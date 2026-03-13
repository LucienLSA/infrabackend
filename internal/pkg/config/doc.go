package config

// 本包负责系统配置的加载与校验
// 设计目标为清晰的职责拆分与可维护扩展
// 对外保持稳定的接口 Load MustLoad 以及 Config 结构
// 代码不设置默认值 缺失项直接报错 便于定位配置来源
//
// 加载工作流程
// 1 读取 .env 注入进程环境 使用 env.go 的 loadDotEnv
// 2 初始化 viper 启用环境变量覆盖 前缀为 AIDOC 下划线分隔
// 3 合并配置文件 使用如下顺序
//    a 合并 configs 目录下的 config.d 中的全部 yaml 文件 按文件名排序 合并到 viper
//    b 根据 app.env 或环境变量 AIDOC_APP_ENV 选择 environments 目录下对应 yaml 并合并
//    c 若存在 configs 目录下的 local.yaml 则最后合并一次 用于开发者本地覆盖
// 4 按领域读取到 Config 结构 使用 readers.go 的分域读取函数
// 5 执行严格校验 使用 validate.go 的校验函数 缺失项报错
// 6 返回最终的 *Config 调用方可通过 cfg.HTTP 等字段使用配置
//
// 文件职责说明
// loader.go 对外入口 包含 Load MustLoad Addr 组织整体流程
// env.go 仅负责读取 .env 并注入到环境变量
// merge.go 负责对单个文件和目录的合并逻辑 合并到 viper 配置
// readers.go 提供分域读取函数 将 viper 中的键解析为各领域结构
// validate.go 提供分域和总入口的校验逻辑 必填项与生产环境附加项
//
// 领域类型文件命名约定
// appconfig.go 定义 AppConfig
// httpconfig.go 定义 HTTPConfig 以及 CORSConfig
// logconfig.go 定义 LogConfig
// databaseconfig.go 定义 DatabaseConfig
// authconfig.go 定义 AuthConfig 以及相关子类型
// sshconfig.go 定义 SSHConfig 和 SSHHost 以及必要方法
// userconfig.go 定义 UserConfig
//
// 扩展指南 新增一个配置域时需要完成的改动
// 1 新建 xxxconfig.go 定义该域的结构体 字段通过 mapstructure 标签与配置键对应
// 2 在 readers.go 中增加该域的读取函数 使用 viper.UnmarshalKey 解析到结构体
// 3 在 config.go 的 Config 结构中新增该域字段 便于统一返回
// 4 在 validate.go 中补充该域的校验逻辑 若该域存在必填项或约束
// 5 在 loader.go 的组装阶段调用新增的读取函数 并按需要参与校验
//
// 变更指南 修改加载顺序或来源时需要关注的文件
// 1 merge.go 若调整文件合并规则 或增加过滤与排序策略 在此修改
// 2 loader.go 若新增新的来源层级 或改变合并优先级 在此调整组织流程
// 3 validate.go 若新增新的校验规则 在此补充
//
// 原则与注意事项
// 1 不在代码设置默认值 所有默认值应来源于配置文件或环境变量 缺失项直接报错
// 2 保持对外接口稳定 调用方无需感知内部文件拆分
// 3 错误信息应明确指出缺失的键或非法的值 便于快速定位
// 4 文件命名使用全小写 避免混淆 领域文件使用 xxxconfig.go 命名
// 5 合并顺序为 config.d 然后 environments 然后 local 环境变量在最终覆盖阶段生效
