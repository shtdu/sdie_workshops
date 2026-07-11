# Repository Tags Specification

## Purpose

Repository tags 是 Gitea 仓库体验的一部分。维护者需要创建、查看、删除 tag，并将 tag 与 release、归档下载、commit 信息关联起来。

本 capability 是一个小范围、可验证的仓库功能切片：它足够小，可以在有限时间内理解；又足够完整，可以覆盖 API、领域模型、BDD、测试和联调。

## Requirements

### Requirement: 维护者可以列出仓库 tags

系统 SHALL 允许有仓库读取权限的用户通过 API 查看仓库 tags 列表，并返回每个 tag 的名称、commit、message、zipball URL 和 tarball URL。

#### Scenario: 查看仓库 tags 列表

- **WHEN** 用户请求 `GET /api/v1/repos/{owner}/{repo}/tags`
- **THEN** 系统返回该仓库可见 tags 列表
- **AND** 每个 tag 包含名称、commit、message、zipball URL 和 tarball URL

### Requirement: 维护者可以获取单个仓库 tag

系统 SHALL 允许有仓库读取权限的用户通过 tag 名称获取单个 tag。

#### Scenario: 获取存在的 tag

- **WHEN** 用户请求 `GET /api/v1/repos/{owner}/{repo}/tags/{tag}`
- **THEN** 系统返回对应 tag 的详情

#### Scenario: 获取不存在的 tag

- **WHEN** 用户请求不存在的 tag
- **THEN** 系统返回 not found

### Requirement: 维护者可以创建仓库 tag

系统 SHALL 允许有写权限的维护者创建新的 Git tag，并在创建后通过 tags 列表观察到它。

#### Scenario: 创建临时 tag

- **WHEN** 维护者请求 `POST /api/v1/repos/{owner}/{repo}/tags`
- **THEN** 系统创建 Git tag
- **AND** 后续 tags 列表包含该 tag

### Requirement: 维护者可以删除仓库 tag

系统 SHALL 允许有写权限的维护者删除未被保护规则阻止的 Git tag。

#### Scenario: 删除临时 tag

- **WHEN** 维护者请求 `DELETE /api/v1/repos/{owner}/{repo}/tags/{tag}`
- **THEN** 系统移除 Git tag
- **AND** 后续获取该 tag 返回 not found

### Requirement: 维护者可以通过 tag 查询 release

系统 SHALL 允许有仓库读取权限的用户通过 tag 名称查询关联 release。

#### Scenario: 通过 tag 查询 release

- **WHEN** 用户请求 `GET /api/v1/repos/{owner}/{repo}/releases/tags/{tag}`
- **THEN** 系统返回该 tag 关联的 release

## API 线索

- `GET /api/v1/repos/{owner}/{repo}/tags` 列出仓库 tags。
- `GET /api/v1/repos/{owner}/{repo}/tags/{tag}` 获取单个 tag。
- `POST /api/v1/repos/{owner}/{repo}/tags` 创建 tag。
- `DELETE /api/v1/repos/{owner}/{repo}/tags/{tag}` 删除 tag。
- `GET /api/v1/repos/{owner}/{repo}/releases/tags/{tag}` 通过 tag 获取 release。
