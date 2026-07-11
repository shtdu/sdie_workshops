# API 契约模板

用于在前后端并行前冻结接口预期。

## API

- 方法：
- 路径：
- 权限：
- 所属 capability：
- 相关 change：

## 请求

### Path 参数

| 名称 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |

### Query 参数

| 名称 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |

### Body

```json
{}
```

## 响应

### 200

```json
{}
```

### 错误

| 状态码 | 条件 | 响应 |
| --- | --- | --- |

## 契约场景

### Scenario: 成功路径

- **WHEN**
- **THEN**

### Scenario: 权限不足

- **WHEN**
- **THEN**

### Scenario: 资源不存在

- **WHEN**
- **THEN**

## 验证

```sh
go test ./tests/integration -run '<test-name>'
```
