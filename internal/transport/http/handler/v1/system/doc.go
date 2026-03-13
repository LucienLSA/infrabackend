// 系统处理器包文档
//
// 作用
// 提供系统状态 与菜单接口 的 HTTP 处理
//
// 目录
// handler.go 处理器实例 与两个接口实现
//
// 核心流程
// Status 从服务获取系统状态 返回结构化数据
// Menu 返回静态菜单结构
//
// 关键入口
// internal/transport/http/handler/v1/system/handler.go:16 NewSystemHandler 创建处理器
// internal/transport/http/handler/v1/system/handler.go:21 Status 返回状态
// internal/transport/http/handler/v1/system/handler.go:26 Menu 返回菜单
//
// 依赖关系
// 依赖系统服务
//
// 新增或修改指引
// 如需新增接口 在服务层提供能力 并在此处添加方法与路由
//
// 测试与校验
// 通过 GET 请求 验证返回结构 与鉴权中间件链
package system
