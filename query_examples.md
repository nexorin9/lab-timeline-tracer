# 常用查询示例

本文档列出 Lab Timeline Tracer 的常用查询命令示例。

## CLI 命令

### 1. 数据导入

```bash
# 导入标本和扫码事件
go run cmd/cli/main.go import \
    --db lab-tracer.db \
    --specimens data/sample_specimens.csv \
    --events data/sample_scan_events.csv
```

### 2. 查询异常

```bash
# 查询所有异常
go run cmd/cli/main.go query-anomalies --db lab-tracer.db

# 按类型查询异常
go run cmd/cli/main.go query-anomalies --db lab-tracer.db --type timeout
go run cmd/cli/main.go query-anomalies --db lab-tracer.db --type time_backtrack
go run cmd/cli/main.go query-anomalies --db lab-tracer.db --type skip_number

# 按标本ID查询
go run cmd/cli/main.go query-anomalies --db lab-tracer.db --specimen DEMO003

# 按时间范围查询
go run cmd/cli/main.go query-anomalies --db lab-tracer.db --start 2026-05-07T00:00:00Z --end 2026-05-07T23:59:59Z
```

### 3. 查询时间线

```bash
# 查询指定标本的时间线
go run cmd/cli/main.go query-timeline --db lab-tracer.db --specimen DEMO003

# 查询所有标本ID
go run cmd/cli/main.go list-specimens --db lab-tracer.db
```

### 4. 统计信息

```bash
# 查看异常统计
go run cmd/cli/main.go stats --db lab-tracer.db

# 生成科室级异常报告
go run cmd/cli/main.go stats-report --db lab-tracer.db --include-recent
go run cmd/cli/main.go stats-report --db lab-tracer.db --output report.json
```

### 5. 数据导出

```bash
# 导出异常清单为 CSV
go run cmd/cli/main.go export-data --db lab-tracer.db --type anomalies --output anomalies.csv

# 导出异常清单为 JSON
go run cmd/cli/main.go export-data --db lab-tracer.db --type anomalies --output anomalies.json

# 导出时间线数据
go run cmd/cli/main.go export-data --db lab-tracer.db --type timeline --output timeline.json

# 导出统计报告
go run cmd/cli/main.go export-data --db lab-tracer.db --type stats --output stats.json
```

### 6. 交互式模式

```bash
# 启动交互式查询模式
go run cmd/cli/main.go interactive --db lab-tracer.db
```

### 7. 演示脚本

```bash
# 运行演示脚本 (在项目目录下执行)
bash run_demo.sh
```

## API 接口

### 健康检查

```bash
# 基础健康检查
curl http://localhost:8080/health

# 详细健康信息
curl http://localhost:8080/health/detailed

# 获取指标
curl http://localhost:8080/metrics
```

### 查询接口

```bash
# 查询所有异常
curl http://localhost:8080/api/anomalies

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

### 数据导出

```bash
# 导出异常
curl http://localhost:8080/export/anomalies?format=csv -o anomalies.csv

# 导出时间线
curl http://localhost:8080/export/timeline -o timeline.json

# 导出统计
curl http://localhost:8080/export/stats -o stats.json
```

## 异常类型说明

| 类型 | 说明 | 示例 |
|------|------|------|
| `timeout` | 节点间隔超过阈值（默认 2 小时） | 标本在标本间滞留超过 2 小时 |
| `time_backtrack` | 时间倒流（子节点时间早于父节点） | receive 时间早于 transit |
| `skip_number` | 序列不连续（跳号） | transit 被跳过 |

## 场景示例

### 场景 1: 检测超时异常

```bash
# DEMO005 transit 到 receive 超过 2 小时
go run cmd/cli/main.go query-timeline --db demo-lab-tracer.db --specimen DEMO005
# 预期: transit 2026-05-07T10:20:00Z, receive 2026-05-07T12:45:00Z (超过2小时)
```

### 场景 2: 检测跳号异常

```bash
# DEMO003 transit 被跳过
go run cmd/cli/main.go query-timeline --db demo-lab-tracer.db --specimen DEMO003
# 预期: 缺少 transit 节点
```

### 场景 3: 检测时间回退

```bash
# DEMO004 receive 时间早于 transit
go run cmd/cli/main.go query-timeline --db demo-lab-tracer.db --specimen DEMO004
# 预期: transit 2026-05-07T10:15:00Z, receive 2026-05-07T09:55:00Z
```

### 场景 4: 生成科室报告

```bash
# 生成包含近期异常的完整报告
go run cmd/cli/main.go stats-report --db demo-lab-tracer.db --include-recent --output dept_report.json
```

## 演示数据说明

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