#!/bin/bash
# Lab Timeline Tracer - 演示脚本
# 用法: bash run_demo.sh

set -e

DB_NAME="demo-lab-tracer.db"
API_PORT=8080

echo "=========================================="
echo "Lab Timeline Tracer - 演示脚本"
echo "=========================================="

# 1. 清理旧数据
echo ""
echo "[1/5] 清理旧数据..."
rm -f "$DB_NAME"
echo "  - 已删除旧数据库 (如果存在)"

# 2. 初始化数据库
echo ""
echo "[2/5] 初始化数据库..."
cd "$(dirname "$0")"
go run cmd/cli/main.go import \
    --db "$DB_NAME" \
    --specimens "data/demo_specimens.csv" \
    --events "data/demo_scan_events.csv"
echo "  - 数据库初始化完成"

# 3. 查询异常记录
echo ""
echo "[3/5] 查询异常记录..."
echo ""
echo "=== 异常清单 ==="
go run cmd/cli/main.go query-anomalies --db "$DB_NAME" --type "timeout" 2>/dev/null || echo "  (无 timeout 类型异常)"
go run cmd/cli/main.go query-anomalies --db "$DB_NAME" --type "time_backtrack" 2>/dev/null || echo "  (无 time_backtrack 类型异常)"
go run cmd/cli/main.go query-anomalies --db "$DB_NAME" --type "skip_number" 2>/dev/null || echo "  (无 skip_number 类型异常)"

# 4. 统计信息
echo ""
echo "=== 科室异常统计 ==="
go run cmd/cli/main.go stats --db "$DB_NAME"

# 5. 生成报告
echo ""
echo "[4/5] 生成异常报告..."
go run cmd/cli/main.go stats-report --db "$DB_NAME" --include-recent --output "demo_stats_report.json" 2>/dev/null || true

# 6. 导出数据示例
echo ""
echo "[5/5] 导出数据示例..."
go run cmd/cli/main.go export-data --db "$DB_NAME" --type anomalies --output "demo_anomalies.csv" 2>/dev/null || echo "  (跳过导出，已生成报告)"
go run cmd/cli/main.go export-data --db "$DB_NAME" --type timeline --output "demo_timeline.json" 2>/dev/null || echo "  (跳过导出)"

echo ""
echo "=========================================="
echo "演示完成！"
echo "=========================================="
echo ""
echo "快速查询示例:"
echo "  查询单个时间线: go run cmd/cli/main.go query-timeline --db $DB_NAME --specimen DEMO003"
echo "  查看所有标本: go run cmd/cli/main.go list-specimens --db $DB_NAME"
echo "  启动交互模式: go run cmd/cli/main.go interactive --db $DB_NAME"
echo ""
echo "演示数据说明:"
echo "  DEMO001, DEMO002, DEMO006, DEMO008, DEMO010: 正常流程"
echo "  DEMO003: 跳号异常 (transit 被跳过)"
echo "  DEMO004: 时间回退异常 (receive 早于 transit)"
echo "  DEMO005: 超时异常 (transit 到 receive 超过 2 小时)"
echo "  DEMO007: 组合异常 (跳号 + 回退)"
echo "  DEMO009: 超长超时异常 (滞留超过 4 小时)"
echo ""
echo "清理演示数据: rm -f $DB_NAME demo_*.csv demo_*.json"