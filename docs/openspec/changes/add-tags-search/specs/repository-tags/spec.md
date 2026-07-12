# Spec：Repository Tags Search

## ADDED Requirements

### Requirement: Tags Page Search By Tag Name

仓库 Tags 页面必须支持通过关键词搜索标签名称。

#### Scenario: Search matching tags

- Given 仓库存在标签 `v1.0.0`、`v1.1.0`、`release-2026`
- When 用户访问 `/tags?q=v1`
- Then 页面展示 `v1.0.0` 和 `v1.1.0`
- And 页面不展示 `release-2026`
- And 搜索框保留关键字 `v1`

#### Scenario: Empty keyword keeps full list behavior

- Given 仓库存在多个标签
- When 用户访问 `/tags` 或提交空关键字搜索
- Then 页面展示完整标签列表
- And 分页行为与变更前一致

#### Scenario: No matched tags

- Given 仓库存在标签但没有标签名称匹配 `not-exist`
- When 用户访问 `/tags?q=not-exist`
- Then 页面保留搜索框和关键字
- And 页面明确展示无匹配结果状态
- And 页面不展示无关标签行

#### Scenario: Pagination respects search keyword

- Given 仓库存在超过一页的标签
- And 其中部分标签名称匹配 `rc`
- When 用户访问 `/tags?q=rc&page=2`
- Then 分页总数基于匹配 `rc` 的标签集合
- And 分页链接保留 `q=rc`

#### Scenario: Existing tag actions remain available

- Given 用户对仓库拥有相应读取或写入权限
- When Tags 页面展示搜索结果
- Then 匹配标签行保留 release 详情、源码包下载、新建 release、删除标签等现有权限控制下的动作
