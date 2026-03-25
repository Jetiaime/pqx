## ADDED Requirements

### Requirement: 显示 Footer 键值对元数据

`meta` 命令 SHALL 从 Parquet 文件 Footer 中读取所有 key-value metadata 条目，并逐条展示键名和对应值。

#### Scenario: 文件含多条元数据
- **WHEN** 执行 `pqx meta <file>`，文件 Footer 含多条键值对
- **THEN** 输出条目数量及每条 `key: value`，以树状视图排列

#### Scenario: 文件无自定义元数据
- **WHEN** 文件 Footer 不含任何键值对元数据
- **THEN** 输出固定英文提示 `no key-value metadata`，退出码为 0

---

### Requirement: 支持 --json 输出

`meta` 命令 SHALL 在传入 `--json` 标志时，将 `[]KeyValue` 序列化为 JSON 数组。

#### Scenario: JSON 模式
- **WHEN** 执行 `pqx meta --json <file>`
- **THEN** stdout 为合法 JSON 数组，每个元素包含 `key` 和 `value` 字段

#### Scenario: 无元数据时的 JSON 模式
- **WHEN** 执行 `pqx meta --json <file>`，文件无键值对元数据
- **THEN** stdout 为空 JSON 数组 `[]`，退出码为 0
