// 服务器清单模块包文档
//
// 作用
// 装配服务器列表与统计路由 统一前缀命名为 server list
//
// 目录
// module.go 模块工厂 与路由注册
//
// 核心流程
// 创建服务与处理器 在 Register 中挂载列表与统计两个接口
//
// 关键入口
// internal/module/serverlist/module.go:15 newModule 构建模块依赖
// internal/module/serverlist/module.go:21 Register 挂载路由
//
// 依赖关系
// 依赖应用上下文与服务器列表服务
//
// 新增或修改指引
// 若增加过滤项或新类型 在服务层扩展 并保持路由不变 或新增路径
//
// 测试与校验
// 通过查询参数过滤 验证返回数据与统计一致
package serverlist
