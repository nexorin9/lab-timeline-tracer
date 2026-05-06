package exporter

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"lab-timeline-tracer/internal/engine"
	"lab-timeline-tracer/internal/store"

	"github.com/xuri/excelize/v2"
)

// Exporter interface defines common export operations
type Exporter interface {
	Export(data interface{}, filename string) error
}

// CSVExporter exports data to CSV format
type CSVExporter struct{}

// NewCSVExporter creates a new CSV exporter
func NewCSVExporter() *CSVExporter {
	return &CSVExporter{}
}

// Export exports data to CSV file
func (e *CSVExporter) Export(data interface{}, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	switch v := data.(type) {
	case []engine.Anomaly:
		// Write header
		writer.Write([]string{"ID", "SpecimenID", "Type", "NodeID", "Description", "DetectedAt"})
		for _, a := range v {
			writer.Write([]string{
				a.ID,
				a.SpecimenID,
				string(a.Type),
				a.NodeID,
				a.Description,
				a.DetectedAt.Format(time.RFC3339),
			})
		}
	case []store.TimelineNode:
		writer.Write([]string{"ID", "SpecimenID", "NodeType", "Timestamp", "ParentNodeID"})
		for _, n := range v {
			parentID := ""
			if n.ParentNodeID != nil {
				parentID = *n.ParentNodeID
			}
			writer.Write([]string{
				n.ID,
				n.SpecimenID,
				n.NodeType,
				n.Timestamp.Format(time.RFC3339),
				parentID,
			})
		}
	case *store.Stats:
		writer.Write([]string{"Metric", "Value"})
		writer.Write([]string{"TotalAnomalies", fmt.Sprintf("%d", v.TotalAnomalies)})
		for k, v := range v.ByType {
			writer.Write([]string{fmt.Sprintf("ByType_%s", k), fmt.Sprintf("%d", v)})
		}
		for k, v := range v.BySpecimen {
			writer.Write([]string{fmt.Sprintf("BySpecimen_%s", k), fmt.Sprintf("%d", v)})
		}
	default:
		return fmt.Errorf("unsupported data type for CSV export")
	}

	return nil
}

// JSONExporter exports data to JSON format
type JSONExporter struct{}

// NewJSONExporter creates a new JSON exporter
func NewJSONExporter() *JSONExporter {
	return &JSONExporter{}
}

// Export exports data to JSON file
func (e *JSONExporter) Export(data interface{}, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}

// ExcelExporter exports data to Excel format
type ExcelExporter struct{}

// NewExcelExporter creates a new Excel exporter
func NewExcelExporter() *ExcelExporter {
	return &ExcelExporter{}
}

// Export exports data to Excel file
func (e *ExcelExporter) Export(data interface{}, filename string) error {
	f := excelize.NewFile()
	defer f.Close()

	switch v := data.(type) {
	case []engine.Anomaly:
		if err := e.exportAnomaliesToExcel(f, v); err != nil {
			return err
		}
	case []store.TimelineNode:
		if err := e.exportTimelineToExcel(f, v); err != nil {
			return err
		}
	case *store.Stats:
		if err := e.exportStatsToExcel(f, v); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unsupported data type for Excel export")
	}

	return f.SaveAs(filename)
}

func (e *ExcelExporter) exportAnomaliesToExcel(f *excelize.File, anomalies []engine.Anomaly) error {
	sheet := "Anomalies"
	index, err := f.NewSheet(sheet)
	if err != nil {
		return err
	}
	f.SetActiveSheet(index)

	headers := []string{"ID", "SpecimenID", "Type", "NodeID", "Description", "DetectedAt"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, h)
	}

	for i, a := range anomalies {
		row := i + 2
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), a.ID)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", row), a.SpecimenID)
		f.SetCellValue(sheet, fmt.Sprintf("C%d", row), string(a.Type))
		f.SetCellValue(sheet, fmt.Sprintf("D%d", row), a.NodeID)
		f.SetCellValue(sheet, fmt.Sprintf("E%d", row), a.Description)
		f.SetCellValue(sheet, fmt.Sprintf("F%d", row), a.DetectedAt.Format(time.RFC3339))
	}

	// Auto-fit column widths
	for i := range headers {
		col, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetColWidth(sheet, col, col, 15)
	}

	return nil
}

func (e *ExcelExporter) exportTimelineToExcel(f *excelize.File, nodes []store.TimelineNode) error {
	sheet := "Timeline"
	index, err := f.NewSheet(sheet)
	if err != nil {
		return err
	}
	f.SetActiveSheet(index)

	headers := []string{"ID", "SpecimenID", "NodeType", "Timestamp", "ParentNodeID"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, h)
	}

	for i, n := range nodes {
		row := i + 2
		parentID := ""
		if n.ParentNodeID != nil {
			parentID = *n.ParentNodeID
		}
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), n.ID)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", row), n.SpecimenID)
		f.SetCellValue(sheet, fmt.Sprintf("C%d", row), n.NodeType)
		f.SetCellValue(sheet, fmt.Sprintf("D%d", row), n.Timestamp.Format(time.RFC3339))
		f.SetCellValue(sheet, fmt.Sprintf("E%d", row), parentID)
	}

	for i := range headers {
		col, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetColWidth(sheet, col, col, 20)
	}

	return nil
}

func (e *ExcelExporter) exportStatsToExcel(f *excelize.File, stats *store.Stats) error {
	sheet := "Statistics"
	index, err := f.NewSheet(sheet)
	if err != nil {
		return err
	}
	f.SetActiveSheet(index)

	f.SetCellValue(sheet, "A1", "Metric")
	f.SetCellValue(sheet, "B1", "Value")

	f.SetCellValue(sheet, "A2", "TotalAnomalies")
	f.SetCellValue(sheet, "B2", stats.TotalAnomalies)

	row := 3
	for k, v := range stats.ByType {
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("ByType_%s", k))
		f.SetCellValue(sheet, fmt.Sprintf("B%d", row), v)
		row++
	}
	for k, v := range stats.BySpecimen {
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("BySpecimen_%s", k))
		f.SetCellValue(sheet, fmt.Sprintf("B%d", row), v)
		row++
	}

	f.SetColWidth(sheet, "A", "A", 25)
	f.SetColWidth(sheet, "B", "B", 15)

	return nil
}

// ExportAnomalies exports anomalies to file (auto-detect format by extension)
func ExportAnomalies(anomalies []engine.Anomaly, filename string) error {
	exporter := getExporterByFilename(filename)
	return exporter.Export(anomalies, filename)
}

// ExportTimeline exports timeline nodes to file
func ExportTimeline(nodes []store.TimelineNode, filename string) error {
	exporter := getExporterByFilename(filename)
	return exporter.Export(nodes, filename)
}

// ExportStatsReport exports statistics report to file
func ExportStatsReport(stats *store.Stats, filename string) error {
	exporter := getExporterByFilename(filename)
	return exporter.Export(stats, filename)
}

func getExporterByFilename(filename string) Exporter {
	ext := getFileExtension(filename)
	switch ext {
	case "csv":
		return NewCSVExporter()
	case "xlsx", "xls":
		return NewExcelExporter()
	default:
		return NewJSONExporter()
	}
}

func getFileExtension(filename string) string {
	for i := len(filename) - 1; i >= 0; i-- {
		if filename[i] == '.' {
			return filename[i+1:]
		}
	}
	return ""
}