// 健康模块包文档
//
// 作用
// 负责根路径与状态接口的路由装配
//
// 目录
// module.go 模块工厂 与路由注册
//
// 核心流程
// 创建服务与处理器 挂载根路径 与版本下状态路由
//
// 关键入口
// internal/module/health/module.go:13 newModule 构建模块依赖
// internal/module/health/module.go:19 Register 挂载路由
//
// 依赖关系
// 依赖应用上下文 提供配置与数据库探活
//
// 新增或修改指引
// 若需新增健康项 在服务层扩展 并在处理器返回
//
// 测试与校验
// 通过访问根路径与状态接口 验证数据与中间件链
package health
