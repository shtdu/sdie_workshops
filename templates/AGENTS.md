# Templates 模块指南

## 模块职责

`templates/` 保存 Gitea 的 Go template 页面与片段，负责页面结构、组件组合和用户可见状态。

## 修改入口

- 仓库页面进入 `templates/repo/`。
- 共享组件先查 `templates/shared/`。
- 布局和基础结构先查 `templates/base/`。
- 文案优先复用既有 locale key；只有确需新增用户可见文案时才改 `options/locale/`。

## 设计约束

- 优先复用已有 template 组件，不为单个页面复制一套相似表单或空状态。
- 模板只消费 handler 提供的上下文，不在模板里编码复杂业务判断。
- 表单参数名要与 handler 读取的 query/form 名称一致。
- 改模板时同步检查空状态、保留筛选值、分页链接和无 JavaScript 情况。

## 验证建议

- 页面结构改动至少通过本地页面或集成测试验证。
- 搜索、筛选、分页等交互要验证 URL 参数是否保留。
- 用户可见文案变更要确认 locale 策略，避免只改单一语言文件造成缺口。
