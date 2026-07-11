## ADDED Requirements

### Requirement: 用户可以在仓库 Tags 页面搜索 tag 名称

系统 SHALL 允许有仓库读取权限的用户在 `/owner/repo/tags` 页面通过关键词过滤 tag 名称，搜索结果只显示名称匹配关键词的 tags。

#### Scenario: 搜索存在的 tag

- **WHEN** 用户访问 `/owner/repo/tags?q=v1`
- **THEN** 系统显示名称包含 `v1` 的 tags
- **AND** 系统不显示名称不匹配 `v1` 的 tags

#### Scenario: 搜索关键词在分页中保留

- **WHEN** 用户在 `/owner/repo/tags?q=v1` 页面进入下一页
- **THEN** 分页链接继续包含 `q=v1`

#### Scenario: 搜索没有匹配结果

- **WHEN** 用户访问 `/owner/repo/tags?q=missing-tag`
- **THEN** 系统不显示 tag 列表项
- **AND** 系统使用用户当前语言显示 Tags 搜索专用的无匹配结果提示
- **AND** 搜索输入框继续保留 `missing-tag`

#### Scenario: 空关键词显示完整列表

- **WHEN** 用户访问 `/owner/repo/tags` 或提交空搜索
- **THEN** 系统显示当前用户可见的完整 tags 列表
