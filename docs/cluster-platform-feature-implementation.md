# 集群平台功能实现说明（基于 infrabackend）

## 1. 文档目的

本文档用于说明以下能力在当前后端工程中的实现方式，并给出可直接落地的接口与数据流设计：

- 集群概览（BMC 联通、OS 装机、交换机联通、集群测试、单机压测）
- 集群信息管理（设备信息、拓扑连接关系）
- GPU/CPU/存储/交换机状态检查
- PXE 装机模板与 ISO 管理
- 多服务器批量装机、进度与日志
- 软件功能模块安装（管理/计算/存储/镜像/数据库/监控/Web）
- 交换机配置（端口分配、VLAN、网络参数）
- GPU 在线压测、端口误码率、网络连通与性能
- NCCL 测试、算力测试（单机/多机）
- 软件仓库管理（检索、登记、版本、架构）

说明：文档优先对齐当前代码结构，必要处补充增强方案，确保功能可演进。

---

## 2. 总体架构与模块映射

### 2.1 分层架构

当前项目采用典型分层：

- transport 层：HTTP Handler，处理入参校验、响应格式
- module 层：路由注册与服务装配
- service 层：业务编排、任务调度、采集与聚合
- repo 层：数据库访问（设备表、检查记录、任务记录等）
- domain 层：业务模型与 DTO

核心路由在 /api/v1 下通过模块自动注册。

### 2.2 与本需求相关的现有模块

- 集群/状态：system, health, serverlist
- 设备与拓扑：connection, topology
- 服务器状态：gpu/gpuserver, cpu/cpuserver, storageserver
- 检查任务：envcheck, tasks
- 装机：batchinstall
- 压测：gpu/gpustress, gpu/gpuburn, gpu/p2pbandwidth, dcgm
- 软件安装与仓库：software/softwareinstall, software/softwarerepo
- 远程执行：ssh（Celery 异步）

---

## 3. 集群概览实现

## 3.1 目标

概览页展示 5 类核心进度：

- BMC 联通
- OS 装机完成
- 交换机设备联通
- 集群测试进度
- 单机压测进度

## 3.2 当前实现基础

已有 /env-check/deployment-progress 能直接输出进度结构（rackMounting, osInstallation, networkRackMounting, softwareConfig, singleNodeTesting, clusterTesting），其中：

- rackMounting 通过 device_info.bmc_ip 是否非空统计
- osInstallation 通过 device_info.business_ip 是否非空统计
- networkRackMounting 通过设备角色包含“交换机”且 BMC 信息有效统计
- softwareConfig 通过 OSVersion 是否非空统计
- singleNodeTesting、clusterTesting 当前为可视化占位百分比（70%/50%）

## 3.3 建议增强（使概览真实可追踪）

将占位值改成可计算指标：

- 单机压测进度：统计类型为 gpuburn、gpustress、dcgm 且状态 completed 的任务占比
- 集群测试进度：统计 type=nccl_test、cluster_benchmark 等任务完成率
- 交换机联通：基于拓扑检查 bad_links/total_links 或交换机采集任务结果

建议新增聚合接口：

- GET /api/v1/overview/progress

返回统一结构：

- infra: bmc, os_install, switch_connect
- test: single_node, cluster
- summary: online_nodes, offline_nodes, active_tasks

## 3.4 数据来源

- device_info：BMC/业务IP/角色/机柜等
- gpu_servers/cpu_servers/storage_servers：在线状态与最近刷新时间
- env_check_records/gpu_check_results：检查结果
- tasks/task_targets/task_exec_logs：任务实时与历史

---

## 4. 集群信息管理（设备信息 + 拓扑关系）

## 4.1 设备信息管理

现有能力：

- serverlist 服务可按 GPU/CPU/Storage 聚合统一列表
- 支持 stats 统计在线离线、类型分布
- envcheck 支持设备导入（Excel/LLD）与历史上传记录

实现方式：

1. 前端上传设备台账（Excel/LLD）
2. parser 解析为设备记录 + 连接记录
3. ApplyParseResult 落库到 device_info / 关联表
4. serverlist 聚合多表后输出统一列表

## 4.2 拓扑关系管理

现有能力：

- connection 模块提供连接关系导入、查询、导出、设备/端口/线缆视图
- topology/check 执行 LLDP + NIC + GPU Topo 联合校验

拓扑校验核心逻辑：

1. 读取 Nodes、LLDP、NIC、GPU topo、cluster_nodes
2. 过滤 leaf -> server 链路，去重并排除管理口
3. 将远端端口映射到 mlx 网卡
4. 校验 GPU 绑定关系
5. 产出 bad_nodes、bad_links、issues（带原因）

这可以直接支撑“连接关系可视化 + 异常链路定位”。

---

## 5. GPU 服务器状态检查实现

## 5.1 目标字段

需要展示：

- IP 地址
- GPU 数量/型号/显存
- 操作系统
- 驱动版本
- CUDA 版本
- 风扇转速
- 运行时间

## 5.2 当前实现

gpuserver 模块提供：

- 列表：GET /gpu/server
- 刷新：POST /gpu/server/refresh
- 统计：GET /gpu/server/stats
- 详情：GET /gpu/server/:id/details
- 刷新流：GET /gpu/server/refresh/stream

数据路径：

1. 初始数据来自 gpu_servers 表
2. refresh 时通过 SSH collector 采集并更新表字段
3. details 接口融合 gpu_servers + device_info

字段覆盖情况：

- 已覆盖：IP、GPUCount、GPUModel、Memory/TotalMemory、OS、Uptime、DriverVersion、CUDAVersion
- 风扇转速字段已预留 FanSpeed，但当前主要为占位，建议在采集脚本中增加 nvidia-smi --query-gpu=fan.speed 并落库

## 5.3 建议采集命令

- GPU 基础：nvidia-smi --query-gpu=name,memory.total,driver_version,utilization.gpu,temperature.gpu,fan.speed --format=csv,noheader,nounits
- CUDA 版本：nvcc --version 或读取 /usr/local/cuda/version.json
- 运行时间：uptime -p

---

## 6. 存储/CPU/交换机状态检查实现

## 6.1 存储服务器

已实现：

- GET /storage/server
- GET /storage/server/stats
- GET /storage/server/:id/details
- POST /storage/server/refresh

采集维度：容量、IOPS、吞吐、延迟、CPU/内存、温度、电源状态等。

## 6.2 CPU 服务器

已实现：

- GET /cpu/server
- GET /cpu/server/stats
- GET /cpu/server/:id/details
- POST /cpu/server/refresh
- POST /cpu/server/test-connection

采集维度：CPU/内存/磁盘使用率、负载、网络、进程数、温度、服务状态、运行时长等。

## 6.3 交换机状态

现状：

- envcheck 任务模型中已支持 target_switches
- SSH 适配层支持交换机命令适配（不同厂商）
- 但 envcheck.executeTask 当前主流程仅执行 serverIDs，交换机执行链路仍需补齐

建议实现：

1. 新增 switch collector（按厂商 CLI 模板）
2. executeTask 中并行处理 target_switches
3. 写入 switch_check_results 表
4. 聚合进 BatchSummary 与概览进度

---

## 7. PXE 装机模板与 ISO 管理实现

## 7.1 ISO 管理

batch-install 已支持：

- GET /batch-install/isos：扫描 /home/pxe, /var/www/html, /srv/tftp 中 ISO
- POST /batch-install/upload-iso：上传镜像

## 7.2 Ubuntu autoinstall 模板

已支持创建：

- POST /batch-install/create-autoinstall

InstallConfig 字段：

- hostname
- username
- password
- network_interface
- boot_mode
- disk_path
- packages
- timezone
- keyboard_layout

当前 user-data 已写入 hostname/username/password/packages/timezone/keyboard，建议补齐：

- network_interface 静态或 DHCP 配置段
- disk_path 对应 storage layout
- password 使用哈希而非明文

示例增强模板建议：

- network:
  - version: 2
  - ethernets:
    - ${network_interface}: { dhcp4: true }
- storage:
  - layout: { name: direct }

## 7.3 PXE 一键部署

已支持：

- POST /batch-install/pxe/deploy

按 OSVersion 选择脚本（ubuntu220405 / centos79 / centos85），生成配置并部署到 tftp/www/dnsmasq。

---

## 8. 多服务器装机、进度与历史日志

## 8.1 批量装机

接口：

- POST /batch-install/start-batch-install
- GET /batch-install/tasks
- GET /batch-install/tasks/:task_id
- DELETE /batch-install/tasks/:task_id
- GET /batch-install/logs/:task_id/:target_ip

实现：

- 服务层维护任务 map + 持久化 tasks 表
- 每台目标维护进度、状态、日志数组
- 支持取消和单机日志查看

说明：当前默认实现含模拟安装流程（simulateInstall），生产建议替换为真实装机回调或日志监听机制。

## 8.2 通用任务流（可用于装机后动作）

tasks 模块提供通用 DSL 执行器：

- 支持多目标、并行、重试、超时
- 支持 run/cd/upload 步骤
- 支持任务日志回放与目标维度日志
- 支持 WebSocket 实时流

这为“安装后初始化、验收脚本、补丁安装”提供统一执行框架。

---

## 9. 软件功能模块安装实现

目标角色：

- k8s 管理节点
- 计算节点
- 存储节点
- 镜像节点
- 数据库节点
- 监控节点
- Web 服务节点

## 9.1 当前能力

software/install 已具备：

- 按服务器列表批量执行安装
- 基于 GenericTaskRequest 下发 apt 安装与自定义脚本
- 任务查询、取消、重试、模板列表

## 9.2 落地方案

将“节点角色”定义成模板目录（建议在数据库或配置中心管理）：

- role = k8s-master：安装 containerd、kubeadm、kubelet、kubectl、初始化控制面
- role = compute：安装 runtime、驱动、监控 agent
- role = storage：安装 ceph/nfs 组件
- role = registry：安装 harbor 或 registry
- role = database：安装 mysql/postgresql + 参数模板
- role = monitor：安装 prometheus/node-exporter/grafana
- role = web：安装 nginx + 应用包

执行时：

1. 前端选择角色模板 + 目标服务器
2. 后端展开为 DSL Steps
3. 交给 tasks 服务执行
4. 结果通过 task_targets + exec_logs 回显

---

## 10. 交换机配置实现（端口/VLAN/网络参数）

## 10.1 推荐实现架构

新增 switch-config 模块（建议）并复用 SSH/Celery：

- POST /switch/config/preview
- POST /switch/config/apply
- GET /switch/config/tasks
- GET /switch/config/tasks/:id
- POST /switch/config/rollback

## 10.2 核心能力

- 端口分配：根据 connection 表映射端口与服务器
- VLAN 配置：access/trunk、native vlan、allowed vlan
- 网络参数：管理 IP、网关、MTU、路由、NTP/SNMP

## 10.3 执行流程

1. 生成厂商命令模板（华为/锐捷）
2. preview 输出变更 diff
3. apply 按事务步骤执行（写配置 -> 校验 -> 保存）
4. 失败自动回滚或提示人工确认

## 10.4 审计与安全

- 所有命令落审计日志
- 敏感字段脱敏
- 支持双人审批（可选）

---

## 11. 在线压测与网络测试实现

## 11.1 GPU 在线压测

现有模块：

- /gpu/stress
- /gpu/burn
- /dcgm
- /gpu/p2p

共性实现：

- 将测试请求转为通用任务 DSL
- 分发到多服务器执行脚本
- 结果写 tasks + 业务结果模型

## 11.2 端口误码率、链路连通、性能

建议在 envcheck + switch collector 合并实现：

- 连通性：ping, arping, lldp 一致性
- 性能：iperf3（带宽/丢包/抖动）
- 误码率：交换机端口 counters（CRC/FEC/符号错误）

建议统一结果模型：

- case_name: link_ber / link_perf / link_connect
- case_result: pass/fail/error
- details: 端口、对端、样本时间窗、指标值

---

## 12. NCCL 测试与算力测试实现

## 12.1 NCCL 测试

推荐复用 tasks 服务定义 nccl_test 类型：

- 单机：all_reduce_perf 在单节点多卡运行
- 多机：通过 hostfile + mpirun/torchrun 分布式运行
- 采集指标：bus bandwidth、alg bandwidth、latency

输出：

- 每轮日志
- 每目标聚合结果
- 与基线比较（是否退化）

## 12.2 算力测试

分两类：

- 单机算力：gpuburn、stress 脚本、模型推理吞吐
- 多机算力：分布式训练/推理 benchmark

建议结构：

- task.type = compute_benchmark
- details 包含模型、batch size、并发、吞吐、功耗、温度

---

## 13. 软件仓库实现

已实现接口：

- GET /software/repo/packages
- POST /software/repo/packages
- PUT /software/repo/packages/:id
- DELETE /software/repo/packages/:id

当前字段已支持：

- name
- version
- arch
- os
- size_bytes
- repo_abs_path

可满足：检索、登记、版本与架构适配查看。

建议增强：

- 新增 checksum、签名、来源仓库、依赖关系
- 增加生命周期状态（draft/verified/deprecated)
- 结合 software/install 支持“从仓库选择包并下发安装”

---

## 14. 关键数据模型建议（统一口径）

建议形成统一状态口径：

- server.status: online/offline/error/unknown
- task.status: pending/running/completed/failed/cancelled
- check.case_result: pass/fail/error

建议补充表：

- switches
- switch_ports
- switch_check_results
- switch_config_tasks
- benchmark_results

---

## 15. 端到端流程（推荐）

### 15.1 上线流程

1. 导入设备与连接关系（Excel/LLD）
2. 执行拓扑校验与基础连通检查
3. 配置 PXE 模板与 ISO，批量装机
4. 装机后执行基础软件安装（按角色模板）
5. 执行单机压测（GPU burn/DCGM）
6. 执行集群测试（NCCL/网络性能）
7. 汇总到概览看板并形成验收报告

### 15.2 可观测性

- WebSocket 推送任务进度
- 任务与检查日志可追溯
- 指标异常告警（envcheck alerts）

---

## 16. 与当前代码的对齐结论

已具备或基本具备：

- 设备管理、拓扑检查、服务器状态采集
- 批量装机流程接口、模板与 ISO 管理
- 通用任务引擎、日志、重试、并行
- GPU/CPU/存储检查与多类压测入口
- 软件仓库 CRUD

需补齐的关键点：

- 交换机目标执行链路（target_switches 真正执行）
- 概览中的单机/集群测试进度从真实任务统计
- autoinstall 网络与磁盘配置细化、密码哈希化
- 角色化软件模板（k8s/数据库/监控等）产品化

---

## 17. 建议优先级

P0：

- 概览真实指标聚合接口
- target_switches 执行链路
- autoinstall 模板增强（网络/磁盘/安全）

P1：

- 角色化软件安装模板中心
- NCCL 与多机算力标准测试模板
- 交换机配置审计与回滚

P2：

- 仓库依赖与签名能力
- 验收报告自动生成

---

## 18. 验收标准（建议）

- 概览 5 大进度项均可回溯到真实数据源
- 任意任务均可查看目标级日志与结果
- 拓扑异常可定位到具体 leaf-port/server-port
- GPU 状态页可显示驱动/CUDA/风扇/运行时间
- 软件安装可按节点角色一键下发并支持重试
- 交换机配置具备预览、执行、回滚、审计

---

## 19. 结语

当前项目已经具备较完整的“设备管理 + 任务编排 + 检查压测”骨架。通过补齐交换机执行链路、概览真实统计与角色化模板，即可形成完整的集群交付与验收平台闭环。

---

## 20. 关键代码实现索引

本章用于补充“这些功能具体由哪些关键代码实现”。建议阅读顺序：module -> handler -> service -> repo/domain。

### 20.1 路由与模块装配总入口

- internal/transport/http/router.go
  - 统一注册所有模块（batchinstall、envcheck、gpu、tasks、software、topology 等）
- internal/app/module.go
  - 模块自注册工厂机制，Build 时装配所有模块
- internal/app/context.go
  - 应用依赖上下文（Config、DB、VenusDB、Log、Auth）

### 20.2 集群概览（进度、状态）

- internal/module/system/module.go
  - 注册 /system/status、/system/menu
- internal/service/system/service.go
  - Status：聚合服务运行状态 + GPU/CPU/Storage 数量统计
  - countGPU/countCPU/countStorage：按设备角色统计在线资产
- internal/module/envcheck/module.go
  - 注册 /env-check/deployment-progress
- internal/service/envcheck/server/service.go
  - DeploymentProgress：计算 rackMounting、osInstallation、networkRackMounting、softwareConfig 等

### 20.3 集群信息管理（设备信息、拓扑关系）

- 设备清单聚合
  - internal/module/serverlist/module.go
  - internal/service/serverlist/service.go
    - List：聚合 GPU/CPU/Storage 三类资产
    - Stats：统一在线离线统计

- 连接关系管理
  - internal/module/connection/module.go
  - internal/transport/http/handler/v1/connection/*
  - internal/service/connection/*
    - 支持连接关系上传、设备/端口/线缆视图与导出

- 拓扑一致性检查
  - internal/module/topology/module.go
  - internal/service/topology/service.go
    - Check：联合 Nodes + LLDP + NIC + GPU Topo 执行 leaf-server 链路校验
    - buildMlxMaps/mapToMlx：网卡映射关键逻辑

### 20.4 GPU 服务器状态检查

- internal/module/gpu/gpuserver/module.go
  - 注册 /gpu/server 列表、刷新、统计、详情、流式刷新
- internal/service/gpu/gpuserver/service.go
  - List：gpu_servers 列表输出
  - Refresh/refreshOne：SSH 采集并更新状态
  - Details：融合 gpu_servers 与 device_info 输出详情
  - Stats：调用 Details 形成完整状态视图
- internal/transport/http/handler/v1/gpu/gpuserver/*
  - 参数绑定与响应封装

### 20.5 存储/CPU 服务器状态检查

- 存储
  - internal/module/storageserver/module.go
  - internal/service/storage/server/service.go
    - List/Details/Stats/Refresh
    - upsert：采集结果写回 storage_servers

- CPU
  - internal/module/cpu/cpuserver/module.go
  - internal/service/cpu/cpuserver/service.go
    - List/Details/Stats/Refresh
    - applyUpdate：采集字段批量更新
    - TestConnection：单机连通性检查

### 20.6 交换机状态与交换机执行能力

- internal/domain/envcheck/types.go
  - Task/TaskCreateRequest 包含 target_switches 字段
- internal/transport/http/handler/v1/envcheck/handler.go
  - CreateTask 请求支持 target_switches 入参
- internal/service/envcheck/server/service.go
  - CreateTask 与 executeTask 是交换机任务并入批量检查的关键入口（当前仅 serverIDs 主路径）
- internal/pkg/ssh/adapter.go
  - Huawei/Ruijie 交换机交互适配器，厂商命令交互基础能力

### 20.7 PXE 装机模板与 ISO 管理

- internal/module/batchinstall/module.go
  - 注册 /batch-install 全部装机路由
- internal/domain/batchinstall/types.go
  - InstallConfig、BatchInstallRequest、PXEDeployRequest 等核心模型
- internal/transport/http/handler/v1/batchinstall/handler.go
  - CreateAutoinstall、ISOList、StartBatchInstall、PXEDeploy 的 API 入参处理
- internal/service/batchinstall/service.go
  - Templates：自动安装模板扫描
  - ISOList：ISO 镜像发现
  - CreateAutoinstall：生成 user-data/meta-data
  - PXEDeploy：按 OSVersion 调脚本生成并部署 PXE 配置

### 20.8 多服务器装机、进度与历史日志

- internal/service/batchinstall/service.go
  - StartBatchInstall：创建批量装机任务
  - Task/Tasks/CancelTask/Logs：任务查询、取消、日志查看
  - simulateInstall：当前默认模拟执行流程
- internal/repo/tasks/*
  - 任务持久化基础能力
- internal/pkg/aggregate/aggregate.go
  - AggregateBatchInstall：装机结果聚合

### 20.9 软件功能模块安装（各节点角色）

- internal/module/software/softwareinstall/module.go
  - 注册 /software/install 路由
- internal/transport/http/handler/v1/software/softwareinstall/handler.go
  - Start：将安装请求展开成 GenericTaskRequest
  - Tasks/Task/Cancel/Retry：任务全生命周期接口
  - Templates：安装模板输出入口
- internal/domain/software/softwareinstall/types.go
  - InstallRequest、SoftwareItem、TemplateMap
- internal/service/tasks/service.go
  - 通用执行引擎（并行、重试、超时、日志）

### 20.10 交换机配置（端口分配、VLAN、网络参数）

当前代码的可复用基座：

- internal/module/connection/module.go
  - 提供端口连接关系数据源
- internal/pkg/ssh/adapter.go
  - 厂商 CLI 交互适配基础
- internal/service/ssh/service.go
  - Celery 异步命令执行通道

待新增主实现建议位置：

- internal/module/switchconfig/module.go
- internal/transport/http/handler/v1/switchconfig/handler.go
- internal/service/switchconfig/service.go
- internal/repo/switchconfig/*

### 20.11 GPU 在线压测、链路测试、NCCL/算力测试

- GPU 压测
  - internal/module/gpu/gpustress/module.go
  - internal/service/gpu/gpustress/*
- GPU 烧机
  - internal/module/gpu/gpuburn/module.go
  - internal/service/gpu/gpuburn/*
- P2P 带宽
  - internal/module/gpu/p2pbandwidth/module.go
  - internal/service/gpu/p2pbandwidth/*
- DCGM 测试
  - internal/module/dcgm/module.go
  - internal/service/dcgm/service.go

共性关键：

- 通过 internal/service/tasks/service.go 将测试请求转为 DSL 并执行
- 通过 task_targets 与 task_exec_logs 存储目标级执行结果与日志

NCCL 与算力多机测试建议复用同一机制，新增 task.type 与测试脚本模板即可。

### 20.12 软件仓库管理

- internal/module/software/softwarerepo/module.go
  - 注册 /software/repo/packages CRUD
- internal/service/software/softwarerepo/service.go
  - List/Register/Update/Delete
- internal/repo/software/softwarerepo/*
  - 包记录持久化与分页过滤
- internal/domain/software/softwarerepo/types.go
  - 包模型字段（name/version/arch/os/size/repo path）

### 20.13 通用任务引擎（很多功能的底层支撑）

- internal/module/tasks/module.go
  - 注册 /tasks 任务 API 与 /tasks/ws
- internal/transport/http/handler/v1/tasks/rest.go
  - Start/List/Get/Cancel/Retry/Templates/Logs
- internal/transport/http/handler/v1/tasks/handler.go
  - Stream：WebSocket 增量推送
- internal/domain/tasks/dsl.go
  - GenericTaskRequest、Step、Options DSL 模型
- internal/service/tasks/service.go
  - Start/execute/Retry/LogsByTask/LogsByTaskAndIP
  - 执行日志回填、聚合结果写库

### 20.14 可直接用于二开排查的阅读路径

建议按下面顺序排查任何功能：

1. internal/module 对应模块，看路由是否注册
2. internal/transport/http/handler 对应 handler，看请求参数和返回
3. internal/service 对应 service，看业务编排、任务分发与采集逻辑
4. internal/repo 与 internal/domain，看数据模型和持久化
5. internal/service/tasks 与 internal/pkg/ssh，看执行与日志链路