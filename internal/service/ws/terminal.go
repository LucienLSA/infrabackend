package ws

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"time"

	"aidoc-backend/internal/pkg/config"
	"github.com/gorilla/websocket"
	gossh "golang.org/x/crypto/ssh"
)

type TerminalService struct{ cfg config.SSHConfig }

func NewTerminalService(cfg config.SSHConfig) *TerminalService { return &TerminalService{cfg: cfg} }

func (s *TerminalService) Serve(conn *websocket.Conn, ip string, rows, cols int) error {
	sshCfg := s.cfg.Resolve(ip)
	auths := []gossh.AuthMethod{}
	if sshCfg.Password != "" {
		auths = append(auths, gossh.Password(sshCfg.Password))
	}
	cfg := &gossh.ClientConfig{User: sshCfg.Username, Auth: auths, HostKeyCallback: gossh.InsecureIgnoreHostKey(), Timeout: sshCfg.TimeoutDuration()}
	client, err := gossh.Dial("tcp", sshAddr(sshCfg.Hostname, sshCfg.EffectivePort()), cfg)
	if err != nil {
		writeClose(conn, "ssh_error")
		conn.Close()
		return err
	}
	session, err := client.NewSession()
	if err != nil {
		writeClose(conn, "ssh_error")
		client.Close()
		conn.Close()
		return err
	}
	stdin, _ := session.StdinPipe()
	stdout, _ := session.StdoutPipe()
	stderr, _ := session.StderrPipe()
	if err := session.RequestPty("xterm-256color", rows, cols, gossh.TerminalModes{}); err != nil {
		writeClose(conn, "ssh_error")
		session.Close()
		client.Close()
		conn.Close()
		return err
	}
	if err := session.Shell(); err != nil {
		writeClose(conn, "ssh_error")
		session.Close()
		client.Close()
		conn.Close()
		return err
	}
	done := make(chan struct{})
	go copyOut(conn, stdout, done)
	go copyOut(conn, stderr, done)
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	go func() {
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				_ = conn.WriteControl(websocket.PingMessage, []byte("ping"), time.Now().Add(5*time.Second))
			}
		}
	}()
	for {
		mt, data, err := conn.ReadMessage()
		if err != nil {
			break
		}
		if mt != websocket.TextMessage && mt != websocket.BinaryMessage {
			continue
		}
		if isJSON(data) {
			var msg map[string]any
			if json.Unmarshal(data, &msg) == nil {
				if t, ok := msg["type"].(string); ok && t == "resize" {
					r := toInt(msg["rows"])
					c := toInt(msg["cols"])
					if r > 0 && c > 0 {
						_ = session.WindowChange(r, c)
					}
					continue
				}
			}
		}
		if _, err := stdin.Write(data); err != nil {
			break
		}
	}
	writeClose(conn, "client_closed")
	session.Close()
	client.Close()
	conn.Close()
	return nil
}

func sshAddr(host string, port int) string { return host + ":" + strconv.Itoa(port) }

func isJSON(b []byte) bool {
	if len(b) == 0 {
		return false
	}
	c := b[0]
	return c == '{' || c == '['
}

func toInt(v any) int {
	switch x := v.(type) {
	case float64:
		return int(x)
	case int:
		return x
	case string:
		n, _ := strconv.Atoi(x)
		return n
	default:
		return 0
	}
}

func copyOut(conn *websocket.Conn, r io.Reader, done chan struct{}) {
	br := bufio.NewReader(r)
	for {
		p, err := br.ReadBytes('\n')
		if len(p) > 0 {
			_ = conn.WriteMessage(websocket.TextMessage, p)
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				close(done)
				return
			}
			close(done)
			return
		}
	}
}

func writeClose(conn *websocket.Conn, reason string) {
	_ = conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"close","reason":"`+reason+`"}`))
}
