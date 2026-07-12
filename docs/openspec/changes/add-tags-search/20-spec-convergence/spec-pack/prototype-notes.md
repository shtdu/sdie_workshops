# Prototype Notes

## 原型结论

本需求不需要单独产出高保真 Vue 原型。原因是目标页面是既有 Gitea 模板页面，交互模式直接沿用 Branches 页面和 Commits 页面搜索模式。独立 Vue 原型会偏离真实技术栈和页面约束。

## 页面结构建议

```text
Tags Page
  Header
  Release/Tag tabs
  Tags section title
  Search segment
    input placeholder: Search tags...
    search button
  Tags table or empty result state
  Pagination
```

## 交互说明

- 搜索框放在标签列表标题下方、表格上方。
- 提交方式为 GET。
- 输入名使用 `q`。
- 搜索后 input value 保持 `.Keyword`。
- 清空关键字后提交，应返回完整 Tags 列表。

## 视觉一致性

- 优先复用 `shared/search/combo` 或 `shared/search/input` 与 `shared/search/button`。
- 不新增独立前端框架。
- 不改变标签行布局和操作按钮。
