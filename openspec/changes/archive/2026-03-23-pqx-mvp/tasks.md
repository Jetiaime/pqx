## 1. 项目骨架

- [x] 1.1 执行 `go mod init github.com/<user>/pqx`，创建 Go 模块
- [x] 1.2 创建完整目录结构：`cmd/pqx/`、`internal/cli/`、`internal/parquet/`、`internal/render/`、`internal/tui/`、`testdata/`
- [x] 1.3 实现 `cmd/pqx/main.go`，引入 cobra root command
- [x] 1.4 实现 `internal/cli/root.go`：根命令、全局标志（`--json`、`--no-color`、`--rg`、`--col`）、版本标志
- [x] 1.5 添加 `inspect` 子命令存根（打印"未实现"）
- [x] 1.6 编写 `Makefile`：`build`、`test`、`lint`、`generate`、`install`、`release` 目标
- [x] 1.7 添加 GitHub Actions CI：`go test ./...` 和 `golangci-lint run`

## 2. 核心解析库（parquet-parser）

- [x] 2.1 实现 `internal/parquet/types.go`：所有结构体定义（`ParquetFileInfo`、`RowGroupInfo`、`ColumnChunkInfo`、`PageInfo`、`SchemaNode`、`ColumnStats`、`KeyValue`）
- [x] 2.2 实现 `internal/parquet/file.go`：`Open` 函数，校验头尾 PAR1 魔数
- [x] 2.3 实现 `internal/parquet/footer.go`：读取 Footer 长度，解码 Thrift `FileMetaData`
- [x] 2.4 实现 `internal/parquet/rowgroup.go`：提取 `RowGroupInfo` 和 `ColumnChunkInfo`
- [x] 2.5 实现 `internal/parquet/schema.go`：扁平模式元素列表 → `SchemaNode` 树，计算 `MaxRepLevel`/`MaxDefLevel`
- [x] 2.6 实现 `internal/parquet/encoding.go`：`EncodingName`、`CompressionName` 映射函数
- [x] 2.7 实现 `internal/parquet/page.go`：`ReadPages` 函数，顺序读取列块页面头部
- [x] 2.8 为上述所有解析函数编写单元测试（使用 `testdata/` 夹具文件）

## 3. 测试夹具

- [x] 3.1 实现 `testdata/generate.go`（`go:generate` 脚本），生成 `simple.parquet`（扁平模式）
- [x] 3.2 生成 `testdata/nested.parquet`（嵌套 group、LIST、MAP）
- [x] 3.3 生成 `testdata/compressed.parquet`（Snappy + ZSTD 混合列）

## 4. 渲染层（output-rendering）

- [x] 4.1 实现 `internal/render/color.go`：ANSI 颜色辅助函数，TTY 检测，`--no-color` 和 `NO_COLOR` 环境变量支持
- [x] 4.2 实现 `internal/render/tree.go`：`Tree` 函数，Unicode 框线字符，数字逗号格式化，文件大小人类可读格式化
- [x] 4.3 实现 `internal/render/table.go`：`Table` 函数，右对齐数字列，左对齐文本列，无外框
- [x] 4.4 实现 `internal/render/json.go`：`JSON` 函数，2 空格缩进的 `MarshalIndent`
- [x] 4.5 为各渲染函数编写 golden file 测试（`go test -update` 可重新生成）

## 5. CLI 命令接线（5 条命令）

- [x] 5.1 接线 `inspect` 命令：调用 `parquet.Open` → `render.Tree` / `render.JSON`，支持 `--rg` 过滤
- [x] 5.2 接线 `schema` 命令：渲染 `SchemaNode` 树，附 R/D 列头，支持 `--json`
- [x] 5.3 接线 `meta` 命令：渲染 `[]KeyValue`，支持 `--json`
- [x] 5.4 接线 `pages` 命令：校验 `--rg` 和 `--col` 必填，调用 `ReadPages`，渲染 `render.Table`，追加摘要行
- [x] 5.5 接线 `stats` 命令：渲染列统计表格，支持 `--col` 单列过滤，支持 `--json`
- [x] 5.6 为所有命令编写集成测试（程序化调用 cobra，捕获 stdout，断言输出格式）

## 6. 完善与发布

- [x] 6.1 编写 README：使用示例、安装方式（go install、二进制下载）
- [x] 6.2 通过构建时注入实现 `--version` 标志（`-ldflags "-X main.version=$(VERSION)"`）
- [x] 6.3 添加 GoReleaser 配置，支持 Linux/macOS/Windows（amd64、arm64）交叉编译
- [x] 6.4 优化错误信息：人性化提示（如「这是一个合法的 Parquet 文件吗？」）
- [x] 6.5 处理边界情况：空文件、0 个 RowGroup 的文件、加密 Parquet 文件（优雅报错）
