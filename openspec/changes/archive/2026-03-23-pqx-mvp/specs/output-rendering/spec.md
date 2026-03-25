## ADDED Requirements

### Requirement: 树状视图渲染

渲染层 SHALL 提供 `Tree` 函数，接受 `ParquetFileInfo` 并使用 Unicode 框线字符（`├──`、`└──`、`│   `）生成层级树状文本，键名与值分色显示。

#### Scenario: 基本树状输出
- **WHEN** 调用 `render.Tree(info)`
- **THEN** 返回以 `├──` / `└──` 缩进的多行字符串，文件级字段在顶层，RowGroup 及列摘要在子层

#### Scenario: 数字格式化
- **WHEN** 数字值 >= 1000
- **THEN** 使用逗号分隔符（如 `1,000,000`）

#### Scenario: 文件大小格式化
- **WHEN** 渲染文件大小或列大小
- **THEN** < 1024 字节显示 `N bytes`，< 1 MB 显示 `N.N KB`，否则显示 `N.N MB`

---

### Requirement: 对齐表格渲染

渲染层 SHALL 提供 `Table` 函数，用于 `pages` 和 `stats` 命令，数值列右对齐，文本列左对齐，无外框，列宽一致。

#### Scenario: 列宽对齐
- **WHEN** 调用 `render.Table(rows, headers)`
- **THEN** 同一列所有单元格宽度一致，标题行与数据行对齐

#### Scenario: 标题行样式
- **WHEN** 颜色启用时渲染表格标题行
- **THEN** 标题行使用暗灰色（ANSI 90）

---

### Requirement: JSON 渲染

渲染层 SHALL 提供 `JSON` 函数，使用 `encoding/json.MarshalIndent` 将任意带 `json` 标签的结构体序列化为缩进 JSON（2 空格缩进）。

#### Scenario: 缩进格式
- **WHEN** 调用 `render.JSON(info)`
- **THEN** 返回人类可读的缩进 JSON 字节切片，`omitempty` 字段在零值时被省略

---

### Requirement: ANSI 颜色控制

渲染层 SHALL 自动检测是否应禁用颜色，并在以下任一条件成立时禁用颜色输出：`--no-color` 标志已设置、`NO_COLOR` 环境变量存在、stdout 不是 TTY（管道或重定向）。

#### Scenario: 管道时自动禁色
- **WHEN** stdout 被重定向到文件或管道
- **THEN** 输出不含任何 ANSI 转义序列

#### Scenario: NO_COLOR 环境变量
- **WHEN** 设置 `NO_COLOR=1` 环境变量
- **THEN** 输出不含任何 ANSI 转义序列

#### Scenario: 颜色方案
- **WHEN** 颜色启用时渲染输出
- **THEN** 以下颜色规则全部生效：
  - 键/字段名：青色（ANSI 36）
  - 数字值：黄色（ANSI 33）
  - 物理类型：蓝色（ANSI 34）
  - 逻辑类型：洋红（ANSI 35）
  - RowGroup 容器 / group 节点名：黄色（ANSI 33）
  - 页面类型（DATA_PAGE / DATA_PAGE_V2）：绿色（ANSI 32）
  - 字典页（DICTIONARY_PAGE）：洋红（ANSI 35）
  - 结构线条（`├──`、`│`）：暗灰（ANSI 90）
  - 表格标题行：暗灰（ANSI 90）
