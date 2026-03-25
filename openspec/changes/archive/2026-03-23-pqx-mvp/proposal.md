## Why

现有的 Parquet 工具（parquet-tools、parquet-cli 等）只提供模式浏览和数据内容查看，无法暴露文件的物理结构细节——页级编码类型、字节偏移量、字典页统计信息，以及 Dremel 嵌套模型中的 R/D 层级。数据工程师和平台工程师在调试存储问题、优化编码策略时缺乏有效的底层工具。

## What Changes

- 新增 `pqx` CLI 工具，提供 5 条子命令：`inspect`、`schema`、`meta`、`pages`、`stats`
- 新增核心 Parquet 解析库（`internal/parquet`），支持从文件尾部读取 Thrift 编码的 Footer、构建 Dremel 模式树、提取 RowGroup/ColumnChunk/Page 元数据
- 新增渲染层（`internal/render`），支持树状视图、对齐表格、JSON 三种输出格式及 ANSI 颜色控制
- 全局标志：`--json`、`--no-color`、`--rg`、`--col`
- 退出码语义：0 成功、1 文件不可读、2 非法 Parquet 文件、3 解析错误、4 参数错误

## Capabilities

### New Capabilities

- `parquet-parser`：核心解析库——打开文件、校验 PAR1 魔数、解码 Thrift Footer、构建模式树（含 R/D 层级）、提取 RowGroup/ColumnChunk/Page 信息、编码与压缩名称映射
- `inspect-command`：`pqx inspect` 命令——显示文件骨架：魔数、版本、创建者、行数、RowGroup 布局及各列摘要
- `schema-command`：`pqx schema` 命令——以 Dremel 树形式展示模式，含最大重复层级（R）和最大定义层级（D）
- `meta-command`：`pqx meta` 命令——显示 Footer 中的键值对元数据
- `pages-command`：`pqx pages` 命令——显示指定列块（RowGroup + 列名）的所有页面详情：偏移量、类型、编码、压缩前后大小
- `stats-command`：`pqx stats` 命令——显示所有列块的统计信息：最小值、最大值、空值数、去重数、布隆过滤器标志
- `output-rendering`：渲染层——树状视图（Unicode 框线字符）、对齐表格、JSON（`encoding/json`）、ANSI 颜色（支持 `--no-color`、`NO_COLOR` 环境变量、非 TTY 自动禁用）

### Modified Capabilities

（无）

## Impact

- 新建 Go 项目：`github.com/<user>/pqx`
- 外部依赖：`github.com/parquet-go/parquet-go`（解析）、`github.com/spf13/cobra`（CLI）
- 测试夹具：`testdata/` 目录下的 `simple.parquet`、`nested.parquet`、`compressed.parquet`
- 构建：Go 1.22+，`golangci-lint`，GoReleaser 跨平台发布（Linux/macOS/Windows）
