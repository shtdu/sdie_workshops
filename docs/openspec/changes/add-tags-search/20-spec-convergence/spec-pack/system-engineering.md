# System / Engineering

## 技术结论

这是一个 Web 页面列表过滤能力，不需要新增 API，也不需要数据库 schema 变更。推荐实现为服务端过滤：Tags 页面读取 `q` 参数，Release 查询层按标签名称过滤，再渲染分页后的结果。

## 现状调用链

```text
GET /{owner}/{repo}/tags
  -> routers/web/web.go
  -> repo.TagsList
  -> repo_model.FindReleasesOptions
  -> db.Find[repo_model.Release]
  -> templates/repo/tag/list.tmpl
```

## 目标调用链

```text
GET /{owner}/{repo}/tags?q=<keyword>
  -> repo.TagsList 读取 q
  -> repo_model.FindReleasesOptions{Keyword: q}
  -> ToConds() 增加标签名称过滤
  -> db.FindAndCount 或等价方式返回 filtered releases + total
  -> 模板展示搜索框、结果和分页
```

## 推荐改动点

| 模块 | 推荐改动 | 原因 |
| --- | --- | --- |
| `routers/web/repo/release.go` | `TagsList` 读取 `q`，设置 `Keyword`，用过滤后的 total 构造分页 | 页面行为入口 |
| `models/repo/release.go` | `FindReleasesOptions` 增加 keyword 字段并构造 tag name 条件 | 保持查询逻辑集中 |
| `templates/repo/tag/list.tmpl` | 标签表格前新增搜索表单和空结果状态 | 用户可见交互 |
| `options/locale/*` | 增加标签搜索 placeholder | 保持 i18n |
| `tests/integration/repo_tag_test.go` 或相邻测试 | 增加 Tags 页面搜索测试 | 验证外部行为 |

## API 契约

无需新增公开 API。

Web URL 契约：

- `GET /{owner}/{repo}/tags`
- `GET /{owner}/{repo}/tags?q=<keyword>`
- `GET /{owner}/{repo}/tags?q=<keyword>&page=<n>`

查询参数：

| 参数 | 类型 | 说明 |
| --- | --- | --- |
| `q` | string | 标签名称搜索关键字；空字符串表示不搜索 |
| `page` | int | 搜索结果页码 |
| `limit` | int | 沿用现有分页限制 |

## 数据与存储

- 不新增表。
- 不新增字段。
- 优先使用已有 `release.tag_name` 或 `release.lower_tag_name`。
- 若使用大小写无关匹配，应避免依赖单一数据库 collation。

## 非功能要求

- 大量标签仓库中必须服务端过滤，不能只过滤当前页 DOM。
- 搜索不应明显降低普通 Tags 页面加载性能。
- 搜索结果 URL 可刷新、可分享。
- 不扩大权限边界。

## 测试策略

- 首选 Web 集成测试覆盖用户可见行为。
- 对条件构造复杂度较高时，补充模型查询测试。
- 研发实现后至少运行相关 Tags 页面测试；如触及共享模板或查询条件，扩展运行 release/branches 相关测试。
