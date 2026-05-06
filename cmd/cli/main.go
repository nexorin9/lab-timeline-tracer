package main

import (
	"encoding/json"
	"fmt"
	"os"

	"lab-timeline-tracer/internal/engine"
	"lab-timeline-tracer/internal/exporter"
	"lab-timeline-tracer/internal/logger"
	"lab-timeline-tracer/internal/parser"
	"lab-timeline-tracer/internal/pipeline"
	"lab-timeline-tracer/internal/store"

	"github.com/spf13/cobra"
)

var (
	dbPath string
)

func main() {
	logger.Init(os.Stdout, "info")

	rootCmd := &cobra.Command{
		Use:   "lab-tracer",
		Short: "Lab Timeline Tracer - 检验采样时间线拼接工具",
	}

	rootCmd.PersistentFlags().StringVar(&dbPath, "db", "lab-tracer.db", "SQLite database path")

	rootCmd.AddCommand(queryAnomaliesCmd())
	rootCmd.AddCommand(queryTimelineCmd())
	rootCmd.AddCommand(exportReportCmd())
	rootCmd.AddCommand(exportDataCmd())
	rootCmd.AddCommand(listSpecimensCmd())
	rootCmd.AddCommand(statsCmd())
	rootCmd.AddCommand(statsReportCmd())
	rootCmd.AddCommand(importCmd())
	rootCmd.AddCommand(interactiveCmd())

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func getStore() (*store.Store, error) {
	db, err := store.NewDB(dbPath)
	if err != nil {
		return nil, err
	}
	return store.NewStore(db), nil
}

func getPipeline() (*pipeline.Pipeline, error) {
	db, err := store.NewDB(dbPath)
	if err != nil {
		return nil, err
	}
	return pipeline.NewPipeline(db), nil
}

func queryAnomaliesCmd() *cobra.Command {
	var (
		specimenID  string
		anomalyType string
		startTime   string
		endTime     string
	)

	cmd := &cobra.Command{
		Use:   "query-anomalies",
		Short: "Query anomalies",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := getStore()
			if err != nil {
				return err
			}

			var anomalies []*engine.Anomaly
			if specimenID != "" {
				anomalies, err = s.AnomalyRepo().FindBySpecimenID(specimenID)
			} else if anomalyType != "" {
				anomalies, err = s.AnomalyRepo().FindByType(engine.AnomalyType(anomalyType))
			} else {
				anomalies, err = s.AnomalyRepo().FindAll()
			}
			if err != nil {
				return err
			}

			data, _ := json.MarshalIndent(anomalies, "", "  ")
			fmt.Println(string(data))
			return nil
		},
	}

	cmd.Flags().StringVar(&specimenID, "specimen", "", "Filter by specimen ID")
	cmd.Flags().StringVar(&anomalyType, "type", "", "Filter by anomaly type")
	cmd.Flags().StringVar(&startTime, "start", "", "Start time (RFC3339)")
	cmd.Flags().StringVar(&endTime, "end", "", "End time (RFC3339)")
	return cmd
}

func queryTimelineCmd() *cobra.Command {
	var specimenID string

	cmd := &cobra.Command{
		Use:   "query-timeline",
		Short: "Query specimen timeline",
		RunE: func(cmd *cobra.Command, args []string) error {
			if specimenID == "" {
				return fmt.Errorf("specimen ID required")
			}

			s, err := getStore()
			if err != nil {
				return err
			}

			events, err := s.ScanEventRepo().FindBySpecimenID(specimenID)
			if err != nil {
				return err
			}

			data, _ := json.MarshalIndent(events, "", "  ")
			fmt.Println(string(data))
			return nil
		},
	}

	cmd.Flags().StringVar(&specimenID, "specimen", "", "Specimen ID (required)")
	cmd.MarkFlagRequired("specimen")
	return cmd
}

func exportReportCmd() *cobra.Command {
	var (
		format     string
		outputFile string
	)

	cmd := &cobra.Command{
		Use:   "export-report",
		Short: "Export anomaly report",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := getStore()
			if err != nil {
				return err
			}

			data, err := s.ExportAnomaliesJSON()
			if err != nil {
				return err
			}

			if outputFile != "" {
				return os.WriteFile(outputFile, data, 0644)
			}
			fmt.Println(string(data))
			return nil
		},
	}

	cmd.Flags().StringVar(&format, "format", "json", "Output format (json/csv)")
	cmd.Flags().StringVar(&outputFile, "output", "", "Output file path")
	return cmd
}

func exportDataCmd() *cobra.Command {
	var (
		dataType   string
		outputFile string
	)

	cmd := &cobra.Command{
		Use:   "export-data",
		Short: "Export data (anomalies/timeline/stats) to CSV/JSON/Excel",
		RunE: func(cmd *cobra.Command, args []string) error {
			if outputFile == "" {
				return fmt.Errorf("output file path required (--output)")
			}

			s, err := getStore()
			if err != nil {
				return err
			}

			switch dataType {
			case "anomalies":
				anomalies, err := s.AnomalyRepo().FindAll()
				if err != nil {
					return err
				}
				return exporter.ExportAnomalies(convertToAnomalies(anomalies), outputFile)

			case "timeline":
				events, err := s.ScanEventRepo().FindAll()
				if err != nil {
					return err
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
				return exporter.ExportTimeline(nodes, outputFile)

			case "stats":
				stats, err := s.GetStats()
				if err != nil {
					return err
				}
				return exporter.ExportStatsReport(stats, outputFile)

			default:
				return fmt.Errorf("unsupported data type: %s (use anomalies/timeline/stats)", dataType)
			}
		},
	}

	cmd.Flags().StringVar(&dataType, "type", "anomalies", "Data type to export (anomalies/timeline/stats)")
	cmd.Flags().StringVar(&outputFile, "output", "", "Output file path (required)")
	cmd.MarkFlagRequired("output")
	return cmd
}

func convertToAnomalies(from []*engine.Anomaly) []engine.Anomaly {
	result := make([]engine.Anomaly, len(from))
	for i, a := range from {
		result[i] = *a
	}
	return result
}

func listSpecimensCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list-specimens",
		Short: "List all specimens",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := getStore()
			if err != nil {
				return err
			}

			events, err := s.ScanEventRepo().FindAll()
			if err != nil {
				return err
			}

			specimens := make(map[string]bool)
			for _, e := range events {
				specimens[e.SpecimenID] = true
			}

			for id := range specimens {
				fmt.Println(id)
			}
			return nil
		},
	}
	return cmd
}

func statsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "stats",
		Short: "Show anomaly statistics",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := getStore()
			if err != nil {
				return err
			}

			stats, err := s.GetStats()
			if err != nil {
				return err
			}

			data, _ := json.MarshalIndent(stats, "", "  ")
			fmt.Println(string(data))
			return nil
		},
	}
	return cmd
}

func statsReportCmd() *cobra.Command {
	var (
		includeRecent bool
		outputFile    string
	)

	cmd := &cobra.Command{
		Use:   "stats-report",
		Short: "Generate comprehensive department-level anomaly statistics report",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := getStore()
			if err != nil {
				return err
			}

			report, err := s.GenerateStatsReport(includeRecent)
			if err != nil {
				return err
			}

			data, _ := json.MarshalIndent(report, "", "  ")

			if outputFile != "" {
				return os.WriteFile(outputFile, data, 0644)
			}
			fmt.Println(string(data))
			return nil
		},
	}

	cmd.Flags().BoolVar(&includeRecent, "include-recent", false, "Include recent anomalies in report")
	cmd.Flags().StringVar(&outputFile, "output", "", "Output file path")
	return cmd
}

func importCmd() *cobra.Command {
	var (
		specimensFile string
		eventsFile    string
	)

	cmd := &cobra.Command{
		Use:   "import",
		Short: "Import data from CSV",
		RunE: func(cmd *cobra.Command, args []string) error {
			db, err := store.NewDB(dbPath)
			if err != nil {
				return fmt.Errorf("failed to open database: %w", err)
			}
			defer db.Close()

			// Initialize database schema
			if err := store.InitDB(db); err != nil {
				return fmt.Errorf("failed to initialize database: %w", err)
			}

			s := store.NewStore(db)

			// Import specimens if provided
			if specimensFile != "" {
				specimens, err := parser.ParseSpecimensCSV(specimensFile)
				if err != nil {
					return fmt.Errorf("failed to parse specimens: %w", err)
				}
				for _, spec := range specimens {
					if err := s.SpecimenRepo().Insert(spec); err != nil {
						logger.Warn("Failed to insert specimen: %v", err)
					}
				}
				logger.Info("Imported %d specimens", len(specimens))
			}

			// Import scan events if provided
			if eventsFile != "" {
				events, err := parser.ParseScanEventsCSV(eventsFile)
				if err != nil {
					return fmt.Errorf("failed to parse scan events: %w", err)
				}
				count := 0
				for _, e := range events {
					if err := s.ScanEventRepo().Insert(e); err != nil {
						logger.Warn("Failed to insert event: %v", err)
					} else {
						count++
					}
				}
				logger.Info("Imported %d scan events", count)
			}

			logger.Info("Import completed successfully")
			return nil
		},
	}

	cmd.Flags().StringVar(&specimensFile, "specimens", "", "Specimens CSV file")
	cmd.Flags().StringVar(&eventsFile, "events", "", "Scan events CSV file")
	return cmd
}

func interactiveCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "interactive",
		Short: "Start interactive query mode",
		RunE: func(cmd *cobra.Command, args []string) error {
			return startInteractiveMode(dbPath)
		},
	}
	return cmd
}