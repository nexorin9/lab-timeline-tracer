package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"lab-timeline-tracer/internal/logger"
	"lab-timeline-tracer/internal/store"
)

type interactiveModel struct {
	store       *store.Store
	menuIndex   int
	searchQuery string
	results     []string
	history     []string
	reader      *bufio.Reader
}

var menuItems = []string{
	"查询异常记录 (Query Anomalies)",
	"查询时间线 (Query Timeline)",
	"模糊搜索检验单 (Fuzzy Search)",
	"导出报告 (Export Report)",
	"查看统计 (View Statistics)",
	"查询历史 (Query History)",
	"帮助 (Help)",
	"退出 (Exit)",
}

func startInteractiveMode(dbPath string) error {
	db, err := store.NewDB(dbPath)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	defer db.Close()

	s := store.NewStore(db)
	m := &interactiveModel{store: s, reader: bufio.NewReader(os.Stdin)}

	return runInteractive(m)
}

func runInteractive(m *interactiveModel) error {
	fmt.Println("\n===========================================")
	fmt.Println(" 检验采样时间线拼接工具 - 交互模式")
	fmt.Println("===========================================")
	fmt.Println("使用 ↑↓ 导航，Enter 选择，Q 退出")
	fmt.Println()

	showMenu := true
	for {
		if showMenu {
			printMenu(m.menuIndex)
			showMenu = false
		}

		fmt.Print("> ")
		input, err := m.reader.ReadString('\n')
		if err != nil {
			continue
		}
		input = strings.TrimSpace(input)

		// Handle arrow keys and regular input
		switch input {
		case "up", "k", "\033[A":
			if m.menuIndex > 0 {
				m.menuIndex--
				showMenu = true
			}
		case "down", "j", "\033[B":
			if m.menuIndex < len(menuItems)-1 {
				m.menuIndex++
				showMenu = true
			}
		case "q", "Q", "quit", "exit":
			fmt.Println("\n再见！")
			return nil
		case "":
			// Enter pressed - execute selected option
			showMenu = true
			if err := executeMenuItem(m); err != nil {
				fmt.Printf("\n错误: %v\n", err)
				m.results = nil
				showMenu = true
			}
			if m.menuIndex == len(menuItems)-1 {
				return nil
			}
			m.results = nil
		case "h", "H", "help", "?":
			showMenu = true
			m.menuIndex = len(menuItems) - 2 // Help index
		default:
			// Check if it's a search query
			if strings.HasPrefix(input, "/") || strings.HasPrefix(input, "s ") {
				m.searchQuery = strings.TrimPrefix(input, "/")
				m.searchQuery = strings.TrimPrefix(m.searchQuery, "s ")
				if m.searchQuery != "" {
					performSearch(m)
					showMenu = true
				}
			}
		}
	}
}

func printMenu(selected int) {
	fmt.Println("\n-------------------------------------------")
	for i, item := range menuItems {
		prefix := "    "
		if i == selected {
			prefix = "  ● "
		} else {
			prefix = "    "
		}
		fmt.Printf("%s%s\n", prefix, item)
	}
	fmt.Println("-------------------------------------------")

	if len(m.results) > 0 {
		for _, r := range m.results {
			fmt.Println(r)
		}
	}
}

func executeMenuItem(m *interactiveModel) error {
	switch m.menuIndex {
	case 0: // Query Anomalies
		return queryAnomalies(m)
	case 1: // Query Timeline
		return queryTimeline(m)
	case 2: // Fuzzy Search
		return fuzzySearch(m)
	case 3: // Export Report
		return exportReport(m)
	case 4: // View Statistics
		return viewStats(m)
	case 5: // Query History
		return viewHistory(m)
	case 6: // Help
		return showHelp(m)
	case 7: // Exit
		return nil
	}
	return nil
}

func queryAnomalies(m *interactiveModel) error {
	anomalies, err := m.store.AnomalyRepo().FindAll()
	if err != nil {
		return err
	}

	data, _ := json.MarshalIndent(anomalies, "", "  ")
	result := fmt.Sprintf("找到 %d 条异常记录:", len(anomalies))
	m.addToHistory("查询异常记录")
	m.results = []string{result, string(data)}
	return nil
}

func queryTimeline(m *interactiveModel) error {
	events, err := m.store.ScanEventRepo().FindAll()
	if err != nil {
		return err
	}

	specimens := make(map[string]bool)
	for _, e := range events {
		specimens[e.SpecimenID] = true
	}

	if len(specimens) == 0 {
		m.results = []string{"没有检验单数据"}
		return nil
	}

	// Get timeline for first specimen
	for id := range specimens {
		events, err := m.store.ScanEventRepo().FindBySpecimenID(id)
		if err != nil {
			return err
		}
		data, _ := json.MarshalIndent(events, "", "  ")
		result := fmt.Sprintf("检验单 %s 时间线 (%d 条事件):", id, len(events))
		m.addToHistory("查询时间线: " + id)
		m.results = []string{result, string(data)}
		break
	}
	return nil
}

func fuzzySearch(m *interactiveModel) error {
	events, err := m.store.ScanEventRepo().FindAll()
	if err != nil {
		return err
	}

	specimens := make(map[string]bool)
	for _, e := range events {
		specimens[e.SpecimenID] = true
	}

	var matched []string
	for id := range specimens {
		matched = append(matched, id)
	}

	result := fmt.Sprintf("找到 %d 个检验单:", len(matched))
	m.addToHistory("模糊搜索")
	m.results = []string{result}
	for _, id := range matched {
		m.results = append(m.results, id)
	}
	return nil
}

func performSearch(m *interactiveModel) {
	events, err := m.store.ScanEventRepo().FindAll()
	if err != nil {
		m.results = []string{fmt.Sprintf("搜索失败: %v", err)}
		return
	}

	specimens := make(map[string]bool)
	for _, e := range events {
		specimens[e.SpecimenID] = true
	}

	query := strings.ToLower(m.searchQuery)
	var matched []string
	for id := range specimens {
		if strings.Contains(strings.ToLower(id), query) {
			matched = append(matched, id)
		}
	}

	result := fmt.Sprintf("搜索 '%s' 找到 %d 个检验单:", m.searchQuery, len(matched))
	m.results = []string{result}
	for _, id := range matched {
		m.results = append(m.results, id)
	}
	if len(matched) == 0 {
		m.results = append(m.results, "(无匹配结果)")
	}
}

func exportReport(m *interactiveModel) error {
	data, err := m.store.ExportAnomaliesJSON()
	if err != nil {
		return err
	}

	m.addToHistory("导出报告")
	m.results = []string{"报告已生成:", string(data)}
	return nil
}

func viewStats(m *interactiveModel) error {
	stats, err := m.store.GetStats()
	if err != nil {
		return err
	}

	data, _ := json.MarshalIndent(stats, "", "  ")
	m.addToHistory("查看统计")
	m.results = []string{"统计数据:", string(data)}
	return nil
}

func viewHistory(m *interactiveModel) error {
	if len(m.history) == 0 {
		m.results = []string{"暂无查询历史"}
		return nil
	}
	m.results = []string{"最近查询历史:"}
	for _, h := range m.history {
		m.results = append(m.results, h)
	}
	return nil
}

func showHelp(m *interactiveModel) error {
	m.results = []string{
		"帮助信息:",
		"  ↑↓ 或 k/j - 导航菜单",
		"  Enter 或 Space - 选择选项",
		"  Q 或 quit - 退出程序",
		"  /search 或 s <关键词> - 搜索检验单",
		"  查询异常和时间线后会自动保存到历史",
	}
	return nil
}

func (m *interactiveModel) addToHistory(action string) {
	m.history = append(m.history, action)
	if len(m.history) > 10 {
		m.history = m.history[len(m.history)-10:]
	}
	logger.Debug("Added to history: %s", action)
}
