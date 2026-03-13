// 服务器列表仓储包文档
//
// 作用
// 提供设备信息 与三类服务器查询 按 ip 返回映射
//
// 目录
// models.go 设备与服务器相关模型
// repo.go 仓储接口 设备查询 与按 ip 查询
//
// 核心流程
// 按角色查询设备信息 提取 ip 并在各类型表查询 对齐后返回映射
//
// 关键入口
// internal/repo/serverlist/repo.go:19 DeviceInfosByRoles 按角色查询设备
// internal/repo/serverlist/repo.go:31 DeviceInfoByID 按主键查询设备
//
// 依赖关系
// 依赖 gorm 数据库实例
//
// 新增或修改指引
// 设备角色 与类型表字段需保持一致 保障统计口径统一
//
// 测试与校验
// 使用种子数据验证设备与类型表的对齐关系
package serverlist
