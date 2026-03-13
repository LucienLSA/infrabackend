package notify

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"aidoc-backend/internal/pkg/config"
	notifyrepo "aidoc-backend/internal/repo/notify"

	gomail "gopkg.in/gomail.v2"
)

type Service struct {
	cfg        *config.NotificationConfig
	httpClient *http.Client
	repo       *notifyrepo.Repository
}

func NewService(cfg *config.NotificationConfig) *Service {
	return &Service{cfg: cfg, httpClient: &http.Client{}}
}

var defaultService *Service

func Init(cfg *config.NotificationConfig) {
	defaultService = NewService(cfg)
}

func Default() *Service { return defaultService }

func (s *Service) SendEmail(subject string, body string) error {
	if s.cfg == nil {
		return nil
	}
	if !s.cfg.Email.Enabled {
		return fmt.Errorf("SMTP未启用")
	}
	recipients := s.cfg.Email.To
	if s.repo != nil {
		if list, err := s.repo.List("email"); err == nil && len(list) > 0 {
			recipients = make([]string, 0, len(list))
			for _, it := range list {
				recipients = append(recipients, it.Address)
			}
		}
	}
	if len(recipients) == 0 {
		return nil
	}
	host := deriveSMTPHost(s.cfg.Email.SMTPHost, s.cfg.Email.From, s.cfg.Email.Username, recipients)
	port := s.cfg.Email.SMTPPort
	if port == 0 {
		port = 587
	}
	if strings.Contains(host, "example.com") || strings.TrimSpace(host) == "" {
		return fmt.Errorf("SMTP未配置")
	}
	if strings.TrimSpace(s.cfg.Email.Username) == "" || strings.TrimSpace(s.cfg.Email.Password) == "" || strings.TrimSpace(s.cfg.Email.From) == "" {
		return fmt.Errorf("SMTP凭据不完整")
	}
	from := s.cfg.Email.From
	to := recipients
	m := gomail.NewMessage()
	m.SetHeader("From", from)
	m.SetHeader("To", to...)
	m.SetHeader("Subject", subject)
	m.SetBody("text/plain", body)
	d := gomail.NewDialer(host, port, s.cfg.Email.Username, s.cfg.Email.Password)
	d.TLSConfig = &tls.Config{ServerName: host}
	if port == 465 {
		d.SSL = true
	}
	return d.DialAndSend(m)
}

func extractDomain(email string) string {
	parts := strings.Split(strings.TrimSpace(email), "@")
	if len(parts) == 2 {
		return strings.ToLower(strings.TrimSpace(parts[1]))
	}
	return ""
}

func deriveSMTPHost(defaultHost string, from string, username string, recipients []string) string {
	h := strings.TrimSpace(defaultHost)
	if h != "" && !strings.Contains(h, "example.com") {
		return h
	}
	var d string
	fd := extractDomain(from)
	if fd != "" && !strings.Contains(fd, "example.com") {
		d = fd
	}
	if d == "" {
		ud := extractDomain(username)
		if ud != "" && !strings.Contains(ud, "example.com") {
			d = ud
		}
	}
	if d == "" {
		for _, rcpt := range recipients {
			rd := extractDomain(rcpt)
			if rd != "" && !strings.Contains(rd, "example.com") {
				d = rd
				break
			}
		}
	}
	if d == "" {
		if fd != "" {
			d = fd
		} else if len(recipients) > 0 {
			d = extractDomain(recipients[0])
		} else {
			return h
		}
	}
	switch d {
	case "gmail.com", "googlemail.com":
		return "smtp.gmail.com"
	case "qq.com":
		return "smtp.qq.com"
	case "163.com":
		return "smtp.163.com"
	case "126.com":
		return "smtp.126.com"
	case "yeah.net":
		return "smtp.yeah.net"
	case "sina.com":
		return "smtp.sina.com"
	case "sohu.com":
		return "smtp.sohu.com"
	case "aliyun.com", "aliyun.com.cn":
		return "smtp.aliyun.com"
	case "outlook.com", "hotmail.com", "live.com", "msn.com":
		return "smtp-mail.outlook.com"
	case "office365.com":
		return "smtp.office365.com"
	case "yahoo.com", "yahoo.com.cn":
		return "smtp.mail.yahoo.com"
	case "icloud.com":
		return "smtp.mail.me.com"
	default:
		return "smtp." + d
	}
}

func (s *Service) SendWebhook(eventType string, payload string) error {
	if s.cfg == nil || !s.cfg.Webhook.Enabled {
		return nil
	}
	req, err := http.NewRequest("POST", s.cfg.Webhook.URL, bytes.NewBufferString(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if sec := strings.TrimSpace(s.cfg.Webhook.Secret); sec != "" {
		mac := hmac.New(sha256.New, []byte(sec))
		mac.Write([]byte(payload))
		req.Header.Set("X-Signature", hex.EncodeToString(mac.Sum(nil)))
	}
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return err
	}
	_ = resp.Body.Close()
	return nil
}

func (s *Service) SendFeishuText(message string) error {
	if s.repo == nil {
		return nil
	}
	list, err := s.repo.List("feishu")
	if err != nil || len(list) == 0 {
		return err
	}
	type Content struct {
		Text string `json:"text"`
	}
	type Body struct {
		MsgType string  `json:"msg_type"`
		Content Content `json:"content"`
	}
	payload, _ := json.Marshal(Body{MsgType: "text", Content: Content{Text: message}})
	for _, it := range list {
		req, e := http.NewRequest("POST", strings.TrimSpace(it.Address), bytes.NewBuffer(payload))
		if e != nil {
			continue
		}
		req.Header.Set("Content-Type", "application/json")
		resp, e := s.httpClient.Do(req)
		if e != nil {
			continue
		}
		_ = resp.Body.Close()
	}
	return nil
}

func (s *Service) SendDingTalkText(message string) error {
	if s.repo == nil {
		return nil
	}
	list, err := s.repo.List("dingtalk")
	if err != nil || len(list) == 0 {
		return err
	}
	type Text struct {
		Content string `json:"content"`
	}
	type Body struct {
		MsgType string `json:"msgtype"`
		Text    Text   `json:"text"`
	}
	payload, _ := json.Marshal(Body{MsgType: "text", Text: Text{Content: message}})
	for _, it := range list {
		req, e := http.NewRequest("POST", strings.TrimSpace(it.Address), bytes.NewBuffer(payload))
		if e != nil {
			continue
		}
		req.Header.Set("Content-Type", "application/json")
		resp, e := s.httpClient.Do(req)
		if e != nil {
			continue
		}
		_ = resp.Body.Close()
	}
	return nil
}

func (s *Service) AddRecipient(ctx context.Context, channel, addr string) error {
	if s.repo == nil {
		return nil
	}
	a := strings.TrimSpace(addr)
	if a == "" {
		return nil
	}
	return s.repo.Upsert(ctx, strings.TrimSpace(channel), a, true)
}

func (s *Service) RemoveRecipient(ctx context.Context, channel, addr string) error {
	if s.repo == nil {
		return nil
	}
	a := strings.TrimSpace(addr)
	if a == "" {
		return nil
	}
	return s.repo.Remove(ctx, strings.TrimSpace(channel), a)
}

func (s *Service) ListRecipients(channel string) ([]string, error) {
	if s.repo == nil {
		return nil, nil
	}
	list, err := s.repo.List(strings.TrimSpace(channel))
	if err != nil {
		return nil, err
	}
	res := make([]string, 0, len(list))
	for _, it := range list {
		res = append(res, it.Address)
	}
	return res, nil
}

func (s *Service) ListEmailRecipients() ([]string, error) {
	return s.ListRecipients("email")
}

func (s *Service) SendSMS(message string) error {
	if s.cfg == nil || !s.cfg.SMS.Enabled {
		return nil
	}
	// 预留: 集成具体短信供应商（例如阿里云/腾讯云）
	// 当前为占位实现，避免引入外部依赖。
	return nil
}

func (s *Service) UpdateWebhook(url string, secret string) {
	if s.cfg == nil {
		return
	}
	s.cfg.Webhook.URL = strings.TrimSpace(url)
	s.cfg.Webhook.Secret = secret
	s.cfg.Webhook.Enabled = s.cfg.Webhook.URL != ""
}

func (s *Service) UpdateEmailRecipients(to []string) {
	if s.cfg == nil {
		return
	}
	var clean []string
	for _, v := range to {
		t := strings.TrimSpace(v)
		if t != "" {
			clean = append(clean, t)
		}
	}
	s.cfg.Email.To = clean
	s.cfg.Email.Enabled = len(clean) > 0 || s.cfg.Email.Enabled
}

func (s *Service) BindRepository(repo *notifyrepo.Repository) { s.repo = repo }

func (s *Service) AddEmailRecipient(ctx context.Context, addr string) error {
	if s.repo == nil {
		return nil
	}
	a := strings.TrimSpace(addr)
	if a == "" {
		return nil
	}
	return s.repo.Upsert(ctx, "email", a, true)
}

func (s *Service) RemoveEmailRecipient(ctx context.Context, addr string) error {
	if s.repo == nil {
		return nil
	}
	a := strings.TrimSpace(addr)
	if a == "" {
		return nil
	}
	return s.repo.Remove(ctx, "email", a)
}
