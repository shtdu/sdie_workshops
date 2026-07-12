# ADR 0001：Tags 页面搜索

- 状态：已采纳
- 日期：2026-07-12
- 范围：仓库 Web Tags 页面 `/{org}/{repo}/tags`
- 最近验证：2026-07-12

## 背景

仓库 Tags 页面原本没有搜索或过滤入口。仓库标签数量较多时，用户只能逐页翻找目标标签，效率很低。相同仓库导航下的 Branches 和 Commits 页面已经提供搜索/过滤能力，因此 Tags 页面在用户体验上不一致。

本次变更必须限定在 Web Tags 页面，不改变 Feeds、REST API、下载、删除、权限判断等既有行为。

## 目标

- 用户可以在 `/{org}/{repo}/tags` 页面通过关键词搜索标签。
- 搜索体验与已有 Branches/Commits 搜索模式保持一致。
- 保持服务端分页、权限和标签操作行为稳定。
- 将关键需求决策、备选方案和验收结果留档，便于后续审查。

## 需求决策

- 查询参数固定使用 `q`。
- 搜索范围仅限标签名称。
- 不搜索 Release 标题、Release 说明、提交 SHA、Tag 注释或 Git ref 元数据。
- 匹配方式采用忽略大小写的包含匹配。
- 查询基于现有 `release` 表及其中的 `lower_tag_name` 字段。
- 不为 Tags 页面搜索实时遍历 Git refs。
- 普通 tag、关联 Release 的 tag，以及 Tags 页面可见的有效 draft tag 使用同一套过滤规则。
- 顶部导航/标题中的 Tags 数量继续表示仓库全量标签数。
- 分页总数使用过滤后的结果数量。
- 搜索结果保持现有排序：`created_unix DESC, id DESC`。
- 权限、Feeds、REST API、`/tags/list`、源码归档下载、Tag 详情页、源码链接和删除行为保持不变。
- 不引入数据库迁移、API Schema 变更或新的前端依赖。
- 只新增英文 locale 中搜索框占位符所需的文案；不手工修改非英文 locale。

## 被否决方案

- 浏览器端过滤：只能过滤当前页，无法正确覆盖服务端分页后的所有标签。
- 实时遍历 Git refs：Tags 页面现有数据来源已经是 release 记录和小写标签名；实时扫描会增加运行时开销，也可能带来行为差异。
- 区分大小写匹配：不如 Branches/Commits 页面已有体验宽容。
- 仅前缀匹配：用户经常只记得中间片段，例如 `rc1`、`auth`、年份等。

## 实现记录

实际代码变更如下：

- `models/repo/release.go`
  - 在 `repo_model.FindReleasesOptions` 增加 `Keyword string`。
  - `Keyword` 非空时，对 `lower_tag_name` 增加参数化 `LIKE` 条件，并在查询前转为小写。
- `routers/web/repo/release.go`
  - `TagsList` 读取 `q` 参数并传入 release 查询。
  - 将关键词写入模板上下文，支持搜索框回显。
  - 使用过滤后的 count 生成分页，同时保留仓库上下文里的全量 `.NumTags`。
  - 保证搜索分页链接继续保留 `q`。
- `templates/repo/tag/list.tmpl`
  - 在 Tags 页面渲染共享搜索框 `shared/search/combo`。
  - 有结果时保留原有标签列表和操作。
  - 无结果时显示标准空结果状态。
- `options/locale/locale_en-US.ini`
  - 新增 `search.tag_kind = Search tags...`。
- `tests/integration/release_test.go`
  - 扩展 `TestViewTagsList`，覆盖大小写、包含匹配、普通 tag、Release tag、空结果、搜索框回显、搜索分页和导航 Tags 全量计数。
- `Dockerfile` 与 `compose.yaml`
  - 新增 `dev` builder/test 容器入口，用于执行 `docker compose run --rm dev ...` 验证命令。
  - `dev` 服务与运行中的 `gitea` 服务分离，不使用或覆盖 Gitea 数据卷。

## 自动化验收标准

- 无关键词时显示既有 fixture 标签。
- 大写关键词能够匹配小写标签。
- 标签中间片段能够匹配。
- 普通 tag 和 Release tag 都能被搜索。
- 不相关标签不出现在搜索结果中。
- 搜索框正确回显 `q`。
- 无匹配时没有 tag 行，并显示空结果状态。
- 使用 `limit=1` 制造分页时，下一页链接继续携带 `q`。
- 搜索期间导航中的 Tags 数仍为仓库全量数量。

## Docker 与真实浏览器验收标准

- 使用包含本次工作区修改的源码构建并运行本地 SQLite Gitea 容器。
- 将当前修改后的源码推送到容器内 Gitea。
- 创建超过默认分页大小的标签，包括：
  - `v1.0.0`
  - `v1.1.0`
  - `v2.0.0-rc1`
  - `docs-preview`
  - `hotfix-auth`
  - 至少十五个 `release-2026.xx` 标签
- 使用宿主机 Chrome 在 `http://localhost:3000/` 验证：
  - 默认 Tags 页面显示标签并产生分页。
  - `?q=V1` 只显示 `v1.*`。
  - `?q=RC1` 匹配 `v2.0.0-rc1`。
  - `?q=2026` 返回多页结果，第二页保留搜索条件。
  - 不存在的关键词显示无结果状态。
  - 清空搜索恢复全部标签。
  - 标签详情、源码链接、ZIP/TAR.GZ 链接和权限相关操作保持正常。

## 实际验收记录

### 容器与仓库数据

- 已构建并启动容器服务：
  - `docker compose build gitea`：成功。
  - `docker compose up -d gitea`：成功。
  - `docker compose restart gitea`：成功，用于恢复宿主端口访问。
- 已构建 dev builder/test 镜像：
  - `docker compose build dev`：成功。
- 当前 compose 服务：
  - `docker compose config --services`：包含 `dev` 和 `gitea`。
- 当前运行容器：
  - `docker compose ps`：`cmm-workshop-gitea` 处于 `healthy` 状态。
  - 端口映射：宿主机 `3000 -> 3000`，`2222 -> 22`。
- 宿主机服务健康检查：
  - `curl --max-time 10 -sS -w '\nHTTP_STATUS:%{http_code}\n' http://localhost:3000/api/healthz`
  - 结果：`HTTP_STATUS:200`，healthz 返回 `status: pass`。
- 容器内 Gitea 版本：
  - `docker exec cmm-workshop-gitea gitea --version`
  - 结果：`Gitea version 6149fa2 built with GNU Make 4.4.1, go1.22.12 : bindata, timetzdata, sqlite, sqlite_unlock_notify`
- 已将当前源码快照推送到容器内 Gitea：
  - 仓库：`http://localhost:3000/cmm-tags-20260711174322/gitea-source`
  - 最终中文 ADR 与验收记录已推送到该仓库的 `main` 分支。
- 已创建并推送 20 个验收标签：
  - `v1.0.0`
  - `v1.1.0`
  - `v2.0.0-rc1`
  - `docs-preview`
  - `hotfix-auth`
  - `release-2026.01` 至 `release-2026.15`
- 已创建 Release：
  - tag：`v1.1.0`
  - 标题：`v1.1.0 release`

### 宿主机 Chrome 验收

验收结果文件：

- `/tmp/cmm-tags-acceptance-20260711174322/chrome-browser-results.json`

截图目录：

- `/tmp/cmm-tags-acceptance-20260711174322/screenshots/`

已通过的 Chrome 验收项：

- 默认 Tags 页面显示标签和分页。
- `?q=V1` 匹配 `v1.0.0`、`v1.1.0`，不显示不相关标签。
- `?q=RC1` 匹配 `v2.0.0-rc1`。
- `?q=2026&limit=5&page=2` 第二页只显示 `release-2026.*`，分页链接保留 `q=2026`。
- `?q=no-such-tag-xyz` 无 tag 行，并显示无结果状态。
- 清空搜索后恢复完整 Tags 列表。
- `v1.1.0` Tag 详情页可打开。
- `v1.0.0` 源码页可打开。
- `v1.0.0.zip` 和 `v1.0.0.tar.gz` 归档链接仍存在。
- 登录状态下 Tags 页面仍显示权限相关操作入口。

关键截图：

- `/tmp/cmm-tags-acceptance-20260711174322/screenshots/chrome-default-tags.png`
- `/tmp/cmm-tags-acceptance-20260711174322/screenshots/chrome-search-v1.png`
- `/tmp/cmm-tags-acceptance-20260711174322/screenshots/chrome-search-rc1.png`
- `/tmp/cmm-tags-acceptance-20260711174322/screenshots/chrome-search-2026-page2.png`
- `/tmp/cmm-tags-acceptance-20260711174322/screenshots/chrome-search-empty.png`
- `/tmp/cmm-tags-acceptance-20260711174322/screenshots/chrome-search-cleared.png`
- `/tmp/cmm-tags-acceptance-20260711174322/screenshots/chrome-tag-source-v1.png`
- `/tmp/cmm-tags-acceptance-20260711174322/screenshots/chrome-signed-in-actions.png`

### 自动化测试与检查

- `docker compose run --rm dev make 'test-sqlite#TestViewTagsList'`：通过。
- `docker compose run --rm -e CGO_ENABLED=0 -e GOMAXPROCS=2 -e GOGC=50 dev make lint-backend`：通过。
  - 说明：直接运行 `docker compose run --rm dev make lint-backend` 时，`go run golangci-lint` 在 Alpine/arm64 上编译 lint 工具本身会触发外部链接器问题；`golangci-lint` 不需要 CGO，因此 backend lint 使用 `CGO_ENABLED=0` 执行。
- `docker compose run --rm dev npm install --no-save`：通过，用于初始化 dev 容器内 `node_modules` 卷。
- `docker compose run --rm dev poetry install --no-root`：通过，用于初始化 dev 容器内 `.venv` 卷。
- `docker compose run --rm dev make lint-templates`：通过，`486` 个模板文件检查，`0` 个错误。
- `git diff --check`：通过。
- 没有回退到宿主机 `go`、`node`、`npm` 或直接宿主机 `make` 作为正式验证方式。

## 后续注意事项

- `dev` 服务是本地 builder/test 容器入口，目的是让本仓库的容器优先验证命令可执行。
- `node_modules` 和 `.venv` 使用容器命名卷隔离，避免把依赖安装结果写入源码树。
- 当前真实页面验收、focused integration test、backend lint 和 template lint 均已完成。
