package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	// Color scheme
	primaryColor   = lipgloss.Color("62")
	secondaryColor = lipgloss.Color("240")
	successColor   = lipgloss.Color("86")
	errorColor     = lipgloss.Color("196")
	warningColor   = lipgloss.Color("214")
	
	// Base styles
	baseStyle = lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		Padding(1).
		Margin(1)
	
	titleStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("211"))
	
	subtitleStyle = lipgloss.NewStyle().
		Foreground(secondaryColor)
	
	labelStyle = lipgloss.NewStyle().
		Foreground(successColor).
		Bold(true)
	
	errorStyle = lipgloss.NewStyle().
		Foreground(errorColor).
		Bold(true)
	
	successStyle = lipgloss.NewStyle().
		Foreground(successColor)
	
	instructionStyle = lipgloss.NewStyle().
		Foreground(secondaryColor)
	
	panelStyle = lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		Padding(0, 1)
	
	activePanelStyle = panelStyle.Copy().
		BorderForeground(primaryColor)
	
	inactivePanelStyle = panelStyle.Copy().
		BorderForeground(secondaryColor)
)

// View renders the TUI
func (m Model) View() string {
	if m.width == 0 || m.height == 0 {
		return "Initializing..."
	}

	switch m.state {
	case StateInput:
		return m.renderMainView()
	case StateResult:
		return m.renderMainView()
	case StateError:
		return m.renderError()
	case StateConfigEdit:
		return m.renderConfigEdit()
	case StateTableList:
		return m.renderTableListView()
	case StateHelp:
		return m.renderHelp()
	case StateCellDetail:
		return m.renderCellDetail()
	default:
		return m.renderMainView()
	}
}

// renderMainView renders the main three-panel view
func (m Model) renderMainView() string {
	if m.viewMode == ViewModeFullTable && m.state == StateResult {
		return m.renderFullTableView()
	}

	// Calculate layout dimensions
	leftPanelWidth := min(m.width/4, 25)
	middlePanelWidth := min(m.width/3, 30)
	rightPanelWidth := m.width - leftPanelWidth - middlePanelWidth - 6
	panelHeight := m.height - 4

	// Left panel - Configuration
	leftPanel := m.renderConfigPanel(leftPanelWidth, panelHeight)
	
	// Middle panel - Table list
	middlePanel := m.renderTablePanel(middlePanelWidth, panelHeight)
	
	// Right panel - Query and results
	rightPanel := m.renderQueryPanel(rightPanelWidth, panelHeight)

	// Combine panels horizontally
	return lipgloss.JoinHorizontal(
		lipgloss.Top,
		leftPanel,
		middlePanel,
		rightPanel,
	)
}

// renderConfigPanel renders the configuration panel
func (m Model) renderConfigPanel(width, height int) string {
	var style lipgloss.Style
	if m.state == StateConfigEdit {
		style = activePanelStyle.Copy()
	} else {
		style = inactivePanelStyle.Copy()
	}
	
	style = style.Width(width).Height(height)

	title := titleStyle.Render("⚙️ 配置")
	
	// Server URL display/edit
	serverLabel := labelStyle.Render("服务器:")
	var serverValue string
	if m.configEditing && m.focusedConfig == 0 {
		serverValue = m.serverInput.View()
	} else {
		serverValue = subtitleStyle.Render(m.serverURL)
	}
	
	// Database path display/edit
	dbLabel := labelStyle.Render("数据库:")
	var dbValue string
	if m.configEditing && m.focusedConfig == 1 {
		dbValue = m.dbInput.View()
	} else {
		dbPath := m.dbPath
		if dbPath == "" {
			dbPath = "未指定"
		}
		dbValue = subtitleStyle.Render(dbPath)
	}

	// Quick commands
	quickCmds := m.renderQuickCommands()
	
	// Status messages
	var statusMsg string
	if m.successMsg != "" {
		statusMsg = successStyle.Render("✓ " + m.successMsg)
	} else if m.errorMsg != "" {
		statusMsg = errorStyle.Render("✗ " + m.errorMsg)
	}

	// Instructions using help component
	instructions := m.help.View(m.getContextualKeyMap())

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		"",
		serverLabel,
		serverValue,
		"",
		dbLabel,
		dbValue,
		"",
		quickCmds,
		"",
		statusMsg,
		"",
		instructions,
	)

	return style.Render(content)
}

// renderTablePanel renders the table list panel
func (m Model) renderTablePanel(width, height int) string {
	style := inactivePanelStyle.Copy().Width(width).Height(height)
	
	title := titleStyle.Render("📋 数据库表")
	
	var content string
	if len(m.tables) == 0 {
		content = subtitleStyle.Render("请先连接数据库")
	} else {
		// Show simplified table list
		var tableItems []string
		for i, table := range m.tables {
			prefix := "  "
			if i < 9 {
				prefix = fmt.Sprintf("%d ", i+1)
			}
			tableItems = append(tableItems, prefix + table.Name)
		}
		content = strings.Join(tableItems, "\n")
	}

	fullContent := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		"",
		content,
	)

	return style.Render(fullContent)
}

// renderQueryPanel renders the query and results panel
func (m Model) renderQueryPanel(width, height int) string {
	style := activePanelStyle.Copy().Width(width).Height(height)
	
	title := titleStyle.Render("💻 SQL 查询")
	
	// SQL input area
	sqlLabel := labelStyle.Render("SQL 查询:")
	sqlInput := m.sqlInput.View()
	
	// Results area
	var resultsContent string
	if m.state == StateResult && m.lastResponse != nil {
		resultsContent = m.renderTableResults()
	} else {
		resultsContent = subtitleStyle.Render("执行查询以查看结果")
	}

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		"",
		sqlLabel,
		sqlInput,
		"",
		labelStyle.Render("查询结果:"),
		resultsContent,
	)

	return style.Render(content)
}

// renderQuickCommands renders the quick commands section
func (m Model) renderQuickCommands() string {
	title := labelStyle.Render("快捷命令:")
	
	commands := GetQuickCommands()
	var cmdItems []string
	for i, cmd := range commands[:min(len(commands), 6)] {
		cmdItems = append(cmdItems, fmt.Sprintf("%d. %s", i+1, cmd.Label))
	}
	
	content := strings.Join(cmdItems, "\n")
	
	return lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		content,
	)
}

// renderTableResults renders the table results
func (m Model) renderTableResults() string {
	if m.lastResponse == nil || len(m.lastResponse.Columns) == 0 {
		return subtitleStyle.Render("无数据")
	}

	// Simple table view for TUI
	return m.table.View()
}

// renderFullTableView renders the full-screen table view
func (m Model) renderFullTableView() string {
	style := baseStyle.Copy().
		Width(m.width - 2).
		Height(m.height - 2).
		BorderForeground(primaryColor)

	title := titleStyle.Render("📊 查询结果 (全屏)")
	
	var content string
	if m.lastResponse != nil {
		content = m.table.View()
	} else {
		content = subtitleStyle.Render("无数据")
	}
	
	instructions := m.help.View(m.getContextualKeyMap())

	fullContent := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		"",
		content,
		"",
		instructions,
	)

	return style.Render(fullContent)
}

// renderError renders error messages
func (m Model) renderError() string {
	style := baseStyle.Copy().
		BorderForeground(errorColor).
		Width(min(m.width-4, 80)).
		Height(min(m.height-4, 20))

	title := errorStyle.Render("❌ 错误")
	
	errorMsg := lipgloss.NewStyle().
		Foreground(errorColor).
		Render(m.errorMsg)

	instructions := m.help.View(m.getContextualKeyMap())

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		"",
		errorMsg,
		"",
		instructions,
	)

	return style.Render(content)
}

// renderConfigEdit renders the config editing form
func (m Model) renderConfigEdit() string {
	style := baseStyle.Copy().
		BorderForeground(warningColor).
		Width(min(m.width-4, 80)).
		Height(min(m.height-4, 20))

	title := lipgloss.NewStyle().
		Foreground(warningColor).
		Bold(true).
		Render("⚙️ 编辑配置")

	serverLabel := labelStyle.Render("服务器 URL:")
	serverInput := m.serverInput.View()
	
	dbLabel := labelStyle.Render("数据库路径:")
	dbInput := m.dbInput.View()

	instructions := m.help.View(m.getContextualKeyMap())

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		"",
		serverLabel,
		serverInput,
		"",
		dbLabel,
		dbInput,
		"",
		instructions,
	)

	return style.Render(content)
}

// renderTableListView renders the full table list view
func (m Model) renderTableListView() string {
	style := baseStyle.Copy().
		BorderForeground(primaryColor).
		Width(m.width - 4).
		Height(m.height - 4)

	title := titleStyle.Render("📋 数据库表列表")
	
	content := m.tableList.View()
	
	instructions := m.help.View(m.getContextualKeyMap())

	fullContent := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		"",
		content,
		"",
		instructions,
	)

	return style.Render(fullContent)
}

// renderHelp renders the help screen
func (m Model) renderHelp() string {
	style := baseStyle.Copy().
		BorderForeground(primaryColor).
		Width(min(m.width-4, 100)).
		Height(min(m.height-4, 30))

	title := titleStyle.Render("❓ 帮助信息")
	
	// Use help component to show all available keys
	m.help.ShowAll = true
	
	helpContent := m.help.View(m.keys)
	
	additionalInfo := `
快捷命令:
  .tables     列出所有表
  .schema     显示数据库模式
  .databases  列出数据库
  .indexes    列出索引

状态说明:
  - 输入状态: 编辑和执行SQL查询
  - 结果状态: 查看查询结果
  - 配置状态: 编辑服务器和数据库设置
  - 表列表: 浏览数据库表
`

	instructions := m.help.View(m.getContextualKeyMap())

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		"",
		helpContent,
		additionalInfo,
		"",
		instructions,
	)

	return style.Render(content)
}

// renderCellDetail renders the cell detail view
func (m Model) renderCellDetail() string {
	style := baseStyle.Copy().
		BorderForeground(primaryColor).
		Width(min(m.width-4, 120)).
		Height(min(m.height-4, 40))

	title := titleStyle.Render("🔍 单元格详情 - " + m.cellDetailColumn)
	
	content := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(secondaryColor).
		Padding(1).
		Width(min(m.width-10, 110)).
		Height(min(m.height-12, 30)).
		Render(m.cellDetailContent)

	instructions := m.help.View(m.getContextualKeyMap())

	fullContent := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		"",
		content,
		"",
		instructions,
	)

	return style.Render(fullContent)
}
