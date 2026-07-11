# Routers/Web 模块指南

## 模块职责

`routers/web/` 是 Gitea Web 页面入口，负责解析请求、权限校验、调用 model/service、组装模板上下文并选择渲染模板。

## 修改入口

- 仓库页面进入 `routers/web/repo/`。
- 组织页面进入 `routers/web/org/`。
- 用户页面进入 `routers/web/user/`。
- 可复用页面片段或跨域 helper 先查 `routers/web/shared/`。

## 设计约束

- Handler 中可以读取 query、path、form 参数，但应尽快转换成明确的 options 或 command。
- 不在 handler 中复制复杂数据库条件；数据库语义放到 model/service。
- 模板上下文字段要命名稳定，避免同一页面多个含义相近的 key。
- 改页面行为时同步检查路由、权限、分页、空状态和错误路径。

## 验证建议

- 用户可见页面优先补 `tests/integration/`。
- 对 query 参数驱动的行为，测试应包含无参数、命中参数、未命中参数。
- 本地联调时记录访问 URL 和关键观察结果。
