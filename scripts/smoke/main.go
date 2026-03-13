package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"aidoc-backend/internal/pkg/config"
	"github.com/gorilla/websocket"
)

type Endpoint struct {
	Method       string
	Path         string
	RequiresAuth bool
	Optional     bool
	Body         string
}

type Result struct {
	Method string
	Path   string
	Code   int
	Err    error
}

func main() {
	base := os.Getenv("API_BASE_URL")
	if base == "" {
		base = "http://localhost:3000"
	}
	cfg := config.MustLoad("")
	user := "admin"
	pass := cfg.Auth.SeedAdmin.Password
	if strings.TrimSpace(pass) == "" {
		envPass := os.Getenv("SMOKE_PASSWORD")
		if strings.TrimSpace(envPass) != "" {
			pass = envPass
		} else {
			pass = "admin123"
		}
	}

	client := &http.Client{Timeout: 20 * time.Second}
	if err := waitReady(client, base, 90, 1*time.Second); err != nil {
		fmt.Printf("API NOT READY: %v\n", err)
		os.Exit(1)
	}
	token, err := login(client, base, user, pass)
	if err != nil {
		fmt.Printf("LOGIN FAILED: %v\n", err)
		os.Exit(1)
	}
	wsBase, werr := getWSBaseURL(base, token)
	if werr != nil {
		// 不阻塞其余检查；WS 握手将回退使用 http->ws 推导
		fmt.Printf("WARN: get ws_base_url failed: %v\n", werr)
	}
	endpoints, derr := discoverEndpoints()
	if derr != nil {
		fmt.Printf("DISCOVER FAILED: %v\n", derr)
		os.Exit(1)
	}
	endpoints = ensureLogoutLast(endpoints)

	var failures int
	for _, ep := range endpoints {
		res := hit(client, base, token, wsBase, ep)
		if res.Err != nil {
			fmt.Printf("%s %s ERROR: %v\n", res.Method, res.Path, res.Err)
			if !ep.Optional {
				failures++
			}
			continue
		}
		if res.Code < 200 || res.Code >= 300 {
			fmt.Printf("%s %s FAILED: status=%d\n", res.Method, res.Path, res.Code)
			if !ep.Optional {
				failures++
			}
		} else {
			fmt.Printf("%s %s OK: status=%d\n", res.Method, res.Path, res.Code)
		}
	}

	if failures > 0 {
		os.Exit(1)
	}
}

func waitReady(_ *http.Client, base string, attempts int, sleep time.Duration) error {
	// 使用 WebSocket 握手确认 /api/v1/status 就绪
	for i := 0; i < attempts; i++ {
		code, err := wsDial(strings.TrimRight(base, "/"), "/api/v1/status", "")
		if err == nil && code == 101 {
			return nil
		}
		time.Sleep(sleep)
	}
	return fmt.Errorf("timeout waiting for %s", "/api/v1/status")
}

func login(client *http.Client, base, user, pass string) (string, error) {
	payload := map[string]string{"username": user, "password": pass}
	b, _ := json.Marshal(payload)
	req, err := http.NewRequest("POST", strings.TrimRight(base, "/")+"/api/v1/auth/login", bytes.NewReader(b))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		bb, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("status=%d body=%s", resp.StatusCode, string(bb))
	}
	var out map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	if d, ok := out["data"].(map[string]any); ok {
		if t, ok := d["accessToken"].(string); ok && t != "" {
			return t, nil
		}
	}
	return "", fmt.Errorf("token not found")
}

func hit(client *http.Client, base, token, wsBase string, ep Endpoint) Result {
	if strings.HasPrefix(ep.Path, "/api/v1/ws/") || ep.Path == "/api/v1/status" || ep.Path == "/api/v1/system/status" {
		code, err := wsHandshake(wsBase, base, token, ep)
		return Result{Method: ep.Method, Path: ep.Path, Code: code, Err: err}
	}
	url := strings.TrimRight(base, "/") + ep.Path
	var body io.Reader
	if ep.Body != "" {
		body = bytes.NewBufferString(ep.Body)
	}
	req, err := http.NewRequest(ep.Method, url, body)
	if err != nil {
		return Result{Method: ep.Method, Path: ep.Path, Err: err}
	}
	if ep.RequiresAuth && token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if ep.Method == "POST" && ep.Body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil {
		return Result{Method: ep.Method, Path: ep.Path, Err: err}
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)
	return Result{Method: ep.Method, Path: ep.Path, Code: resp.StatusCode}
}
func discoverEndpoints() ([]Endpoint, error) {
	cfg := config.MustLoad("")
	pubs := cfg.Auth.Public
	var out []Endpoint
	b, err := os.ReadFile("scripts/api.json")
	if err != nil {
		return nil, fmt.Errorf("read scripts/api.json: %w", err)
	}
	var payload struct {
		Routes []struct {
			Method string `json:"method"`
			Path   string `json:"path"`
		} `json:"routes"`
		GeneratedAt string `json:"generated_at"`
	}
	if err := json.Unmarshal(b, &payload); err != nil {
		return nil, fmt.Errorf("unmarshal scripts/api.json: %w", err)
	}
	for _, r := range payload.Routes {
		m := strings.ToUpper(r.Method)
		p := r.Path
		if !strings.HasPrefix(p, "/api/") {
			continue
		}
		if strings.Contains(p, ":") {
			continue
		}
		if strings.HasSuffix(p, "/*") {
			continue
		}
		ep := Endpoint{Method: m, Path: p}
		ep.RequiresAuth = strings.HasPrefix(p, "/api/v1") && !isPublic(pubs, p, m)
		if m == "POST" || strings.HasPrefix(p, "/api/v1/ws/") {
			ep.Optional = true
		}
		out = append(out, ep)
	}
	return out, nil
}

func ensureLogoutLast(in []Endpoint) []Endpoint {
	var out []Endpoint
	var has bool
	for _, ep := range in {
		if ep.Method == "POST" && ep.Path == "/api/v1/auth/logout" {
			has = true
			continue
		}
		out = append(out, ep)
	}
	le := Endpoint{Method: "POST", Path: "/api/v1/auth/logout", RequiresAuth: true, Optional: true}
	if has {
		out = append(out, le)
		return out
	}
	out = append(out, le)
	return out
}

func getWSBaseURL(base, token string) (string, error) {
	// 通过 WS 连接读取首条消息，提取 ws_base_url
	header := http.Header{}
	if strings.TrimSpace(token) != "" {
		header.Set("Authorization", "Bearer "+token)
	}
	d := websocket.Dialer{HandshakeTimeout: 10 * time.Second}
	wsURL := deriveWSBase(strings.TrimRight(base, "/")) + "/api/v1/system/status"
	conn, _, err := d.Dial(wsURL, header)
	if err != nil {
		return "", err
	}
	defer conn.Close()
	_, b, err := conn.ReadMessage()
	if err != nil {
		return "", err
	}
	var out map[string]any
	if err := json.Unmarshal(b, &out); err != nil {
		return "", err
	}
	if u, ok := out["ws_base_url"].(string); ok && strings.TrimSpace(u) != "" {
		return u, nil
	}
	return "", fmt.Errorf("ws_base_url not found")
}

func wsHandshake(wsBase, httpBase, token string, ep Endpoint) (int, error) {
	// 推导 wsBaseURL
	base := wsBase
	if strings.TrimSpace(base) == "" {
		base = deriveWSBase(strings.TrimRight(httpBase, "/"))
	}
	// 终端需要 ip 参数
	path := ep.Path
	if strings.HasPrefix(path, "/api/v1/ws/terminal") {
		cfg := config.MustLoad("")
		ip := strings.TrimSpace(cfg.SSH.Hostname)
		if ip == "" && len(cfg.SSH.Hosts) > 0 {
			ip = strings.TrimSpace(cfg.SSH.Hosts[0].IP)
		}
		if ip == "" {
			ip = "127.0.0.1"
		}
		if !strings.Contains(path, "?") {
			path = path + "?ip=" + ip + "&rows=24&cols=80"
		}
	}
	url := strings.TrimRight(base, "/") + path
	header := http.Header{}
	if ep.RequiresAuth && token != "" {
		header.Set("Authorization", "Bearer "+token)
	}
	d := websocket.Dialer{HandshakeTimeout: 10 * time.Second}
	conn, _, err := d.Dial(url, header)
	if err != nil {
		return 0, err
	}
	defer conn.Close()
	return 101, nil
}

func wsDial(httpBase, path, token string) (int, error) {
	url := deriveWSBase(httpBase) + path
	header := http.Header{}
	if strings.TrimSpace(token) != "" {
		header.Set("Authorization", "Bearer "+token)
	}
	d := websocket.Dialer{HandshakeTimeout: 10 * time.Second}
	conn, _, err := d.Dial(url, header)
	if err != nil {
		return 0, err
	}
	defer conn.Close()
	return 101, nil
}

func deriveWSBase(httpBase string) string {
	b := strings.TrimRight(httpBase, "/")
	lower := strings.ToLower(b)
	if strings.HasPrefix(lower, "https://") {
		return "wss://" + strings.TrimPrefix(lower, "https://")
	} else if strings.HasPrefix(lower, "http://") {
		return "ws://" + strings.TrimPrefix(lower, "http://")
	}
	return "ws://" + b
}

func isPublic(routes []config.AuthPublicRoute, fullPath, method string) bool {
	method = strings.ToUpper(method)
	for _, r := range routes {
		if matchMethod(r.Method, method) && matchPath(r.Path, fullPath) {
			return true
		}
	}
	return false
}

func matchMethod(expect, actual string) bool {
	return expect == "*" || strings.ToUpper(expect) == actual
}
func matchPath(expect, actual string) bool {
	if expect == "*" {
		return true
	}
	if strings.HasSuffix(expect, "/*") {
		prefix := strings.TrimSuffix(expect, "/*")
		return strings.HasPrefix(actual, prefix)
	}
	return expect == actual
}
