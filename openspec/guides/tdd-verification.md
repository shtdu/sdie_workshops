# TDD 与验证闭环

## TDD 节奏

1. 读 OpenSpec delta spec，确认可观察行为。
2. 定位最近的已有测试。
3. 写一个失败测试或补充断言。
4. 实现最小代码让测试通过。
5. 补边界用例。
6. 运行最小验证命令。
7. 把命令、结果、风险写入 `verification.md`。

## Gitea 常用测试落点

| 变更类型 | 推荐测试 |
| --- | --- |
| Git tag 解析、排序、分页 | `go test ./modules/git` |
| release/tag 服务流程 | `go test ./services/release` |
| REST API 行为 | `go test ./tests/integration -run '<test-name>'` |
| 前端构建 | `make frontend` |
| bindata / 打包行为 | `TAGS="bindata" make build` |

## Verification 记录格式

| 命令 | 结果 | 说明 |
| --- | --- | --- |
| `go test ...` | 通过 / 失败 | 失败时写明错误摘要和下一步 |

## 完成前必须回答

- 哪些行为已经由测试覆盖？
- 哪些行为只做了人工检查？
- 哪些风险尚未覆盖？
- 是否需要更新 OpenSpec 主 spec 或 change delta spec？
