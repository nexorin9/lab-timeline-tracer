# 系统架构

## 整体架构

Lab Timeline Tracer 采用模块化分层架构，主要分为以下层次：

```
┌─────────────────────────────────────────────────────────────┐
│                      CLI / API 入口层                        │
│                  (cmd/cli, cmd/server)                       │
├─────────────────────────────────────────────────────────────┤
│                      API 服务层                              │
│               (internal/api: HTTP + 健康检查)                 │
├─────────────────────────────────────────────────────────────┤
│                      业务逻辑层                              │
│  ┌─────────────┬─────────────┬─────────────┬─────────────┐ │
│  │  parser/    │    dag/     │   engine/   │  exporter/  │ │
│  │  扫码解析    │  DAG构建    │  矛盾检测    │   数据导出   │ │
│  └─────────────┴─────────────┴─────────────┴─────────────┘ │
│  ┌─────────────┬─────────────┬─────────────┬─────────────┐ │
│  │  pipeline/  │   config/   │   logger/   │   errors/   │ │
│  │  数据流水线  │    配置     │    日志     │    错误定义   │ │
│  └─────────────┴─────────────┴─────────────┴─────────────┘ │
├─────────────────────────────────────────────────────────────┤
│                      数据存储层                              │
│                  (internal/store: SQLite)                    │
└─────────────────────────────────────────────────────────────┘
```

## 模块说明

### cmd/cli（命令行入口）
- 主入口：`main.go`
- 交互模式：`interactive.go`
- 支持命令：import, query-anomalies, query-timeline, list-specimens, stats, stats-report, export-data, interactive

### cmd/server（API 服务入口）
- HTTP 服务器，基于 `net/http`
- 路由注册在 `internal/api/server.go`

### internal/parser（扫码事件解析器）
- 解析 CSV/JSON 格式扫码事件
- 事件分类：Sampling, Transit, Receive, Inspect, Authorize

### internal/dag（DAG 构建引擎）
- `node.go`：节点模型定义
- `builder.go`：有向无环图构建，支持拓扑排序、环检测、路径查找

### internal/engine（矛盾检测引擎）
- `detector.go`：检测跳号、时间回退、超时
- `alerter.go`：告警生成与持久化

### internal/store（SQLite 存储层）
- `db.go`：数据库连接与初始化
- `migrate.go`：Schema 迁移
- `repository.go`：数据访问对象
- `stats.go`：统计报表

### internal/api（HTTP API）
- `server.go`：路由与处理函数
- `gantt.go`：甘特图数据生成
- `health.go`：健康检查与监控

### internal/pipeline（数据流水线）
- 整合 parser → dag → engine → store 的完整处理流程

### internal/config（配置管理）
- 支持 YAML 配置文件和环境变量
- 规则阈值可配置（超时阈值默认 2 小时）

### internal/logger（日志）
- 结构化日志，基于 `slog`

### internal/exporter（数据导出）
- 支持 CSV、JSON、Excel 格式导出

## 数据流

```
CSV/JSON 输入
    ↓
Parser（解析扫码事件）
    ↓
DAG Builder（构建时间线 DAG）
    ↓
Detector（矛盾检测）
    ↓
Store（持久化）+ Alerter（告警）
    ↓
输出（CLI 报表 / API 响应 / 导出文件）
```

## 数据库 Schema

### scan_events（扫码事件表）
| 字段 | 类型 | 说明 |
|------|------|------|
| id | INTEGER | 主键 |
| specimen_id | TEXT | 标本编号 |
| event_type | TEXT | 事件类型 |
| timestamp | DATETIME | 事件时间 |
| operator | TEXT | 操作员 |
| location | TEXT | 地点 |

### timeline_nodes（时间线节点表）
| 字段 | 类型 | 说明 |
|------|------|------|
| id | INTEGER | 主键 |
| specimen_id | TEXT | 标本编号 |
| node_type | TEXT | 节点类型 |
| timestamp | DATETIME | 节点时间 |
| parent_node_id | INTEGER | 父节点 ID |
| data_json | TEXT | 附加数据 |

### anomalies（异常记录表）
| 字段 | 类型 | 说明 |
|------|------|------|
| id | INTEGER | 主键 |
| specimen_id | TEXT | 标本编号 |
| anomaly_type | TEXT | 异常类型 |
| node_id | INTEGER | 相关节点 |
| description | TEXT | 描述 |
| detected_at | DATETIME | 检测时间 |

### departments（科室表）
| 字段 | 类型 | 说明 |
|------|------|------|
| id | INTEGER | 主键 |
| name | TEXT | 科室名称 |
| contact | TEXT | 联系方式 |

## 异常检测规则

| 异常类型 | 检测逻辑 | 阈值 |
|----------|----------|------|
| skip_number | 节点 ID 序列不连续 | 无 |
| time_backtrack | 子节点时间 < 父节点时间 | 无 |
| timeout | 节点间隔时长 | 默认 2 小时 |

## 部署架构

- **CLI 模式**：适用于一次性分析任务和脚本集成
- **API 模式**：适用于实时查询和系统集成
- **数据存储**：SQLite 单文件，适合中小规模数据（< 100 万记录）