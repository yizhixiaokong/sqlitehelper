package tui

import (
	"fmt"
	"strings"
	"encoding/json"
	"encoding/csv"
	"os"
	"time"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"

	"sqlitehelper/pkg/types"
)

// executeCurrentQuery executes the current SQL query
func (m Model) executeCurrentQuery() tea.Cmd {
	dbPath := m.dbPath
	if dbPath == "" {
		return func() tea.Msg {
			return queryError{error: "数据库路径不能为空"}
		}
	}

	sqlQuery := strings.TrimSpace(m.sqlInput.Value())
	if sqlQuery == "" {
		return func() tea.Msg {
			return queryError{error: "SQL 查询不能为空"}
		}
	}

	return func() tea.Msg {
		response, err := m.client.ExecuteQuery(dbPath, sqlQuery, nil)
		if err != nil {
			return queryError{error: err.Error()}
		}
		return queryResult{response: response}
	}
}

// loadTables loads the list of tables from the database
func (m Model) loadTables() tea.Cmd {
	dbPath := m.dbPath
	if dbPath == "" {
		return nil
	}

	return func() tea.Msg {
		// Load tables using .tables command
		response, err := m.client.ExecuteQuery(dbPath, ".tables", nil)
		if err != nil {
			return tablesLoadError{error: err.Error()}
		}

		var tables []TableInfo
		if response.Rows != nil {
			for _, row := range response.Rows {
					if len(row) > 0 {
						tableName := fmt.Sprintf("%v", row[0])
						tables = append(tables, TableInfo{
							Name: tableName,
							Desc: "数据表",
						})
					}
				}
		}

		return tablesLoaded{tables: tables}
	}
}

// setupTable sets up the table with query results
func (m *Model) setupTable(response *types.QueryResponse) {
	if response == nil || response.Columns == nil {
		return
	}

	// Create columns
	columns := make([]table.Column, len(response.Columns))
	for i, col := range response.Columns {
		columns[i] = table.Column{
			Title: col,
			Width: calculateColumnWidth(col, response.Rows, i),
		}
	}

	// Create rows
	rows := make([]table.Row, len(response.Rows))
	for i, row := range response.Rows {
		tableRow := make(table.Row, len(row))
		for j, val := range row {
			tableRow[j] = formatCellValue(val)
		}
		rows[i] = tableRow
	}

	m.table.SetColumns(columns)
	m.table.SetRows(rows)
}

// calculateColumnWidth calculates the optimal width for a column
func calculateColumnWidth(columnName string, rows [][]interface{}, columnIndex int) int {
	maxWidth := len(columnName)
	
	// Check first 20 rows to determine width
	checkRows := min(len(rows), 20)
	for i := 0; i < checkRows; i++ {
		if columnIndex < len(rows[i]) {
			cellValue := formatCellValue(rows[i][columnIndex])
			if len(cellValue) > maxWidth {
				maxWidth = len(cellValue)
			}
		}
	}
	
	// Apply reasonable limits
	if maxWidth < 8 {
		maxWidth = 8
	} else if maxWidth > 40 {
		maxWidth = 40
	}
	
	return maxWidth
}

// formatCellValue formats a cell value for display
func formatCellValue(value interface{}) string {
	if value == nil {
		return "NULL"
	}
	
	switch v := value.(type) {
	case string:
		if len(v) > 100 {
			return v[:97] + "..."
		}
		return v
	case []byte:
		s := string(v)
		if len(s) > 100 {
			return s[:97] + "..."
		}
		return s
	default:
		str := fmt.Sprintf("%v", v)
		if len(str) > 100 {
			return str[:97] + "..."
		}
		return str
	}
}

// exportData exports the current query results
func (m Model) exportData(format string) tea.Cmd {
	if m.lastResponse == nil {
		return func() tea.Msg {
			return exportError{error: "没有可导出的数据"}
		}
	}

	return func() tea.Msg {
		timestamp := time.Now().Format("20060102_150405")
		
		switch format {
		case "csv":
			filename := fmt.Sprintf("query_results_%s.csv", timestamp)
			err := m.exportToCSV(filename)
			if err != nil {
				return exportError{error: err.Error()}
			}
			return exportComplete{format: "CSV", filename: filename}
			
		case "json":
			filename := fmt.Sprintf("query_results_%s.json", timestamp)
			err := m.exportToJSON(filename)
			if err != nil {
				return exportError{error: err.Error()}
			}
			return exportComplete{format: "JSON", filename: filename}
			
		default:
			return exportError{error: "不支持的导出格式"}
		}
	}
}

// exportToCSV exports data to CSV format
func (m Model) exportToCSV(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("创建文件失败: %v", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write headers
	if err := writer.Write(m.lastResponse.Columns); err != nil {
		return fmt.Errorf("写入表头失败: %v", err)
	}

	// Write data rows
	for _, row := range m.lastResponse.Rows {
		record := make([]string, len(row))
		for i, val := range row {
			if val == nil {
				record[i] = ""
			} else {
				record[i] = fmt.Sprintf("%v", val)
			}
		}
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("写入数据行失败: %v", err)
		}
	}

	return nil
}

// exportToJSON exports data to JSON format
func (m Model) exportToJSON(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("创建文件失败: %v", err)
	}
	defer file.Close()

	// Create structured data
	data := map[string]interface{}{
		"columns": m.lastResponse.Columns,
		"rows":    m.lastResponse.Rows,
		"count":   len(m.lastResponse.Rows),
		"exported_at": time.Now().Format(time.RFC3339),
	}

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	
	if err := encoder.Encode(data); err != nil {
		return fmt.Errorf("编码JSON失败: %v", err)
	}

	return nil
}

// setQuickCommand sets a predefined SQL command
func (m *Model) setQuickCommand(index int) {
	commands := GetQuickCommands()
	if index >= 0 && index < len(commands) {
		m.sqlInput.SetValue(commands[index].SQL)
		m.currentQuery = commands[index].SQL
	}
}

// selectTableByIndex selects a table by its index
func (m *Model) selectTableByIndex(index int) tea.Cmd {
	if index >= 0 && index < len(m.tables) {
		table := m.tables[index]
		sql := fmt.Sprintf("SELECT * FROM `%s` LIMIT 100;", table.Name)
		m.sqlInput.SetValue(sql)
		m.currentQuery = sql
		m.state = StateInput
		return m.executeCurrentQuery()
	}
	return nil
}

// clearMessages clears success and error messages
func (m *Model) clearMessages() {
	m.successMsg = ""
	m.errorMsg = ""
}
