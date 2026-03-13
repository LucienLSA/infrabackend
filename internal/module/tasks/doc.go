// 任务模块包文档
//
// 作用
// 负责将任务相关服务与路由绑定 注册 HTTP 接口
// 提供任务创建 查询 取消 重试 目标查询 删除 日志查询 模板列表
//
// 路由
// /api/v1/tasks/ws 推送最近任务信息
// /api/v1/tasks/start 创建任务
// /api/v1/tasks 列表查询 支持过滤与分页
// /api/v1/tasks/:task_id 任务详情
// /api/v1/tasks/:task_id 删除为取消 标记状态
// /api/v1/tasks/:task_id/hard_delete 硬删除任务与目标
// /api/v1/tasks/:task_id/retry 重试任务 可选指定目标
// /api/v1/tasks/:task_id/targets 目标列表
// /api/v1/tasks/:task_id/targets/:server_ip 单目标查询
// /api/v1/tasks/:task_id/targets/:server_ip 单目标删除
// /api/v1/tasks/:task_id/logs 按任务查询执行日志
// /api/v1/tasks/:task_id/logs/:server_ip 按任务与目标查询执行日志
// /api/v1/tasks/templates 模板列表
//
// 集成
// 在应用启动时通过工厂注册模块 完成服务初始化与路由注册
// 使用统一的数据库与配置实例 保证依赖一致
package tasks
