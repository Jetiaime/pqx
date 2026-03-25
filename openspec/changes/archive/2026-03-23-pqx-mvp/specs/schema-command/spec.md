## ADDED Requirements

### Requirement: 以 Dremel 树形式展示模式

`schema` 命令 SHALL 以树状结构展示 Parquet 文件的完整模式，每个节点显示字段名、最大重复层级（R）、最大定义层级（D）、物理类型（叶子节点）及逻辑类型注解（如有）。

#### Scenario: 扁平模式展示
- **WHEN** 执行 `pqx schema <file>`（文件模式无嵌套）
- **THEN** 每个叶子字段显示 `R=0  D=0` 或对应层级值，以树状缩进排列

#### Scenario: 嵌套 group 展示
- **WHEN** 模式含嵌套 group（如 `user.id`、`user.name`）
- **THEN** group 节点作为父节点显示，叶子字段以子节点缩进展示，R/D 层级正确反映嵌套深度

#### Scenario: REPEATED 字段展示
- **WHEN** 模式含 LIST 或 MAP 类型（使用 REPEATED 字段）
- **THEN** REPEATED 节点正确显示，叶子节点的 `MaxRepLevel >= 1`

---

### Requirement: 显示 R/D 层级列头注解

`schema` 命令 SHALL 在模式树输出下方显示注解 `R = max repetition level, D = max definition level`。

#### Scenario: 输出包含注解
- **WHEN** 执行 `pqx schema <file>`
- **THEN** 输出末尾包含固定英文注解行：`R = max repetition level, D = max definition level`

---

### Requirement: 支持 --json 输出

`schema` 命令 SHALL 在传入 `--json` 标志时，将根节点 `SchemaNode`（包含 message root 本身）序列化为单个 JSON 对象输出，而非直接输出子节点数组。

#### Scenario: JSON 模式
- **WHEN** 执行 `pqx schema --json <file>`
- **THEN** stdout 为单个 JSON 对象，代表根节点（`name` 为 `"schema"`，`repetition` 为 `"REQUIRED"`，`max_rep_level` 为 `0`，`max_def_level` 为 `0`），其 `children` 数组包含所有顶层字段，每个子节点含 `name`、`repetition`、`max_rep_level`、`max_def_level`、`children`（非叶子节点）或 `type`（叶子节点）字段
