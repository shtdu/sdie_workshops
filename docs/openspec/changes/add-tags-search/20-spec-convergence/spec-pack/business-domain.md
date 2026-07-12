# Business / Domain

## 业务目标

让用户在仓库 Tags 页面能够通过关键词快速找到目标标签，补齐 Tags、Branches、Commits 三类仓库引用页面的搜索一致性。

## 领域对象

| 对象 | 定义 | 关键属性 |
| --- | --- | --- |
| Repository | 承载代码、分支、提交、标签和发布的仓库 | owner、name、permissions、units |
| Tag | 指向特定 Git 对象的命名引用 | tag_name、lower_tag_name、sha1、created_unix |
| Release | 与标签关联的发布记录或纯标签记录 | is_tag、is_draft、tag_name、sha1 |
| Tag Search Query | 用户输入的标签名称关键词 | q |
| Tag Search Result | 匹配关键词的标签集合 | releases、total、page |

## 业务规则

- 搜索字段仅限标签名称。
- 搜索结果必须仍然是当前仓库内的真实标签。
- 搜索不得改变标签行已有权限控制。
- 空关键字等价于未搜索。
- 分页必须基于搜索后的结果集合。
- 搜索关键字应在 URL 中表达，便于刷新和分享。

## BDD 验收

### 主流程：搜索命中

- Given 仓库包含多个标签
- When 用户在 Tags 页面输入关键字并提交
- Then 页面只展示标签名称匹配关键字的标签
- And 搜索框保留关键字

### 边界：空关键字

- Given 用户在 Tags 页面提交空关键字
- When 页面重新加载
- Then 展示完整标签列表

### 边界：无匹配

- Given 搜索关键字不匹配任何标签名称
- When 页面重新加载
- Then 页面显示无匹配结果
- And 页面不显示无关标签

### 兼容：权限动作

- Given 用户拥有对应读写权限
- When 搜索结果中展示某个标签
- Then 该标签仍保留原有 release 链接、源码下载和管理操作
