# Executing Plan 模板

本模板用于把 OpenSpec change 转成可执行计划。计划必须能指导实现，也必须能留下验证证据。

## 1. 目标

- Change ID：
- Capability：
- 用户价值：
- 非目标：

## 2. 影响范围

| 层 | 路径 | 是否修改 | 说明 |
| --- | --- | --- | --- |
| API / Web 路由 | `routers/` |  |  |
| 应用服务 | `services/` |  |  |
| 数据模型 | `models/` |  |  |
| Git / 基础模块 | `modules/` |  |  |
| 模板 / 前端 | `templates/`, `web_src/` |  |  |
| 测试 | `tests/` |  |  |

## 3. TDD 顺序

1. 先定位已有测试：
2. 先新增或调整失败测试：
3. 再实现最小代码：
4. 最后补边界测试：

## 4. 并行任务

| 角色 | 任务 | 输入 | 输出 |
| --- | --- | --- | --- |
| 产品 |  |  |  |
| 后端 |  |  |  |
| 前端 |  |  |  |
| 测试 |  |  |  |

## 5. 验证命令

```sh
# 示例：按实际变更范围替换
go test ./modules/git
go test ./tests/integration -run 'TestAPIRepoTags|TestAPIGitTags|TestAPIDeleteTagByName|TestCreateNewTagProtected|TestRepushTag'
```

## 6. 完成检查

- [ ] OpenSpec proposal/design/specs/tasks 已更新。
- [ ] 测试先于或伴随实现更新。
- [ ] 验证命令已执行。
- [ ] `verification.md` 已记录结果。
- [ ] 未覆盖风险已写明。
