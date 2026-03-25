## ADDED Requirements

### Requirement: --rg 和 --col 为局部必填标志

`pages` 命令 SHALL 将 `--rg <N>` 和 `--col <name>` 声明为**该命令局部的必填标志**（而非全局标志），缺少任一标志时报错并给出使用提示，退出码为 4。两个标志均不从全局根命令继承，仅在 `pages` 子命令上注册。

#### Scenario: 缺少 --col 标志
- **WHEN** 执行 `pqx pages --rg 0 <file>`（未提供 --col）
- **THEN** 输出错误提示 `required flag --col not set`，退出码为 4

#### Scenario: 缺少 --rg 标志
- **WHEN** 执行 `pqx pages --col name <file>`（未提供 --rg）
- **THEN** 输出错误提示 `required flag --rg not set`，退出码为 4

#### Scenario: 列名不存在于文件中
- **WHEN** 执行 `pqx pages --rg 0 --col nonexistent <file>`，该文件 RowGroup[0] 中不存在名为 `nonexistent` 的列
- **THEN** 输出错误提示 `column "nonexistent" not found in row group 0`，退出码为 4

---

### Requirement: 显示指定列块的所有页面详情

`pages` 命令 SHALL 显示指定 RowGroup 中指定列的所有页面信息，每页一行，包含：十六进制偏移量、页面类型、编码、压缩后大小 → 原始大小、值数量。

偏移量格式为 `0x` 前缀加 **8 位大写十六进制**，不足 8 位补前导零（如 `0x00001A2F`）。

#### Scenario: 含字典页和数据页的列
- **WHEN** 执行 `pqx pages --rg 0 --col name <file>`
- **THEN** 输出中字典页（DICTIONARY_PAGE）显示在首行，后续为数据页（DATA_PAGE / DATA_PAGE_V2），偏移量格式为 `0x00001A2F`（8 位补零）

#### Scenario: 输出摘要行
- **WHEN** 页面列表输出完成
- **THEN** 追加摘要，内容来源如下：
  - 字典页数量 + 数据页数量：对 `[]PageInfo` 按 `Type` 分组计数
  - 压缩比：`ColumnChunkInfo.CompressedSize / ColumnChunkInfo.UncompressedSize * 100`（百分比）
  - 空值数：取自 `ColumnChunkInfo.NullCount`（不对页面求和）
  - dict fallback：调用 `parquet.HasDictFallback(pages)` 返回值

---

### Requirement: 支持 --json 输出

`pages` 命令 SHALL 在传入 `--json` 标志时，将 `[]PageInfo` 序列化为 JSON 数组。

#### Scenario: JSON 模式
- **WHEN** 执行 `pqx pages --rg 0 --col name --json <file>`
- **THEN** stdout 为合法 JSON 数组，每个元素包含 `type`、`offset`、`encoding`、`compressed_size`、`uncompressed_size`、`num_values` 字段
