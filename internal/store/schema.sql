-- Lab Timeline Tracer Database Schema

-- Scan Events table: records all barcode scan events
CREATE TABLE IF NOT EXISTS scan_events (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    specimen_id TEXT NOT NULL,
    event_type TEXT NOT NULL,
    timestamp DATETIME NOT NULL,
    operator TEXT,
    location TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Timeline Nodes table: DAG nodes for specimen timeline
CREATE TABLE IF NOT EXISTS timeline_nodes (
    id TEXT PRIMARY KEY,
    specimen_id TEXT NOT NULL,
    node_type TEXT NOT NULL,
    timestamp DATETIME NOT NULL,
    parent_node_id TEXT,
    data_json TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Anomalies table: detected timeline anomalies
CREATE TABLE IF NOT EXISTS anomalies (
    id TEXT PRIMARY KEY,
    specimen_id TEXT NOT NULL,
    anomaly_type TEXT NOT NULL,
    node_id TEXT,
    description TEXT,
    severity TEXT DEFAULT 'warning',
    detected_at DATETIME NOT NULL,
    resolved_at DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Departments table: department information
CREATE TABLE IF NOT EXISTS departments (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    contact TEXT,
    location TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Specimens table: master record of specimens
CREATE TABLE IF NOT EXISTS specimens (
    id TEXT PRIMARY KEY,
    patient_id TEXT NOT NULL,
    patient_name TEXT,
    test_type TEXT,
    application_time DATETIME,
    status TEXT DEFAULT 'pending',
    department_id INTEGER,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (department_id) REFERENCES departments(id)
);

-- Alerts table: triggered alerts
CREATE TABLE IF NOT EXISTS alerts (
    id TEXT PRIMARY KEY,
    anomaly_id TEXT NOT NULL,
    severity TEXT NOT NULL,
    message TEXT,
    acknowledged INTEGER DEFAULT 0,
    acknowledged_by TEXT,
    acknowledged_at DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (anomaly_id) REFERENCES anomalies(id)
);

-- Indexes for performance
CREATE INDEX IF NOT EXISTS idx_scan_events_specimen ON scan_events(specimen_id);
CREATE INDEX IF NOT EXISTS idx_scan_events_timestamp ON scan_events(timestamp);
CREATE INDEX IF NOT EXISTS idx_timeline_nodes_specimen ON timeline_nodes(specimen_id);
CREATE INDEX IF NOT EXISTS idx_timeline_nodes_type ON timeline_nodes(node_type);
CREATE INDEX IF NOT EXISTS idx_anomalies_specimen ON anomalies(specimen_id);
CREATE INDEX IF NOT EXISTS idx_anomalies_type ON anomalies(anomaly_type);
CREATE INDEX IF NOT EXISTS idx_anomalies_detected ON anomalies(detected_at);
CREATE INDEX IF NOT EXISTS idx_specimens_patient ON specimens(patient_id);
CREATE INDEX IF NOT EXISTS idx_alerts_anomaly ON alerts(anomaly_id);
CREATE INDEX IF NOT EXISTS idx_alerts_acknowledged ON alerts(acknowledged);