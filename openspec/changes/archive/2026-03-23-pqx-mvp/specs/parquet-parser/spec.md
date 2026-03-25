## ADDED Requirements

### Requirement: 校验 PAR1 魔数

解析器 SHALL 在打开 Parquet 文件后，校验文件头部前 4 字节和尾部最后 4 字节均为 `PAR1`，否则返回错误。

#### Scenario: 合法 Parquet 文件
- **WHEN** 打开头尾均含 `PAR1` 的文件
- **THEN** 返回 `*ParquetFileInfo`，无错误

#### Scenario: 文件头魔数不符
- **WHEN** 文件头前 4 字节不是 `PAR1`
- **THEN** 返回错误，退出码为 2

#### Scenario: 文件尾魔数不符
- **WHEN** 文件尾最后 4 字节不是 `PAR1`
- **THEN** 返回错误，退出码为 2

---

### Requirement: 读取并解码 Footer

解析器 SHALL 从文件尾部读取 4 字节小端序 int32 作为 Footer 长度，定位 Footer 起始偏移量，并将其作为 Thrift Compact Protocol 编码的 `FileMetaData` 进行解码。

#### Scenario: 正常 Footer 读取
- **WHEN** 文件结构完整，Footer 长度字段合法
- **THEN** 返回解码后的 `FileMetaData`，包含版本、行数、RowGroup 列表、模式元素、键值对元数据

#### Scenario: Footer 长度超出文件大小
- **WHEN** Footer 长度值大于实际文件可用字节数
- **THEN** 返回错误，退出码为 3

#### Scenario: Thrift 解码失败
- **WHEN** Footer 字节序列无法被 Thrift Compact Protocol 解码
- **THEN** 返回错误，退出码为 3

---

### Requirement: 构建 Dremel 模式树

解析器 SHALL 将 `FileMetaData` 中扁平的模式元素列表（深度优先顺序）转换为 `SchemaNode` 树结构，并为每个叶子节点计算最大重复层级（`MaxRepLevel`）和最大定义层级（`MaxDefLevel`）。

#### Scenario: 扁平模式
- **WHEN** 模式无嵌套，所有字段为 REQUIRED 叶子节点
- **THEN** 所有叶子节点的 `MaxRepLevel=0`，`MaxDefLevel=0`

#### Scenario: 含 OPTIONAL 字段
- **WHEN** 字段标记为 OPTIONAL
- **THEN** 该字段的 `MaxDefLevel` 等于路径中 OPTIONAL/REPEATED 祖先（含自身）的数量

#### Scenario: 含 REPEATED 字段
- **WHEN** 字段标记为 REPEATED
- **THEN** 该字段的 `MaxRepLevel` 等于路径中 REPEATED 祖先（含自身）的数量

---

### Requirement: 提取 RowGroup 与 ColumnChunk 信息

解析器 SHALL 从 `FileMetaData` 中提取所有 RowGroup 及其包含的 ColumnChunk 信息，填充 `RowGroupInfo` 和 `ColumnChunkInfo` 结构体。

#### Scenario: 多 RowGroup 文件
- **WHEN** 文件包含多个 RowGroup
- **THEN** 返回与文件中 RowGroup 数量相同的 `RowGroupInfo` 切片，每个 `RowGroupInfo.Columns` 包含该 RowGroup 的所有列信息

#### Scenario: ColumnChunk 字段填充
- **WHEN** 提取 ColumnChunk 信息
- **THEN** 每个 `ColumnChunkInfo` 的 `Path`、`Type`、`Encoding`、`Compression`、`CompressedSize`、`UncompressedSize`、`NumValues`、`Offset` 均被正确填充

---

### Requirement: 读取页面头部（懒加载）

解析器 SHALL 提供 `ReadPages` 函数，接受文件句柄和 `ColumnChunkInfo`，从 `Offset` 起顺序读取页面头部，返回 `[]PageInfo`。此函数仅在 `pages` 命令中调用。

#### Scenario: 读取字典页和数据页
- **WHEN** 列块包含一个字典页和多个数据页
- **THEN** 返回的 `[]PageInfo` 首元素 `Type` 为 `DICTIONARY_PAGE`，其余元素 `Type` 为 `DATA_PAGE` 或 `DATA_PAGE_V2`

#### Scenario: inspect 命令不触发页面读取
- **WHEN** 执行 `pqx inspect` 命令
- **THEN** `ColumnChunkInfo.Pages` 为空切片，不读取任何页面头部

---

### Requirement: 编码与压缩名称映射

解析器 SHALL 提供 `EncodingName` 和 `CompressionName` 函数，将 Thrift 枚举整数值映射为人类可读的字符串（如 `8` → `"RLE_DICTIONARY"`，`1` → `"SNAPPY"`）。

#### Scenario: 已知枚举值
- **WHEN** 传入已知的编码或压缩枚举值
- **THEN** 返回对应的规范名称字符串

#### Scenario: 未知枚举值
- **WHEN** 传入未定义的枚举值
- **THEN** 返回 `"UNKNOWN(<value>)"` 格式的字符串

---

### Requirement: 检测字典回退（Dict Fallback）

解析器 SHALL 提供 `HasDictFallback` 函数，接受 `[]PageInfo`，当列块中存在字典页（`DICTIONARY_PAGE`）但后续**至少一个数据页**的编码不是 `RLE_DICTIONARY`（即回退为 `PLAIN` 或其他非字典编码）时，返回 `true`；否则返回 `false`。

#### Scenario: 无字典页
- **WHEN** `[]PageInfo` 中不存在 `Type == "DICTIONARY_PAGE"` 的页面
- **THEN** 返回 `false`

#### Scenario: 有字典页且所有数据页均为 RLE_DICTIONARY
- **WHEN** 列块含字典页，且所有数据页 `Encoding == "RLE_DICTIONARY"`
- **THEN** 返回 `false`（无回退）

#### Scenario: 有字典页但存在非字典编码数据页
- **WHEN** 列块含字典页，且至少一个数据页的 `Encoding` 为 `"PLAIN"` 或其他非 `RLE_DICTIONARY` 值
- **THEN** 返回 `true`（发生字典回退）
