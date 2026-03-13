// 认证仓储包文档
//
// 作用
// 提供账号与分组查询 以及管理员种子写入
//
// 目录
// models.go 模型定义
// repository.go 查询函数 与种子初始化
//
// 核心流程
// 通过用户名查询账号 关联查询账号与分组关系
// 根据配置生成默认管理员账号 用于开发环境初始化
//
// 关键入口
// internal/repo/auth/repository.go:10 GetAccountByUsername 按用户名查询
// internal/repo/auth/repository.go:18 ListGroupsByAccountID 查询分组
// internal/repo/auth/repository.go:37 EnsureAdminSeed 管理员种子
//
// 依赖关系
// 依赖 gorm 数据库实例 与配置包
//
// 新增或修改指引
// 新增字段时先更新模型 再在查询函数中扩展筛选与返回
//
// 测试与校验
// 使用本地数据库验证查询结果与种子行为
package auth
