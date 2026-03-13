// 服务器清单处理器包文档
//
// 作用
// 提供服务器列表与统计接口 的 HTTP 处理 支持查询参数过滤
//
// 目录
// handler.go 处理器实例 与列表与统计两个接口实现
//
// 核心流程
// List 读取查询参数 调用服务层 获取列表与计数 返回成功或错误
// Stats 调用服务层 获取统计结果 返回成功或错误
//
// 关键入口
// internal/transport/http/handler/v1/serverlist/handler.go:15 NewServerListHandler 创建处理器
// internal/transport/http/handler/v1/serverlist/handler.go:20 List 返回服务器列表
// internal/transport/http/handler/v1/serverlist/handler.go:33 Stats 返回统计信息
//
// 依赖关系
// 依赖服务器清单服务 与统一响应包
//
// 新增或修改指引
// 新增过滤项 在服务层扩展 并在此处读取参数与传递
//
// 测试与校验
// 通过 GET 请求 与不同参数 验证返回正确性
package serverlist
