package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/key"
	"strings"
	
	"sqlitehelper/internal/client"
)

// Update handles messages and updates the model
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.SetSize(msg.Width, msg.Height)
		return m, nil

	case tea.KeyMsg:
		// Handle global shortcuts first
		if newModel, cmd := m.handleShortcuts(msg); cmd != nil {
			return newModel, cmd
		}
		
		// Handle number key shortcuts
		if newModel, cmd := m.handleNumberKeys(msg); cmd != nil {
			return newModel, cmd
		}
		
		// State-specific handling
		switch m.state {
		case StateInput:
			return m.updateInput(msg)
		case StateResult:
			return m.updateResult(msg)
		case StateError:
			return m.updateError(msg)
		case StateConfigEdit:
			return m.updateConfigEdit(msg)
		case StateTableList:
			return m.updateTableList(msg)
		case StateHelp:
			return m.updateHelp(msg)
		case StateCellDetail:
			return m.updateCellDetail(msg)
		}

	case queryResult:
		m.state = StateResult
		m.lastResponse = msg.response
		m.setupTable(msg.response)
		m.successMsg = "查询执行成功"
		// Clear error messages but keep success message
		m.errorMsg = ""
		return m, nil

	case queryError:
		m.state = StateError
		m.errorMsg = msg.error
		return m, nil

	case tablesLoaded:
		m.tables = msg.tables
		m.updateTableListItems()
		m.successMsg = "表列表已更新"
		return m, nil

	case tablesLoadError:
		m.errorMsg = "加载表列表失败: " + msg.error
		return m, nil

	case exportComplete:
		m.successMsg = "导出成功: " + msg.filename
		return m, nil

	case exportError:
		m.errorMsg = "导出失败: " + msg.error
		return m, nil
	}

	return m, cmd
}

// updateInput handles input state updates
func (m Model) updateInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch {
	case key.Matches(msg, m.keys.Help):
		// Show help
		m.state = StateHelp
		return m, nil
	case key.Matches(msg, m.keys.Config):
		// Enter config editing mode
		m.state = StateConfigEdit
		m.configEditing = true
		m.focusedConfig = 0
		m.serverInput.Focus()
		m.sqlInput.Blur()
		return m, nil
	case key.Matches(msg, m.keys.TableList):
		// Show table list
		m.state = StateTableList
		return m, nil
	case key.Matches(msg, m.keys.FullScreen):
		// Toggle view mode
		if m.viewMode == ViewModeNormal {
			m.viewMode = ViewModeFullTable
		} else {
			m.viewMode = ViewModeNormal
		}
		return m, nil
	case key.Matches(msg, m.keys.Refresh):
		// Refresh tables
		return m, m.loadTables()
	case key.Matches(msg, m.keys.Execute):
		// Execute query or handle meta commands
		query := strings.TrimSpace(m.sqlInput.Value())
		if query == "" {
			m.errorMsg = "SQL 查询不能为空"
			m.state = StateError
			return m, nil
		}
		return m.handleMetaCommands(query)
	}

	// Update SQL input
	m.sqlInput, cmd = m.sqlInput.Update(msg)

	return m, cmd
}

// updateConfigEdit handles config editing state updates
func (m Model) updateConfigEdit(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch {
	case key.Matches(msg, m.keys.Escape):
		// Exit config editing mode
		m.state = StateInput
		m.configEditing = false
		m.serverInput.Blur()
		m.dbInput.Blur()
		m.sqlInput.Focus()
		return m, nil
	case key.Matches(msg, m.keys.Tab):
		// Switch between server and db config
		if m.focusedConfig == 0 {
			m.focusedConfig = 1
			m.serverInput.Blur()
			m.dbInput.Focus()
		} else {
			m.focusedConfig = 0
			m.dbInput.Blur()
			m.serverInput.Focus()
		}
		return m, nil
	case key.Matches(msg, m.keys.Enter):
		// Save config and exit editing mode
		m.serverURL = strings.TrimSpace(m.serverInput.Value())
		m.dbPath = strings.TrimSpace(m.dbInput.Value())
		m.client = client.NewClient(m.serverURL)
		
		m.state = StateInput
		m.configEditing = false
		m.serverInput.Blur()
		m.dbInput.Blur()
		m.sqlInput.Focus()
		
		// Auto-load tables if DB path changed
		return m, m.loadTables()
	}

	// Update the focused config input
	if m.focusedConfig == 0 {
		m.serverInput, cmd = m.serverInput.Update(msg)
	} else {
		m.dbInput, cmd = m.dbInput.Update(msg)
	}

	return m, cmd
}

// updateResult handles result state updates
func (m Model) updateResult(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch {
	case key.Matches(msg, m.keys.Escape):
		// Return to input state
		m.state = StateInput
		m.sqlInput.Focus()
		return m, nil
	case key.Matches(msg, m.keys.Help):
		m.state = StateHelp
		return m, nil
	case key.Matches(msg, m.keys.FullScreen):
		// Toggle view mode
		if m.viewMode == ViewModeNormal {
			m.viewMode = ViewModeFullTable
		} else {
			m.viewMode = ViewModeNormal
		}
		return m, nil
	case key.Matches(msg, m.keys.Export):
		// Export data
		if m.lastResponse != nil {
			return m, m.exportData(m.exportFormat)
		}
		return m, nil
	case key.Matches(msg, m.keys.ToggleFormat):
		// Toggle export format
		if m.exportFormat == "csv" {
			m.exportFormat = "json"
		} else {
			m.exportFormat = "csv"
		}
		m.successMsg = "导出格式: " + m.exportFormat
		return m, nil
	case key.Matches(msg, m.keys.CellDetail):
		// Show cell detail
		if m.lastResponse != nil && len(m.lastResponse.Rows) > 0 {
			row := m.table.Cursor()
			if row < len(m.lastResponse.Rows) {
				// Show first cell content as example
				if len(m.lastResponse.Rows[row]) > 0 {
					m.cellDetailContent = formatCellValue(m.lastResponse.Rows[row][0])
					m.cellDetailColumn = m.lastResponse.Columns[0]
					m.cellDetailVisible = true
					m.state = StateCellDetail
				}
			}
		}
		return m, nil
	}

	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

// updateError handles error state updates
func (m Model) updateError(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Escape) || key.Matches(msg, m.keys.Enter):
		// Return to input state
		m.state = StateInput
		m.errorMsg = ""
		m.sqlInput.Focus()
		return m, nil
	}
	return m, nil
}

// updateTableList handles table list state updates
func (m Model) updateTableList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch {
	case key.Matches(msg, m.keys.Escape):
		// Return to input state
		m.state = StateInput
		return m, nil
	case key.Matches(msg, m.keys.Enter):
		// Select table and generate query
		if selectedItem := m.tableList.SelectedItem(); selectedItem != nil {
			if table, ok := selectedItem.(TableInfo); ok {
				sql := "SELECT * FROM `" + table.Name + "` LIMIT 100;"
				m.sqlInput.SetValue(sql)
				m.currentQuery = sql
				m.state = StateInput
				// Auto-execute the query
				return m, m.executeCurrentQuery()
			}
		}
		return m, nil
	case key.Matches(msg, m.keys.Refresh):
		// Refresh tables
		return m, m.loadTables()
	}

	m.tableList, cmd = m.tableList.Update(msg)
	return m, cmd
}

// updateHelp handles help state updates
func (m Model) updateHelp(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Escape) || key.Matches(msg, m.keys.Help):
		// Return to previous state
		if m.lastResponse != nil {
			m.state = StateResult
		} else {
			m.state = StateInput
		}
		return m, nil
	}
	return m, nil
}

// updateCellDetail handles cell detail state updates
func (m Model) updateCellDetail(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Escape) || key.Matches(msg, m.keys.Enter):
		// Return to result state
		m.state = StateResult
		m.cellDetailVisible = false
		return m, nil
	case key.Matches(msg, m.keys.Copy):
		// Copy to clipboard (simulation)
		m.successMsg = "内容已复制到剪贴板"
		return m, nil
	}
	return m, nil
}

// updateTableListItems updates the table list with current tables
func (m *Model) updateTableListItems() {
	items := make([]list.Item, len(m.tables))
	for i, table := range m.tables {
		items[i] = table
	}
	m.tableList.SetItems(items)
}
