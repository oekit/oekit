# Changelog — oekit/oekit

oekit 组织**兼容矩阵快照（BOM）**仓：本仓自身即模块 `github.com/oekit/oekit`，
声明「当前互相兼容的一组模块版本」。各模块独立 SemVer，数字本身不带兼容信息。

## [v0.21.0] — 2027-01-02

- chore(bom)!: **伞仓版本线跃迁 v0.20.9 → v0.21.0**（演进阶段标记，同 v0.12.0 先例）——原未发布的 v0.20.10 快照并入本版：1 个模块版本入账：pkg **v0.95.1 → v0.95.2**；gen_matrix_go 重新生成 go.mod + matrix.go（44 模块）。0.x 语义下 minor 跨越承载伞仓演进阶段声明，模块各自 SemVer 不受影响；消费方按 `@latest` 跟随时为纯版本号变化（外加 pkg 一个 patch 升级），无内容迁移。

## [v0.20.9] — 2027-01-02

- chore(bom): 快照 v0.20.9——1 个模块版本入账：gormx **v0.24.2 → v0.24.3**；gen_matrix_go 重新生成 go.mod + matrix.go（44 模块）。

## [v0.20.8] — 2027-01-02

- chore(bom): 快照 v0.20.8——组合与上一版 v0.20.7 一致（44 模块）；gen_matrix_go 重新生成 go.mod + matrix.go。

## [v0.20.7] — 2027-01-02

- chore(bom): 快照 v0.20.7——4 个模块版本入账：gormx **v0.24.1 → v0.24.2**、httpx **v0.21.4 → v0.21.5**、kitx **v0.27.0 → v0.27.1**、network **v0.19.5 → v0.19.7**；gen_matrix_go 重新生成 go.mod + matrix.go（44 模块）。

## [v0.20.6] — 2027-01-02

- chore(bom): 快照 v0.20.6——3 个模块版本入账：kitex/observability/tracing/instrumentation/kitexotel **v0.7.21 → v0.7.22**、middleware **v0.35.0 → v0.35.1**、pkg **v0.95.0 → v0.95.1**；gen_matrix_go 重新生成 go.mod + matrix.go（44 模块）。

## [v0.20.5] — 2027-01-02

- chore(bom): 快照 v0.20.5——1 个模块版本入账：kitex **v0.17.0 → v0.18.0**；gen_matrix_go 重新生成 go.mod + matrix.go（44 模块）。

## [v0.20.4] — 2027-01-01

- chore(bom): 快照 v0.20.4——2 个模块版本入账：hertz/crudh **v0.2.1 → v0.2.2**、hertz/health/redischeck **v0.1.3 → v0.1.4**；gen_matrix_go 重新生成 go.mod + matrix.go（44 模块）。

## [v0.20.3] — 2027-01-01

- chore(bom): 快照 v0.20.3——2 个模块版本入账：hertz **v0.23.0 → v0.24.0**、middleware **v0.34.8 → v0.35.0**；gen_matrix_go 重新生成 go.mod + matrix.go（44 模块）。

## [v0.20.2] — 2027-01-01

- chore(bom): 快照 v0.20.2——4 个模块版本入账：authx（移除，原 **v0.26.4**）、gormx **v0.24.0 → v0.24.1**、kitx **v0.27.0**（新增）、pkg **v0.94.4 → v0.95.0**；gen_matrix_go 重新生成 go.mod + matrix.go（44 模块）。

## [v0.20.1] — 2027-01-01

- chore(bom): 快照 v0.20.1——1 个模块版本入账：gormx **v0.23.3 → v0.24.0**；gen_matrix_go 重新生成 go.mod + matrix.go（44 模块）。

## [v0.20.0] — 2027-01-01

- chore(bom): 快照 v0.20.0——嵌套模块登记 23→21（kitex/cmd/thrift2openapi、hertz/validatorh 并回各自根模块后移除地板，已随 kitex v0.17.0 / hertz v0.23.0 发布）；41 个模块版本入账（2027-01-01 矩阵地板对齐发版波）：authx **v0.26.3 → v0.26.4**、bootstrap **v0.9.6 → v0.9.7**、bootstrap/nacos **v0.3.29 → v0.3.30**、bootstrap/obs **v0.2.29 → v0.2.30**、concurrency **v0.55.8 → v0.55.9**、core **v0.25.6 → v0.25.7**、core/transport/hertzbridge **v0.1.2 → v0.1.4**、data **v0.33.1 → v0.33.2**、etcdx **v0.7.4 → v0.7.5**、hertz **v0.22.9 → v0.23.0**、hertz/crudh **v0.2.0 → v0.2.1**、hertz/health/redischeck **v0.1.2 → v0.1.3**、hertz/hertzotel **v0.1.4 → v0.1.5**、hertz/hertztracer **v0.1.3 → v0.1.4**、hertz/render **v0.1.3 → v0.1.4**、hertz/validatorh（移除，原 **v0.2.0**）、httpx **v0.21.3 → v0.21.4**、k8s **v0.3.10 → v0.3.11**、kitex **v0.16.0 → v0.17.0**、kitex/cmd/thrift2openapi（移除，原 **v0.1.2**）、kitex/istio **v0.7.2 → v0.7.3**、kitex/nacosgov **v0.2.7 → v0.2.8**、kitex/observability/tracing/instrumentation/kitexotel **v0.7.20 → v0.7.21**、logx/hertzlog **v0.2.1 → v0.2.2**、logx/hlog **v0.3.3 → v0.3.4**、logx/kitexlog **v0.1.14 → v0.1.16**、logx/sink **v0.1.4 → v0.1.5**、metrics **v0.8.4 → v0.8.5**、middleware **v0.34.7 → v0.34.8**、network **v0.19.4 → v0.19.5**、nns **v0.19.2 → v0.19.3**、nns-endpoint **v0.7.2 → v0.7.3**、nns/nacos **v0.3.0 → v0.3.1**、redisx **v0.27.6 → v0.27.7**、registry/nacos **v0.4.2 → v0.4.3**、registry/nacosimpl **v0.3.8 → v0.3.10**、timertask/redis **v0.5.8 → v0.5.9**、tracing **v0.11.2 → v0.11.3**、tracing/gormotel **v0.1.1 → v0.1.2**、tracing/redisotel **v0.1.1 → v0.1.2**、workflow **v0.14.3 → v0.14.4**；gen_matrix_go 重新生成 go.mod + matrix.go（44 模块）。

## [v0.18.16] — 2026-12-31

- chore(bom): 快照 v0.18.16——12 个模块版本入账：authx **v0.26.2 → v0.26.3**、concurrency **v0.55.7 → v0.55.8**、core **v0.25.5 → v0.25.6**、hertz **v0.22.8 → v0.22.9**、httpx **v0.21.2 → v0.21.3**、logx **v0.20.1 → v0.20.2**、logx/hlog **v0.3.2 → v0.3.3**、pkg **v0.94.3 → v0.94.4**、registry **v0.12.3 → v0.12.4**、registry/nacosimpl **v0.3.7 → v0.3.8**、timertask **v0.6.10 → v0.6.11**、timertask/redis **v0.5.7 → v0.5.8**；gen_matrix_go 重新生成 go.mod + matrix.go（46 模块）。

## [v0.18.15] — 2026-12-30

- chore(bom): 快照 v0.18.15——4 个模块版本入账：httpx **v0.21.1 → v0.21.2**、middleware **v0.34.6 → v0.34.7**、nns **v0.19.1 → v0.19.2**、pkg **v0.94.2 → v0.94.3**；gen_matrix_go 重新生成 go.mod + matrix.go（46 模块）。

## [v0.18.14] — 2026-12-30

- chore(bom): 快照 v0.18.14——7 个模块版本入账：authx **v0.26.1 → v0.26.2**、gormx **v0.23.2 → v0.23.3**、kitex **v0.15.2 → v0.15.3**、metrics **v0.8.3 → v0.8.4**、nns-endpoint **v0.7.1 → v0.7.2**、pkg **v0.94.1 → v0.94.2**、redisx **v0.27.5 → v0.27.6**；gen_matrix_go 重新生成 go.mod + matrix.go（46 模块）。

## [v0.18.13] — 2026-12-29

- chore(bom): 快照 v0.18.13——12 个模块版本入账：authx **v0.26.0 → v0.26.1**、concurrency **v0.55.6 → v0.55.7**、gormx **v0.23.0 → v0.23.2**、hertz **v0.22.7 → v0.22.8**、httpx **v0.21.0 → v0.21.1**、logx **v0.20.0 → v0.20.1**、middleware **v0.34.5 → v0.34.6**、pkg **v0.94.0 → v0.94.1**、redisx **v0.27.4 → v0.27.5**、registry **v0.12.2 → v0.12.3**、registry/nacosimpl **v0.3.6 → v0.3.7**、timertask **v0.6.9 → v0.6.10**；gen_matrix_go 重新生成 go.mod + matrix.go（46 模块）。

## [v0.18.12] — 2026-12-29

- chore(bom): 快照 v0.18.12——8 个模块版本入账：bootstrap **v0.9.5 → v0.9.6**、concurrency **v0.55.5 → v0.55.6**、k8s **v0.3.9 → v0.3.10**、network **v0.19.3 → v0.19.4**、nns **v0.19.0 → v0.19.1**、nns-endpoint **v0.7.0 → v0.7.1**、timertask **v0.6.8 → v0.6.9**、timertask/redis **v0.5.6 → v0.5.7**；gen_matrix_go 重新生成 go.mod + matrix.go（46 模块）。

## [v0.18.11] — 2026-12-28

- chore(bom): 快照 v0.18.11——16 个模块版本入账：authx **v0.25.1 → v0.26.0**、concurrency **v0.55.4 → v0.55.5**、core **v0.25.4 → v0.25.5**、gormx **v0.22.6 → v0.23.0**、hertz **v0.22.6 → v0.22.7**、httpx **v0.20.2 → v0.21.0**、kitex **v0.15.1 → v0.15.2**、kitex/nacosgov **v0.2.6 → v0.2.7**、logx **v0.19.3 → v0.20.0**、logx/hlog **v0.3.1 → v0.3.2**、metrics **v0.8.2 → v0.8.3**、middleware **v0.34.4 → v0.34.5**、nns **v0.18.2 → v0.19.0**、pkg **v0.93.2 → v0.94.0**、redisx **v0.27.3 → v0.27.4**、workflow **v0.14.2 → v0.14.3**；gen_matrix_go 重新生成 go.mod + matrix.go（46 模块）。

## [v0.18.10] — 2026-12-27

- chore(bom): 快照 v0.18.10——17 个模块版本入账：bootstrap **v0.9.4 → v0.9.5**、concurrency **v0.55.3 → v0.55.4**、core **v0.25.3 → v0.25.4**、data **v0.33.0 → v0.33.1**、etcdx **v0.7.3 → v0.7.4**、gormx **v0.22.5 → v0.22.6**、hertz **v0.22.5 → v0.22.6**、httpx **v0.20.1 → v0.20.2**、logx **v0.19.2 → v0.19.3**、middleware **v0.34.3 → v0.34.4**、network **v0.19.2 → v0.19.3**、nns **v0.18.1 → v0.18.2**、pkg **v0.93.1 → v0.93.2**、redisx **v0.27.2 → v0.27.3**、timertask **v0.6.7 → v0.6.8**、timertask/redis **v0.5.5 → v0.5.6**、workflow **v0.14.1 → v0.14.2**；gen_matrix_go 重新生成 go.mod + matrix.go（46 模块）。

## [v0.18.9] — 2026-12-27

- chore(bom): 快照 v0.18.9——7 个模块版本入账：gormx **v0.22.4 → v0.22.5**、hertz **v0.22.4 → v0.22.5**、hertz/hertzotel **v0.1.3 → v0.1.4**、kitex **v0.15.0 → v0.15.1**、kitex/nacosgov **v0.2.5 → v0.2.6**、metrics **v0.8.1 → v0.8.2**、middleware **v0.34.2 → v0.34.3**；gen_matrix_go 重新生成 go.mod + matrix.go（46 模块）。

## [v0.18.8] — 2026-12-27

- chore(bom): 快照 v0.18.8——10 模块版本入账：concurrency **v0.55.2 → v0.55.3**（ratelimit/loop/budget/breaker 深挖审计修复 #556–#563）、core **v0.25.2 → v0.25.3**（ValidateTags 浮点 range 拒 NaN #385）、data **v0.32.1 → v0.33.0**（门面转发 RedisMode 常量与 TenantKeyHash #479 #480）、gormx **v0.22.2 → v0.22.4**（Or 跨租户旁路 + 构造器 nil db fail-loud #426 #427；SQL 脱敏函数调用值整体掩码 #431）、httpx **v0.19.2 → v0.20.1**（ConsistentHash done hook + FormCodec slice 空白保真 #432 #433；WithRetryConfig 负值构造期报错 #438）、kitex **v0.14.2 → v0.15.0**（BizError 感知熔断分类 additive #522）、logx **v0.19.1 → v0.19.2**（WithGroup 脱敏/ExtractTrace panic 隔离/printf 对齐 #339–#341）、pkg **v0.93.0 → v0.93.1**（procx MaxStdout 负值 fail-fast #929）、timertask/redis **v0.5.4 → v0.5.5**（停机回投保留 MaxRetry=-1 #444）、tracing **v0.11.1 → v0.11.2**（UUID 折叠/端点空白/秒级上界 #331–#333）；gen_matrix_go 重新生成 go.mod + matrix.go（46 模块）。

## [v0.18.7] — 2026-12-27

- chore(bom): 快照 v0.18.7——pkg **v0.92.0 → v0.93.0**（pkg/pii.normalizeForDetect 非法 UTF-8 越界 panic 修复，Detect/Apply 全路径，#912）；其余 45 模块组合与 v0.18.6 一致；gen_matrix_go 重新生成 go.mod + matrix.go（46 模块）。

## [v0.18.6] — 2026-12-26

- chore(bom): 快照 v0.18.6——12 模块补丁入账：pkg **v0.91.0 → v0.92.0**（procfs ParsePressure 暴露 PSI avg60 并纳入必填键校验）、bootstrap **v0.9.4**（WorkerManager.AddTicker/AddOnce 拒绝 nil fn 返回 ErrNilTask）、concurrency **v0.55.2**（retry 测试去 flaky）、core **v0.25.2**（探活超时错误链竞态：deadline 截断的 i/o timeout 不再覆盖真实 dial 根因）、gormx **v0.22.2**（tenant.Row() 无租户 ctx fail-closed 不再返回 nil *sql.Row）、httpx **v0.19.2**（resolver 用例 flaky 修复，#427）、kitex/istio **v0.7.2**（依赖地板对齐 concurrency v0.23.2）、kitex/cmd/thrift2openapi **v0.1.2**（istio InitXDS sync.Once 钉死首调错误 #514 + bool/enum 默认值）、logx/hlog **v0.3.1**（奇数 kv 尾键组前缀，消除与 std/slog 后端 schema 分叉）、network **v0.19.2**（conn.NewManager 补 nil after 构造期 fail-fast）、registry/nacosimpl **v0.3.6**（Subscribe 取消清理不再用裸 Background 拖住调用方）、timertask/redis **v0.5.4**（回投 member 字节稳定 + retry_count 迁 hash #188）；gen_matrix_go 重新生成 go.mod + matrix.go（46 模块）。

## [v0.18.5] — 2026-12-26

- chore(bom): 快照 v0.18.5——21 模块补丁波入账：workflow **v0.14.1**（流程自引用/并发互加死锁在 Add/Case 装配期显式拒绝，#262）、pkg **v0.91.0**（cache Checker 共享刷新上界与 GenerationSnapshot 墓碑压缩修复、新增 TenantKeyHash、procx WaitOrKill 等）、authx **v0.25.1**（authz Kick 合成批失败/长度违约释放会话 ID 锁、过期索引原子比较删除、jwt/jwks 修复）、bootstrap **v0.9.3**（RunServerCore 探活协程内联 recover+日志+RequestShutdown，#423）、concurrency **v0.55.1**（gopool 跟随 async 全局 panic handler、timewheel 自续订死锁、window 时钟回拨、shedding 负/零 RT）、core **v0.25.1**（lifecycle 探活总超时截断错误链丢失修复、config 占位符展开拒载修复）、data **v0.32.1**（twolevel NoBackgroundSweep 过期 L1 条目回收、cached Get 修复）、etcdx **v0.7.3**（Health/HealthDetail 零探测错误文案对齐，#345）、gormx **v0.22.1**（Row()/Rows() 补挂租户回调、批量 slice/map Create reflect panic 修复）、hertz **v0.22.4**（health timedOut 判定收口，#556）、httpx **v0.19.1**（头名/头值 RFC 7230 构造期校验、ctx 截止约束在途请求、熔断拒绝不惩罚 p2c 健康节点，#420-#422）、k8s **v0.3.9**（InsecureSkipTLSVerify 下沉 ConfigOverrides 并清 CA，#256）、kitex **v0.14.2**（dualcontract 匿名 struct 形状漂移漏报修复、thrift2openapi bool/enum 默认值与路径模板反向校验）、logx **v0.19.1**（slog JSON 降级同名用户字段丢失与 _renamed 标记、hlog 奇数 kv 尾键组前缀）、metrics **v0.8.1**（sharedGuards 改 weak.Pointer + runtime.AddCleanup，#231）、middleware **v0.34.2**（Fail 不再把 BizCode=0 渲染成成功信封、ResponseMiddleware Content-Type 媒体解析）、nns **v0.18.1**（watchRegister 补偿取消带超时，#405）、redisx **v0.27.2**（ReplicaPicker 拒绝 nil 从库并拷贝快照，#418-#419）、registry **v0.12.2**（configbridge 派发锁窗口丢失与新旧 relay 并发投递代数校验）、timertask **v0.6.7**（cron 优雅停机不误取消在飞 Executor ctx、Remove 撤销已排定接管重试）、tracing **v0.11.1**（gRPC Endpoint 校验拦 fragment、Provider.Shutdown(nil) panic，#325-#326）；gen_matrix_go 重新生成 go.mod + matrix.go（46 模块）。

## [v0.18.4] — 2026-12-26

- chore(bom): 快照 v0.18.4——整体重生成修复 v0.18.3 的 breaking 索引陈旧（v0.18.3 生成时模块克隆陈旧，漏收 53 条各仓 CHANGELOG breaking 条目：pkg v0.87.0/v0.86.0、logx v0.19.0/v0.18.0/v0.17.0、hlog v0.3.0/v0.2.0、concurrency v0.55.0、core v0.24.0、gormx v0.20.0/v0.18.0、data/httpx/nns/middleware/hertz crudh/kitex 等；CI#944 实录红「oekit BOM 陈旧：matrix.go」）。用全新克隆的模块仓 + 钉定 matrix-tools ref 重生成：46 模块版本与 go.mod 地板均与 v0.18.3 一致，只补回 breaking 索引（538 条，恢复 v0.18.2 口径）。

## [v0.18.3] — 2026-12-25

- chore(bom): 快照 v0.18.3——authx **v0.24.0 → v0.25.0**（authz StoreRegistry 热路径继续收口 Redis 往返：Kick 抢锁+读快照+TTL、重抢锁+复读主键、下线清理），其余 45 模块与 v0.18.2 一致；gen_matrix_go 重新生成 go.mod + matrix.go（46 模块）。
- ⚠️ 已知缺陷：本版生成环境模块克隆陈旧，matrix.go 的 breaking 索引丢失 53 条历史条目；下一版 v0.18.4 以全新克隆重生成修复（模块版本不变），引用 breaking 索引请以 v0.18.4 及之后为准。

## [v0.18.2] — 2026-12-25

- chore(bom): 快照 v0.18.2——**版本线自 v0.16.21 跃迁至 v0.18.2**（点名词发），并补齐 v0.16.12~21 十个 tag 缺失的 CHANGELOG 版本节（changelog_tag_snapshot_gate 只拦最新 tag，历史空洞一并在此摘要）。组合增量（相对上一文档化快照 v0.16.11）：
  - pkg **v0.90.0**（procx Run/RunDetailed 树终止装配与退出清组收编单源 + RunWithRetry 累计推进等后续补丁；cache 9 接口收编设计评审开单 #839）
  - timertask/redis **v0.5.3**（canonicalMember 保留负 MaxRetry 三态——显式不重试不再被烤成后端默认，#425/#426；随附 wire 兼容 golden 测试）
  - hertz **v0.22.3**（/metrics 桥请求头全量透传给 promhttp + health traceIDFrom 单源收编，#548；官方 adaptor.HertzHandler 经 ut 实测否决收编，trade-off 记桥内注释）
  - hertz/validatorh **v0.2.0**（EngineOption 引擎级校验器接线——authx validate tag 经 WithCustomValidatorFunc 注引擎，裸绑定调用点统一口径；实测踩中并钉住 MakeValidatorFunc reflect.Value 装箱契约陷阱）
  - kitex **v0.14.0 / v0.14.1**（istio 聚合 xDS Suite 路由/发现/熔断/重试一次接入 + 服务端限流热更；kitexotel 遗留传播面 Deprecated 化；kitexmeta 透传缺省传输统一 TTHeaderFramed #503；AGENTS 版本行对齐）
  - kitex/nacosgov **v0.2.5**（degradation 类别——Nacos 配置驱动 client.WithFallback 热更，#495/#499）
  - kitexotel **v0.7.20**（并行发版入账）
  - v0.16.12~21 快照序列说明：#436~#458 期间 pkg v0.89.1/v0.90.0、timertask/redis v0.5.3、hertz v0.22.2/3、validatorh v0.2.0、kitex v0.14.x 等相继入账，其中 v0.16.17~20 四个 tag 快照因 bom-follow 陈旧 tag 视图缺陷（#457，已自愈闭环）缺 validatorh v0.2.0 与 kitex v0.14.1——以本版为准。

## [v0.16.11] — 2026-12-23

- chore(bom): 快照 v0.16.11——data **v0.31.1** 补丁入账（data/cache 门面转发 pkg v0.88.0 新增哨兵 ErrInvalidationGuardUnsupported，修复 audit 壳同步门禁）；gen_matrix_go 重新生成 go.mod + matrix.go（46 模块，其余组合与 v0.16.10 一致）

## [v0.16.10] — 2026-12-23

- chore(bom): 快照 v0.16.10——code_pattern 门禁收口补丁入账：pkg **v0.88.1**（procx attach 失败路径显式处理 Process.Kill 返回值）、network **v0.19.1**（sshx 握手失败路径 Close 错误并入原始错误）、redisx **v0.27.1**（distlock discardStateLocked 直接调用 cleanup）、etcdx **v0.7.2**（Registrar.Close 用 sync.Once 一次性置 closed，保留失败条目重试）、kitex/nacosgov **v0.2.4**（GovernanceConfig.closed 改 atomic.Bool + CompareAndSwap 幂等支持重订阅复位）；gen_matrix_go 重新生成 go.mod + matrix.go（46 模块，其余组合与 v0.16.9 一致）

## [v0.16.9] — 2026-12-23

- chore(bom): 快照 v0.16.9——Round-3 深挖修复波 22 仓入账：pkg **v0.88.0**（tarx 根目录符号链接拒绝、kv 覆写不误淘汰、procx Windows attach 兜底/nil ctx、httpjson Retry-After 清理；BREAKING：resumable Abandon 拒绝 Merging、cache SingleFlight 转发 InvalidationGuard + Close 首错/clearEpoch）、logx **v0.19.0**（BREAKING：嵌套/Delegating WithFilter 对无 AttrKeyMasker 基座 fail-loud，空组 no-op，typed-nil 守卫）、concurrency **v0.55.0**（BREAKING：gopool nil 任务返回 ErrNilTask 不泄漏 wg；batch idle 排空/Wait Flush）、core **v0.25.0**（ConfigWatcher 生命周期串行化、ReadyProbe 总预算、governance 尾随错误链）、authx **v0.24.0**（BREAKING：WithExpectedIssuer/WithAudience 零值 fail-fast；Flow 空 aud、authz 锁 token、jwks 限流错误、snowflake 时钟）、metrics **v0.8.0**（Init 单一原子快照、resilience 共享 guard）、tracing **v0.11.0**（Shutdown 可重试、re-Init 关闭旧 MeterProvider、traceid nil ctx）、registry **v0.12.1** + nacosimpl **v0.3.5**（迟到订阅清理、instancewatcher Cluster 比较、clusters clone）、gormx **v0.22.0**（BREAKING：tenant 无 Schema/Table 不一致 fail-closed；gormrepo GroupBy COUNT/decorator 修复 + total 统一；RepairSequences identity/schema；migrate 唯一冲突作用域）、redisx **v0.27.0**（single Tuning、BREAKING 分片跨 slot 统一报错、distlock watchdog 释放窗口、MaxRetries=-1）、etcdx **v0.7.1**（订阅取数失败重建快照、Registrar.Close 可重试）、data **v0.31.0**（twolevel L1 nil 命中、Close 首错）、httpx **v0.19.0**（头规范化、取消 CallerFault、EndpointManager 首刷等待）、network **v0.19.0**（Broadcaster 关闭竞态、sshx 握手取消）、timertask **v0.6.6** + redis **v0.5.2**（Lua 原子回扫、Reconcile 锁内收敛、停机 MarkStopping）、middleware **v0.34.1**（BufferedSink 回调锁外）、k8s **v0.3.8**（Insecure 清 CA）、nns **v0.18.0**（注册注销对称、Close 反向在途、LocalServiceInit 快照）、nns-endpoint **v0.7.0**（CallerFault/取消）、bootstrap/nacos **v0.3.29**（Required 关停清理）、hertz **v0.22.1**（health nil checker）、kitex/nacosgov **v0.2.3**（Close 复用/limiter 锁内下发）；gen_matrix_go 重新生成 go.mod + matrix.go（46 模块）

## [v0.16.8] — 2026-12-22

- chore(bom): 快照 v0.16.8——BOM 版本线自 v0.15.17 跃迁至 v0.16.8；46 模块兼容组合保持 v0.15.17 口径（pkg **v0.87.0** / logx **v0.18.0**+hlog **v0.3.0** / concurrency **v0.54.0** / authx **v0.23.0** / gormx **v0.21.1** / redisx **v0.26.0** / tracing **v0.10.0** / metrics **v0.7.0** / workflow **v0.14.0** / etcdx **v0.7.0** / middleware **v0.34.0** / nns **v0.17.0** / hertz **v0.22.0** / timertask **v0.6.5** 等），gen_matrix_go 重新生成 matrix.go（Version 常量对齐 v0.16.8，go.mod 地板与 breaking 索引不变）。

## [v0.15.17] — 2026-12-22

- chore(bom): 快照 v0.15.17——整体重生成修正 breaking 索引：v0.15.16 快照的模块版本指针已追平 gormx **v0.21.1**（代码模式门禁 R4a/R2 收口：openconfig Option→ConfigOption、tenant AddError 返回值显式判空）与 timertask **v0.6.5**（并行会话 @every 相位对齐发版），但生成时未同步 round-1/round-2 的 CHANGELOG breaking 条目；本版从各仓最新 CHANGELOG 全量重生成 matrix.go（46 模块），补齐 pkg **v0.87.0**、logx **v0.18.0**/hlog **v0.3.0**、concurrency **v0.54.0**、authx **v0.23.0**、gormx **v0.21.0**、redisx **v0.26.0**、tracing **v0.10.0**、metrics **v0.7.0**、workflow **v0.14.0**、etcdx **v0.7.0**、middleware **v0.34.0**、nns **v0.17.0**、hertz **v0.22.0** 等破坏性索引，go.mod 指针不变。

## [v0.15.15] — 2026-12-22

- chore(bom): 快照 v0.15.15——深挖修复波入账：pkg **v0.87.0**（BREAKING：pagination Walk/WalkEach 统一分页内核、envx 白名单严格校验改 error、webhook HMAC 仅 SHA-256/384/512、kv LocalStore.Close(ctx) error + ErrClosed、procx RunDetailed 逃逸感知 terminateTree + RunRequest.Grace）、logx **v0.18.0**（BREAKING：WithFilter 基座缺 AttrKeyMasker 构造期 panic；hlog **v0.3.0** WithGroup 真组前缀）、concurrency **v0.54.0**（KeyedLimiter Get factory 移出注册表锁防死锁 + nil factory 构造 panic）、authx **v0.23.0**（jwt 删除不可达 MapClaims 回退）、gormx **v0.21.0**（BREAKING：默认日志级别 Info→Warn、OpenMySQLCluster 副本池参数构造 fail-fast、OpenOption 单源解析）、redisx **v0.26.0**（kv WRONGTYPE 改用 redis.HasErrorPrefix）、tracing **v0.10.0**（Insecure/https 冲突构造 fail-fast + OTLP/HTTP endpoint 单次 url.Parse 守卫）、metrics **v0.7.0**（CircuitState 非法值输出 invalid + Init 冲突 WithRegistry stderr WARN）、workflow **v0.14.0**（BREAKING：Hook.After 返回 error 并聚合进 safeRun）、etcdx **v0.7.0**（BREAKING：distlock 显式空/纯斜杠前缀构造 fail-fast）、middleware **v0.34.0**（BREAKING：ResponseMiddleware 删除顶层 code JSON 嗅探，改显式已包装标记）、nns **v0.17.0**（BREAKING：删除零消费本地元数据 API）、hertz **v0.22.0**（StaticFSHandler prefix 目录缺失/非目录构造期 panic）全部入账；另全矩阵 14 仓地板追平 + 13 仓 README/AGENTS 版本行 doc_wave 同步；gen_matrix_go 重新生成 go.mod + matrix.go（46 模块）

## [v0.15.14] — 2026-12-22

- chore(bom): 快照 v0.15.14——兼容清仓波入账：pkg **v0.86.0**（BREAKING：删 slicex.First、stringx 重复特化 Contains/Filter/Remove/Union，pkg/sse ctx-only 收口，PanicError 增 Task 字段作为全矩阵唯一 panic 载体）、logx **v0.17.0**（BREAKING：NewStdLogger/NewHlogLogger 统一函数选项；hlog v0.2.0）、core **v0.24.0**（BREAKING：App 收口 AddResourceTimeout、chain.PanicError 归并 pkg 单源、GetPodIP 改 (string,error) fail-closed）、concurrency **v0.53.0**（BREAKING：breaker 旧回调清零、async.PanicError 别名 pkg 单源、retry/httpx.ParseRetryAfter 删除；gopool Close 后 ErrPoolClosed；batch Flush 串行化）、tracing **v0.9.0**（BREAKING：删 OpenTracing 过渡开关）、metrics **v0.6.0**（BREAKING：resilience caller 显式参数）、authx **v0.22.0**（BREAKING：Validator 并入 ValidateVarNamed）、gormx **v0.20.0**（BREAKING：删旧非事务钩子/WithNotFoundErr，tenant fail-closed）、redisx **v0.25.0**（BREAKING：删 legacy JSON null 兼容路径，distlock 空前缀统一）、registry **v0.12.0**（BREAKING：ParseAddr 的 GetPodIP 错误传播）、etcdx **v0.6.0**（BREAKING：删 ErrNotOwner 别名）、data **v0.30.0**（BREAKING：cached/twolevel 构造期 fail-fast）、httpx **v0.18.0**（BREAKING：规范化 selector 名/fail-closed 端点解析）、network **v0.18.0**（BREAKING：conn 写 deadline fail-closed/sshx Retry 零值语义）、middleware **v0.33.0**（BREAKING：删 SmartRBAC 裸头兼容档/TrustLoopback fail-closed/兼容响应头/别名）、nns **v0.16.0**（BREAKING：删 WithLocalConfigOptional/GetPodIP 错误传播）、nns-endpoint **v0.6.0**（BREAKING：NewGRPCPool 非变长/规范 selector）、workflow **v0.13.0**（BREAKING：UnboundedConcurrency=-1 零值 panic/Switch 快照）、kitex **v0.13.0**（BREAKING：chainmw 返回 endpoint.Middleware 修复/ResolverOption 删除）、hertz **v0.21.0**（BREAKING：crudh 删旧行为开关/sse ctx-only 适配；crudh v0.2.0）全部入账；gen_matrix_go 重新生成 go.mod + matrix.go（46 模块）与 BREAKING 索引

## [v0.15.12] — 2026-12-20

- chore(bom): 快照 v0.15.12——hertz **v0.20.0** 入账（WithReadyProbeAddr 探活地址覆盖选项，hertz#518；并行会话发版）。gen_matrix_go 重生成 matrix.go（46 模块）。

## [v0.15.11] — 2026-12-20

- chore(bom): 快照 v0.15.11——发版尾四仓+地板波入账：middleware **v0.32.0**（ratelimit MaxEntries 缺省护栏 100000 #453 / response 空前缀回历史语义 #126 / contrib 双射归一 #125 / pprof fgprof 兄弟前缀 #124 / chainmw Recovery 对齐 #123 / csrf Secret fail-fast #122 / jwt 签发验签同源）、data **v0.29.0**（redisx 三模式壳导出 + gormx v0.19.0 主从壳）、workflow **v0.12.0**（BREAKING：Switch 构造期拒 nil 改 error 形态 #243）、network **v0.17.0**（BREAKING：conn nil-dialer fail-fast + Write 10s 默认写超时 #371）、concurrency **v0.52.0** / logx **v0.16.0** / metrics **v0.5.0** / tracing **v0.8.0** / pkg **v0.85.0**（kv 子包）。gen_matrix_go 重生成 go.mod + matrix.go（46 模块）。

## [v0.15.6] — 2026-12-13

- chore(bom): 快照 v0.15.6——修复波入账：pkg **v0.81.0**（sse Hub unsubscribe 持锁关通道消 send-on-closed panic #781 / errors Append 全路径展平补完 #746 承诺 #775 / sse 客户端面四项 #777 / stringx+envx #778）；authx **v0.19.1**（jwt Refresh 继承 header typ 修 RFC 9068 首轮换丢失 #330 / KickContended 双 %w + MGetter 长度防御 #331）；concurrency/middleware/tracing 文档收口（#494/#436/#285）；全矩阵 21 仓 pkg v0.81.0 + authx v0.19.1 地板追平；Version 常量 --version v0.15.6 对齐。

## [v0.15.3] — 2026-12-12

- chore(bom): 快照 v0.15.3——**矩阵层序修正**（logx 下移至 concurrency 之前）：logx 零矩阵依赖（go.mod 不 require 任何 oekit/*）⇒ 是叶子门面；上一版 drain 子包引入的 logx 依赖在旧层序下违例（依赖方向：被依赖者应排在依赖者之后）。本版只调整 matrix.go 的模块登记顺序，**46 条登记条目数不变、地板逐条比对无变化**（pkg v0.79.0 / concurrency v0.48.0 / authx v0.19.0 / middleware v0.31.0 四条地板保持 v0.15.2 的快照）。Version 常量 --version v0.15.3 对齐。

关联问题单：oekit/oekit#396、matrix-tools#418。

## [v0.15.2] — 2026-12-12

- chore(bom): 快照 v0.15.2——**四地板抬升**（本轮治理发版列车入账，全部为 additive 面，无新增 BREAKING 条目）：
  - pkg **v0.79.0**（承 v0.78.0 集合查找族/路径取值族/envx 严格白名单/流式哈希读面/保尾 rune 截断/多错误递归展平/sse 客户端侧对偶 + v0.77.0 pathx ContentDisposition + v0.79.0 errors.PanicError.ValueType）；
  - concurrency **v0.48.0**（承 v0.47.0 drain 优雅排水子包 + v0.46.0 退避节奏/OnSentinel/group.All/Runner fn-error 上报/PanicError.As 跨载体互认/KeyedGate 回收口）；
  - authx **v0.19.0**（承 v0.18.0 JWT WithTypHeader/分型签发选项/RotateRefresh 认领败方映射 ErrReplayed）；
  - middleware **v0.31.0**（BearerTokenAuth 验证后 ctx 改写钩子）。
  其余 42 个模块地板逐条比对无变化（46 条登记表条目数不变，唯一变化是 4 条 Path→Version）。Version 常量 --version v0.15.2 对齐。

关联问题单：oekit/oekit#396、concurrency#470、middleware#424、authx#291、pkg#751。

## [v0.15.1] — 2026-12-10

- chore(bom): 快照 v0.15.1——tracing **v0.7.0** 入账（**BREAKING**：缺省传播器组合摘除 OpenTracing 互操作项，tracing#266；新增 `Config.OpenTracing` 开关可显式恢复 v0.6.x 组合）；其余 45 个模块地板**逐条比对无变化**（46 条登记表条目数不变，唯一变化是 tracing 的 Path→Version）。Version 常量 --version v0.15.1 对齐。

## [v0.15.0] — 2026-12-10

- chore(bom): 快照 v0.12.20——治理发版波 38 tag 入账：hertz **v0.19.3**（6 嵌套 train）；kitex **v0.11.3**（3 嵌套 train）；tracing **v0.6.1**（gormotel/redisotel train + SA1019 留痕）；registry **v0.11.5**（nacos v0.4.2/nacosimpl v0.3.4 train）；nns **v0.14.2**（nacos v0.2.1 train）；bootstrap **v0.9.2**（obs v0.2.29 train）；timertask **v0.6.4**（redis v0.5.1 train）；middleware **v0.30.1**（chainmw 预算收口）；network **v0.16.0**（**BREAKING** streamx Close(ctx)）；redisx **v0.20.1/v0.20.2**（审计 P3 收口 + 劈叉补正）；gormx **v0.17.1**、authx **v0.17.2**、data **v0.28.1**、httpx **v0.16.3**、nns-endpoint **v0.5.8**、workflow **v0.11.7**、k8s **v0.3.6**、etcdx **v0.4.4**、metrics **v0.4.4**、logx **v0.15.1**、core **v0.23.1**（api-lifecycle 23/23 收口 + CodeQL 23/23 覆盖）；Version 常量 --version v0.15.0 对齐（BOM 版本线跃迁 v0.12→v0.15：v0.12.20 未进任何消费面即被本版替换，旧 tag/Release 已撤）。

## [v0.12.19] — 2026-12-09

- chore(bom): 快照 v0.12.19——pkg **v0.76.0**（envx 新增 K=V 环境变量清单纪律包 #722 + stringx.TruncTailBytes #720 + convert 宽松取值家族 #721 + encoding.Sha256Tee #723 + 微助手三件 #724）；concurrency **v0.45.0**（ratelimit.Realert 键控重报原语 #458 + async.DetachedWithTimeout #459 + 依赖地板追平 pkg v0.76.0）；k8s **v0.3.5**（Config 新增 Context 字段按名选 context，未知 context 报错不静默回落）；pkg 子包口径 39→40 合 1（envx 入公开子包清单）；Version 常量 --version v0.12.19 对齐。

关联问题单：pkg#722、concurrency#458、oekit/oekit#396。

## [v0.12.18] — 2026-12-08

- chore(bom): 快照 v0.12.18——pkg **v0.74.1**（CodeQL Alert #1 AnyToInt 32 位边界检查）；concurrency **v0.44.1**（#449/#450 限流换速/回 0 闭合 + panic 8/8）；registry **v0.11.4** + **nacos/v0.4.1** + **nacosimpl/v0.3.3**（#355 configbridge 快照入派发锁 + 嵌套父地板对齐）；network **v0.15.0**（#326 Broadcaster 丢帧计数与观测）；data **v0.28.0**（门面壳同步 + #408/#409）；httpx **v0.16.2**（#355/#356/#357 + CodeQL）；middleware **v0.30.0**（#401/#403-#406）；kitex **v0.11.2** + **kitexotel/v0.7.18**（#425 + 嵌套父地板对齐）；nns-endpoint **v0.5.7**（#307/#308）；Version 常量 --version v0.12.18 对齐。

## [v0.12.17] — 2026-12-08

- chore(bom): 快照 v0.12.17——core **v0.23.0** + core/transport/hertzbridge **v0.1.2**（父地板对齐）；pkg **v0.74.0**（KeyedEntry 按 (cacheKey, mergeKey) 回填 + secretx/cache 文档收口 + CodeQL 定时扫描）；gormx **v0.17.0**（Delete 事务对称 #343 / Update·Delete 事务感知钩子 #344 / BatchCreate 显式事务 #345 / IntSoftDelete 唯一键警示与 UniqueAliveIndexSQL #346）；redisx **v0.20.0**（MGet 分批上限+Ring 降级 #341 / Pipeline 分片多键立约与 ErrCrossSlotKeys #342）；Version 常量 --version v0.12.17 对齐。

## [v0.12.16] — 2026-12-08

- chore(bom): 快照 v0.12.16——pkg **v0.73.0**（httpjson RawResponse 透出响应头）；nns-endpoint **v0.5.6**（依赖地板追平：nns v0.14.1 + nns/nacos v0.2.0 + pkg v0.73.0，修掉已发布产物地板过旧时与 nns v0.14.x 组合的编译失败）；bootstrap/nacos **v0.3.28**（同上地板追平）；Breaking 索引随新版本节重生成；Version 常量 --version v0.12.16 对齐（matrix-tools#406）

关联问题单：matrix-tools#406。

## [v0.12.10] — 2026-12-06

- chore(bom): 快照 v0.12.10——R10 发版入账（pkg **v0.70.0**：api-lifecycle remove 期限履约，删 slicex Contains/Index + contextx ValueOnlyFrom（BREAKING）；hertz **v0.19.2**：clientip 内容桶表硬上界；timertask/redis **v0.2.26**：嵌套 lint 存量清零）；Breaking 索引随新版本节重生成；Version 常量 --version v0.12.10 对齐。

## [v0.12.9] — 2026-12-05

- chore(bom): 快照 v0.12.9——R8 收口发版入账（registry **v0.11.3**：注册面不可路由补 loopback/未指定 + urlguard 子集差分表；gormx **v0.16.2**：MySQL DateBucket 文本统一 + RepairSequences 并发 DDL 容错）；Version 常量 --version v0.12.9 对齐。

## [v0.12.8] — 2026-12-05

- chore(bom): 快照 v0.12.8——R7 单源波入账（pkg **v0.69.1**：Retry-After 规范单源；concurrency **v0.43.1**：retry/httpx 薄委托；nns **v0.14.1**：registry 委托 sdbridge）；Version 常量 --version v0.12.8 对齐。

## [v0.12.7] — 2026-12-05

- chore(bom): 快照 v0.12.7——R6 深度审计修复波入账（data **v0.27.0**：P0 具名主键 panic/Bloom 时序/L1 落盘校验/Tx 哨兵；middleware **v0.28.0**：角色头多值 fail-closed/栈顺序契约/401 WWW-Auth 等；core **v0.22.0**：关停日志 panic 隔离/${VAR} fail-closed/ReadyProbe/range 精度/watcher/ServerIP/governance 严格解码）；Breaking 索引随新版本节重生成；Version 常量 --version v0.12.7 对齐。

## [v0.12.6] — 2026-12-05

- chore(bom): 快照 v0.12.6——redisx **v0.19.0** additive 入账（Semaphore `WithSemaphorePrefix` 命名空间前缀 + Lock `WithRetryJitter` 重试间隔抖动；默认行为不变）；Version 常量 --version v0.12.6 对齐。

## [v0.12.5] — 2026-12-05

- chore(bom): 快照 v0.12.5——redisx **v0.18.1** 入账（测试硬化波：8 fuzz/属性目标实跑零缺陷、distlock 不稳定测试 sleep 28→6、drained/tick 注入确定性 seam、热路径 benchmark 基线；无 API/行为变更）；Version 常量 --version v0.12.5 对齐。

## [v0.12.4] — 2026-12-05

- chore(bom): 快照 v0.12.4——redisx **v0.18.0** 入账（对抗复审硬化波：Cluster slot 运行期校验/ErrKeyNotClusterSafe、快照改 Lua GET×2 修 WRONGTYPE 覆盖、十进制 token + genTTL 1h、Semaphore 并发代际与 owner hash 生存期、nil 选项/Bloom 校验/ctx 快路径）；Breaking 索引随新版本节重生成（slot 收口与数据安全两条）；Version 常量 --version v0.12.4 对齐。

## [v0.12.3] — 2026-12-05

- chore(bom): 快照 v0.12.3——12-05 第二轮发版波入账（core v0.21.1 / network v0.14.2 / registry v0.11.2 / registry/nacos v0.4.0 / registry/nacosimpl v0.3.2 / logx hlog v0.1.13·sink v0.1.3·hertzlog v0.2.0·kitexlog v0.1.13 / hertz/crudh v0.1.2 / kitex cmd/thrift2openapi v0.1.1·nacosgov v0.2.1）；Breaking 索引随新版本节重生成（registry/nacos v0.4.0：LoadAndMerge 加 ctx；logx/hertzlog v0.2.0：identity 适配函数删除）；Version 常量 --version v0.12.3 对齐。

## [v0.12.2] — 2026-12-05

- chore(bom): 快照 v0.12.2——12-05 发版波入账（redisx v0.17.0 / authx v0.17.1 / etcdx v0.4.3）+ Breaking 索引随新版本节重生成（redisx v0.17.0：`GetDelCompat` 删除、Redis ≥ 6.2 地板、Semaphore 会话 token 语义——Release/Renew 仅作用于本实例 Acquire 的会话）；Version 常量 --version v0.12.2 对齐；matrix_tools_ref 钉当前 main（生成器口径）。

## [v0.12.1] — 2026-12-04

- chore(bom): 快照 v0.12.1——12-04 八仓发版波入账（pkg v0.69.0 / redisx v0.16.12 / middleware v0.27.2 / bootstrap v0.9.1 / timertask v0.6.3 / data v0.26.2 / kitex v0.11.1 / hertz v0.19.1）+ Breaking 索引随新版本节重生成；Version 常量 --version v0.12.1 强制对齐（接续 v0.12.0 版本线）

## [v0.12.0] — 2026-12-02

- chore(bom)!: **伞仓版本线跃迁 v0.7.35 → v0.12.0**（演进阶段标记）——快照内容按 mt#378 收敛态（23 嵌套真相源 + 五道 breakingIndex 数据质量门 + 全量生成器修复 + 本窗全部 tag：timertask v0.6.2 / timertask/redis v0.2.25 / tracing v0.5.1 / middleware v0.27.1 等）全量对齐；模块清单与地板面不因跃迁变化（消费方按 @latest 跟随时为纯版本号变化，无内容迁移）。0.x 语义下 minor 跨越承载伞仓演进阶段声明，模块各自 SemVer 不受影响。

- chore(bom): （原记于未发布的 v0.7.36 段，随 v0.12.0 一并生效）nns v0.14.0（RegisterCore 下探 BREAKING 入 breakingIndex）/ nns-nacos v0.2.0（ProviderFunc 升格）/ middleware v0.27.1 / tracing v0.5.1 / timertask v0.6.2 地板入账 + README pkg 子包计数 38→39 合 1（besteffort）；Version 常量 --version 强制对齐
关联问题单：oekit#262。


## [v0.7.35] — 2026-12-02

- chore(bom): 快照 v0.7.35——并行 tag 波入账（tracing v0.5.1、timertask v0.6.2 + redis v0.2.25、bootstrap v0.6.15、workflow v0.3.15 线）；Breaking 索引随 #386 生成器五类数据质量门重生成（否定语/tag 对账/归属/镜像/首发版——240→217 条，oekit/oekit#330/#331/#332/#342/#343）；Version 常量 --version v0.7.35 强制对齐

## [v0.7.34] — 2026-12-02

- chore(bom): 快照 v0.7.34——23 嵌套态入账（hertz/hertzotel + hertz/hertztracer + hertz/render + kitex/nacosgov 四单元首列）+ 今日发版地板（redisx v0.16.11 / middleware v0.27.0 / timertask v0.6.0 / kitex v0.11.0 / registry/nacos v0.3.2 / pkg v0.68.2）+ Version 常量回钩（v0.7.31-33 三 tag 脱钩 v0.7.30，第七轮审计 Lane5 P1；本版起 gen_matrix_go --version 强制对齐）+ matrix_tools_ref 钉 2cad045（matrix-tools#378 同波 artifacts 先行落地）

## [v0.7.30] — 2026-12-01

- 矩阵地板随 data v0.26.1 推进（data/cache 门面壳补 pkg/cache.GetExOrGet 转发——门面跟版税漏跟，pkg v0.67.0 新增导出）；其余 41 模块地板与 v0.7.29 一致

## [v0.7.29] — 2026-12-01

> **v0.7.28 是空壳 tag**（02:32Z 打出时地板尚未对齐）：其 matrix.go 钉 pkg v0.65.0 / authx v0.16.0 / bootstrap v0.8.0 等**上一轮**地板，且快照 CHANGELOG 无 v0.7.28 段（版本节在其后才合入 #302）⇒ `go get oekit/oekit@v0.7.28` 拉不到本波任何新版本。tag 不可重推（重推 = 代理/sumdb 集体中毒），故本版以 **v0.7.29** 重发正确快照，内容与 v0.7.28 段描述一致。

- 2026-12-01 六路审计收编波的全矩阵快照（42 模块）：pkg v0.67.0（ValueOnlyFrom 退役/GetExOrGet/ValidateGlob/ReleaseTimeout/DefaultNullTTL）、concurrency v0.43.0（DelayHint 契约裁决/IdempotentMethod）、registry v0.11.1+nacos v0.3.0+nacosimpl v0.3.1（CloneInstances/BridgeHooks 单源）、bootstrap v0.9.0（RunServerCore 骨架，hertz v0.18.1+crudh v0.1.1/kitex v0.10.5 消费）、data v0.26.0（BloomChecker 签名 BREAKING+GetExOrGet 消费）、authx v0.17.0（Snowflake 时钟缝）、network v0.14.1（conn 退避单源）、redisx v0.16.10（bucketCache epoch）、httpx v0.16.1、nns v0.13.1、nns-endpoint v0.5.5、middleware v0.26.1、etcdx v0.4.2


## [v0.7.27] — 2026-11-30

### fix(bom)/ci/test：矩阵快照 v0.7.27 + 14 条单的修复与门禁落地

- fix(bom): BreakingOf 区分「已知且无 breaking 记录」（返回非 nil 空切片）与「未收录」（返回 nil），同一事实不再有两个公开表示（#287）
  - 修法落在生成器 matrix-tools（gen_matrix_go.py），本仓产物由生成器重生成（const Version v0.7.27）
  - matrix_contract_test.go 补契约：nil 语义与 Matrix()[i].Breaking 逐模块对齐
- fix(bom): 发布 tag 与 matrix.go 的 const Version 对齐（BOM 重生成至 v0.7.27），杜绝「tag 声明旧 Version」（#266）
- ci: 新增门禁——发布 tag 必须与 matrix.go 的 const Version 一致，不一致即红（#267）
- ci: 新鲜度自证的第二变体先还原 go.mod 快照，避免第一变体的残留造成假阳性（#268）
- fix(ci): pull_request_target 事件也要触发看板 Link 步骤（此前被条件跳过）（#269）
- test: copy-isolation 判据补上「改值」穿透路径，不再只查追加路径（#270）
- docs: 架构图 Go 地板对齐 1.26+，浅色文字换成可读对比度的色值（#271）
- fix(ci): issue/PR 标题编辑事件也触发看板刷新（此前看板推导字段不更新）（#280）
- ci: go mod download 重试耗尽后不再多睡 100 秒（#281）
- docs: 徽章与注释去掉写死的模块计数（#282）
- test: Versions/Matrix 双向一致性判据补真（原先恒真，等于没判）（#286）
- ci: 根模块存在性判据按快照里的精确路径匹配，注释里出现的路径不再算命中（#290）
- ci: go list 失败时模块计数不再被掩盖（fail loud，不再吞掉失败）（#291）
- test: breaking 索引补内容一致性与副本隔离判据（#292）


## [v0.7.26] — 2026-11-30

- 快照对齐（无模块版本变化）。


## [v0.7.25] — 2026-11-30

> 注：v0.7.24 快照曾合入 main 但未打远端 tag（被同日 v0.7.25 顺延覆盖）。

- 矩阵快照更新：authx v0.15.0→v0.16.0、bootstrap v0.7.16→v0.8.0、bootstrap/nacos v0.3.26→v0.3.27、bootstrap/obs v0.2.27→v0.2.28、concurrency v0.41.0→v0.42.0、core v0.19.0→v0.21.0、data v0.25.1→v0.25.2、etcdx v0.4.0→v0.4.1、gormx v0.16.0→v0.16.1、hertz v0.15.0→v0.17.0、hertz/crudh v0.1.0→v0.1.1、hertz/health/redischeck v0.1.0→v0.1.1、hertz/validatorh v0.1.0→v0.1.1、httpx v0.15.0→v0.16.0、k8s v0.3.3→v0.3.4、kitex v0.10.2→v0.10.4、logx v0.13.0→v0.14.0、middleware v0.24.0→v0.26.0、network v0.13.0→v0.14.0、nns v0.11.0→v0.13.0、nns-endpoint v0.5.3→v0.5.4、nns/nacos v0.1.0（新增）、pkg v0.62.0→v0.65.0、redisx v0.16.8→v0.16.9、registry v0.9.0→v0.10.0、timertask v0.5.13→v0.5.14、workflow v0.11.5→v0.11.6。


## [v0.7.24] — 2026-11-30

### chore(bom): BOM 快照重生成——治理尾波 42 模块（const Version v0.7.24）

- 根模块与对应嵌套模块入账（oekit#262）。
- 备注：该快照已合入 main，但远端始终未出现 v0.7.24 tag ⇒ 本节按提交事实补记（补记自 #272 收口）。


## [v0.7.23] — 2026-11-30

- 矩阵快照更新：core/transport/hertzbridge v0.1.0→v0.1.1、hertz v0.14.3→v0.15.0、hertz/crudh v0.1.0（新增）、hertz/health/redischeck v0.1.0（新增）、hertz/validatorh v0.1.0（新增）。


## [v0.7.22] — 2026-11-30

- 快照对齐（无模块版本变化）。


## [v0.7.21] — 2026-11-30

- 矩阵快照更新：authx v0.14.0→v0.15.0、bootstrap v0.7.15→v0.7.16、bootstrap/nacos v0.3.25→v0.3.26、bootstrap/obs v0.2.26→v0.2.27、data v0.25.0→v0.25.1、etcdx v0.3.8→v0.4.0、gormx v0.15.3→v0.16.0、hertz v0.14.2→v0.14.3、httpx v0.14.1→v0.15.0、kitex v0.10.1→v0.10.2、middleware v0.23.1→v0.24.0、network v0.12.1→v0.13.0、nns v0.10.2→v0.11.0、nns-endpoint v0.5.2→v0.5.3、registry v0.8.4→v0.9.0。


## [v0.7.20] — 2026-11-30

- 矩阵快照更新：core v0.18.0→v0.19.0、core/transport/hertzbridge v0.1.0（新增）、tracing v0.4.9→v0.5.0、tracing/gormotel v0.1.0（新增）、tracing/redisotel v0.1.0（新增）。


## [v0.7.19] — 2026-11-30

- 矩阵快照更新：concurrency v0.40.0→v0.41.0、gormx v0.14.2→v0.15.3、logx v0.12.1→v0.13.0、pkg v0.60.0→v0.62.0。


## [v0.7.18] — 2026-11-23

### chore: BOM 快照重生成——kitx→authx 改名 + 各仓地板对齐（35 模块，const Version v0.7.18）

- **改名落地**：根模块 github.com/oekit/kitx v0.13.0 → **github.com/oekit/authx v0.14.0**（仓与 module 同时改名，消除与 RPC 框架仓 kitex 的一字之差误查面；旧路径 github.com/oekit/kitx 冻结在 v0.13.0，v0.14.0 起该路径不可解析）。authx v0.14.0 的 breakingIndex 已随改名收录。
- **移出矩阵**：kitex-examples（已出矩阵，不再是发版单元）从地板快照与登记表移除。
- **地板对齐各仓远端最新 tag**（17 个根模块版本推进）：data v0.24.1 → **v0.25.0**、kitex v0.10.0 → **v0.10.1**、pkg v0.59.1 → **v0.60.0**、tracing v0.4.8 → v0.4.9、registry v0.8.3 → v0.8.4、gormx v0.14.1 → v0.14.2、redisx v0.16.7 → v0.16.8、etcdx v0.3.7 → v0.3.8、httpx v0.14.0 → v0.14.1、network v0.12.0 → v0.12.1、timertask v0.5.12 → v0.5.13、middleware v0.23.0 → v0.23.1、k8s v0.3.2 → v0.3.3、nns v0.10.1 → v0.10.2、nns-endpoint v0.5.1 → v0.5.2、bootstrap v0.7.14 → v0.7.15、hertz v0.14.1 → v0.14.2。
- **源面钉扎**（新机制）：data/matrix_tools_ref + ci.yml「按本仓声明取 matrix-tools 状态」。改名/口径类变更的落地顺序天然跨仓互锁——BOM 要按新口径重生成，而新口径的生成器此刻在 matrix-tools 的 PR 分支上；若本仓 CI 钉死 main 就要求 matrix-tools 先合，而 matrix-tools 的矩阵审计又要求本仓 BOM 已更新 ⇒ 两边先合任一个都红。破法：被审方声明它对应的审判方状态，审判方按声明取源（声明值为不可变提交 SHA，源合并后仍在历史里可达）。
- **门禁加固**：BOM CI 的判据自证改挑 **patch > 0** 的地板行降档，并断言降档后快照**真的变了**。改名后首行地板是 authx v0.14.0（patch=0），旧写法按 max(c-1,0) 降档会夹回 0 ⇒ 快照没变 ⇒ 自证空转 ⇒ 门禁失牙（本轮实测自证判「未被判红，实际 0」）。

## [v0.7.17] — 2026-11-22

### chore: BOM 快照重生成——pkg v0.59.1 对齐（36 模块，const Version v0.7.17）

- 根模块：pkg v0.59.0 → **v0.59.1**（零行为变化的注释层与声明面对齐）。
- 快照自身版本 v0.7.16 → v0.7.17。
- ⚠️ 本节为**补记**：v0.7.17 发布时未在 CHANGELOG 留下版本节（tag 快照的 CHANGELOG 顶部停在 v0.7.16）⇒ 半程发布状态；本版补齐说明，避免版本线倒挂。

## [v0.7.16] — 2026-11-22

### chore: BOM 快照重生成——pkg v0.59.0 breakingIndex/dead-path 补录（36 模块，const Version v0.7.16）

- pkg v0.59.0 的 BREAKING 段（删除 toolname 包）此前因原节为散文形态被解析器漏收——pkg CHANGELOG 已 bullet 化（pkg#589），本版 breakingIndex 补录 2 条（含 `pkg/toolname` dead-path，下游 import 会构建失败的显式提示）。

## [v0.7.15] — 2026-11-22

### chore: BOM 快照重生成——pkg v0.59.0 breakingIndex 收录（36 模块，const Version v0.7.15）

- 根模块：pkg v0.58.2 → **v0.59.0**（v0.59.0 带 BREAKING 段，breakingIndex 补录——audit 解析器口径「CHANGELOG 有 Breaking 而索引无条目」判红的修复）。

## [v0.7.14] — 2026-11-22

### chore: BOM 快照重生成——深度优化轮与版本倒挂收敛（36 模块，const Version v0.7.14）

- 根模块：pkg v0.56.0 → **v0.57.1**（#571 pii/subhub 上移 + #572 LRU TryLock 性能补丁；v0.56.1/v0.57.0 时序倒挂由本版收敛，v0.57.0 裸 tag 已补 Release）；
- 服务承载：kitex v0.9.0 → **v0.10.0**（thrift2openapi 消费方后处理收编：-envelope-fields/-error-responses/-extra-routes，#281/#288）。

## [v0.7.13] — 2026-11-21

### chore: BOM 快照重生成——第三轮设计/缺陷审计波 20 仓发版收录（36 模块，const Version v0.7.13）

本版重生成兼容快照（`gen_matrix_go.py`，各仓**远端** tag 口径，与站点 versions.json 同源）。第三轮设计合理性+缺陷审计（29 单 + 并发会话 4 单）全部修复发版：

- 根模块：pkg v0.55.1 → **v0.56.0**、core v0.17.2 → **v0.18.0**、concurrency v0.39.2 → **v0.40.0**、kitx v0.12.2 → **v0.13.0**、logx v0.12.0 → **v0.12.1**、metrics v0.4.2 → **v0.4.3**、registry v0.8.2 → **v0.8.3**、gormx v0.14.0 → **v0.14.1**、redisx v0.16.6 → **v0.16.7**、network v0.11.4 → **v0.12.0**、nns v0.10.0 → **v0.10.1**、etcdx v0.3.6 → **v0.3.7**、httpx v0.13.0 → **v0.14.0**、timertask v0.5.11 → **v0.5.12**、data v0.23.0 → **v0.24.1**、nns-endpoint v0.5.0 → **v0.5.1**；
- 服务承载：middleware v0.22.0 → **v0.23.0**、hertz v0.14.0 → **v0.14.1**、kitex v0.8.7 → **v0.9.0**、kitex-examples v0.1.31 → **v0.1.32**（各模块变更明细见各仓 CHANGELOG）。

## [v0.7.12] — 2026-11-21

### chore: BOM 快照重生成（并发会话波，36 模块，const Version v0.7.12）

- 本 tag 由并发发版波生成（gen_matrix_go.py，远端 tag 口径）；版本节为事后按发布事实补记，模块版本明细以 matrix.go 的 require 为准。

## [v0.7.11] — 2026-11-20

### chore: BOM 快照重生成——10 仓新版收录（36 模块，const Version v0.7.11）

本版重生成兼容快照（`gen_matrix_go.py`，各仓**远端** tag 口径，与站点 versions.json 同源），收录并发发版波与本轮地板波：

- 根模块：pkg v0.55.0 → **v0.55.1**、registry v0.8.1 → **v0.8.2**、kitx v0.12.1 → **v0.12.2**、nns v0.9.4 → **v0.10.0**、gormx v0.13.1 → **v0.14.0**（OpenMySQL 护栏 WithSkipProbe）、data v0.22.5 → **v0.23.0**、redisx v0.16.5 → **v0.16.6**、etcdx v0.3.5 → **v0.3.6**、httpx v0.12.3 → **v0.13.0**、middleware v0.21.0 → **v0.22.0**。

## [v0.7.10] — 2026-11-19

### chore: BOM 快照重生成——data 壳跟版收录（36 模块，const Version v0.7.10）

- 根模块：data v0.22.4 → **v0.22.5**（门面壳跟版 gormx/timertask 四个导出符号——audit 壳同步红卡解锁）。

## [v0.7.9] — 2026-11-19

### chore: BOM 快照重生成——第二轮重复逻辑深挖审计波 13 仓发版收录（36 模块，const Version v0.7.9）

本版重生成兼容快照（`gen_matrix_go.py`，各仓**远端** tag 口径，与站点 versions.json 同源）。本轮为第二轮全矩阵重复逻辑深挖审计修复波（11 单行为级孪生 bug + 收割尾巴）：

- 根模块：pkg v0.54.0 → **v0.55.0**（singleflight nil-ctx 同步+契约化/httpjson 退避判据对齐/UUIDv4Err/单源收割尾巴）、core v0.17.0 → **v0.17.1**（lifecycle OrBackground 收割）、kitx v0.12.0 → **v0.12.1**（RefreshJTI 签发直出/jwt ttl 单源/索引挂载骨架合并）、registry v0.8.0 → **v0.8.1**（权重链恒正单口径/nacosimpl panic 走 Recovered/OrBackground 收敛）、nns → **v0.9.4**（registry 常量收口）、network → **v0.11.4**（sleepRedial 接 SleepContext/rand v2）、redisx → **v0.16.5**（ratelimit bucketCache 单源）、data → **v0.22.4**（门面泛型构造器冒烟测试）、timertask → **v0.5.10**（requeueClaim 走 canonicalMember）、nns-endpoint → **v0.4.3**（grpc Acquire 不回写节点惩罚）、etcdx → **v0.3.5**（registry stop 失败记 Warn/resnap 探活窗口）；
- 服务承载：hertz v0.12.8 → **v0.13.0**（权重截断顺序修复 + adapter 能力面对齐 kitex）、kitex v0.8.5 → **v0.8.6**（nns typed-nil fail-fast + WithOnReady 无目标路径收敛 Started 门）。

## [v0.7.7] — 2026-11-18

### chore: BOM 快照重生成——大件收敛波发版收录（36 模块，const Version v0.7.7）

- 根模块:pkg v0.53.0 → **v0.54.0**(container.VersionedCell/Checker 收敛/SignerWithClock nil 回退/pagination 信封原语)、core v0.16.0 → **v0.17.0**(lifecycle.ReadyProbe 就绪探活单源 + Snapshot/Store 换 VersionedCell 薄包装)、concurrency v0.39.0 → **v0.39.1**(keyedTTLRegistry 骨架单源)、kitx v0.11.0 → **v0.11.1**(WithClock(nil) 语义统一 5 处回退默认,行为变更)、registry v0.7.0 → **v0.8.0**(sdbridge 注册预算/InstanceEndpoint/WeightOrDefault/EnsureNotNil + instancewatcher 包)、gormx v0.13.0 → **v0.13.1**(分页信封口径单源)、timertask v0.5.7 → **v0.5.9**(指纹 diff 下沉/生命周期骨架单源/redis 分片时钟)、metrics → v0.4.2(容忍面 internal 单源)、tracing → v0.4.8(otlp 装配泛化/守卫构造单源);
- 嵌套:timertask/redis v0.2.21 → **v0.2.22**(ShardManager 时钟注入);
- 服务承载:kitex v0.8.4 → **v0.8.5**(ReadyProbe/sdbridge 消费)、hertz v0.12.6 → **v0.12.7**(ReadyProbe/instancewatcher 薄壳/sdbridge 消费)。
## [v0.7.6] — 2026-11-18

### chore: BOM 快照重生成——2026-11-17/18 全矩阵重复逻辑审计修复波 24 仓发版收录（36 模块，const Version v0.7.6）

本版重生成兼容快照（`gen_matrix_go.py`，各仓**远端** tag 口径，与站点 versions.json 同源）。本轮为全矩阵重复逻辑深挖审计修复波：

- 根模块：pkg v0.52.0 → **v0.53.0**（八原语：RecoverTo/RandomToken/UUIDv4/OrBackground/SleepContext/JoinURL/Degraded/MaxLifetime）、core v0.15.4 → **v0.16.0**（chain.PanicError 补 Unwrap）、logx v0.11.0 → **v0.12.0**（渲染面脱敏组链双匹配安全修复 + mask 工具面导出）、concurrency v0.38.1 → **v0.39.0**（KeyedLimiterOf 时钟注入 + retry.Wait/SaturatedBackoff 导出）、kitx v0.10.1 → **v0.11.0**（validator Recovered/ErrValidation + authz ttlmap 单源）、registry v0.6.2 → **v0.7.0**（DefaultGroup/DefaultInstanceWeight/ErrInvalidPort）、gormx v0.12.2 → **v0.13.0**（crud List 溢出回显修复 + PrimaryKeyColumn 单源）、middleware v0.20.0 → **v0.20.1**（trace_id 单源 + registerReuse 收敛）、metrics → **v0.4.2**、tracing → **v0.4.8**；
- 基础设施：etcdx → **v0.3.4**（errors.Join/watchRegistry 单源/backoffFor）、redisx → **v0.16.4**、k8s → **v0.3.2**、data → **v0.22.3**、timertask → **v0.5.7**（takeover retry 注入时钟）、workflow → **v0.11.4**（errAggregator 收敛）、network → **v0.11.3**、nns → **v0.9.3**（在途握手状态机单源）、bootstrap → **v0.7.14**（RecoverTo/Degraded 收敛）；
- 服务承载：kitex → **v0.8.4**、kitex-examples → **v0.1.31**、httpx → **v0.12.3**（UTF-8 截断修复 + FNV/JoinURL/SleepContext 收敛）、hertz → **v0.12.6**（health panic/注册预算/权重兜底）、nns-endpoint → **v0.4.2**（URL 拼接修复 + 重试判定单源）。

注：v0.7.0～v0.7.5 的 CHANGELOG 节欠账由历史会话遗留（tag 已发布但版本节缺失），本节不代补。

## [v0.6.1] — 2026-11-12

### chore: BOM 快照重生成——11-12 晚间 5 个根模块发版入快照（36 模块，const Version v0.6.1）

本版重生成兼容快照（`gen_matrix_go.py`，各仓**远端** tag 口径，与站点 versions.json 同源）：

- hertz v0.11.4 → **v0.11.5**（全矩阵 issue 清零战役：crudh/handler.go 1109 行同包拆四文件、
  transportx 收敛 core/transport/hertzbridge 单源薄委托、nns/registry 四段近似块收敛、
  WithWatchInterval / NewRegistry 构造期 panic fail-fast；Go 1.26 现代化，行为零变更）；
- middleware v0.17.0 → **v0.18.0**（hertzTransporter 删除、统一消费 hertzbridge 单源（#180）；
  **BREAKING**（#179）legacySkipResponseWrapHeader 兼容路径到期移除，SkipResponseWrap 只写
  X-Oekit-No-Wrap；i18n ensureCatalog 锁外发布 + single-flight + 失败退避）；
- nns-endpoint v0.3.4 → **v0.3.5**（Go 1.26 现代化清扫 + 地板对齐，行为零变更）；
- tracing v0.4.1 → **v0.4.2**（gormotel 导出签名 interface{}→any、并发测试 fan-out，行为零变更）；
- kitex-examples v0.1.28 → **v0.1.29**（矩阵依赖地板对齐）。

## [v0.6.0] — 2026-11-12

### chore: BOM 快照重生成——11-11～11-12 发版潮入快照（36 模块，const Version v0.6.0）

本版重生成兼容快照（`gen_matrix_go.py`，各仓**远端** tag 口径，与站点 versions.json 同源）：

- 根模块：pkg v0.44.0 → **v0.46.0**（v0.45.0 distlock 契约单源 + errors.Errorf 删除、
  v0.46.0 reflectx 深拷贝单源；子包口径 31 → 33 合 1）、concurrency → v0.34.1、
  logx → v0.10.0（BaseLogger.Level 改 AtomicLevel，BREAKING）、kitx → v0.9.0（jwt 无 exp
  缺省拒收，BREAKING）、core → v0.15.0（transport/hertzbridge 单源）、registry → v0.5.15、
  etcdx → v0.3.1、gormx → v0.11.14、httpx → v0.11.0（删 WithDebug 占位选项，BREAKING）、
  nns → v0.8.0、timertask → v0.5.1（local.Clock 加 NewTimer，BREAKING）、
  bootstrap → v0.7.8、workflow → v0.11.1、metrics → v0.3.0、network → v0.10.2、
  k8s → v0.2.4、tracing → v0.4.1、data → v0.21.1；
- 嵌套单元：bootstrap/nacos v0.3.24、bootstrap/obs v0.2.26、logx/{hlog,kitexlog} v0.1.12、
  logx/{sink,hertzlog} v0.1.2、registry/nacos v0.1.14、registry/nacosimpl v0.2.0
  （删 GetPodIP 纯转发，BREAKING）、timertask/redis v0.2.20；
- breakingIndex 随 `gen_versions.py` 补收 26 条 CHANGELOG 破坏性变更（pkg/logx/kitx/
  registry/gormx/redisx/etcdx/httpx/timertask/k8s/nns 等），快照内的 Breaking 明细同步刷新。

## [v0.2.12] — 2026-11-09

### chore: BOM 重生成——11-08 并发发版潮地板收口（37 发版单元）

本版重生成兼容快照，覆盖 11-08 之后的并发发版潮：pkg v0.41.0、concurrency v0.31.0、
logx v0.8.12、core v0.13.5、kitx v0.5.0、metrics v0.2.0、registry v0.5.11、
data v0.20.9、gormx v0.11.7、redisx v0.12.0、etcdx v0.2.9、httpx v0.8.16、
network v0.7.14、timertask v0.2.14、middleware v0.14.1、k8s v0.2.0、nns v0.5.13、
nns-endpoint v0.3.0、bootstrap v0.7.0、hertz v0.11.0、workflow v0.3.10、
tracing v0.3.9。

- **依赖地板变更**：本版重生成 BOM 快照（37 个发版单元）

## [v0.2.11] — 2026-11-08

### chore: BOM 重生成——registry v0.5.9 收口（v0.5.8 干净重发的终态地板）

## [v0.2.10] — 2026-11-08

### chore: BOM 重生成——今日发版潮地板收口（pkg v0.38.0 / concurrency v0.29.0 / logx v0.8.11 / core v0.13.4 / gormx v0.11.7 / httpx v0.8.16 / network v0.7.13 / hertz v0.10.5 / middleware v0.13.14 / data v0.20.6 / registry v0.5.8 / metrics v0.1.16 / tracing v0.3.7 等）

第三轮 issue 清零（98 单）+ 级联地板对齐轮后的兼容快照刷新。

## [v0.2.9] — 2026-11-08

- **依赖地板变更**：本版重生成 BOM 快照（0 个发版单元）
  

## [v0.2.7] — 2026-11-08

- **新增发版单元**：kitex/cmd/thrift2openapi v0.1.0
- **依赖地板变更**（30 个模块）：bootstrap v0.6.14 → v0.6.15；bootstrap/nacos v0.3.17 → v0.3.19；bootstrap/obs v0.2.19 → v0.2.21；concurrency v0.27.0 → v0.28.3；core v0.13.0 → v0.13.2；data v0.20.2 → v0.20.4；etcdx v0.2.5 → v0.2.6；gormx v0.11.2 → v0.11.5；hertz v0.10.0 → v0.10.3；httpx v0.8.11 → v0.8.14；k8s v0.1.7 → v0.1.9；kitex v0.7.10 → v0.7.13；kitex-examples v0.1.26 → v0.1.27；kitex/observability/tracing/instrumentation/kitexotel v0.7.11 → v0.7.13；kitx v0.4.1 → v0.4.2；logx v0.8.4 → v0.8.8；metrics v0.1.13 → v0.1.14；middleware v0.13.12 → v0.13.14；network v0.7.9 → v0.7.11；nns v0.5.9 → v0.5.10；nns-endpoint v0.2.13 → v0.2.14；pkg v0.35.2 → v0.37.3；redisx v0.11.1 → v0.11.3；registry v0.5.4 → v0.5.5；registry/nacos v0.1.7 → v0.1.9；registry/nacosimpl v0.1.7 → v0.1.9；timertask v0.2.11 → v0.2.12；timertask/redis v0.2.13 → v0.2.15；tracing v0.3.4 → v0.3.5；workflow v0.3.7 → v0.3.8

## [v0.2.6] — 2026-11-07

- **依赖地板变更**（1 个模块）：pkg v0.35.1 → v0.35.2

## [v0.2.5] — 2026-11-07

- **依赖地板变更**（1 个模块）：hertz v0.9.6 → v0.10.0

## [v0.2.4] — 2026-11-07

- **依赖地板变更**（1 个模块）：core v0.12.2 → v0.13.0

## [v0.2.3] — 2026-11-07

- **依赖地板变更**（31 个模块）：bootstrap v0.6.8 → v0.6.14；bootstrap/nacos v0.3.10 → v0.3.17；bootstrap/obs v0.2.14 → v0.2.19；concurrency v0.23.4 → v0.27.0；core v0.12.1 → v0.12.2；data v0.20.0 → v0.20.2；etcdx v0.2.3 → v0.2.5；gormx v0.8.0 → v0.11.2；hertz v0.9.1 → v0.9.6；httpx v0.8.8 → v0.8.11；k8s v0.1.4 → v0.1.7；kitex v0.7.6 → v0.7.10；kitex/observability/tracing/instrumentation/kitexotel v0.7.7 → v0.7.11；kitx v0.3.4 → v0.4.1；logx v0.8.2 → v0.8.4；logx/hlog v0.1.8 → v0.1.9；logx/kitexlog v0.1.8 → v0.1.9；metrics v0.1.11 → v0.1.13；middleware v0.13.8 → v0.13.12；network v0.7.5 → v0.7.9；nns v0.5.7 → v0.5.9；nns-endpoint v0.2.10 → v0.2.13；pkg v0.33.0 → v0.35.1；redisx v0.11.0 → v0.11.1；registry v0.5.3 → v0.5.4；registry/nacos v0.1.3 → v0.1.7；registry/nacosimpl v0.1.4 → v0.1.7；timertask v0.2.7 → v0.2.11；timertask/redis v0.2.7 → v0.2.13；tracing v0.3.2 → v0.3.4；workflow v0.3.4 → v0.3.7

## [v0.2.2] — 2026-11-04

- **依赖地板变更**（2 个模块）：data v0.19.9 → v0.20.0；hertz v0.9.0 → v0.9.1

## [v0.2.1] — 2026-11-04

- **依赖地板变更**（1 个模块）：gormx v0.7.1 → v0.8.0
## [v0.2.0] — 2026-11-03
- **BOM 快照带 breaking 索引**（BREAKING）：从「只钉版本」升级为「钉版本 + 声明每个模块自己的破坏性变更」

  **为什么 breaking**：矩阵里有 **108 条** breaking 记录（19 个仓），而本仓产物 `matrix.go`
  里 breaking 信息**为零** ⇒ `go get github.com/oekit/oekit@latest` 的消费方
  **无法知道这组版本里哪些模块 breaking 了** ⇒ 矩阵对下游说谎。
  现在每个模块自带 `Breaking []Breaking`（嵌套模块只归自己，不再折叠进宿主），
  并新增三个查询 API：

  - `BreakingOf(module string) []Breaking` —— 该模块自己的破坏性变更（未收录返回 nil）
  - `HasBreaking(module string) bool` —— 该模块有没有破坏性变更
  - `BreakingModules() []string` —— 有破坏性变更的模块路径（矩阵序）

- **导出面降级为不可变**（BREAKING）：`Matrix` / `Versions` 由**导出的可变全局**改为**返回副本的函数**

  **为什么是 breaking**：旧 `Versions` 是包级导出 map、`VersionOf` 直接读它无锁 ⇒ 实测
  `go run -race` 报 **DATA RACE**（`runtime.mapaccess2_faststr()` vs `oekit.VersionOf`）
  ⇒ 消费方并发读写会 `fatal error: concurrent map read and map write`（**不可 recover，直接崩进程**）；
  `Matrix` 同样可被消费方 `append` / 改写元素。
  ⇒ 现在只暴露 `Matrix()` / `Versions()`（返回副本）与 `VersionOf`（不变），并发读干净。

  **迁移位**：

  | 旧写法 | 新写法 |
  |---|---|
  | `oekit.Versions["github.com/oekit/pkg"]` | `oekit.Versions()["github.com/oekit/pkg"]` |
  | `len(oekit.Matrix)` | `len(oekit.Matrix())` |
  | `range oekit.Matrix` | `range oekit.Matrix()` |
  | `oekit.Module{"p","r","v","1.24"}` | 改用**键名字面量**（结构体新增了 `Breaking` 字段） |
  | `oekit.Versions["x"] = "y"`（写） | 不再可能（这正是本次降级的目的） |

- **fix**：嵌套模块的 Go 地板取错文件 ⇒ 对外报错的 go 地板比真实**低报**
  （`git show obs/v0.2.14:go.mod` 取到的是宿主仓根的 go.mod，不是 `obs/go.mod`）
  ⇒ `bootstrap/obs` 与 `timertask/redis` 的 `Go` 由 `1.24.0` 修正为 `1.26.0`。

  **依据**：全部为实测复现（下游探针 + `go run -race` 真实输出 + 变异自证）。

## [v0.1.81] — 2026-11-03
- BOM 推荐组合更新（v0.1.81，35 模块）：hertz v0.8.14。

## [v0.1.80] — 2026-11-03
- BOM 推荐组合更新（v0.1.80，35 模块）：kitex v0.7.6。

## [v0.1.79] — 2026-11-03
- BOM 推荐组合更新（v0.1.79，35 模块）：gormx v0.7.1、hertz v0.8.13。
