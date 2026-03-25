## ADDED Requirements

### Requirement: 显示文件概要信息

`inspect` 命令 SHALL 显示 Parquet 文件的整体元数据：魔数、格式版本、创建工具、总行数、RowGroup 数量、列数、文件大小、Footer 大小。

#### Scenario: 基本文件概要
- **WHEN** 执行 `pqx inspect <file>`
- **THEN** 输出包含文件路径、magic（PAR1）、version、created_by、rows、row_groups、columns、file_size、footer_size

---

### Requirement: 显示每个 RowGroup 的列摘要

`inspect` 命令 SHALL 为每个 RowGroup 列出所有列的摘要行，格式为 `{列名}  {物理类型} {编码}/{压缩} {压缩后大小}`。

#### Scenario: 多 RowGroup 多列
- **WHEN** 文件包含多个 RowGroup，每个 RowGroup 有多列
- **THEN** 每个 RowGroup 显示为独立节点，包含行数、总大小，其下列出所有列摘要行

---

### Requirement: 支持 --rg 过滤

`inspect` 命令 SHALL 支持全局标志 `--rg N`，仅显示第 N 个 RowGroup（从 0 起计）的信息。

#### Scenario: 指定有效 RowGroup 索引
- **WHEN** 执行 `pqx inspect --rg 0 <file>`
- **THEN** 仅输出 RowGroup[0] 的信息，其余 RowGroup 被忽略

#### Scenario: 指定越界索引
- **WHEN** `--rg` 值超出 RowGroup 数量范围
- **THEN** 输出错误信息 `row group index N out of range (file has M row groups)`，退出码为 4

---

### Requirement: 支持 --json 输出

`inspect` 命令 SHALL 在传入 `--json` 标志时，将完整的 `ParquetFileInfo` 结构体序列化为缩进 JSON 输出到 stdout。

#### Scenario: JSON 模式
- **WHEN** 执行 `pqx inspect --json <file>`
- **THEN** stdout 为合法 JSON，顶层字段名与结构体 JSON 标签一致：`path`、`file_size`、`magic`、`version`、`created_by`、`num_rows`、`footer_size`、`schema`、`row_groups`、`key_value_metadata`（如有）；嵌套 RowGroup 字段名为 `index`、`num_rows`、`total_byte_size`、`columns`；输出不含 ANSI 颜色代码
