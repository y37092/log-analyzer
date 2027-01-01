# Nginx Log Analyzer

## 1. 项目简介

一个基于 Go 开发的 Nginx 访问日志分析工具。

读取 Nginx 访问日志，统计 HTTP 状态码、热门访问路径和请求响应耗时，帮助运维人员了解接口访问情况和服务性能。

## 2. 项目需求

读取指定格式的 Nginx 访问日志，实现以下统计功能：

1. **状态码统计**：统计各 HTTP 状态码出现的次数。
2. **热门路径统计**：统计访问次数最多的前 N 个请求路径。
3. **响应耗时统计**：计算平均响应耗时和 P95 响应耗时。
4. **行数统计**：统计总行数和解析失败的坏行数。

约定：

- 统计路径时去掉 `?` 及其后面的查询参数。
- 例如 `/api/orders?page=2` 和 `/api/orders?page=3` 统一统计为 `/api/orders`。
- 日志解析失败时计入坏行数并跳过当前行，继续处理后续日志；最多输出前 5 条失败原因。
- P95 的定义：耗时从小到大排序后，取第 ⌈数量 × 95%⌉ 个值。
- 平均耗时和 P95 只统计解析成功的行，没有有效行时为 0。
- 按行读取日志，不一次性加载整个文件；单行最大 1 MB，超过时终止分析并报错。

## 3. 支持的日志格式

项目只支持自定义的 Nginx `timed` 日志格式，不支持默认的 `combined` 格式。

### 日志示例

```text
192.168.1.10 - - [28/Dec/2026:09:00:01 +0800] "GET /api/orders?page=2 HTTP/1.1" 200 1832 "-" "Mozilla/5.0 (X11; Linux x86_64)" 0.051
```

### Nginx 配置

```nginx
log_format timed '$remote_addr - $remote_user [$time_local] "$request" '
                 '$status $body_bytes_sent "$http_referer" "$http_user_agent" '
                 '$request_time';

access_log /var/log/nginx/access.log timed;
```

项目实际使用的字段：

| 字段 | 含义 |
|---|---|
| `$request` | 提取请求路径 |
| `$status` | HTTP 状态码 |
| `$request_time` | 请求处理耗时，单位秒 |

其他字段暂时不参与统计。

## 4. 模块划分

程序分为四个逻辑模块，由 `cmd/log-analyzer` 处理命令行参数并串联。

### 4.1 读取模块（`internal/analyzer`）

- 输入：日志文件路径。
- 输出：Statistics 统计对象，或者 error。
- 负责：打开文件、逐行读取、检查文件读取错误，并调用解析和统计模块；对解析失败的行计数，输出前 5 条的行号和原因后继续。
- 不负责：解析细节、统计细节和结果输出。

### 4.2 解析模块（`internal/logparser`）

- 输入：一行日志字符串。
- 输出：LogEntry 结构体，或者 error。
- 负责：提取请求路径、状态码和请求耗时。
- 不负责：文件读取、统计、打印和错误处理策略。

### 4.3 统计模块（`internal/stats`）

- 输入：解析成功的状态码、请求路径和耗时，以及坏行计数。
- 输出：总行数、坏行数、平均耗时、P95，以及排序后的状态码统计和热门路径。
- 负责：行数、状态码和路径计数，平均耗时和 P95 计算。为计算 P95，会在内存中保存每条有效日志的耗时。
- 不负责：读取文件、解析日志和打印结果。

### 4.4 输出模块（`internal/output`）

- 输入：Statistics 和热门路径数量 N。
- 输出：文本或 JSON 格式的统计结果。
- 负责：格式化和输出统计结果。
- 不负责：文件读取、日志解析和统计计算。

## 5. 项目结构

```text
log-analyzer/
├── cmd/
│   ├── genlog/
│   │   └── main.go
│   └── log-analyzer/
│       └── main.go
├── data/
├── internal/
│   ├── analyzer/
│   ├── logparser/
│   ├── output/
│   └── stats/
├── testdata/
│   ├── bad.log
│   └── sample.log
├── .gitignore
├── go.mod
└── README.md
```

目录说明：

- `cmd/genlog`：日志生成程序。
- `cmd/log-analyzer`：日志分析程序。
- `data`：存放生成的大规模日志文件，不提交到 Git。
- `internal`：日志分析相关的内部业务包，对应第 4 节的四个模块。
- `testdata`：存放手写的小规模测试日志，提交到 Git。`sample.log` 混有正常行和异常行，`bad.log` 全部是异常行。

## 6. 使用方法

```bash
go run ./cmd/log-analyzer -file <日志文件> [-top N] [-format table|json]
```

| 参数 | 含义 | 默认值 |
|---|---|---|
| `-file` | 日志文件路径 | 无，必填 |
| `-top` | 显示访问最多的前几个路径，必须是正整数 | `10` |
| `-format` | 输出格式，`table`（文本）或 `json` | `table` |

使用 `-h` 查看参数说明。

### 6.1 文本格式

```bash
go run ./cmd/log-analyzer -file testdata/sample.log -top 3
```

统计结果写入标准输出：

```text
总行数：13
坏行数：3
平均耗时：0.214 秒
P95 耗时：1.830 秒

状态码统计
200          6
301          1
304          1
404          1
500          1

访问最多的 3 个路径
1  /api/orders          4
2  /                    2
3  /login               2
```

解析失败的原因写入标准错误，最多输出前 5 条，全部坏行都计入坏行数：

```text
第 6 行：日志行不完整：预期6个双引号，实际有 1 个
第 8 行：请求行格式错误：必须包含方法、路径、协议三部分，实际有 1 部分
第 11 行：日志行不完整：缺少请求耗时
```

### 6.2 JSON 格式

```bash
go run ./cmd/log-analyzer -file testdata/sample.log -top 3 -format json
```

```json
{
  "total_lines": 13,
  "skipped_lines": 3,
  "mean_seconds": 0.21399999999999997,
  "p95_seconds": 1.83,
  "status_counts": [
    {
      "status": 200,
      "count": 6
    },
    {
      "status": 301,
      "count": 1
    },
    {
      "status": 304,
      "count": 1
    },
    {
      "status": 404,
      "count": 1
    },
    {
      "status": 500,
      "count": 1
    }
  ],
  "top_paths": [
    {
      "path": "/api/orders",
      "count": 4
    },
    {
      "path": "/",
      "count": 2
    },
    {
      "path": "/login",
      "count": 2
    }
  ]
}
```

| 字段 | 含义 |
|---|---|
| `total_lines` | 总行数，包括坏行 |
| `skipped_lines` | 坏行数 |
| `mean_seconds` | 平均耗时，单位秒，不做舍入 |
| `p95_seconds` | P95 耗时，单位秒 |
| `status_counts` | 各状态码的次数，没有数据时为 `[]` |
| `top_paths` | 热门路径及访问次数，没有数据时为 `[]` |

### 6.3 排序和退出码

- 状态码按从小到大排序；路径按访问次数从多到少排序，次数相同时按字典序排序。
- 参数错误或文件读取失败时退出码为 1，且不输出统计结果；仅有解析失败的行时退出码仍为 0。

### 6.4 运行单元测试

```bash
go test ./...
```

## 7. 生成测试数据

使用 `cmd/genlog` 生成模拟的访问日志，格式与第 3 节一致：

```bash
go run ./cmd/genlog <输出文件> <行数>
```

例如生成 100 万行日志（约 117 MB）：

```bash
go run ./cmd/genlog data/access.log 1000000
```

说明：

- 父目录不存在时自动创建，输出文件已存在时会被覆盖。
- 随机种子和起始时间固定，相同行数每次生成的内容一致。
- 状态码占比：200 占 90%，404 占 5%，301 占 3%，500 占 2%。
- 请求耗时：92% 为 0.005～0.100 秒，8% 为 0.500～3.000 秒的慢请求。
- `/api/orders` 和 `/api/search` 请求都带有查询参数，用于验证路径归并。

上述 100 万行日志的平均耗时约为 0.188 秒，P95 为 1.438 秒，可用于核对分析结果。

## 8. 性能基准

### 8.1 测试环境

- CPU：13th Gen Intel Core i5-13600KF，分到 8 个逻辑核（4 核 8 线程）。
- Go 版本：go1.27.5 linux/amd64。
- 系统：Ubuntu 24.04，在 Hyper-V 虚拟机的 WSL2 里运行。

### 8.2 测试数据

100 万行、约 117 MB 的日志，由 `genlog` 生成，命令见第 7 节。

### 8.3 测试方法

先编译再运行，不用 `go run`，避免把编译时间算进去：

```bash
go build -o bin/log-analyzer ./cmd/log-analyzer

for i in 1 2 3 4 5 6; do
  time ./bin/log-analyzer -file data/access.log > /dev/null
done
```

- 耗时看 `real`。第 1 次文件可能还没进内存缓存，不算；取后 5 次的中位数。
- 内存峰值看 `Maximum resident set size`，测 3 次取中位数：

```bash
/usr/bin/time -v ./bin/log-analyzer -file data/access.log 2>&1 >/dev/null | grep Maximum
```

### 8.4 测试结果

| 版本 | 耗时（中位数） | 内存峰值 |
|---|---|---|
| 单线程 | 0.450 秒 | 34 MB |

结论：时间主要花在逐行切分、解析和统计上，而不是读文件。依据是 `wc -l` 读完同一个文件只要约 0.010 秒，约占程序耗时的 2%。

## 9. 项目进度

### 已完成

- [x] 确定项目需求。
- [x] 确定支持的 Nginx 日志格式。
- [x] 确定日志解析和统计的基本设计。
- [x] 确定项目目录结构。
- [x] 实现日志生成程序。
- [x] 准备测试日志样本。
- [x] 实现日志读取和解析。
- [x] 实现状态码、热门路径和耗时统计。
- [x] 实现总行数和坏行数统计。
- [x] 实现文本格式输出。
- [x] 实现 JSON 格式输出。
- [x] 支持 `-file`、`-top`、`-format` 命令行参数。
- [x] 编写各模块和命令行参数的单元测试。
- [x] 记录单线程版本的耗时基准。

第 2 节列出的功能均已完成。
