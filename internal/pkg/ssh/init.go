package ssh

import (
	appLogger "aidoc-backend/internal/pkg/logger"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/pkg/sftp"
	"go.uber.org/zap"
	gossh "golang.org/x/crypto/ssh"
)

const (
	logTag                 = "util_ssh_helper"
    defaultAllCmdTimeout   = time.Second * 60
    defaultEveryCmdTimeout = time.Second * 10
	defaultConnectTimeout  = time.Second * 10
)

// Info Ssh 连接所需的信息
type Info struct {
	Host      string
	Port      string
	User      string
	Pwd       string
	KeyPath   string
	KeyPass   string
	ProxyHost string
	ProxyPort string
	ProxyUser string
	ProxyPwd  string
}

func NewInfo(host string, port string, user string, pwd string) *Info {
	return &Info{Host: host, Port: port, User: user, Pwd: pwd}
}

type CmdFinishHelper struct {
	adapter CmdFinishAdapter
	block   chan struct{}
}

func (c *CmdFinishHelper) CheckFinished(stdout string) {
	if c.adapter.IsFinished(stdout) {
		c.CancelWait()
	}
}

func (c *CmdFinishHelper) WaitCmdFinished() {
	<-c.block
}

func (c *CmdFinishHelper) CancelWait() {
	c.block <- struct{}{}
}

func NewCmdFinishHelper(adapter CmdFinishAdapter) *CmdFinishHelper {
	return &CmdFinishHelper{
		adapter: adapter,
		block:   make(chan struct{}),
	}
}

type sshRecord struct {
	client  *gossh.Client
	session *gossh.Session
	stdin   io.WriteCloser
	stdout  io.Reader
	stderr  io.Reader
}

// CmdFinishAdapter 命令结束适配器，用于检查命令是否结束
type CmdFinishAdapter interface {
	// IsFinished 根据命令返回情况判断是否结束
	IsFinished(stdout string) bool
}

// PwdEnterAdapter 密码输入适配器，用于在合适的时机自动输入密码
type PwdEnterAdapter interface {
	// CheckNeedPwd 根据命令返回情况判断是否需要输入密码
	CheckNeedPwd(stdout string) bool
	// GetPwd 提供密码
	GetPwd() string
}

type Helper struct {
	info            *Info
	sshRecord       *sshRecord
	cmdFinishHelper *CmdFinishHelper
	pwdEnterAdapter PwdEnterAdapter

	connected bool
	lock      sync.Mutex

	workerOnce sync.Once
	stdoutText *strings.Builder
	stderrText *strings.Builder
}

func (h *Helper) Connect() error {
	return h.ConnectWithTimeout(defaultConnectTimeout)
}

func (h *Helper) ConnectWithTimeout(timeout time.Duration) error {
	if h.sshRecord != nil {
		return errors.New("已经打开")
	}

	auths := []gossh.AuthMethod{}
	if h.info.Pwd != "" {
		auths = append(auths, gossh.Password(h.info.Pwd))
	}
	if h.info.KeyPath != "" {
		if signer, err := loadSigner(h.info.KeyPath, h.info.KeyPass); err == nil {
			auths = append(auths, gossh.PublicKeys(signer))
		}
	}
	sshConfig := &gossh.ClientConfig{
		User:            h.info.User,
		Auth:            auths,
		HostKeyCallback: gossh.InsecureIgnoreHostKey(),
		HostKeyAlgorithms: []string{
			"ssh-rsa",
			"rsa-sha2-256",
			"rsa-sha2-512",
			"ecdsa-sha2-nistp256",
			"ecdsa-sha2-nistp384",
			"ecdsa-sha2-nistp521",
			"ssh-ed25519",
			"ssh-dss",
		},
		Timeout: timeout,
	}

	addr := fmt.Sprintf("%s:%s", h.info.Host, h.info.Port)
	var client *gossh.Client
	if strings.TrimSpace(h.info.ProxyHost) != "" {
		proxyAuths := []gossh.AuthMethod{}
		if h.info.ProxyPwd != "" {
			proxyAuths = append(proxyAuths, gossh.Password(h.info.ProxyPwd))
		}
		proxyCfg := &gossh.ClientConfig{User: h.info.ProxyUser, Auth: proxyAuths, HostKeyCallback: gossh.InsecureIgnoreHostKey(), HostKeyAlgorithms: sshConfig.HostKeyAlgorithms, Timeout: timeout}
		proxyAddr := fmt.Sprintf("%s:%s", h.info.ProxyHost, h.info.ProxyPort)
		pclient, perr := gossh.Dial("tcp", proxyAddr, proxyCfg)
		if perr != nil {
			return fmt.Errorf("连接失败：%v", perr)
		}
		conn, derr := pclient.Dial("tcp", addr)
		if derr != nil {
			_ = pclient.Close()
			return fmt.Errorf("连接失败：%v", derr)
		}
		cconn, chans, reqs, nerr := gossh.NewClientConn(conn, addr, sshConfig)
		if nerr != nil {
			_ = pclient.Close()
			return fmt.Errorf("连接失败：%v", nerr)
		}
		client = gossh.NewClient(cconn, chans, reqs)
	} else {
		c, err := gossh.Dial("tcp", addr, sshConfig)
		if err != nil {
			return fmt.Errorf("连接失败：%v", err)
		}
		client = c
	}

	session, err := client.NewSession()
	if err != nil {
		return fmt.Errorf("交换机 SSH 会话创建失败：%v", err)
	}

	modes := gossh.TerminalModes{
		gossh.ECHO:          0,
		gossh.TTY_OP_ISPEED: 14400,
		gossh.TTY_OP_OSPEED: 14400,
	}

	err = session.RequestPty("xterm", 80, 150, modes)
	if err != nil {
		return fmt.Errorf("虚拟终端请求失败：%v", err)
	}

	stdin, err := session.StdinPipe()
	if err != nil {
		return fmt.Errorf("StdinPipe 获取失败：%v", err)
	}

	stdout, err := session.StdoutPipe()
	if err != nil {
		return fmt.Errorf("StdoutPipe 获取失败：%v", err)
	}

	stderr, err := session.StderrPipe()
	if err != nil {
		return fmt.Errorf("StderrPipe 获取失败：%v", err)
	}

	h.connected = true
	h.sshRecord = &sshRecord{client, session, stdin, stdout, stderr}
	return nil
}

func (h *Helper) Close() error {
	h.lock.Lock()
	if !h.connected {
		h.lock.Unlock()
		return errors.New("未处于连接状态")
	}

	if h.sshRecord == nil {
		h.lock.Unlock()
		return errors.New("没有连接记录")
	}

	h.connected = false
	h.lock.Unlock()

	if h.sshRecord.session != nil {
		err := h.sshRecord.session.Close()
		if err != nil {
			return fmt.Errorf("ssh session 关闭出错：%v", err)
		}
	}

	if h.sshRecord.client != nil {
		err := h.sshRecord.client.Close()
		if err != nil {
			return fmt.Errorf("ssh client 关闭出错：%v", err)
		}
	}

	return nil
}

func (h *Helper) writeStdoutLocked(text string) {
	h.lock.Lock()
	defer h.lock.Unlock()

	h.stdoutText.WriteString(text)
}

func (h *Helper) clearStdoutLocked() {
	h.lock.Lock()
	defer h.lock.Unlock()

	h.stdoutText.Reset()
}

func (h *Helper) readStdoutLocked() string {
	h.lock.Lock()
	defer h.lock.Unlock()

	return h.stdoutText.String()
}

func (h *Helper) writeStderrLocked(text string) {
	h.lock.Lock()
	defer h.lock.Unlock()

	h.stderrText.WriteString(text)
}

func (h *Helper) readStderrLocked() string {
	h.lock.Lock()
	defer h.lock.Unlock()

	return h.stderrText.String()
}

// 不断读取 reader 的内容
func keepReaderReading(reader io.Reader) (out string, err error) {
	buffer := make([]byte, 2048)
	output := &strings.Builder{}
	for {
		n, err := reader.Read(buffer)
		if err != nil && err != io.EOF {
			// 读取出现异常
			return output.String(), err
		}

		output.Write(buffer[:n])

		if errors.Is(err, io.EOF) {
			// 交互式 shell 被终止
			break
		}
	}

	return output.String(), nil
}

func (h *Helper) writeTextToStdin(text string) (int, error) {
	n, err := h.sshRecord.stdin.Write([]byte(text + "\n"))
	return n, err
}

func (h *Helper) handleCmdOutputAndWait() {
	h.workerOnce.Do(func() {
		// 读取 stdout 协程
		go func() {
			buffer := make([]byte, 2048)
			output := &strings.Builder{}
			for {
				n, err := h.sshRecord.stdout.Read(buffer)
				if err != nil && err != io.EOF {
					// 读取出错
					h.writeStderrLocked(fmt.Sprintf("[SshHelper] stdout 读取出错：%v", err))
					break
				}

				output.Write(buffer[:n])

				if errors.Is(err, io.EOF) {
					// 命令结束
					h.writeStderrLocked("[SshHelper] 命令执行终止")
					break
				}

				bufferText := string(buffer[:n])
				if h.pwdEnterAdapter.CheckNeedPwd(bufferText) {
					_, err := h.writeTextToStdin(h.pwdEnterAdapter.GetPwd())
					if err != nil {
						h.writeStderrLocked(fmt.Sprintf("[SshHelper] 密码写入出错：%v", err))
						break
					}
				} else {
					// 跳过输入密码的流程
					h.cmdFinishHelper.CheckFinished(bufferText)
				}

				h.writeStdoutLocked(bufferText)
				if appLogger.L() != nil && appLogger.IsDev() {
					appLogger.L().Info("ssh stdout", zap.String("out", sanitizeOutput(bufferText)))
				}
			}

			_ = h.Close()
		}()

		// 读取 stderr 协程
		go func() {
			text, err := keepReaderReading(h.sshRecord.stderr)
			if err != nil {
				h.writeStderrLocked(fmt.Sprintf("[SshHelper] stderr 读取出错：%v", err))
			}

			h.writeStderrLocked(text)
			_ = h.Close()
		}()

		// 等待 shell 结束
		go func() {
			if err := h.sshRecord.session.Shell(); err != nil {
				h.writeStderrLocked(fmt.Sprintf("[SshHelper] session.Shell 出错：%v", err))
				_ = h.Close()
			}

			err := h.sshRecord.session.Wait()
			if err != nil {
				h.writeStderrLocked(fmt.Sprintf("[SshHelper] session.Wait 出错：%v", err))
				_ = h.Close()
			}
		}()
	})

	// 等待登录设备后的初始输出结束
	_, err := runWithTimeout(defaultEveryCmdTimeout, func() any {
		h.cmdFinishHelper.WaitCmdFinished()
		return nil
	})
	if err != nil {
		h.writeStderrLocked(fmt.Sprintf("[SshHelper] 服务器初始输出读取出错：%v", err))
		_ = h.Close()
	}

	// 清理登录后的输出内容
	h.clearStdoutLocked()
}

func (h *Helper) Exec(commands ...string) (stdout, stderr string, err error) {
	return h.ExecWithTimeout(defaultAllCmdTimeout, commands...)
}

func (h *Helper) ExecWithTimeout(timeout time.Duration, commands ...string) (stdout, stderr string, err error) {
	h.lock.Lock()
	if !h.connected {
		h.lock.Unlock()
		return "", "", errors.New("未连接")
	}

	h.lock.Unlock()

	// 初始化命令接收和输出读取
	h.handleCmdOutputAndWait()

	retError, timoutError := runWithTimeout[error](timeout, func() error {
		for _, cmd := range commands {
			_, err := h.writeTextToStdin(cmd)
			if err != nil {
				return fmt.Errorf("命令 %s 写入失败：%v", cmd, err)
			}

			// 等待每条命令结束
			_, err = runWithTimeout(defaultEveryCmdTimeout, func() any {
				h.cmdFinishHelper.WaitCmdFinished()
				return nil
			})

			if err != nil {
				return fmt.Errorf("命令 %s 执行超时", cmd)
			}
		}

		return nil
	})

	if timoutError != nil {
		h.cmdFinishHelper.CancelWait()
		_ = h.Close()
		return sanitizeOutput(h.readStdoutLocked()), sanitizeOutput(h.readStderrLocked()), errors.New("命令执行超时")
	}

	if retError != nil {
		// 命令执行异常
		return sanitizeOutput(h.readStdoutLocked()), sanitizeOutput(h.readStderrLocked()), retError
	}

	// 命令执行完毕
	return sanitizeOutput(h.readStdoutLocked()), sanitizeOutput(h.readStderrLocked()), nil
}

type EmptyPwdAdapter struct {
}

func (e EmptyPwdAdapter) CheckNeedPwd(string) bool {
	return false
}

func (e EmptyPwdAdapter) GetPwd() string {
	return ""
}

func NewHelper(info *Info, cmdFinishAdapter CmdFinishAdapter) *Helper {
	return NewHelperWithPwd(info, cmdFinishAdapter, EmptyPwdAdapter{})
}

func NewHelperWithPwd(info *Info, cmdFinishAdapter CmdFinishAdapter, pwdEnterAdapter PwdEnterAdapter) *Helper {
	return &Helper{
		info:            info,
		cmdFinishHelper: NewCmdFinishHelper(cmdFinishAdapter),
		pwdEnterAdapter: pwdEnterAdapter,
		stdoutText:      &strings.Builder{},
		stderrText:      &strings.Builder{},
	}
}

// util

// runWithTimeout 执行 task，如果超时，返回 err，t 为 task 的返回值
func runWithTimeout[T any](timeout time.Duration, task func() T) (rets T, timoutError error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	done := make(chan struct{})
	var ret T
	var retLock sync.Mutex

	go func() {
		ret1 := task()

		retLock.Lock()
		ret = ret1
		retLock.Unlock()

		close(done)
	}()

	select {
	case <-done:
		return ret, nil
	case <-ctx.Done():
		return ret, errors.New("执行超时")
	}
}

// test

func TestSshHelper() {

	// info := NewInfo("10.8.0.13", "22", "h3c", "Infrawaves@421!@#")
	info := NewInfo("192.168.2.26", "2222", "wsh", "650274")
	cmdFinishAdapter := NewCommonServerCmdFinishAdapter()
	helper := NewHelper(info, cmdFinishAdapter)
	err := helper.Connect()
	if err != nil {
		if appLogger.L() != nil {
			appLogger.L().Fatal("ssh connect 失败", zap.Error(err))
		} else {
			fmt.Println("ssh connect 失败:", err)
		}
	}

	defer func(helper *Helper) {
		_ = helper.Close()
	}(helper)

	stdout, stderr, err := helper.ExecWithTimeout(time.Second*3, "echo 'hello world'")
	if err != nil {
		if appLogger.L() != nil {
			appLogger.L().Fatal("执行出错", zap.String("tag", logTag), zap.Error(err))
		} else {
			fmt.Println("执行出错:", err)
		}
	}

	if appLogger.L() != nil {
		appLogger.L().Info("stdout", zap.String("out", stdout))
		appLogger.L().Info("stderr", zap.String("err", stderr))
	} else {
		fmt.Println("stdout:", stdout)
		fmt.Println("stderr:", stderr)
	}

}

func loadSigner(p string, pass string) (gossh.Signer, error) {
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	if pass != "" {
		return gossh.ParsePrivateKeyWithPassphrase(b, []byte(pass))
	}
	return gossh.ParsePrivateKey(b)
}

func (h *Helper) RunCommand(cmd string) (string, error) {
	if h.sshRecord == nil || h.sshRecord.client == nil {
		return "", errors.New("未连接")
	}
	s, err := h.sshRecord.client.NewSession()
	if err != nil {
		return "", err
	}
	defer s.Close()
	out, err := s.CombinedOutput(cmd)
	if err != nil {
		return sanitizeOutput(string(out)), err
	}
	return sanitizeOutput(string(out)), nil
}

func sanitizeOutput(s string) string {
	ansi := regexp.MustCompile(`\x1b\[[0-9;]*[A-Za-z]`)
	osc := regexp.MustCompile(`\x1b][^\x07]*\x07`)
	mode := regexp.MustCompile(`\x1b\[\?2004[hl]`)
	s = ansi.ReplaceAllString(s, "")
	s = osc.ReplaceAllString(s, "")
	s = mode.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "")
	return s
}

func (h *Helper) Upload(content []byte, remotePath string) error {
	if h.sshRecord == nil || h.sshRecord.client == nil {
		return errors.New("未连接")
	}
	c, err := sftp.NewClient(h.sshRecord.client)
	if err != nil {
		return err
	}
	defer c.Close()
	dir := path.Dir(remotePath)
	if err := c.MkdirAll(dir); err != nil {
		return err
	}
	f, err := c.Create(remotePath)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.Write(content); err != nil {
		return err
	}
	return nil
}
