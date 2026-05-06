package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"lab-timeline-tracer/internal/engine"
	"lab-timeline-tracer/internal/errors"
	"lab-timeline-tracer/internal/exporter"
	"lab-timeline-tracer/internal/parser"
	"lab-timeline-tracer/internal/store"

	"github.com/gin-gonic/gin"
)

// Config holds server configuration
type Config struct {
	Port string
}

// Server is the HTTP API server
type Server struct {
	config        *Config
	scanEventRepo store.ScanEventRepository
	anomalyRepo   store.AnomalyRepository
	store        *store.Store
	healthChecker *HealthChecker
}

// NewServer creates a new API server
func NewServer(cfg *Config, scanEventRepo store.ScanEventRepository, anomalyRepo store.AnomalyRepository, store *store.Store, db *sql.DB) *Server {
	return &Server{
		config:        cfg,
		scanEventRepo: scanEventRepo,
		anomalyRepo:   anomalyRepo,
		store:        store,
		healthChecker: NewHealthChecker(db),
	}
}

// Start starts the HTTP server
func (s *Server) Start() error {
	r := gin.Default()

	// Health check
	r.GET("/health", s.healthHandler)
	r.GET("/health/detailed", s.healthDetailedHandler)
	r.GET("/metrics", s.metricsHandler)

	// API routes
	api := r.Group("/api")
	{
		api.GET("/anomalies", s.listAnomaliesHandler)
		api.GET("/anomalies/:id", s.getAnomalyHandler)
		api.GET("/timeline/:specimen_id", s.getTimelineHandler)
		api.GET("/specimens", s.listSpecimensHandler)
		api.GET("/stats/department", s.departmentStatsHandler)
		api.GET("/stats/report", s.statsReportHandler)
		api.POST("/scan-events", s.createScanEventHandler)
		api.GET("/gantt/:specimen_id", s.getGanttHandler)
		api.GET("/export/anomalies", s.exportAnomaliesHandler)
		api.GET("/export/timeline", s.exportTimelineHandler)
		api.GET("/export/stats", s.exportStatsHandler)
	}

	port := s.config.Port
	if port == "" {
		port = "8080"
	}
	return r.Run(":" + port)
}

func (s *Server) healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, s.healthChecker.CheckHealth())
}

func (s *Server) healthDetailedHandler(c *gin.Context) {
	status, err := s.healthChecker.GetDetailedHealth()
	if err != nil {
		errResp := errors.NewErrorResponse(errors.NewDBError("failed to get health status", err))
		c.JSON(http.StatusInternalServerError, errResp)
		return
	}
	c.JSON(http.StatusOK, status)
}

func (s *Server) metricsHandler(c *gin.Context) {
	metrics, err := s.healthChecker.GetMetrics()
	if err != nil {
		errResp := errors.NewErrorResponse(errors.NewDBError("failed to get metrics", err))
		c.JSON(http.StatusInternalServerError, errResp)
		return
	}
	c.JSON(http.StatusOK, metrics)
}

func (s *Server) listAnomaliesHandler(c *gin.Context) {
	// Get filtering parameters
	typeFilter := c.Query("type")
	specimenIDFilter := c.Query("specimen_id")
	startTimeStr := c.Query("start_time")
	endTimeStr := c.Query("end_time")

	// Fetch all anomalies first (in production would use database-level filtering)
	anomalies, err := s.anomalyRepo.FindAll()
	if err != nil {
		errResp := errors.NewErrorResponse(errors.NewDBError("failed to query anomalies", err))
		c.JSON(http.StatusInternalServerError, errResp)
		return
	}

	// Apply type filter
	if typeFilter != "" {
		filtered := make([]*engine.Anomaly, 0)
		for _, a := range anomalies {
			if string(a.Type) == typeFilter {
				filtered = append(filtered, a)
			}
		}
		anomalies = filtered
	}

	// Apply specimen_id filter
	if specimenIDFilter != "" {
		filtered := make([]*engine.Anomaly, 0)
		for _, a := range anomalies {
			if a.SpecimenID == specimenIDFilter {
				filtered = append(filtered, a)
			}
		}
		anomalies = filtered
	}

	// Apply time range filter
	if startTimeStr != "" || endTimeStr != "" {
		filtered := make([]*engine.Anomaly, 0)
		for _, a := range anomalies {
			if startTimeStr != "" {
				startTime, err := time.Parse(time.RFC3339, startTimeStr)
				if err == nil && a.DetectedAt.Before(startTime) {
					continue
				}
			}
			if endTimeStr != "" {
				endTime, err := time.Parse(time.RFC3339, endTimeStr)
				if err == nil && a.DetectedAt.After(endTime) {
					continue
				}
			}
			filtered = append(filtered, a)
		}
		anomalies = filtered
	}

	total := len(anomalies)

	// Pagination
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	start := (page - 1) * pageSize
	end := start + pageSize
	if start > total {
		anomalies = []*engine.Anomaly{}
	} else if end > total {
		anomalies = anomalies[start:]
	} else {
		anomalies = anomalies[start:end]
	}

	c.JSON(http.StatusOK, gin.H{
		"data":       anomalies,
		"page":       page,
		"page_size":  pageSize,
		"total":      total,
		"filters": gin.H{
			"type":         typeFilter,
			"specimen_id":  specimenIDFilter,
			"start_time":   startTimeStr,
			"end_time":     endTimeStr,
		},
	})
}

func (s *Server) getAnomalyHandler(c *gin.Context) {
	id := c.Param("id")
	anomalies, err := s.anomalyRepo.FindAll()
	if err != nil {
		errResp := errors.NewErrorResponse(errors.NewDBError("failed to query anomalies", err))
		c.JSON(http.StatusInternalServerError, errResp)
		return
	}

	for _, a := range anomalies {
		if a.ID == id {
			c.JSON(http.StatusOK, a)
			return
		}
	}
	errResp := errors.NewErrorResponse(errors.NewNotFoundError("anomaly not found"))
	c.JSON(http.StatusNotFound, errResp)
}

func (s *Server) getTimelineHandler(c *gin.Context) {
	specimenID := c.Param("specimen_id")
	events, err := s.scanEventRepo.FindBySpecimenID(specimenID)
	if err != nil {
		errResp := errors.NewErrorResponse(errors.NewDBError("failed to query timeline", err))
		c.JSON(http.StatusInternalServerError, errResp)
		return
	}
	c.JSON(http.StatusOK, gin.H{"specimen_id": specimenID, "events": events})
}

func (s *Server) listSpecimensHandler(c *gin.Context) {
	events, err := s.scanEventRepo.FindAll()
	if err != nil {
		errResp := errors.NewErrorResponse(errors.NewDBError("failed to query specimens", err))
		c.JSON(http.StatusInternalServerError, errResp)
		return
	}

	// Deduplicate specimen IDs
	specimenIDs := make(map[string]bool)
	for _, e := range events {
		specimenIDs[e.SpecimenID] = true
	}

	result := make([]string, 0, len(specimenIDs))
	for id := range specimenIDs {
		result = append(result, id)
	}

	c.JSON(http.StatusOK, gin.H{"specimens": result})
}

func (s *Server) departmentStatsHandler(c *gin.Context) {
	stats, err := s.anomalyRepo.GetDepartmentStats()
	if err != nil {
		errResp := errors.NewErrorResponse(errors.NewDBError("failed to query department stats", err))
		c.JSON(http.StatusInternalServerError, errResp)
		return
	}
	c.JSON(http.StatusOK, stats)
}

func (s *Server) statsReportHandler(c *gin.Context) {
	includeRecent := c.Query("include_recent") == "true"
	report, err := s.store.GenerateStatsReport(includeRecent)
	if err != nil {
		errResp := errors.NewErrorResponse(errors.NewDBError("failed to generate stats report", err))
		c.JSON(http.StatusInternalServerError, errResp)
		return
	}
	c.JSON(http.StatusOK, report)
}

func (s *Server) createScanEventHandler(c *gin.Context) {
	var event struct {
		SpecimenID string    `json:"specimen_id" binding:"required"`
		EventType  string    `json:"event_type" binding:"required"`
		Timestamp  time.Time `json:"timestamp" binding:"required"`
		Operator   string    `json:"operator"`
		Location   string    `json:"location"`
	}
	if err := c.ShouldBindJSON(&event); err != nil {
		errResp := errors.NewErrorResponse(errors.NewInvalidInputError(err.Error()))
		c.JSON(http.StatusBadRequest, errResp)
		return
	}

	// Convert to parser.ScanEvent and insert
	scanEvent := &parser.ScanEvent{
		SpecimenID: event.SpecimenID,
		EventType:  event.EventType,
		Timestamp:  event.Timestamp,
		Operator:   event.Operator,
		Location:   event.Location,
	}

	if err := s.scanEventRepo.Insert(scanEvent); err != nil {
		errResp := errors.NewErrorResponse(errors.NewDBError("failed to insert scan event", err))
		c.JSON(http.StatusInternalServerError, errResp)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":     "scan event created",
		"specimen_id": event.SpecimenID,
		"event_type":  event.EventType,
	})
}

func (s *Server) getGanttHandler(c *gin.Context) {
	specimenID := c.Param("specimen_id")
	events, err := s.scanEventRepo.FindBySpecimenID(specimenID)
	if err != nil {
		errResp := errors.NewErrorResponse(errors.NewDBError("failed to query gantt data", err))
		c.JSON(http.StatusInternalServerError, errResp)
		return
	}

	// Generate proper Gantt data structure
	ganttData := GenerateGanttData(specimenID, events)

	c.JSON(http.StatusOK, ganttData)
}

func (s *Server) exportAnomaliesHandler(c *gin.Context) {
	format := c.DefaultQuery("format", "csv")
	anomalies, err := s.anomalyRepo.FindAll()
	if err != nil {
		errResp := errors.NewErrorResponse(errors.NewDBError("failed to query anomalies", err))
		c.JSON(http.StatusInternalServerError, errResp)
		return
	}

	// Convert []*engine.Anomaly to []engine.Anomaly
	result := make([]engine.Anomaly, len(anomalies))
	for i, a := range anomalies {
		result[i] = *a
	}

	filename := "anomalies." + format
	if err := exporter.ExportAnomalies(result, filepath.Join(os.TempDir(), filename)); err != nil {
		errResp := errors.NewErrorResponse(errors.NewDBError("failed to export anomalies", err))
		c.JSON(http.StatusInternalServerError, errResp)
		return
	}

	c.Header("Content-Description", "File Transfer")
	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.File(filepath.Join(os.TempDir(), filename))
}

func (s *Server) exportTimelineHandler(c *gin.Context) {
	specimenID := c.Query("specimen_id")
	format := c.DefaultQuery("format", "csv")

	var events []*parser.ScanEvent
	var err error
	if specimenID != "" {
		events, err = s.scanEventRepo.FindBySpecimenID(specimenID)
	} else {
		events, err = s.scanEventRepo.FindAll()
	}
	if err != nil {
		errResp := errors.NewErrorResponse(errors.NewDBError("failed to query timeline", err))
		c.JSON(http.StatusInternalServerError, errResp)
		return
	}

	nodes := make([]store.TimelineNode, 0, len(events))
	for _, e := range events {
		nodes = append(nodes, store.TimelineNode{
			ID:         e.SpecimenID + "-" + string(e.EventType),
			SpecimenID: e.SpecimenID,
			NodeType:   string(e.EventType),
			Timestamp:  e.Timestamp,
		})
	}

	filename := "timeline." + format
	if err := exporter.ExportTimeline(nodes, filepath.Join(os.TempDir(), filename)); err != nil {
		errResp := errors.NewErrorResponse(errors.NewDBError("failed to export timeline", err))
		c.JSON(http.StatusInternalServerError, errResp)
		return
	}

	c.Header("Content-Description", "File Transfer")
	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.File(filepath.Join(os.TempDir(), filename))
}

func (s *Server) exportStatsHandler(c *gin.Context) {
	format := c.DefaultQuery("format", "csv")
	stats, err := s.store.GetStats()
	if err != nil {
		errResp := errors.NewErrorResponse(errors.NewDBError("failed to get stats", err))
		c.JSON(http.StatusInternalServerError, errResp)
		return
	}

	filename := "stats." + format
	if err := exporter.ExportStatsReport(stats, filepath.Join(os.TempDir(), filename)); err != nil {
		errResp := errors.NewErrorResponse(errors.NewDBError("failed to export stats", err))
		c.JSON(http.StatusInternalServerError, errResp)
		return
	}

	c.Header("Content-Description", "File Transfer")
	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.File(filepath.Join(os.TempDir(), filename))
}