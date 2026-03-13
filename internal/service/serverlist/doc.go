// 服务器清单服务包文档
//
// 作用
// 聚合统一服务器列表 支持按类型与状态过滤 并提供统计信息
//
// 目录
// service.go 服务实现 包含列表与统计 以及三类构建函数
//
// 核心流程
// List 依据过滤参数 调用各类型构建函数 合并并过滤 返回列表与计数
// Stats 复用 List 产物 计算在线与离线数量 与类型计数
//
// 关键入口
// internal/service/serverlist/service.go:26 NewService 创建服务实例
// internal/service/serverlist/service.go:32 List 返回服务器列表
// internal/service/serverlist/service.go:82 Stats 返回统计信息
// internal/service/serverlist/service.go:105 buildGPU 构建 GPU 列表
// internal/service/serverlist/service.go:143 buildCPU 构建 CPU 列表
// internal/service/serverlist/service.go:181 buildStorage 构建存储列表
//
// 依赖关系
// 依赖服务器列表仓储 提供设备信息 与类型表查询
//
// 新增或修改指引
// 新增类型时 需在仓储层增加查询接口 在服务层新增构建函数 并在 List 合并
// 角色与字段需与设备信息保持一致 保证展示与统计一致
//
// 测试与校验
// 使用种子数据或真实数据 验证三类列表与统计结果是否匹配
package serverlist
