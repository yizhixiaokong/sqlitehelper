package tui

import (
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/help"
	tea "github.com/charmbracelet/bubbletea"

	"sqlitehelper/internal/client"
)

// NewModel creates a new TUI model
func NewModel(serverURL, dbPath string) Model {
	// Load saved config
	config, _ := LoadConfig()
	
	// Use provided parameters or fall back to config
	if serverURL == "" {
		serverURL = config.ServerURL
	}
	if dbPath == "" {
		dbPath = config.DatabasePath
	}

	// Server URL input
	serverInput := textinput.New()
	serverInput.Placeholder = "输入服务器 URL..."
	serverInput.CharLimit = 256
	serverInput.Width = 50
	serverInput.SetValue(serverURL)

	// Database path input
	dbInput := textinput.New()
	dbInput.Placeholder = "输入 SQLite 数据库路径..."
	dbInput.CharLimit = 256
	dbInput.Width = 50
	dbInput.SetValue(dbPath)

	// SQL query textarea
	sqlInput := textarea.New()
	sqlInput.Placeholder = "输入 SQL 查询..."
	sqlInput.SetWidth(50)
	sqlInput.SetHeight(3)
	sqlInput.SetValue(config.LastQuery)
	sqlInput.Focus() // Focus on SQL input by default

	// Table for results
	t := table.New(
		table.WithFocused(true),
		table.WithHeight(10),
	)

	// Table list
	tableList := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	tableList.Title = "数据库表"
	tableList.SetShowStatusBar(false)
	tableList.SetFilteringEnabled(true)
	tableList.SetShowHelp(false)

	// Help component
	helpComponent := help.New()
	helpComponent.ShowAll = false  // Start with compact view

	// Key bindings
	keys := DefaultKeyMap()

	model := Model{
		state:         StateInput,
		viewMode:      ViewModeNormal,
		serverURL:     serverURL,
		dbPath:        dbPath,
		serverInput:   serverInput,
		dbInput:       dbInput,
		sqlInput:      sqlInput,
		table:         t,
		tableList:     tableList,
		help:          helpComponent,
		keys:          keys,
		client:        client.NewClient(serverURL),
		tables:        []TableInfo{},
		configEditing: false,
		focusedConfig: 0,
		exportFormat:  config.ExportFormat,
	}

	// Apply config dimensions if available
	if config.WindowWidth > 0 && config.WindowHeight > 0 {
		model.SetSize(config.WindowWidth, config.WindowHeight)
	}

	return model
}

// Init initializes the model
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		textinput.Blink,
		m.loadTables(), // Auto-load tables if DB path is set
	)
}

// SetSize updates the model size and adjusts components
func (m *Model) SetSize(width, height int) {
	m.width = width
	m.height = height
	
	// Calculate dimensions for different sections
	leftPanelWidth := min(width/4, 25)
	middlePanelWidth := min(width/3, 30)
	rightPanelWidth := width - leftPanelWidth - middlePanelWidth - 4
	
	// Update component sizes
	m.serverInput.Width = min(leftPanelWidth-2, 80)
	m.dbInput.Width = min(leftPanelWidth-2, 80)
	m.sqlInput.SetWidth(min(rightPanelWidth-2, 80))
	
	// Update list and table sizes
	m.tableList.SetSize(middlePanelWidth-2, height-8)
	m.table.SetHeight(min(height-15, 20))
}

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// max returns the maximum of two integers
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
