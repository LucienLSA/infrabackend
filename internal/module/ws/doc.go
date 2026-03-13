// WebSocket 模块包文档
//
// 作用
// 管理告警与终端连接路由 装配 Hub 并定时广播健康与系统状态
//
// 目录
// module.go 模块工厂 与路由注册 包含两个定时广播协程
//
// 核心流程
// 创建终端服务 与告警 Hub 启动 Hub 事件循环
// 每秒获取健康与系统状态 编码后发布到 Hub
// 注册 ws 路由 包含终端 与 alerts
//
// 关键入口
// internal/module/ws/module.go:21 newModule 构建模块依赖 与启动 Hub
// internal/module/ws/module.go:30 定时广播健康状态
// internal/module/ws/module.go:39 定时广播系统状态
// internal/module/ws/module.go:51 Register 挂载路由
//
// 依赖关系
// 依赖应用上下文 配置 健康服务 系统服务 与 Hub
//
// 新增或修改指引
// 如需新增消息类型 在协程中构造并发布 或在其他模块发布
// 客户端握手细节在处理器中实现 子协议按需协商
//
// 测试与校验
// 通过浏览器或脚本连接 alerts 验证定时消息接收 与心跳
package ws
