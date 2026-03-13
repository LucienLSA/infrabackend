package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"sync"
	"time"

	"aidoc-backend/internal/pkg/config"
	"aidoc-backend/internal/pkg/database"
	repoauth "aidoc-backend/internal/repo/auth"

	jwt "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// ErrInvalidCredentials 表示用户名或密码错误。
var ErrInvalidCredentials = errors.New("invalid credentials")

type Claims struct {
	Username string   `json:"sub"`
	Roles    []string `json:"roles"`
	Nickname string   `json:"nickname,omitempty"`
	jwt.RegisteredClaims
}

type RefreshClaims struct {
	jwt.RegisteredClaims
}

// Service 处理认证与用户信息的基础逻辑。
type Service struct {
	db                *database.Client
	tokenTTL          time.Duration
	refreshTTL        time.Duration
	secret            string
	issuer            string
	maxSessions       int
	revocationEnabled bool
	refreshPepper     string
	revoked           map[string]struct{}
	revokedMu         sync.RWMutex
}

// NewService 创建认证服务。
func NewService(db *database.Client, cfg *config.Config) *Service {
	s := &Service{
		db:                db,
		tokenTTL:          cfg.Auth.TokenTTL,
		refreshTTL:        cfg.Auth.RefreshTTL,
		secret:            defaultSecret(cfg.Auth.Secret, cfg.App.Env),
		issuer:            cfg.Auth.Issuer,
		maxSessions:       cfg.Auth.Sessions.MaxPerUser,
		revocationEnabled: cfg.Auth.Revocation.Enabled,
		refreshPepper:     strings.TrimSpace(cfg.Auth.Security.RefreshPepper),
		revoked:           make(map[string]struct{}),
	}
	go s.startCleanup()
	return s
}

type Tokens struct {
	AccessToken      string
	AccessExpiresIn  int
	RefreshToken     string
	RefreshExpiresIn int
	JTI              string
}

func (s *Service) Login(ctx context.Context, username, password string, deviceId string, ua string, ip string) (Tokens, error) {
	var (
		dbh = s.db.DB()
	)
	acc, ok := repoauth.GetAccountByUsername(dbh, username)
	if !ok {
		return Tokens{}, ErrInvalidCredentials
	}
	if bcrypt.CompareHashAndPassword([]byte(acc.PasswordHash), []byte(password)) != nil {
		return Tokens{}, ErrInvalidCredentials
	}
	groups, err := repoauth.ListGroupsByAccountID(dbh, acc.ID)
	if err != nil {
		return Tokens{}, err
	}
	var roleCodes []string
	for _, g := range groups {
		roleCodes = append(roleCodes, g.Code)
	}
	user := config.AuthUser{Username: acc.Username, Nickname: acc.Nickname, Roles: roleCodes}
	access, accessExp, _, err := s.generateAccess(user)
	if err != nil {
		return Tokens{}, err
	}
	isAdmin := hasRole(roleCodes, "admin")
	var refresh string
	var refreshExp int
	var refreshJTI string
	if isAdmin {
		refresh, refreshExp, refreshJTI, err = s.generateRefresh(acc.Username)
		if err != nil {
			return Tokens{}, err
		}
	}
	rolesSnapshot := strings.Join(roleCodes, ",")
	now := time.Now()
	var devPtr, uaPtr, ipPtr, rsPtr *string
	if strings.TrimSpace(deviceId) != "" {
		v := strings.TrimSpace(deviceId)
		devPtr = &v
	}
	if strings.TrimSpace(ua) != "" {
		v := strings.TrimSpace(ua)
		uaPtr = &v
	}
	if strings.TrimSpace(ip) != "" {
		v := strings.TrimSpace(ip)
		ipPtr = &v
	}
	if strings.TrimSpace(rolesSnapshot) != "" {
		v := rolesSnapshot
		rsPtr = &v
	}
	if isAdmin {
		hash := s.hashRefresh(refresh)
		sess := &repoauth.AuthSession{
			AccountID:      acc.ID,
			JTI:            refreshJTI,
			TokenHash:      hash,
			IssuedAt:       now,
			ExpiresAt:      now.Add(s.refreshTTL),
			RotatedFromJTI: nil,
			UA:             uaPtr,
			IP:             ipPtr,
			DeviceID:       devPtr,
			RolesSnapshot:  rsPtr,
			Revoked:        false,
		}
		if err := repoauth.CreateSession(dbh, sess, s.maxSessions); err != nil {
			return Tokens{}, err
		}
	}
	return Tokens{AccessToken: access, AccessExpiresIn: accessExp, RefreshToken: refresh, RefreshExpiresIn: refreshExp, JTI: refreshJTI}, nil
}

func (s *Service) IssueToken(user config.AuthUser) (string, error) {
	token, _, _, err := s.generateAccess(user)
	return token, err
}

func (s *Service) generateToken(user config.AuthUser) (string, error) {
	token, _, _, err := s.generateAccess(user)
	return token, err
}

func (s *Service) LogoutWithDevice(_ context.Context, token string, deviceId string) {
	if token == "" {
		return
	}
	parsed, err := jwt.ParseWithClaims(token, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		return []byte(s.secret), nil
	})
	if err != nil || !parsed.Valid {
		return
	}
	if claims, ok := parsed.Claims.(*Claims); ok {
		if claims.ID != "" {
			s.revokedMu.Lock()
			s.revoked[claims.ID] = struct{}{}
			s.revokedMu.Unlock()
			if s.revocationEnabled {
				var acc repoauth.AuthInfo
				db := s.db.DB()
				if err := db.Where("username = ?", claims.Username).First(&acc).Error; err == nil {
					_ = repoauth.MarkAccessRevoked(db, claims.ID, &acc.ID, claims.ExpiresAt.Time, "logout")
					var target repoauth.AuthSession
					q := db.Model(&repoauth.AuthSession{}).Where("account_id = ? AND revoked = 0", acc.ID)
					if strings.TrimSpace(deviceId) != "" {
						q = q.Where("device_id = ?", strings.TrimSpace(deviceId))
					}
					_ = q.Order("issued_at DESC").First(&target).Error
					if target.ID > 0 {
						_ = db.Model(&repoauth.AuthSession{}).Where("id = ?", target.ID).Update("revoked", true).Error
					}
				}
			}
		}
	}
}

func (s *Service) Logout(ctx context.Context, token string) {
	s.LogoutWithDevice(ctx, token, "")
}

func (s *Service) generateAccess(user config.AuthUser) (string, int, string, error) {
	now := time.Now()
	jti := uuid.NewString()
	claims := Claims{
		Username: user.Username,
		Roles:    append([]string(nil), user.Roles...),
		Nickname: user.Nickname,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    s.issuer,
			Subject:   user.Username,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.tokenTTL)),
			ID:        jti,
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(s.secret))
	if err != nil {
		return "", 0, "", err
	}
	return signed, int(s.tokenTTL.Seconds()), jti, nil
}

func (s *Service) generateRefresh(subject string) (string, int, string, error) {
	now := time.Now()
	jti := uuid.NewString()
	claims := RefreshClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    s.issuer,
			Subject:   subject,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.refreshTTL)),
			ID:        jti,
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(s.secret))
	if err != nil {
		return "", 0, "", err
	}
	return signed, int(s.refreshTTL.Seconds()), jti, nil
}

func (s *Service) Refresh(ctx context.Context, refreshToken string, deviceId string, ua string, ip string) (Tokens, error) {
	if strings.TrimSpace(refreshToken) == "" {
		return Tokens{}, ErrInvalidCredentials
	}
	parsed, err := jwt.ParseWithClaims(refreshToken, &RefreshClaims{}, func(t *jwt.Token) (interface{}, error) {
		return []byte(s.secret), nil
	})
	if err != nil || !parsed.Valid {
		return Tokens{}, ErrInvalidCredentials
	}
	rc, ok := parsed.Claims.(*RefreshClaims)
	if !ok {
		return Tokens{}, ErrInvalidCredentials
	}
	if rc.ExpiresAt != nil && time.Now().After(rc.ExpiresAt.Time) {
		return Tokens{}, ErrInvalidCredentials
	}
	db := s.db.DB()
	sess, found := repoauth.FindSessionByJTI(db, rc.ID)
	if !found {
		return Tokens{}, ErrInvalidCredentials
	}
	if sess.Revoked || time.Now().After(sess.ExpiresAt) {
		return Tokens{}, errors.New("refresh conflict")
	}
	if s.revocationEnabled && repoauth.IsTokenRevoked(db, rc.ID, "refresh") {
		return Tokens{}, errors.New("refresh conflict")
	}
	if s.hashRefresh(refreshToken) != sess.TokenHash {
		return Tokens{}, ErrInvalidCredentials
	}
	roles := []string{}
	if sess.RolesSnapshot != nil {
		for _, r := range strings.Split(*sess.RolesSnapshot, ",") {
			r = strings.TrimSpace(r)
			if r != "" {
				roles = append(roles, r)
			}
		}
	}
	if !hasRole(roles, "admin") {
		return Tokens{}, ErrInvalidCredentials
	}
	user := config.AuthUser{Username: rc.Subject, Nickname: "", Roles: roles}
	access, accessExp, _, err := s.generateAccess(user)
	if err != nil {
		return Tokens{}, err
	}
	nextRefresh, nextExp, nextJTI, err := s.generateRefresh(rc.Subject)
	if err != nil {
		return Tokens{}, err
	}
	now := time.Now()
	var devPtr, uaPtr, ipPtr *string
	if strings.TrimSpace(deviceId) != "" {
		v := strings.TrimSpace(deviceId)
		devPtr = &v
	}
	if strings.TrimSpace(ua) != "" {
		v := strings.TrimSpace(ua)
		uaPtr = &v
	}
	if strings.TrimSpace(ip) != "" {
		v := strings.TrimSpace(ip)
		ipPtr = &v
	}
	nextSess := &repoauth.AuthSession{
		AccountID:      sess.AccountID,
		JTI:            nextJTI,
		TokenHash:      s.hashRefresh(nextRefresh),
		IssuedAt:       now,
		ExpiresAt:      now.Add(s.refreshTTL),
		RotatedFromJTI: &sess.JTI,
		UA:             uaPtr,
		IP:             ipPtr,
		DeviceID:       devPtr,
		RolesSnapshot:  sess.RolesSnapshot,
		Revoked:        false,
	}
	if err := repoauth.RotateSession(db, sess, nextSess); err != nil {
		return Tokens{}, err
	}
	return Tokens{AccessToken: access, AccessExpiresIn: accessExp, RefreshToken: nextRefresh, RefreshExpiresIn: nextExp, JTI: nextJTI}, nil
}

func (s *Service) ParseJWT(token string) (config.AuthUser, bool) {
	parsed, err := jwt.ParseWithClaims(token, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidCredentials
		}
		return []byte(s.secret), nil
	})
	if err != nil || !parsed.Valid {
		return config.AuthUser{}, false
	}
	claims, ok := parsed.Claims.(*Claims)
	if !ok {
		return config.AuthUser{}, false
	}
	if s.issuer != "" && claims.Issuer != s.issuer {
		return config.AuthUser{}, false
	}
	if claims.ExpiresAt != nil && time.Now().After(claims.ExpiresAt.Time) {
		return config.AuthUser{}, false
	}
	if claims.ID != "" {
		s.revokedMu.RLock()
		_, revoked := s.revoked[claims.ID]
		s.revokedMu.RUnlock()
		if revoked {
			return config.AuthUser{}, false
		}
		if s.revocationEnabled {
			if repoauth.IsTokenRevoked(s.db.DB(), claims.ID, "access") {
				return config.AuthUser{}, false
			}
		}
	}
	return config.AuthUser{
		Username: claims.Username,
		Nickname: claims.Nickname,
		Roles:    claims.Roles,
	}, true
}

// Verify 校验 token 并返回对应用户。
func (s *Service) Verify(token string) (config.AuthUser, bool) {
	return s.ParseJWT(token)
}

func (s *Service) startCleanup() {
	ticker := time.NewTicker(1 * time.Hour)
	go func() {
		defer ticker.Stop()
		for range ticker.C {
			repoauth.CleanupExpired(s.db.DB())
		}
	}()
}

type CreateUserInput struct {
	Username string
	Password string
	Nickname string
	Remark   string
	Roles    []string
}

type UpdateUserInput struct {
	Password string
	Nickname string
	Remark   string
	Status   *int
	Roles    []string
}

type UserSummary struct {
	ID       int64
	Username string
	Nickname string
	Remark   string
	Status   int
	Roles    []string
}

func (s *Service) CreateUser(actor config.AuthUser, in CreateUserInput) (int64, error) {
	if !hasRole(actor.Roles, "auth") && !hasRole(actor.Roles, "admin") {
		return 0, ErrInvalidCredentials
	}
	if hasRole(in.Roles, "auth") {
		return 0, ErrInvalidCredentials
	}
	db := s.db.DB()
	acc, err := repoauth.CreateAccount(db, in.Username, in.Password, in.Nickname, in.Remark)
	if err != nil {
		return 0, err
	}
	if len(in.Roles) > 0 {
		if err := repoauth.SetAccountRoles(db, acc.ID, in.Roles); err != nil {
			return 0, err
		}
	}
	return acc.ID, nil
}

func (s *Service) UpdateUser(actor config.AuthUser, id int64, in UpdateUserInput) error {
	if !hasRole(actor.Roles, "auth") && !hasRole(actor.Roles, "admin") {
		return ErrInvalidCredentials
	}
	db := s.db.DB()
	var target repoauth.AuthInfo
	if err := db.First(&target, id).Error; err != nil {
		return err
	}
	if target.Username == "admin" && actor.Username != "admin" {
		return ErrInvalidCredentials
	}
	if len(in.Roles) > 0 {
		if hasRole(in.Roles, "auth") && actor.Username != target.Username {
			return ErrInvalidCredentials
		}
		if err := repoauth.SetAccountRoles(db, id, in.Roles); err != nil {
			return err
		}
	}
	return repoauth.UpdateAccount(db, id, in.Password, in.Nickname, in.Remark, in.Status)
}

func (s *Service) DeleteUser(actor config.AuthUser, id int64) error {
	if !hasRole(actor.Roles, "auth") && !hasRole(actor.Roles, "admin") {
		return ErrInvalidCredentials
	}
	db := s.db.DB()
	var target repoauth.AuthInfo
	if err := db.First(&target, id).Error; err != nil {
		return err
	}
	if target.Username == "admin" {
		return ErrInvalidCredentials
	}
	return repoauth.DeleteAccount(db, id)
}

func hasRole(roles []string, code string) bool {
	for _, r := range roles {
		if r == code {
			return true
		}
	}
	return false
}

func (s *Service) ListUsers(actor config.AuthUser, username string) ([]UserSummary, error) {
	if !hasRole(actor.Roles, "auth") && !hasRole(actor.Roles, "admin") {
		return nil, ErrInvalidCredentials
	}
	db := s.db.DB()
	items, err := repoauth.ListAccounts(db, username)
	if err != nil {
		return nil, err
	}
	out := make([]UserSummary, 0, len(items))
	for _, it := range items {
		groups, gerr := repoauth.ListGroupsByAccountID(db, it.ID)
		if gerr != nil {
			return nil, gerr
		}
		var roleCodes []string
		for _, g := range groups {
			roleCodes = append(roleCodes, g.Code)
		}
		out = append(out, UserSummary{ID: it.ID, Username: it.Username, Nickname: it.Nickname, Remark: it.Remark, Status: it.Status, Roles: roleCodes})
	}
	return out, nil
}

func defaultSecret(in, env string) string {
	if in != "" {
		return in
	}
	if env == "prod" {
		return ""
	}
	return "aidoc-dev-secret"
}

func isBcryptHash(s string) bool {
	return len(s) > 4 && s[:4] == "$2"
}

func (s *Service) hashRefresh(raw string) string {
	base := strings.TrimSpace(raw)
	if base == "" {
		return ""
	}
	src := []byte(s.refreshPepper + ":" + base)
	sum := sha256.Sum256(src)
	return hex.EncodeToString(sum[:])
}
