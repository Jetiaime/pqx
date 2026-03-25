## Context

Apache Parquet 是大数据生态中最广泛使用的列式存储格式，但其物理结构对工程师几乎是黑盒——现有工具（parquet-tools、parquet-cli）止步于模式和行数展示，无法暴露页级编码、字节偏移量、字典回退状态，以及 Dremel 嵌套模型中的 R/D 层级。

pqx MVP 以纯 Go 实现，采用四层架构：CLI 层（cobra）→ lib 层（internal/parquet）→ render 层（internal/render），lib 层是核心重力中心，CLI 和 render 均为其薄消费者。

## Goals / Non-Goals

**Goals:**
- 从文件尾部单次读取即可完成元数据解析（标准 Parquet 读协议）
- 暴露页级编码、压缩比、字节偏移量等底层细节
- 以 Go 结构体作为 API 边界，使 CLI、TUI、测试均可直接访问字段
- 渲染层为无状态纯函数，易于单元测试（golden file）
- 支持 `--json` 输出以接入脚本和 CI 流水线

**Non-Goals:**
- 读取或展示行数据（实际值）
- 写入或修改 Parquet 文件
- 支持 ORC、Avro、Arrow IPC 等其他格式（延至 Phase 3+）
- Phase 2 TUI（bubbletea）：本次 MVP 不实现，仅保留目录占位

## Decisions

### 决策 1：以 parquet-go 作为底层解析后端

**选择**：`github.com/parquet-go/parquet-go`
**理由**：Go 生态中最成熟的 Parquet 库，可访问 Footer 元数据、页面头部、列块信息，且不会将底层细节抽象掉。
**备选**：`github.com/xitongsys/parquet-go`——API 更高层，无法访问 Thrift 解码细节；自行实现 Thrift 解码——工作量过大，收益不足。

### 决策 2：lib 层使用 Go 结构体而非接口作为 API

**选择**：`ParquetFileInfo`、`RowGroupInfo`、`ColumnChunkInfo` 等为具体结构体，消费者直接读取字段。
**理由**：CLI 工具无需多态性，接口增加间接层且让 JSON 序列化变复杂；结构体 + json 标签天然支持 `--json` 输出。

### 决策 3：渲染层不导入 internal/parquet

**选择**：render 函数接受具体结构体类型，但 render 包不 import internal/parquet。
**理由**：避免循环依赖风险，保持渲染逻辑可独立测试；CLI 层同时 import 两者并传递结构体即可（同二进制内无问题）。

### 决策 4：Pages 懒加载

**选择**：`inspect`、`schema`、`meta`、`stats` 命令不读取页面头部；仅 `pages` 命令调用 `ReadPages`。
**理由**：读取大文件所有列的页面头部代价高昂（可能数千次 seek），而大多数命令不需要此信息。

### 决策 5：枚举值存为字符串而非整数

**选择**：编码类型、压缩编解码器、物理类型均以字符串形式存入结构体（如 `"SNAPPY"`、`"RLE_DICTIONARY"`）。
**理由**：简化渲染和 JSON 输出，调试时直接可读；运行时开销可忽略（CLI 工具场景）。

### 决策 6：退出码语义

| 退出码 | 含义 |
|--------|------|
| 0 | 成功 |
| 1 | 文件不存在或不可读 |
| 2 | 非法 Parquet 文件（魔数校验失败） |
| 3 | 解析错误（Footer 损坏、Thrift 解码失败） |
| 4 | 参数错误（缺少必填标志） |

## Risks / Trade-offs

- **parquet-go API 稳定性** → 锁定具体版本，通过 go.sum 固定，监控 major 版本变更
- **Thrift Compact Protocol 细节** → 依赖 parquet-go 内部解码而非自行实现，减少风险；边界情况（加密文件、列索引）优雅报错而非崩溃
- **颜色检测在 CI 环境的兼容性** → 遵循 `NO_COLOR` 标准，额外检测 `stdout` 是否为 TTY，确保管道输出始终无颜色
- **`pages` 命令在大文件上的性能** → 由于是顺序读取页面头部，性能瓶颈取决于 seek 延迟；建议文档中说明对超大文件（>10GB）需一定等待时间
