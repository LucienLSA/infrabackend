// WebSocket 处理器包文档
//
// 作用
// 提供告警与终端连接的握手与处理 实现子协议协商 与心跳设置
//
// 目录
// alerts.go 告警握手 回显子协议 注册客户端 启动读写泵
// terminal.go 终端握手 参数检查 升级连接 与服务转发
//
// 核心流程
// alerts 握手后将客户端注册到 Hub 通过写泵发送心跳 读泵在异常时注销
// terminal 验证参数 成功升级后转发到终端服务
//
// 关键入口
// internal/transport/http/handler/v1/ws/alerts.go:18 Handle 告警握手与注册
// internal/transport/http/handler/v1/ws/terminal.go:24 Handle 终端握手与转发
//
// 依赖关系
// 依赖 ws Hub 与终端服务
//
// 新增或修改指引
// 新增消息类型 在模块中发布 或在服务层构造 再通过 Hub 分发
// 握手协议细节 可以在处理器中扩展子协议字段与校验
//
// 测试与校验
// 通过浏览器或脚本连接 验证子协议 心跳 与消息收发
package ws
