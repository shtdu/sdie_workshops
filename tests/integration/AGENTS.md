# Tests/Integration 模块指南

## 模块职责

`tests/integration/` 通过真实 Web 路由、测试 fixture 和测试应用配置验证用户可见行为，是页面级需求的优先证据来源。

## 修改入口

- 页面行为测试通常放在相邻既有 `*_test.go` 中。
- 新需求优先复用已有 fixture、登录 helper、路由 helper 和 HTML 断言方式。
- 测试名应描述用户可见行为，而不是实现细节。

## 设计约束

- 测试先刻画无参数、命中、未命中、权限或错误等关键路径。
- 不依赖本地开发服务的运行状态；集成测试应使用测试自己的配置和数据。
- 若本地服务锁定 `data/` 导致测试失败，要记录原因，并给出停止服务或隔离数据目录后重跑的建议。

## 常用命令

```bash
/Users/cds-dn-862/.asdf/shims/go test -tags 'sqlite sqlite_unlock_notify' ./tests/integration -run <TestName>
```

## 完成证据

- 记录执行的测试命令。
- 记录通过或失败的关键输出。
- 对无法完成的自动化验证，补充人工验证 URL 与观察结果。
