# RD Handoff：仓库 Tags 页面支持标签名称搜索

## 结论

需求已完成 PRD 发散和 Spec 收束，可进入研发技术方案确认。当前建议门禁为：可进入技术方案但不可开工。

## 研发要解决的问题

在仓库 Tags 页面增加服务端标签名称搜索，让用户通过 `q` 参数快速定位标签，并保持 Tags、Branches、Commits 的搜索体验一致。

## 标准输入

- PRD：`10-prd-discovery/prd.md`
- OpenSpec Proposal：`proposal.md`
- OpenSpec Spec：`specs/repository-tags/spec.md`
- Spec 包：`20-spec-convergence/spec-pack/`

## 推荐实现路径

1. 在 `FindReleasesOptions` 增加搜索关键字字段。
2. 在 release 查询条件中按标签名称过滤。
3. 在 `TagsList` 读取 `q`、设置 `Keyword`、使用过滤 total 构造分页。
4. 在 Tags 模板新增搜索表单和无结果状态。
5. 增加 locale 文案。
6. 增加 Tags 页面集成测试。

## 必须检查

- 搜索不能只过滤当前页。
- 搜索态分页必须保留 `q`。
- 搜索态 total 必须是过滤后的 total。
- 现有标签行权限动作不能回归。
- 不做数据库 schema 变更。

## 建议验收

研发提交前至少提供：

- 代码改动说明。
- 相关测试命令与结果。
- 对大小写匹配策略的说明。
- 对 locale 处理范围的说明。
