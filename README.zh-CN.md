# pqx

[![CI](https://github.com/Jetiaime/pqx/actions/workflows/ci.yml/badge.svg)](https://github.com/Jetiaime/pqx/actions/workflows/ci.yml)
[![Go 版本](https://img.shields.io/github/go-mod/go-version/Jetiaime/pqx)](https://github.com/Jetiaime/pqx)
[![许可证: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![发布版本](https://img.shields.io/github/v/release/Jetiaime/pqx)](https://github.com/Jetiaime/pqx/releases/latest)

强大的 Apache Parquet 文件结构检查 CLI 工具。pqx 揭示 Parquet 文件在各个层面的物理布局——从文件级元数据到单个页面编码和字节偏移。

## 为什么选择 pqx？

大多数 Parquet 工具关注的是 **数据内容** — schema 浏览、行过滤、CSV 导出。pqx 与众不同：它是一个**结构显微镜**，揭示其他工具隐藏的内容：

- 页面级编码详情、字典页统计、每列压缩比
- 带 R/D 级别的 Dremel schema 树，用于理解嵌套数据
- 每个组件的字节偏移和大小
- 整个文件层次的树形视图

## 功能特性

| 特性 | 描述 |
|------|------|
| **文件元数据** | 魔数、版本、创建者、行数、footer 大小 |
| **行组** | 布局及每列摘要 |
| **Schema 树** | 带 R/D 级别的 Dremel 结构 |
| **页面详情** | 偏移、编码、压缩、大小 |
| **列统计** | 最小值/最大值、空值计数、去重计数、Bloom 过滤器 |
| **JSON 输出** | 机器可读，用于脚本和 CI 流水线 |
| **彩色输出** | ANSI 颜色，支持 `NO_COLOR` 环境变量 |

## 安装

### 通过 Go 安装（最新版本）

```bash
go install github.com/Jetiaime/pqx/cmd/pqx@latest
```

### 通过 Homebrew 安装

```bash
brew install pqx
```

### 下载预编译二进制文件

访问 [发布页面](https://github.com/Jetiaime/pqx/releases) 获取：
- Linux (amd64, arm64)
- macOS (amd64, arm64)
- Windows (amd64)

## 快速开始

```bash
# 检查 Parquet 文件
pqx inspect data.parquet

# 查看 schema 树
pqx schema data.parquet

# 获取列统计信息
pqx stats data.parquet

# 页面级详情（需要指定行组和列）
pqx pages --rg 0 --col id data.parquet

# JSON 输出用于脚本处理
pqx inspect --json data.parquet | jq '.row_groups'
```

## 命令

| 命令 | 描述 |
|------|------|
| `inspect` | 文件概览：魔数、行数、行组、列 |
| `schema` | 带 R/D 级别的 Dremel schema 树 |
| `meta` | Footer 键值元数据 |
| `pages` | 页面级详情（需要 `--rg` 和 `--col`） |
| `stats` | 列统计信息：最小值、最大值、空值计数、去重计数 |

## 全局参数

| 参数 | 描述 |
|------|------|
| `--json` | 以 JSON 格式输出 |
| `--no-color` | 禁用彩色输出 |
| `--rg N` | 按行组索引筛选 |
| `--col name` | 按列名筛选（嵌套字段使用点分隔，如 `user.name`） |

## 退出码

| 代码 | 含义 |
|------|------|
| 0 | 成功 |
| 1 | 文件未找到或无法读取 |
| 2 | 无效的 Parquet 文件 |
| 3 | 解析错误 |
| 4 | 参数错误 |

## 架构

```
┌─────────────────────────────────────┐
│           CLI 层                   │
│  inspect │ schema │ meta │ pages   │
└──────────┬──────────────────────────┘
           │
           ▼
┌─────────────────────────────────────┐
│       internal/parquet (核心库)    │
│  file │ schema │ rowgroup │ page   │
└──────────┬──────────────────────────┘
           │
           ▼
┌─────────────────────────────────────┐
│       internal/render (渲染层)      │
│  tree │ table │ json │ color       │
└─────────────────────────────────────┘
```

## 相关项目

- [parquet-go](https://github.com/parquet-go/parquet-go) — 纯 Go 实现的 Parquet 库
- [Apache Parquet 格式规范](https://parquet.apache.org/docs/file-format/) — 官方规范
- [Dremel 论文](https://research.google/pubs/pub36632/) — 原始嵌套列式存储论文

## 许可证

MIT 许可证 — 详见 [LICENSE](LICENSE)。

## 贡献

欢迎贡献代码！提交 PR 前请先阅读我们的 [贡献指南](CONTRIBUTING.md)。

---

<p align="center">让 Parquet 文件结构更透明</p>