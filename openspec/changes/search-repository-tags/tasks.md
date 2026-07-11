## 1. 规格与测试定位

- [x] 1.1 建立 Tags 页面搜索的 proposal、design 和 repository-tags delta spec。
- [x] 1.2 建立 DDD domain model、BDD feature、HLD 和页面契约。
- [x] 1.3 定位 Tags 页面路由、模板、分页和 release/tag 查询模型。
- [x] 1.4 增加 Tags 页面搜索、分页保留关键词和无结果空状态的集成测试。

## 2. 后端与模板实现

- [x] 2.1 在 release/tag 查询选项中增加 tag 名称关键词过滤。
- [x] 2.2 在 `TagsList` 中读取 `q`、设置 `Keyword` 并传入查询条件。
- [x] 2.3 在 Tags 页面模板中增加搜索表单、关键词回显和搜索无结果提示，并保留现有列表行为。
- [x] 2.4 在英文和简体中文 locale 中增加 Tags 搜索专用无结果文案，并由模板引用该文案。

## 3. 验证与证据

- [x] 3.1 运行最小相关 Go 测试。
- [x] 3.2 运行模板或前端相关验证命令。
- [x] 3.3 将命令结果、行为说明和剩余风险写入 `verification.md`。
- [x] 3.4 验证专用 locale key、模板引用和集成测试断言保持一致。
