@echo off
REM Lab Timeline Tracer - Windows 演示脚本
REM 用法: run_demo.cmd

setlocal

set DB_NAME=demo-lab-tracer.db
set API_PORT=8080

echo ==========================================
echo Lab Timeline Tracer - 演示脚本
echo ==========================================

REM 1. 清理旧数据
echo.
echo [1/5] 清理旧数据...
if exist "%DB_NAME%" del /f "%DB_NAME%"
if exist "demo_stats_report.json" del /f "demo_stats_report.json"
if exist "demo_anomalies.csv" del /f "demo_anomalies.csv"
if exist "demo_timeline.json" del /f "demo_timeline.json"
echo   - 已删除旧数据文件 (如果存在)

REM 2. 检查 Go 是否可用
echo.
echo [2/5] 检查环境...
go version >nul 2>&1
if errorlevel 1 (
    echo   - WARNING: Go 未在 PATH 中，请确保已安装 Go 并配置好环境变量
    echo   - 可直接运行: go run cmd\cli\main.go import ...
)

REM 3. 导入数据 (如果 Go 可用)
echo.
echo [3/5] 数据导入...
echo   - 请手动执行以下命令导入数据:
echo   - go run cmd\cli\main.go import --db %DB_NAME% --specimens "data\demo_specimens.csv" --events "data\demo_scan_events.csv"

REM 4. 演示数据说明
echo.
echo ==========================================
echo 演示数据说明:
echo ==========================================
echo   DEMO001, DEMO002, DEMO006, DEMO008, DEMO010: 正常流程
echo   DEMO003: 跳号异常 (transit 被跳过)
echo   DEMO004: 时间回退异常 (receive 早于 transit)
echo   DEMO005: 超时异常 (transit 到 receive 超过 2 小时)
echo   DEMO007: 组合异常 (跳号 + 回退)
echo   DEMO009: 超长超时异常 (滞留超过 4 小时)
echo.
echo 可用命令示例:
echo   go run cmd\cli\main.go query-anomalies --db %DB_NAME%
echo   go run cmd\cli\main.go query-timeline --db %DB_NAME% --specimen DEMO003
echo   go run cmd\cli\main.go stats --db %DB_NAME%
echo.
echo 清理演示数据: del /f %DB_NAME% demo_*.json demo_*.csv

echo.
echo ==========================================
echo 演示脚本完成！
echo ==========================================

endlocal