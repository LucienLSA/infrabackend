// WebSocket 包文档
//
// 作用
// 管理告警中心 实现客户端注册 注销 消息广播 心跳与读写泵
//
// 目录
// hub.go Hub 客户端 以及读写泵 实现 发布与订阅
//
// 核心流程
// 客户端连接后注册 加入管理集合
// 服务端发布消息 通过广播分发到所有客户端
// 写泵定时发送心跳 读泵在连接断开时触发注销
//
// 关键入口
// internal/pkg/ws/hub.go:16 NewHub 创建告警中心
// internal/pkg/ws/hub.go:18 Run 启动事件循环
// internal/pkg/ws/hub.go:31 Publish 发布消息
// internal/pkg/ws/hub.go:56 ReadPump 读取消息 与异常退出
// internal/pkg/ws/hub.go:40 WritePump 写入消息 与心跳
//
// 依赖关系
// 与模块路由与处理器协作 完成握手 与消息构造
//
// 新增或修改指引
// 新增消息类型时 定义结构 并在发布处编码为文本 或二进制
// 如需改变心跳策略 在写泵定时器处调整
//
// 测试与校验
// 通过本地连接 验证发布 与心跳机制 工作正常
package ws
