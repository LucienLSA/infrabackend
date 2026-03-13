// 系统模块包文档
//
// 作用
// 负责系统路由与服务装配 将系统状态与菜单接口挂载到版本路由
//
// 目录
// module.go 模块工厂 与路由注册
//
// 核心流程
// 在模块工厂中创建服务与处理器 在 Register 中挂载路由
//
// 关键入口
// internal/module/system/module.go:13 newModule 构建模块依赖
// internal/module/system/module.go:19 Register 挂载路由
//
// 依赖关系
// 依赖应用上下文 提供数据库与配置 依赖系统服务与处理器
//
// 新增或修改指引
// 新增接口时 在处理器中实现 并在 Register 中增加路由项
//
// 测试与校验
// 通过访问对应路径 验证返回数据与权限中间件链是否正常
package system
