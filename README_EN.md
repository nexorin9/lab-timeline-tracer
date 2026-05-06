# Lab Timeline Tracer

## Project Overview

Lab specimen timeline stitching tool — using patient test order QR code scans as time-series anchors, automatically stitching sampling → transit → reception → authorization timelines, constructing DAGs and flagging time contradictions (skipped nodes / time backtrack / timeout), outputting anomaly reports for LIS quality control.

## Core Features

- **Scan Event Parsing**: Supports CSV/JSON format scan events, automatically classifying node types (sampling, transit, reception, authorization)
- **DAG Construction**: Builds directed acyclic graphs based on scan event sequences, sorted by time with parent-child relationships
- **Contradiction Detection**: Detects skipped sequence numbers, time backtrack, and timeout (excessive interval between nodes)
- **SQLite Ledger**: Persistently stores test orders, timeline nodes, and anomaly records
- **CLI/API Dual Entry**: Command-line queries and HTTP API service

## Tech Stack

- **Golang** + SQLite + CLI/API

## Directory Structure

```
lab-timeline-tracer/
├── cmd/
│   ├── cli/          # CLI entry point
│   └── server/       # API server
├── internal/
│   ├── parser/       # Scan event parser
│   ├── dag/          # DAG construction engine
│   ├── engine/       # Contradiction detection engine
│   ├── store/        # SQLite storage layer
│   ├── api/          # HTTP API
│   ├── config/       # Configuration loading
│   ├── logger/       # Logging
│   ├── exporter/     # Data export
│   ├── pipeline/     # Data pipeline
│   ├── errors/       # Error definitions
│   └── logger/       # Logger module
├── data/             # Mock data
├── architecture.md   # System architecture document
├── query_examples.md # Query examples
└── README.md
```

## Installation

### Prerequisites

- Go 1.21+
- SQLite3

### Initialize Project

```bash
# Clone or enter project directory
cd lab-timeline-tracer

# Download dependencies
go mod tidy

# Build CLI tool
go build -o cli cmd/cli/main.go

# Build API server
go build -o server cmd/server/main.go
```

### Database Initialization

```bash
# Import sample data (auto-creates database)
./cli import \
    --db lab-tracer.db \
    --specimens data/demo_specimens.csv \
    --events data/demo_scan_events.csv
```

## Usage

### CLI Commands

```bash
# Query all anomalies
./cli query-anomalies --db lab-tracer.db

# Query anomalies by type
./cli query-anomalies --db lab-tracer.db --type timeout
./cli query-anomalies --db lab-tracer.db --type time_backtrack
./cli query-anomalies --db lab-tracer.db --type skip_number

# Query anomalies by specimen ID
./cli query-anomalies --db lab-tracer.db --specimen DEMO003

# Query timeline
./cli query-timeline --db lab-tracer.db --specimen DEMO003

# List all specimens
./cli list-specimens --db lab-tracer.db

# View statistics
./cli stats --db lab-tracer.db

# Generate department report
./cli stats-report --db lab-tracer.db --output report.json

# Export data
./cli export-data --db lab-tracer.db --type anomalies --output anomalies.csv
./cli export-data --db lab-tracer.db --type timeline --output timeline.json

# Interactive mode
./cli interactive --db lab-tracer.db
```

### API Endpoints

Start the server:

```bash
./server --port 8080 --db lab-tracer.db
```

#### Health Check

```bash
# Basic health check
curl http://localhost:8080/health

# Detailed health info
curl http://localhost:8080/health/detailed

# Get metrics
curl http://localhost:8080/metrics
```

#### Query Endpoints

```bash
# Query all anomalies (paginated)
curl "http://localhost:8080/api/anomalies?page=1&page_size=20"

# Query specific anomaly
curl http://localhost:8080/api/anomalies/1

# Query timeline for specific specimen
curl http://localhost:8080/api/timeline/DEMO003

# Query all specimens
curl http://localhost:8080/api/specimens

# Department anomaly statistics
curl http://localhost:8080/api/stats/department

# Statistics report
curl http://localhost:8080/api/stats/report

# Gantt chart data
curl http://localhost:8080/api/gantt/DEMO003
```

#### Data Export

```bash
# Export anomaly list (CSV)
curl "http://localhost:8080/export/anomalies?format=csv" -o anomalies.csv

# Export anomaly list (JSON)
curl "http://localhost:8080/export/anomalies?format=json" -o anomalies.json

# Export timeline
curl "http://localhost:8080/export/timeline?specimen_id=DEMO003" -o timeline.json

# Export statistics report
curl http://localhost:8080/export/stats -o stats.json
```

## Example Output

### Normal Scenario (DEMO001)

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

### Anomaly Scenario (DEMO003 - Skipped Node)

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

### Anomaly Scenario (DEMO004 - Time Backtrack)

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

## Anomaly Types

| Type | Description | Detection Logic |
|------|-------------|-----------------|
| `timeout` | Node interval exceeds threshold | transit→receive exceeds 2 hours (default) |
| `time_backtrack` | Time flows backward | Child node time earlier than parent node time |
| `skip_number` | Sequence discontinuous | Node ID sequence has gaps |

## Configuration File

Configuration file `config.yaml`:

```yaml
database:
  path: "lab-tracer.db"

api:
  port: 8080

detection_rules:
  timeout_threshold_hours: 2
```

Or use environment variables (see `.env.example`).

## Demo Data

| Specimen ID | Scenario | Anomaly Type |
|-------------|---------|--------------|
| DEMO001 | Normal flow | None |
| DEMO002 | Normal flow | None |
| DEMO003 | Transit skipped | skip_number |
| DEMO004 | Receive before transit | time_backtrack |
| DEMO005 | transit→receive timeout | timeout |
| DEMO006 | Normal flow | None |
| DEMO007 | Transit skipped + backtrack | skip_number + time_backtrack |
| DEMO008 | Normal flow | None |
| DEMO009 | Very long timeout (>4 hours) | timeout |
| DEMO010 | Normal flow | None |

Run demo script:

```bash
bash run_demo.sh
```

## Use Cases

- **LIS Quality Control Staff**: Monitor lab timeline anomalies, discover issues in sampling-transit-authorization workflow
- **IT Department**: Troubleshoot interface data issues, locate QR scanner or interface failures
- **Department Managers**: View department anomaly statistics, evaluate workflow efficiency

## Related Documentation

- [architecture.md](architecture.md) - System architecture document
- [query_examples.md](query_examples.md) - Detailed query examples

---

## Support the Author

If you find this project helpful, feel free to buy me a coffee! ☕

![Buy Me a Coffee](buymeacoffee.png)

**Buy me a coffee (crypto)**

| Chain | Address |
|-------|---------|
| BTC | `bc1qc0f5tv577z7yt59tw8sqaq3tey98xehy32frzd` |
| ETH / USDT | `0x3b7b6c47491e4778157f0756102f134d05070704` |
| SOL | `6Xuk373zc6x6XWcAAuqvbWW92zabJdCmN3CSwpsVM6sd` |
