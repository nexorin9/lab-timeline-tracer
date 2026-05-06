package engine

import (
	"fmt"
	"time"
)

// Severity represents alert severity level
type Severity string

const (
	SeverityInfo     Severity = "info"
	SeverityWarning  Severity = "warning"
	SeverityError    Severity = "error"
)

// Alert represents a triggered alert
type Alert struct {
	ID          string    `json:"id"`
	AnomalyID   string    `json:"anomaly_id"`
	Severity    Severity  `json:"severity"`
	Message     string    `json:"message"`
	Timestamp   time.Time `json:"timestamp"`
	Acknowledged bool     `json:"acknowledged"`
	AcknowledgedBy string `json:"acknowledged_by,omitempty"`
	AcknowledgedAt time.Time `json:"acknowledged_at,omitempty"`
}

// AlertRule defines conditions for triggering an alert
type AlertRule struct {
	Type       AnomalyType
	Severity   Severity
	Threshold  int // minimum anomalies before alerting (0 = always alert)
	Enabled    bool
}

// Alerter is the alert generation engine
type Alerter struct {
	rules    []AlertRule
	thresholds map[Severity]int
}

// NewAlerter creates a new alerter with default rules
func NewAlerter() *Alerter {
	return &Alerter{
		rules: []AlertRule{
			{Type: AnomalySkipNumber, Severity: SeverityWarning, Threshold: 0, Enabled: true},
			{Type: AnomalyTimeBacktrack, Severity: SeverityError, Threshold: 0, Enabled: true},
			{Type: AnomalyTimeout, Severity: SeverityWarning, Threshold: 3, Enabled: true},
		},
		thresholds: map[Severity]int{
			SeverityInfo:    5,
			SeverityWarning: 2,
			SeverityError:   1,
		},
	}
}

// AlertOnAnomaly generates alerts for detected anomalies
func (a *Alerter) AlertOnAnomaly(anomalies []Anomaly) []Alert {
	alerts := make([]Alert, 0)

	for _, anomaly := range anomalies {
		rule := a.findRule(anomaly.Type)
		if rule == nil || !rule.Enabled {
			continue
		}

		if !a.ShouldAlert(anomaly.Type, len(anomalies)) {
			continue
		}

		severity := a.AlertBySeverity(anomaly.Type)
		alert := Alert{
			ID:        fmt.Sprintf("alert-%s-%d", anomaly.ID, time.Now().UnixNano()),
			AnomalyID: anomaly.ID,
			Severity:  severity,
			Message:   fmt.Sprintf("[%s] %s: %s", anomaly.Type, anomaly.NodeID, anomaly.Description),
			Timestamp: time.Now(),
		}
		alerts = append(alerts, alert)
	}

	return alerts
}

// AlertBySeverity determines alert severity based on anomaly type
func (a *Alerter) AlertBySeverity(anomalyType AnomalyType) Severity {
	for _, rule := range a.rules {
		if rule.Type == anomalyType {
			return rule.Severity
		}
	}
	return SeverityInfo
}

// ShouldAlert determines whether an alert should be triggered based on thresholds
func (a *Alerter) ShouldAlert(anomalyType AnomalyType, totalCount int) bool {
	rule := a.findRule(anomalyType)
	if rule == nil {
		return false
	}

	if rule.Threshold == 0 {
		return true
	}

	return totalCount >= rule.Threshold
}

func (a *Alerter) findRule(anomalyType AnomalyType) *AlertRule {
	for i := range a.rules {
		if a.rules[i].Type == anomalyType {
			return &a.rules[i]
		}
	}
	return nil
}

// SetThreshold sets the threshold for a severity level
func (a *Alerter) SetThreshold(severity Severity, threshold int) {
	a.thresholds[severity] = threshold
}

// GetThreshold gets the threshold for a severity level
func (a *Alerter) GetThreshold(severity Severity) int {
	if t, ok := a.thresholds[severity]; ok {
		return t
	}
	return 0
}

// SeverityFromString converts a string to Severity
func SeverityFromString(s string) Severity {
	switch s {
	case "info":
		return SeverityInfo
	case "warning":
		return SeverityWarning
	case "error":
		return SeverityError
	default:
		return SeverityInfo
	}
}

// ToSeverity converts anomaly type to recommended severity
func (a *Alerter) ToSeverity(anomalyType AnomalyType) Severity {
	return a.AlertBySeverity(anomalyType)
}

// AddRule adds a new alert rule
func (a *Alerter) AddRule(rule AlertRule) {
	a.rules = append(a.rules, rule)
}

// DisableRule disables alerting for a specific anomaly type
func (a *Alerter) DisableRule(anomalyType AnomalyType) {
	for i := range a.rules {
		if a.rules[i].Type == anomalyType {
			a.rules[i].Enabled = false
		}
	}
}

// EnableRule enables alerting for a specific anomaly type
func (a *Alerter) EnableRule(anomalyType AnomalyType) {
	for i := range a.rules {
		if a.rules[i].Type == anomalyType {
			a.rules[i].Enabled = true
		}
	}
}

// GenerateAlertSummary creates a human-readable summary of alerts
func (a *Alerter) GenerateAlertSummary(alerts []Alert) string {
	if len(alerts) == 0 {
		return "No alerts triggered"
	}

	summary := fmt.Sprintf("Generated %d alerts:\n", len(alerts))
	bySeverity := make(map[Severity]int)
	for _, alert := range alerts {
		bySeverity[alert.Severity]++
	}

	for sev, count := range bySeverity {
		summary += fmt.Sprintf("- %s: %d\n", sev, count)
	}

	return summary
}