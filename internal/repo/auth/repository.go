package auth

import (
	"aidoc-backend/internal/pkg/config"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func GetAccountByUsername(db *gorm.DB, username string) (AuthInfo, bool) {
	var a AuthInfo
	if err := db.Where("username = ?", username).First(&a).Error; err != nil {
		return AuthInfo{}, false
	}
	return a, true
}

func ListGroupsByAccountID(db *gorm.DB, accountID int64) ([]AuthGroup, error) {
	var rels []AuthAccountGroup
	if err := db.Where("account_id = ?", accountID).Find(&rels).Error; err != nil {
		return nil, err
	}
	if len(rels) == 0 {
		return []AuthGroup{}, nil
	}
	ids := make([]int64, 0, len(rels))
	for _, r := range rels {
		ids = append(ids, r.GroupID)
	}
	var groups []AuthGroup
	if err := db.Where("id IN ?", ids).Find(&groups).Error; err != nil {
		return nil, err
	}
	return groups, nil
}

func EnsureAdminSeed(db *gorm.DB, cfg *config.Config) error {
	if cfg == nil {
		return nil
	}
	var count int64
	if err := db.Model(&AuthInfo{}).Where("username = ?", "admin").Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	pwd := cfg.Auth.SeedAdmin.Password
	if pwd == "" && cfg.App.Env == "prod" {
		return nil
	}
	hash := []byte(pwd)
	if !isBcryptHash(pwd) {
		h, err := bcrypt.GenerateFromPassword([]byte(pwd), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		hash = h
	}
	admin := &AuthInfo{Username: "admin", PasswordHash: string(hash), Nickname: cfg.Auth.SeedAdmin.Nickname, Remark: "seed-admin"}
	if err := db.Create(admin).Error; err != nil {
		return err
	}
	codesSet := map[string]struct{}{"admin": {}}
	for _, rule := range cfg.Auth.Policy {
		for _, r := range rule.RequiredRoles {
			if r != "" {
				codesSet[r] = struct{}{}
			}
		}
	}
	codes := make([]string, 0, len(codesSet))
	for k := range codesSet {
		codes = append(codes, k)
	}
	if err := SetAccountRoles(db, admin.ID, codes); err != nil {
		return err
	}
	return nil
}

func isBcryptHash(s string) bool {
	return len(s) > 4 && s[:4] == "$2"
}

func CreateAccount(db *gorm.DB, username, rawPassword, nickname, remark string) (AuthInfo, error) {
	if username == "" {
		return AuthInfo{}, gorm.ErrInvalidData
	}
	if username == "admin" {
		return AuthInfo{}, gorm.ErrInvalidData
	}
	var count int64
	if err := db.Model(&AuthInfo{}).Where("username = ?", username).Count(&count).Error; err != nil {
		return AuthInfo{}, err
	}
	if count > 0 {
		return AuthInfo{}, gorm.ErrRegistered
	}
	pwd := []byte(rawPassword)
	if !isBcryptHash(rawPassword) {
		h, err := bcrypt.GenerateFromPassword([]byte(rawPassword), bcrypt.DefaultCost)
		if err != nil {
			return AuthInfo{}, err
		}
		pwd = h
	}
	acc := AuthInfo{Username: username, PasswordHash: string(pwd), Nickname: nickname, Remark: remark, Status: 1}
	if err := db.Create(&acc).Error; err != nil {
		return AuthInfo{}, err
	}
	return acc, nil
}

func UpdateAccount(db *gorm.DB, id int64, password, nickname, remark string, status *int) error {
	var acc AuthInfo
	if err := db.First(&acc, id).Error; err != nil {
		return err
	}
	if acc.Username == "admin" {
		return gorm.ErrInvalidData
	}
	updates := map[string]any{}
	if password != "" {
		var out []byte
		if isBcryptHash(password) {
			out = []byte(password)
		} else {
			h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
			if err != nil {
				return err
			}
			out = h
		}
		updates["password_hash"] = string(out)
	}
	if nickname != "" {
		updates["nickname"] = nickname
	}
	if remark != "" {
		updates["remark"] = remark
	}
	if status != nil {
		updates["status"] = *status
	}
	if len(updates) == 0 {
		return nil
	}
	return db.Model(&AuthInfo{}).Where("id = ?", id).Updates(updates).Error
}

func DeleteAccount(db *gorm.DB, id int64) error {
	var acc AuthInfo
	if err := db.First(&acc, id).Error; err != nil {
		return err
	}
	if acc.Username == "admin" {
		return gorm.ErrInvalidData
	}
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("account_id = ?", id).Delete(&AuthAccountGroup{}).Error; err != nil {
			return err
		}
		if err := tx.Delete(&AuthInfo{}, id).Error; err != nil {
			return err
		}
		return nil
	})
}

func SetAccountRoles(db *gorm.DB, accountID int64, codes []string) error {
	// SetAccountRoles，为账户设置角色码集合；若角色码不存在会自动插入到角色表。
	// 参数：
	//                 db：数据库连接。
	//                 accountID：账户 ID。
	//                 codes：角色码数组（如 "ws-terminal"、"ws-alerts"）。
	// 返回值：
	//                 错误信息；nil 表示成功。
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("account_id = ?", accountID).Delete(&AuthAccountGroup{}).Error; err != nil {
			return err
		}
		if len(codes) == 0 {
			return nil
		}
		for _, code := range codes {
			g, err := ensureGroupCode(tx, code)
			if err != nil {
				return err
			}
			if err := tx.Create(&AuthAccountGroup{AccountID: accountID, GroupID: g.ID}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func ensureGroupCode(db *gorm.DB, code string) (AuthGroup, error) {
	// ensureGroupCode，确保角色码存在；如果不存在则自动创建后返回。
	// 参数：
	//                 db：数据库连接。
	//                 code：角色码（作为 AuthGroup.code）。
	// 返回值：
	//                 角色记录；错误信息。
	var g AuthGroup
	if err := db.Where("code = ?", code).First(&g).Error; err == nil {
		return g, nil
	}
	g = AuthGroup{Code: code, Name: code}
	if err := db.Create(&g).Error; err != nil {
		return AuthGroup{}, err
	}
	return g, nil
}

func ListAccounts(db *gorm.DB, username string) ([]AuthInfo, error) {
	var items []AuthInfo
	q := db.Model(&AuthInfo{})
	if username != "" {
		q = q.Where("username LIKE ?", username+"%")
	}
	if err := q.Order("id DESC").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}
