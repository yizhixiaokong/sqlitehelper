package tui

import (
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/help"

	"sqlitehelper/internal/client"
	"sqlitehelper/pkg/types"
)

// State represents the current state of the TUI
type State int

const (
	StateInput State = iota
	StateResult
	StateError
	StateConfigEdit
	StateTableList
	StateHelp
	StateCellDetail
)

// ViewMode represents the current view layout
type ViewMode int

const (
	ViewModeNormal ViewMode = iota  // 正常三栏布局
	ViewModeFullTable               // 全屏表格视图
)

// Model represents the TUI model
type Model struct {
	state         State
	viewMode      ViewMode
	serverURL     string
	dbPath        string
	
	// Input components
	serverInput   textinput.Model
	dbInput       textinput.Model
	sqlInput      textarea.Model
	
	// Display components
	table         table.Model
	tableList     list.Model
	help          help.Model
	keys          KeyMap
	
	// Data
	tables        []TableInfo
	currentQuery  string
	lastResponse  *types.QueryResponse
	
	// State management
	errorMsg      string
	successMsg    string
	client        *client.Client
	
	// Layout
	width         int
	height        int
	
	// Focus management
	configEditing bool
	focusedConfig int   // 0 = server, 1 = db
	
	// Cell detail view
	cellDetailContent string
	cellDetailColumn  string
	cellDetailVisible bool
	
	// Export state
	exportFormat  string // "csv" or "json"
}

// TableInfo represents information about a database table
type TableInfo struct {
	Name   string
	Schema string
	Desc   string
}

// Implement list.Item interface
func (t TableInfo) FilterValue() string {
	return t.Name
}

func (t TableInfo) Title() string {
	return t.Name
}

func (t TableInfo) Description() string {
	return t.Desc
}

// Message types for async operations
type queryResult struct {
	response *types.QueryResponse
}

type queryError struct {
	error string
}

type tablesLoaded struct {
	tables []TableInfo
}

type tablesLoadError struct {
	error string
}

type exportComplete struct {
	format   string
	filename string
}

type exportError struct {
	error string
}

// QuickCommand represents a predefined SQL command
type QuickCommand struct {
	Label       string
	SQL         string
	Description string
}

// GetQuickCommands returns a list of predefined quick commands
func GetQuickCommands() []QuickCommand {
	return []QuickCommand{
		{".tables", ".tables", "列出所有表"},
		{".schema", ".schema", "显示数据库模式"},
		{".databases", ".databases", "列出数据库"},
		{".indexes", ".indexes", "列出索引"},
		{"SELECT 示例", "SELECT * FROM sqlite_master LIMIT 10;", "查看系统表"},
		{"COUNT 示例", "SELECT name, sql FROM sqlite_master WHERE type='table';", "查看表定义"},
	}
}
