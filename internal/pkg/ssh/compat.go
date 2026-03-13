package ssh

import (
    "aidoc-backend/internal/pkg/config"
    "strconv"
)

type Client struct{ h *Helper }

func NewClient(cfg config.SSHConfig) *Client {
    host := cfg.Hostname
    if host == "" {
        host = cfg.Hostname
    }
    info := &Info{Host: host, Port: strconv.Itoa(cfg.EffectivePort()), User: cfg.Username, Pwd: cfg.Password, KeyPath: cfg.PrivateKey, KeyPass: cfg.Passphrase}
    return &Client{h: NewHelper(info, NewCommonServerCmdFinishAdapter())}
}

func (c *Client) Connect() error                 { return c.h.Connect() }
func (c *Client) Close() error                   { return c.h.Close() }
func (c *Client) Run(cmd string) (string, error) { return c.h.RunCommand(cmd) }
func (c *Client) Upload(content []byte, remotePath string) error {
	return c.h.Upload(content, remotePath)
}
