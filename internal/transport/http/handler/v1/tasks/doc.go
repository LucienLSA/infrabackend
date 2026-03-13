// 任务 HTTP 处理包文档
//
// 作用
// 提供任务相关的 REST 与 WebSocket 接口
// 负责解析请求 参数校验 与统一响应格式
//
// 接口说明
// Start 创建任务 请求体为通用 DSL
// List 列表查询 支持类型 名称 发起者 状态 与时间范围过滤
// Get 任务详情 返回任务与所有目标
// Cancel 取消任务 更新状态为已取消
// Retry 重试任务 支持指定目标
// TargetsList 目标列表
// TargetGet 单目标详情
// TargetDelete 单目标删除
// LogsByTask 按任务查询执行日志
// LogsByTaskAndIP 按任务与目标查询执行日志
// Templates 返回内置模板 用于快速验证与演示
// Stream WebSocket 推送最近任务信息
//
// 设计要点
// 统一使用响应封装 输出 code data err msg 四段式结构
// 使用请求上下文贯穿调用 保持超时与取消语义
package tasks
