package main

import (
	"fmt"
	"os"
	"strconv"
	"time"

	gossh "golang.org/x/crypto/ssh"
)

func env(key, def string) string {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	return v
}

func loadSigner(path string, passphrase string) (gossh.Signer, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if passphrase != "" {
		return gossh.ParsePrivateKeyWithPassphrase(b, []byte(passphrase))
	}
	return gossh.ParsePrivateKey(b)
}

func main() {
	host := env("SSH_HOST", "192.168.2.26")
	portStr := env("SSH_PORT", "2222")
	user := env("SSH_USER", "wsh")
	pass := env("SSH_PASS", "650274")
	key := env("SSH_KEY", "")
	keyPass := env("SSH_PASSPHRASE", "")
	cmd := env("SSH_CMD", "echo hello")

	port, _ := strconv.Atoi(portStr)

	auths := []gossh.AuthMethod{}
	if pass != "" {
		auths = append(auths, gossh.Password(pass))
	}
	if key != "" {
		signer, err := loadSigner(key, keyPass)
		if err == nil {
			auths = append(auths, gossh.PublicKeys(signer))
		} else {
			fmt.Println("load key error:", err)
		}
	}

	cfg := &gossh.ClientConfig{User: user, Auth: auths, HostKeyCallback: gossh.InsecureIgnoreHostKey(), Timeout: 10 * time.Second}
	addr := fmt.Sprintf("%s:%d", host, port)
	client, err := gossh.Dial("tcp", addr, cfg)
	if err != nil {
		fmt.Println("dial error:", err)
		os.Exit(1)
	}
	defer client.Close()

	session, err := client.NewSession()
	if err != nil {
		fmt.Println("new session error:", err)
		os.Exit(1)
	}
	defer session.Close()

	out, err := session.CombinedOutput(cmd)
	if err != nil {
		fmt.Println("run error:", err)
	}
	fmt.Println(string(out))
}
