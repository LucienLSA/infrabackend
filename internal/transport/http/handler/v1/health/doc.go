// 健康处理器包文档
//
// 作用
// 提供根路径与状态接口 的 HTTP 处理
//
// 目录
// handler.go 处理器实例 与两个接口实现
//
// 核心流程
// Root 返回应用名称与版本
// Status 返回数据库连通状态 与运行状态
//
// 关键入口
// internal/transport/http/handler/v1/health/handler.go:16 NewHealthHandler 创建处理器
// internal/transport/http/handler/v1/health/handler.go:21 Root 返回根路径
// internal/transport/http/handler/v1/health/handler.go:26 Status 返回健康状态
//
// 依赖关系
// 依赖健康服务
//
// 新增或修改指引
// 如需新增健康项 在服务层扩展 并在此处返回
//
// 测试与校验
// 通过 GET 请求 验证数据与鉴权中间件链
package health
