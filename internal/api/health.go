package api

import (
	"database/sql"
	"time"
)

// HealthChecker provides health check functionality
type HealthChecker struct {
	db *sql.DB
}

// NewHealthChecker creates a new health checker
func NewHealthChecker(db *sql.DB) *HealthChecker {
	return &HealthChecker{db: db}
}

// HealthStatus represents the health status
type HealthStatus struct {
	Status    string `json:"status"`
	Timestamp string `json:"timestamp"`
}

// DetailedHealthStatus represents detailed health status
type DetailedHealthStatus struct {
	Status           string `json:"status"`
	Timestamp        string `json:"timestamp"`
	TotalAnomalies   int    `json:"total_anomalies"`
	TotalScanEvents  int    `json:"total_scan_events"`
	TotalSpecimens   int    `json:"total_specimens"`
	UnacknowledgedAlerts int `json:"unacknowledged_alerts"`
	DatabaseOK       bool   `json:"database_ok"`
}

// Metrics represents system metrics
type Metrics struct {
	TotalProcessed int `json:"total_processed"`
	TotalAnomalies int `json:"total_anomalies"`
	TotalSpecimens int `json:"total_specimens"`
}

// CheckHealth returns basic health status
func (h *HealthChecker) CheckHealth() HealthStatus {
	return HealthStatus{
		Status:    "ok",
		Timestamp: time.Now().Format(time.RFC3339),
	}
}

// CheckDatabaseConnection tests database connectivity
func (h *HealthChecker) CheckDatabaseConnection() bool {
	if h.db == nil {
		return false
	}
	err := h.db.Ping()
	return err == nil
}

// GetDetailedHealth returns detailed health status
func (h *HealthChecker) GetDetailedHealth() (DetailedHealthStatus, error) {
	status := DetailedHealthStatus{
		Status:    "ok",
		Timestamp: time.Now().Format(time.RFC3339),
		DatabaseOK: h.CheckDatabaseConnection(),
	}

	// Get total anomalies count
	var anomalyCount int
	err := h.db.QueryRow("SELECT COUNT(*) FROM anomalies").Scan(&anomalyCount)
	if err == nil {
		status.TotalAnomalies = anomalyCount
	}

	// Get total scan events count
	var scanEventCount int
	err = h.db.QueryRow("SELECT COUNT(*) FROM scan_events").Scan(&scanEventCount)
	if err == nil {
		status.TotalScanEvents = scanEventCount
	}

	// Get total specimens count
	var specimenCount int
	err = h.db.QueryRow("SELECT COUNT(*) FROM specimens").Scan(&specimenCount)
	if err == nil {
		status.TotalSpecimens = specimenCount
	}

	// Get unacknowledged alerts count
	var alertCount int
	err = h.db.QueryRow("SELECT COUNT(*) FROM alerts WHERE acknowledged = 0").Scan(&alertCount)
	if err == nil {
		status.UnacknowledgedAlerts = alertCount
	}

	return status, nil
}

// GetMetrics returns system metrics
func (h *HealthChecker) GetMetrics() (Metrics, error) {
	metrics := Metrics{}

	// Get total scan events (processed records)
	var scanEventCount int
	err := h.db.QueryRow("SELECT COUNT(*) FROM scan_events").Scan(&scanEventCount)
	if err == nil {
		metrics.TotalProcessed = scanEventCount
	}

	// Get total anomalies
	var anomalyCount int
	err = h.db.QueryRow("SELECT COUNT(*) FROM anomalies").Scan(&anomalyCount)
	if err == nil {
		metrics.TotalAnomalies = anomalyCount
	}

	// Get total specimens
	var specimenCount int
	err = h.db.QueryRow("SELECT COUNT(*) FROM specimens").Scan(&specimenCount)
	if err == nil {
		metrics.TotalSpecimens = specimenCount
	}

	return metrics, nil
}