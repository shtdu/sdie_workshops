## Why

仓库 Tags 页面目前只能分页浏览，仓库存在大量标签时用户无法快速定位某个 tag。Branches 和 Commits 页面已经提供搜索/过滤入口，Tags 页面需要补齐一致的仓库浏览体验。

## What Changes

- 在仓库 `/owner/repo/tags` 页面增加按 tag 名称关键词搜索。
- 搜索使用 `q` query 参数，并在分页跳转时保留关键词。
- 搜索结果继续沿用当前 tag 列表展示、权限判断、release/tag 链接和下载入口。

## Non-Goals

- 不改变 tag API 契约。
- 不新增数据库表或重构 release/tag 列表模型。
- 不改变 tag 创建、删除、同步和保护规则。
- 不增加按 release 标题、commit SHA、作者、消息或正则表达式搜索。

## Capabilities

### New Capabilities

- 无

### Modified Capabilities

- `repository-tags`: 增加 Web Tags 页面按 tag 名称搜索的用户可见行为。

## Impact

- `routers/web/repo/release.go`: Tags 页面读取 `q` 并传入 release/tag 查询条件。
- `models/repo/release*`: 若现有查询选项缺少 tag 名称过滤，需要补充最小过滤能力。
- `templates/repo/tag/list.tmpl`: 增加与 Branches 页面一致的搜索表单。
- `options/locale/locale_en-US.ini`, `options/locale/locale_zh-CN.ini`: 增加 Tags 搜索无结果专用文案。
- `tests/integration/release_test.go`: 增加 Tags 页面搜索行为集成测试。
