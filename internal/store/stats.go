package store

import (
	"database/sql"
	"encoding/json"
	"time"

	"lab-timeline-tracer/internal/engine"
)

// DepartmentAnomalyCount represents anomaly count for a department
type DepartmentAnomalyCount struct {
	Department   string `json:"department"`
	AnomalyCount int    `json:"anomaly_count"`
}

// AnomalyTypeDistribution represents distribution of anomaly types
type AnomalyTypeDistribution struct {
	Type          engine.AnomalyType `json:"type"`
	Count         int                `json:"count"`
	Percentage    float64            `json:"percentage"`
}

// AnomalyTrend represents anomaly count for a time period
type AnomalyTrend struct {
	Period      string `json:"period"`
	Year        int    `json:"year"`
	Month       int    `json:"month,omitempty"`
	Week        int    `json:"week,omitempty"`
	AnomalyCount int   `json:"anomaly_count"`
}

// StatsReport is the comprehensive statistics report
type StatsReport struct {
	GeneratedAt           time.Time                `json:"generated_at"`
	TotalAnomalies       int                      `json:"total_anomalies"`
	ByDepartment         []DepartmentAnomalyCount  `json:"by_department"`
	ByType               []AnomalyTypeDistribution `json:"by_type"`
	Trend                []AnomalyTrend            `json:"trend"`
	RecentAnomalies      []*engine.Anomaly         `json:"recent_anomalies,omitempty"`
}

// GetDepartmentAnomalyCounts returns anomaly counts grouped by department
func (s *Store) GetDepartmentAnomalyCounts() ([]DepartmentAnomalyCount, error) {
	// Join anomalies with specimens to get department info
	query := `
		SELECT COALESCE(dept.name, 'Unknown') as department, COUNT(a.id) as anomaly_count
		FROM anomalies a
		LEFT JOIN specimens sp ON a.specimen_id = sp.id
		LEFT JOIN departments dept ON sp.department_id = dept.id
		GROUP BY dept.name
		ORDER BY anomaly_count DESC
	`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []DepartmentAnomalyCount
	for rows.Next() {
		var d DepartmentAnomalyCount
		if err := rows.Scan(&d.Department, &d.AnomalyCount); err != nil {
			return nil, err
		}
		results = append(results, d)
	}

	return results, nil
}

// GetAnomalyTypeDistribution returns the distribution of anomaly types
func (s *Store) GetAnomalyTypeDistribution() ([]AnomalyTypeDistribution, error) {
	anomalies, err := s.anomalyRepo.FindAll()
	if err != nil {
		return nil, err
	}

	if len(anomalies) == 0 {
		return []AnomalyTypeDistribution{}, nil
	}

	// Count by type
	typeCounts := make(map[engine.AnomalyType]int)
	total := 0
	for _, a := range anomalies {
		typeCounts[a.Type]++
		total++
	}

	// Build distribution
	var distribution []AnomalyTypeDistribution
	for atype, count := range typeCounts {
		percentage := float64(count) / float64(total) * 100
		distribution = append(distribution, AnomalyTypeDistribution{
			Type:       atype,
			Count:      count,
			Percentage: percentage,
		})
	}

	return distribution, nil
}

// GetAnomalyTrend returns anomaly counts by time period (monthly or weekly)
func (s *Store) GetAnomalyTrend(period string) ([]AnomalyTrend, error) {
	var query string

	switch period {
	case "weekly":
		// Week format: "2024-W01"
		query = `
			SELECT
				STRFTIME('%Y-W%W', detected_at) as period,
				COUNT(*) as anomaly_count
			FROM anomalies
			GROUP BY period
			ORDER BY period DESC
			LIMIT 52
		`
	case "monthly":
		fallthrough
	default:
		period = "monthly"
		query = `
			SELECT
				STRFTIME('%Y-%m', detected_at) as period,
				COUNT(*) as anomaly_count
			FROM anomalies
			GROUP BY period
			ORDER BY period DESC
			LIMIT 24
		`
	}

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trends []AnomalyTrend
	for rows.Next() {
		var t AnomalyTrend
		var periodStr string
		if err := rows.Scan(&periodStr, &t.AnomalyCount); err != nil {
			return nil, err
		}
		t.Period = periodStr

		// Parse year from period
		if len(periodStr) >= 4 {
			t.Year = int(periodStr[0]-'0')*1000 + int(periodStr[1]-'0')*100 + int(periodStr[2]-'0')*10 + int(periodStr[3]-'0')
		}

		if period == "monthly" && len(periodStr) >= 7 {
			t.Month = int(periodStr[5]-'0')*10 + int(periodStr[6]-'0')
		} else if period == "weekly" && len(periodStr) >= 9 {
			t.Week = int(periodStr[7]-'0')*10 + int(periodStr[8]-'0')
		}

		trends = append(trends, t)
	}

	return trends, nil
}

// GenerateStatsReport generates a comprehensive statistics report
func (s *Store) GenerateStatsReport(includeRecent bool) (*StatsReport, error) {
	anomalies, err := s.anomalyRepo.FindAll()
	if err != nil {
		return nil, err
	}

	// Get department counts
	deptCounts, err := s.GetDepartmentAnomalyCounts()
	if err != nil {
		// Fallback to empty if department join fails
		deptCounts = []DepartmentAnomalyCount{}
	}

	// Get type distribution
	typeDist, err := s.GetAnomalyTypeDistribution()
	if err != nil {
		typeDist = []AnomalyTypeDistribution{}
	}

	// Get monthly trend
	trend, err := s.GetAnomalyTrend("monthly")
	if err != nil {
		trend = []AnomalyTrend{}
	}

	report := &StatsReport{
		GeneratedAt:     time.Now(),
		TotalAnomalies:  len(anomalies),
		ByDepartment:    deptCounts,
		ByType:          typeDist,
		Trend:           trend,
	}

	if includeRecent {
		// Include last 10 anomalies
		recentCount := 10
		if len(anomalies) < recentCount {
			recentCount = len(anomalies)
		}
		report.RecentAnomalies = anomalies[:recentCount]
	}

	return report, nil
}

// GetDepartmentAnomalyCountsDB is a standalone function for use with db directly
func GetDepartmentAnomalyCountsDB(db *sql.DB) ([]DepartmentAnomalyCount, error) {
	query := `
		SELECT COALESCE(dept.name, 'Unknown') as department, COUNT(a.id) as anomaly_count
		FROM anomalies a
		LEFT JOIN specimens sp ON a.specimen_id = sp.id
		LEFT JOIN departments dept ON sp.department_id = dept.id
		GROUP BY dept.name
		ORDER BY anomaly_count DESC
	`

	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []DepartmentAnomalyCount
	for rows.Next() {
		var d DepartmentAnomalyCount
		if err := rows.Scan(&d.Department, &d.AnomalyCount); err != nil {
			return nil, err
		}
		results = append(results, d)
	}

	return results, nil
}

// ExportStatsReportJSON exports the stats report as JSON
func (s *Store) ExportStatsReportJSON(includeRecent bool) ([]byte, error) {
	report, err := s.GenerateStatsReport(includeRecent)
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(report, "", "  ")
}