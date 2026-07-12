# 原始输入

## 需求来源

- 来源类型：一句话需求
- 提交日期：2026-07-11
- 目标代码事实目录：`/Users/laiqingping/Codex/sdie_workshops`
- 标准交付物目录：`/Users/laiqingping/Codex/sdie_workshops/docs/openspec/changes/add-tags-search`

## 原始需求

仓库 Tags 页面没有搜索功能。当仓库有大量标签时，用户无法快速找到特定标签。而仓库的 Branches 和 Commits 页面已经有搜索过滤功能，Tags 页面缺少一致的用户体验。

期望行为：用户能在仓库 Tags 页面通过关键词搜索标签名称，与已有的 Branches/Commits 搜索模式保持一致。原始路径文本存在符号噪声，按本仓库真实路由归一化为 `/{owner}/{repo}/tags`。

## 输入归一化

- 页面对象：仓库 Tags 列表页。
- 用户问题：标签数量较多时，无法通过关键字快速定位标签。
- 一致性基准：仓库 Branches 页面和 Commits 页面已有搜索入口。
- 目标行为：在 Tags 页面输入关键字后，列表只展示匹配标签名称的结果，并保留分页、权限、下载、删除等现有行为。
