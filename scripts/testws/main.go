package main

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

func main() {
	base := os.Getenv("API_BASE_URL")
	if strings.TrimSpace(base) == "" {
		base = "http://localhost:3009"
	}
	token := os.Getenv("TOKEN")
	header := http.Header{}
	if strings.TrimSpace(token) != "" {
		header.Set("Authorization", "Bearer "+token)
	}
	url := deriveWSBase(base) + "/api/v1/ws/alerts"
	d := websocket.Dialer{HandshakeTimeout: 10 * time.Second}
	conn, _, err := d.Dial(url, header)
	if err != nil {
		fmt.Println("WS_ALERTS_ERROR", err)
		os.Exit(1)
	}
	defer conn.Close()
	fmt.Println("WS_ALERTS_OK")
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	var n int
	for n < 5 {
		mt, b, err := conn.ReadMessage()
		if err != nil {
			fmt.Println("WS_ALERTS_READ_ERROR", err)
			break
		}
		s := string(b)
		if len(s) > 200 {
			s = s[:200]
		}
		fmt.Printf("WS_ALERTS_MSG mt=%d len=%d payload=%s\n", mt, len(b), s)
		n++
	}
}

func deriveWSBase(httpBase string) string {
	b := strings.TrimRight(httpBase, "/")
	lb := strings.ToLower(b)
	if strings.HasPrefix(lb, "https://") {
		return "wss://" + strings.TrimPrefix(lb, "https://")
	}
	if strings.HasPrefix(lb, "http://") {
		return "ws://" + strings.TrimPrefix(lb, "http://")
	}
	return "ws://" + b
}
