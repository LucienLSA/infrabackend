// 任务仓储包文档
//
// 作用
// 管理任务表的数据访问 提供新增 更新 查询 与时间范围列表
//
// 目录
// models.go 模型定义
// repo.go 仓储接口 与具体方法
//
// 核心流程
// 上下文驱动的写入与查询 按任务标识更新字段 按创建时间倒序返回列表
//
// 关键入口
// internal/repo/tasks/repo.go:12 NewRepository 创建仓储
// internal/repo/tasks/repo.go:15 Create 新增任务
// internal/repo/tasks/repo.go:18 UpdateFields 更新字段
// internal/repo/tasks/repo.go:23 FindByTaskID 按标识查询
// internal/repo/tasks/repo.go:30 ListSince 按时间列表
//
// 依赖关系
// 依赖 gorm 数据库实例
//
// 新增或修改指引
// 扩展字段时 同步模型 与更新函数的白名单
//
// 测试与校验
// 通过最小样例验证新增 更新 与查询一致
package tasks
