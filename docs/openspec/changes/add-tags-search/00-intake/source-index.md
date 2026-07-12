# 来源索引

## 输入来源

| 编号 | 类型 | 位置 | 用途 |
| --- | --- | --- | --- |
| SRC-1 | 一句话需求 | 本次对话 | 定义用户问题、期望路径和一致性目标 |
| SRC-2 | 项目规则 | `/Users/laiqingping/Codex/sdie_workshops/AGENTS.md` | 约束 Spec + Design 必须形成验证网络 |
| SRC-3 | 代码事实 | `routers/web/repo/branch.go` | 确认 Branches 页面使用 `q` 参数过滤分支 |
| SRC-4 | 代码事实 | `templates/repo/branch/list.tmpl` | 确认 Branches 页面搜索表单复用 `shared/search/combo` |
| SRC-5 | 代码事实 | `routers/web/repo/commit.go` | 确认 Commits 搜索使用 `/commits/{branch}/search?q=...` |
| SRC-6 | 代码事实 | `templates/repo/commits_table.tmpl` | 确认 Commits 页面搜索表单、输入框和搜索按钮组合 |
| SRC-7 | 代码事实 | `routers/web/repo/release.go` | 确认 Tags 页面当前只按分页读取 `FindReleasesOptions` |
| SRC-8 | 代码事实 | `templates/repo/tag/list.tmpl` | 确认 Tags 页面当前没有搜索表单 |
| SRC-9 | 代码事实 | `models/repo/release.go` | 确认 `FindReleasesOptions` 当前没有关键字过滤字段 |
| SRC-10 | 代码事实 | `options/locale/locale_zh-CN.ini`、`options/locale/locale_en-US.ini` | 确认已有 `search.branch_kind`、`search.commit_kind`，Tags 需要补齐标签搜索文案 |

## 可信度

- 用户输入可信度：高，问题和期望路径明确。
- 代码事实可信度：高，已基于本地源码读取。
- 尚未确认事项：最终实现时应通过集成测试或页面测试确认 URL 参数、分页和空结果行为。
