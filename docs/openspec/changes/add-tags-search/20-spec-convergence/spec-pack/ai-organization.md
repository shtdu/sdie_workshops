# AI / Organization

## 建议 Agent 组织

| 角色 | 职责 | 输入 | 输出 |
| --- | --- | --- | --- |
| Spec Reader | 阅读本交付包并生成实现计划 | PRD、Spec、代码事实 | 实现任务清单 |
| Backend Implementer | 修改 Tags 路由与 Release 查询 | system-engineering.md | 后端改动与查询测试 |
| Frontend Template Implementer | 修改 Tags 页面模板和 locale | prototype-notes.md、system-engineering.md | 模板与文案改动 |
| Test Implementer | 补齐集成测试 | test-cases.md | 测试用例 |
| Review Agent | 检查需求覆盖和回归风险 | 全部改动 | Review 结论 |

## 编排原则

- Backend 与模板可以并行分析，但最终实现必须以同一个 URL 契约 `q` 收敛。
- Test Implementer 应以用户可见行为写测试，不锁死内部函数名。
- Review Agent 必须检查分页 total、权限动作、空结果状态和大小写匹配。

## 人工确认点

- 技术负责人确认是否允许本次实现同时补全所有 locale，或只补英文、中文并按项目现有回退策略处理。
- 技术负责人确认实际测试命令范围，避免在大型仓库中无必要跑全量测试。
