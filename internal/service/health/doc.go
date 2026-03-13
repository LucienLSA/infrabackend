// 健康服务包文档
//
// 作用
// 聚合健康检查数据 包含应用版本 运行状态 与数据库连通性
//
// 目录
// service.go 服务实现 提供根路径与状态接口数据
//
// 核心流程
// Root 返回应用名称与版本状态
// Status 通过数据库探活接口判断连接状态 并返回结构化数据
//
// 关键入口
// internal/service/health/service.go:25 NewService 创建服务实例
// internal/service/health/service.go:32 Root 返回根路径信息
// internal/service/health/service.go:42 Status 返回健康状态
//
// 依赖关系
// 依赖配置包与数据库探活接口 dbChecker
//
// 新增或修改指引
// 若新增检查项 例如外部服务 连通性 检查函数应保持最小接口 并在 Status 聚合
//
// 测试与校验
// 通过断开与连接数据库 验证状态切换是否正确
package health
