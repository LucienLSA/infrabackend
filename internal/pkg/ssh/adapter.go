package ssh

import (
	"strings"
)

// CommonCmdFinishAdapter 通用命令结束适适配器
type CommonCmdFinishAdapter struct {
	finishMarks []string
}

func (c *CommonCmdFinishAdapter) IsFinished(stdout string) bool {
	trim := strings.TrimSpace(stdout)

	for _, mark := range c.finishMarks {
		if strings.HasSuffix(trim, mark) {
			return true
		}
	}

	return false
}

func NewCommonCmdFinishAdapter(finishMarks ...string) *CommonCmdFinishAdapter {
	return &CommonCmdFinishAdapter{
		finishMarks: finishMarks,
	}
}

// CommonServerCmdFinishAdapter 服务器通用命令结束适配器
type CommonServerCmdFinishAdapter struct {
	*CommonCmdFinishAdapter
}

func NewCommonServerCmdFinishAdapter() *CommonServerCmdFinishAdapter {
	return &CommonServerCmdFinishAdapter{
		CommonCmdFinishAdapter: NewCommonCmdFinishAdapter("$", "#"),
	}
}

// RuijieSwitchCmdFinishAdapter 锐捷交换机命令结束适配器
type RuijieSwitchCmdFinishAdapter struct {
	*CommonCmdFinishAdapter
}

func NewRuijieSwitchCmdFinishAdapter() *RuijieSwitchCmdFinishAdapter {
	return &RuijieSwitchCmdFinishAdapter{
		CommonCmdFinishAdapter: NewCommonCmdFinishAdapter(">", "#"),
	}
}

// HuaweiSwitchCmdFinishAdapter 锐捷交换机命令结束适配器
type HuaweiSwitchCmdFinishAdapter struct {
	*CommonCmdFinishAdapter
}

func NewHuaweiSwitchCmdFinishAdapter() *HuaweiSwitchCmdFinishAdapter {
	return &HuaweiSwitchCmdFinishAdapter{
		CommonCmdFinishAdapter: NewCommonCmdFinishAdapter(">", "]"),
	}
}

// CommonPwdEnterAdapter 通用密码输入适配器
type CommonPwdEnterAdapter struct {
	enterPwdMark []string
	pwd          string
}

func (c *CommonPwdEnterAdapter) CheckNeedPwd(stdout string) bool {
	trim := strings.TrimSpace(stdout)
	for _, mark := range c.enterPwdMark {
		if strings.HasSuffix(trim, mark) {
			return true
		}
	}

	return false
}

func (c *CommonPwdEnterAdapter) GetPwd() string {
	return c.pwd
}

func NewCommonPwdEnterAdapter(pwd string, enterPwdMark ...string) *CommonPwdEnterAdapter {
	return &CommonPwdEnterAdapter{
		pwd:          pwd,
		enterPwdMark: enterPwdMark,
	}
}

// CommonServerPwdEnterAdapter 服务器通用密码适配器
type CommonServerPwdEnterAdapter struct {
	*CommonPwdEnterAdapter
}

func NewCommonServerPwdEnterAdapter(pwd string) *CommonServerPwdEnterAdapter {
	return &CommonServerPwdEnterAdapter{
		CommonPwdEnterAdapter: NewCommonPwdEnterAdapter(pwd, "的密码：", "password for"),
	}
}

// RuijieSwitchPwdEnterAdapter 锐捷交换机密码适配器
type RuijieSwitchPwdEnterAdapter struct {
	*CommonPwdEnterAdapter
}

func NewRuijieSwitchPwdEnterAdapter(pwd string) *RuijieSwitchPwdEnterAdapter {
	return &RuijieSwitchPwdEnterAdapter{
		CommonPwdEnterAdapter: NewCommonPwdEnterAdapter(pwd, "Password:"),
	}
}
