## ADDED Requirements

### Requirement: 以表格形式显示所有列的统计信息

`stats` 命令 SHALL 显示文件中所有列（跨所有 RowGroup 聚合或逐 RowGroup 展示）的统计信息，包含：列名、物理类型、最小值、最大值、空值数、去重数（如有）、布隆过滤器标志。

#### Scenario: 全量统计展示
- **WHEN** 执行 `pqx stats <file>`
- **THEN** 以对齐表格输出，每行对应一列，列头为 `name`、`type`、`min`、`max`、`nulls`、`distinct`、`bloom`

#### Scenario: 统计信息不存在
- **WHEN** 某列 ColumnChunk 的统计信息为空（写入时未包含）
- **THEN** 对应字段显示 `—`（或等价空值标记），不报错

---

### Requirement: 支持 --rg 过滤单个 RowGroup

`stats` 命令 SHALL 支持 `--rg <N>` 标志（从全局标志继承），当提供时仅显示第 N 个 RowGroup 中所有列的统计信息。`--rg` 为可选标志，默认值 `-1` 表示展示所有 RowGroup。

#### Scenario: 指定有效 RowGroup 索引
- **WHEN** 执行 `pqx stats --rg 1 <file>`
- **THEN** 仅输出 RowGroup[1] 中所有列的统计行，其余 RowGroup 被忽略

#### Scenario: 指定越界索引
- **WHEN** `--rg` 值超出文件 RowGroup 数量范围
- **THEN** 输出错误信息 `row group index N out of range (file has M row groups)`，退出码为 4

---

### Requirement: 支持 --col 过滤单列

`stats` 命令 SHALL 支持 `--col <name>` 标志，当提供时仅显示该列在所有 RowGroup 中的统计信息，每个 RowGroup 占一行。

#### Scenario: 指定列过滤
- **WHEN** 执行 `pqx stats --col id <file>`
- **THEN** 仅输出 `id` 列的统计行，每个 RowGroup 对应一行

#### Scenario: 列名不存在
- **WHEN** 执行 `pqx stats --col nonexistent <file>`，文件中不存在该列
- **THEN** 输出错误信息 `column "nonexistent" not found`，退出码为 4

---

### Requirement: 支持 --json 输出

`stats` 命令 SHALL 在传入 `--json` 标志时，将统计信息序列化为 JSON。

#### Scenario: JSON 模式
- **WHEN** 执行 `pqx stats --json <file>`
- **THEN** stdout 为合法 JSON，包含 `columns` 数组，每个元素含 `path`、`stats`（含 `min`、`max`、`null_count` 等）字段
