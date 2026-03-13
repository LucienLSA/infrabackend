// CPU 仓储包文档
//
// 作用
// 提供 CPU 服务器模型 与列表查询 按 ip 的映射查询
//
// 目录
// models.go 模型定义
// repo.go 仓储接口 列表 与按 ip 查询
//
// 核心流程
// 列出全部服务器 或按 ip 集合查询 返回键值映射
//
// 关键入口
// internal/repo/cpu/repo.go:15 NewRepository 创建仓储
// internal/repo/cpu/repo.go:19 List 返回列表
//
// 依赖关系
// 依赖 gorm 数据库实例
//
// 新增或修改指引
// 扩展查询时保持上下文与错误返回一致
//
// 测试与校验
// 验证列表数量 与按 ip 查询映射正确
package cpu
