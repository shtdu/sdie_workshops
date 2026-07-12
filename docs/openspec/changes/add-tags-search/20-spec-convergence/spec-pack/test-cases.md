# Test Cases

## 集成测试建议

### TC-1：搜索命中标签

- Given 测试仓库存在标签 `v1.0.0`、`v1.1.0`、`release-2026`
- When 请求 `GET /user/repo/tags?q=v1`
- Then 响应包含 `v1.0.0`、`v1.1.0`
- And 响应不包含 `release-2026`
- And 搜索输入 value 包含 `v1`

### TC-2：无匹配结果

- Given 测试仓库存在标签
- When 请求 `GET /user/repo/tags?q=not-exist`
- Then 响应不包含已有标签名称
- And 响应包含无结果提示或等价空状态
- And 搜索输入 value 包含 `not-exist`

### TC-3：空关键字

- Given 测试仓库存在多个标签
- When 请求 `GET /user/repo/tags?q=`
- Then 行为等价于 `GET /user/repo/tags`

### TC-4：分页保留关键字

- Given 匹配标签数量超过一页
- When 请求 `GET /user/repo/tags?q=rc`
- Then 分页链接包含 `q=rc`
- And 分页总数基于匹配结果

### TC-5：权限动作不回归

- Given 可写用户访问 Tags 搜索结果
- When 某个匹配标签可被管理
- Then 现有删除标签入口仍按原权限条件展示

## 建议命令

研发实现后优先扩展现有 Tags 列表测试，并运行：

```bash
make test-sqlite#TestViewTagsList
```

现有相邻测试位于 `tests/integration/release_test.go`。如果实现时新增独立搜索测试名，例如 `TestViewTagsListSearch`，应运行新增测试名。若改动共享搜索组件或 locale 生成逻辑，应追加前端 lint 或相关模板测试。
