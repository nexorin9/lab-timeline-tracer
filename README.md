# 检验时间线拼接工具 (Lab Timeline Tracer)

## 项目简介

检验采样时间线拼接工具 — 患者检验申请单扫码作为时序锚点，自动拼接采样→回送→审核时间线，构建 DAG 并标记时间矛盾（跳号/回退/超时），输出异常报告供 LIS 质控。

## 核心功能

- **扫码事件解析**：支持 CSV/JSON 格式的扫码事件，自动分类节点类型（采样、回送、签收、审核）
- **DAG 构建**：根据扫码事件序列构建有向无环图，按时间排序并建立父子关系
- **矛盾检测**：检测跳号（序列不连续）、回退（时间倒流）、超时（节点间隔超限）
- **SQLite 台账**：持久化存储检验单、时间线节点、异常记录
- **CLI/API 双入口**：命令行查询和 HTTP API 服务

## 技术栈

- **Golang** + SQLite + CLI/API

## 目录结构

```
lab-timeline-tracer/
├── cmd/
│   ├── cli/          # CLI 入口
│   └── server/       # API 服务器
├── internal/
│   ├── parser/       # 扫码事件解析器
│   ├── dag/          # DAG 构建引擎
│   ├── engine/       # 矛盾检测引擎
│   ├── store/        # SQLite 存储层
│   ├── api/          # HTTP API
│   ├── config/       # 配置加载
│   ├── logger/       # 日志
│   ├── exporter/     # 数据导出
│   ├── pipeline/    # 数据流水线
│   ├── errors/       # 错误定义
│   └── logger/       # 日志模块
├── data/             # 模拟数据
├── architecture.md   # 系统架构文档
├── query_examples.md # 查询示例
└── README.md
```

## 安装步骤

### 前置条件

- Go 1.21+
- SQLite3

### 初始化项目

```bash
# 克隆或进入项目目录
cd lab-timeline-tracer

# 下载依赖
go mod tidy

# 构建 CLI 工具
go build -o cli cmd/cli/main.go

# 构建 API 服务器
go build -o server cmd/server/main.go
```

### 数据库初始化

```bash
# 导入示例数据（自动创建数据库）
./cli import \
    --db lab-tracer.db \
    --specimens data/demo_specimens.csv \
    --events data/demo_scan_events.csv
```

## 使用说明

### CLI 命令

```bash
# 查询所有异常
./cli query-anomalies --db lab-tracer.db

# 按类型查询异常
./cli query-anomalies --db lab-tracer.db --type timeout
./cli query-anomalies --db lab-tracer.db --type time_backtrack
./cli query-anomalies --db lab-tracer.db --type skip_number

# 按标本ID查询异常
./cli query-anomalies --db lab-tracer.db --specimen DEMO003

# 查询时间线
./cli query-timeline --db lab-tracer.db --specimen DEMO003

# 查看所有标本
./cli list-specimens --db lab-tracer.db

# 查看统计信息
./cli stats --db lab-tracer.db

# 生成科室报告
./cli stats-report --db lab-tracer.db --output report.json

# 导出数据
./cli export-data --db lab-tracer.db --type anomalies --output anomalies.csv
./cli export-data --db lab-tracer.db --type timeline --output timeline.json

# 交互式模式
./cli interactive --db lab-tracer.db
```

### API 接口

启动服务：

```bash
./server --port 8080 --db lab-tracer.db
```

#### 健康检查

```bash
# 基础健康检查
curl http://localhost:8080/health

# 详细健康信息
curl http://localhost:8080/health/detailed

# 获取指标
curl http://localhost:8080/metrics
```

#### 查询接口

```bash
# 查询所有异常（分页）
curl "http://localhost:8080/api/anomalies?page=1&page_size=20"

# 查询指定异常
curl http://localhost:8080/api/anomalies/1

# 查询指定标本的时间线
curl http://localhost:8080/api/timeline/DEMO003

# 查询所有标本
curl http://localhost:8080/api/specimens

# 科室异常统计
curl http://localhost:8080/api/stats/department

# 统计报告
curl http://localhost:8080/api/stats/report

# 甘特图数据
curl http://localhost:8080/api/gantt/DEMO003
```

#### 数据导出

```bash
# 导出异常清单（CSV）
curl "http://localhost:8080/export/anomalies?format=csv" -o anomalies.csv

# 导出异常清单（JSON）
curl "http://localhost:8080/export/anomalies?format=json" -o anomalies.json

# 导出时间线
curl "http://localhost:8080/export/timeline?specimen_id=DEMO003" -o timeline.json

# 导出统计报告
curl http://localhost:8080/export/stats -o stats.json
```

## 示例输出

### 正常场景 (DEMO001)

```json
{
  "specimen_id": "DEMO001",
  "timeline": [
    {"node_type": "sampling", "timestamp": "2026-05-07T08:00:00Z", "status": "normal"},
    {"node_type": "transit", "timestamp": "2026-05-07T08:30:00Z", "status": "normal"},
    {"node_type": "receive", "timestamp": "2026-05-07T08:45:00Z", "status": "normal"},
    {"node_type": "inspect", "timestamp": "2026-05-07T09:30:00Z", "status": "normal"},
    {"node_type": "authorize", "timestamp": "2026-05-07T10:00:00Z", "status": "normal"}
  ],
  "anomalies": []
}
```

### 异常场景 (DEMO003 - 跳号)

```json
{
  "specimen_id": "DEMO003",
  "timeline": [
    {"node_type": "sampling", "timestamp": "2026-05-07T08:00:00Z", "status": "normal"},
    {"node_type": "transit", "timestamp": "2026-05-07T08:30:00Z", "status": "skipped", "note": "transit node missing in sequence"},
    {"node_type": "receive", "timestamp": "2026-05-07T08:35:00Z", "status": "normal"},
    {"node_type": "inspect", "timestamp": "2026-05-07T09:30:00Z", "status": "normal"},
    {"node_type": "authorize", "timestamp": "2026-05-07T10:00:00Z", "status": "normal"}
  ],
  "anomalies": [
    {
      "type": "skip_number",
      "description": "transit node was skipped in sequence",
      "detected_at": "2026-05-07T10:05:00Z"
    }
  ]
}
```

### 异常场景 (DEMO004 - 时间回退)

```json
{
  "specimen_id": "DEMO004",
  "timeline": [
    {"node_type": "sampling", "timestamp": "2026-05-07T08:00:00Z", "status": "normal"},
    {"node_type": "transit", "timestamp": "2026-05-07T10:15:00Z", "status": "normal"},
    {"node_type": "receive", "timestamp": "2026-05-07T09:55:00Z", "status": "anomaly", "note": "time earlier than transit"},
    {"node_type": "inspect", "timestamp": "2026-05-07T11:00:00Z", "status": "normal"},
    {"node_type": "authorize", "timestamp": "2026-05-07T11:30:00Z", "status": "normal"}
  ],
  "anomalies": [
    {
      "type": "time_backtrack",
      "description": "receive time (09:55) earlier than transit time (10:15)",
      "detected_at": "2026-05-07T11:35:00Z"
    }
  ]
}
```

## 异常类型说明

| 类型 | 说明 | 检测逻辑 |
|------|------|----------|
| `timeout` | 节点间隔超过阈值 | transit→receive 超过 2 小时（默认） |
| `time_backtrack` | 时间倒流 | 子节点时间早于父节点时间 |
| `skip_number` | 序列不连续 | 节点 ID 序列存在跳跃 |

## 配置文件

配置文件 `config.yaml`：

```yaml
database:
  path: "lab-tracer.db"

api:
  port: 8080

detection_rules:
  timeout_threshold_hours: 2
```

或使用环境变量（参见 `.env.example`）。

## 演示数据

| 标本ID | 场景 | 异常类型 |
|--------|------|----------|
| DEMO001 | 正常流程 | 无 |
| DEMO002 | 正常流程 | 无 |
| DEMO003 | transit 被跳过 | skip_number |
| DEMO004 | receive 早于 transit | time_backtrack |
| DEMO005 | transit→receive 超时 | timeout |
| DEMO006 | 正常流程 | 无 |
| DEMO007 | transit 跳号 + 回退 | skip_number + time_backtrack |
| DEMO008 | 正常流程 | 无 |
| DEMO009 | 超长超时 (>4小时) | timeout |
| DEMO010 | 正常流程 | 无 |

运行演示脚本：

```bash
bash run_demo.sh
```

## 使用场景

- **LIS 质控人员**：监控检验时间线异常，发现采样-回送-审核流程中的问题
- **信息科**：排查接口数据问题，定位扫码设备或接口故障
- **科室管理者**：查看科室异常统计，评估流程效率

## 相关文档

- [architecture.md](architecture.md) - 系统架构文档
- [query_examples.md](query_examples.md) - 详细查询示例

---

## 支持作者

如果您觉得这个项目对您有帮助，欢迎打赏支持！
Wechat:gdgdmp
![Buy Me a Coffee](buymeacoffee.png)

**Buy me a coffee (crypto)**

| 币种 | 地址 |
|------|------|
| BTC | `bc1qc0f5tv577z7yt59tw8sqaq3tey98xehy32frzd` |
| ETH / USDT | `0x3b7b6c47491e4778157f0756102f134d05070704` |
| SOL | `6Xuk373zc6x6XWcAAuqvbWW92zabJdCmN3CSwpsVM6sd` |