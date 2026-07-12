# ADR 0002：Actions job 状态聚合

- 状态：已采纳
- 日期：2026-07-12
- 范围：Actions workflow 运行状态及仓库 Actions 运行列表筛选
- 最近验证：2026-07-12

## 背景

一个 Actions workflow run 由多个 job 组成，页面使用 `aggregateJobStatus` 将 job 状态聚合为 run 状态。状态枚举和页面图标已经支持 Success、Failure、Cancelled、Skipped、Waiting、Running、Blocked，但原聚合算法只会稳定产出 Success、Failure、Waiting、Running，状态筛选下拉框也只列出这四项。

测试先行的复现结果表明，原实现会把单个或全部 Skipped 聚合为 Success，把 Cancelled 聚合为 Failure，把 Blocked 聚合为 Running；空 job 列表会得到 Success，Unknown 会得到 Running。状态筛选测试同时证明下拉框实际只有 4 项，缺少 Cancelled、Skipped 和 Blocked。

## 决策

- 非空且全部为 Skipped 时，run 为 Skipped。
- 非空且全部为 Success 或 Skipped 时，run 为 Success。
- workflow 尚未结束时，活动态优先级为 Running、Waiting、Blocked。
- 没有活动态时，Cancelled 优先于 Failure。
- 空 job 列表或无法归类的状态组合回退为 Unknown。
- Actions 运行列表提供全部可聚合状态作为筛选项；Unknown 是异常回退，不加入筛选项。
- 不改变状态枚举值、数据库结构、HTTP API、图标、locale 或权限行为。

## 被否决方案

- 继续把 Cancelled 当作 Failure：丢失了用户主动取消与执行失败的区别。
- 把 Skipped 当作 Success：无法表达所有 job 都没有执行的 workflow。
- 只要出现 Cancelled 就立即覆盖活动态：会把仍在 Running、Waiting 或 Blocked 的 workflow 错误显示为已经结束。
- 仅修复聚合、不扩充筛选项：虽然 run 能保存正确状态，用户仍无法在 Actions 列表中筛选这些运行。

## 自动化验收标准

- 单一状态和关键混合状态均按既定优先级聚合。
- 全部 Skipped 聚合为 Skipped，Success/Skipped 混合聚合为 Success。
- Running、Waiting、Blocked 分别优先于 Cancelled 和 Failure。
- 全部 job 结束后，Cancelled 优先于 Failure。
- 空列表和 Unknown 回退为 Unknown。
- 状态筛选项按 Success、Failure、Cancelled、Skipped、Waiting、Running、Blocked 顺序返回。

## 验收记录

修复前，以下容器内聚焦测试按预期失败，证明缺陷存在：

- `docker compose run --rm dev make GO_TEST_PACKAGES=./models/actions 'test#TestAggregateJobStatus'`：失败；实际包含 Skipped→Success、Cancelled→Failure、Blocked→Running 等错误。
- `docker compose run --rm dev make GO_TEST_PACKAGES=./models/actions 'test#TestGetStatusInfoList'`：失败；期望 7 个状态，实际只有 4 个。

原计划直接使用未限定包的 `make 'test#TestAggregateJobStatus'`，但其 `go list ./...` 在容器内依赖解析阶段超过 15 分钟无进展，未产生测试结果，因此改用相同 Make 目标并将 `GO_TEST_PACKAGES` 限定到实际变更包。

修复后验证结果：

- `docker compose run --rm dev make GO_TEST_PACKAGES=./models/actions 'test#TestAggregateJobStatus'`：通过。
- `docker compose run --rm dev make GO_TEST_PACKAGES=./models/actions 'test#TestGetStatusInfoList'`：通过。
- `docker compose run --rm dev make test-backend`：本次相关的 `models/actions` 包通过；全量命令因 dev 镜像缺少 `ssh-keygen`、hCaptcha 测试访问外网超时、容器 UID 没有用户映射这三类既有环境问题而整体失败。
- `docker compose run --rm dev make lint-backend`：直接运行因 Alpine/arm64 缺少 linker 失败；`CGO_ENABLED=0` 重跑因内存不足被终止；最终使用 `CGO_ENABLED=0 GOMAXPROCS=2 GOGC=50 make lint-backend` 通过全部 golangci、vet 和 editorconfig 检查。
- `docker compose build dev`：通过。
- 新增 Go build/module named volume 后，首个一次性 dev 容器完成缓存填充，第二个独立容器运行同一聚焦测试时无依赖下载并返回 `(cached)`。
