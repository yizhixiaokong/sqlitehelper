package tui

import "github.com/charmbracelet/bubbles/key"

// KeyMap represents the key bindings for the TUI
type KeyMap struct {
	// Global keys
	Quit    key.Binding
	Help    key.Binding
	Save    key.Binding
	
	// Navigation keys
	Up      key.Binding
	Down    key.Binding
	Left    key.Binding
	Right   key.Binding
	Enter   key.Binding
	Escape  key.Binding
	Tab     key.Binding
	
	// Function keys
	Config      key.Binding
	TableList   key.Binding
	FullScreen  key.Binding
	Refresh     key.Binding
	
	// Query execution
	Execute     key.Binding
	
	// Result view
	Export      key.Binding
	ToggleFormat key.Binding
	CellDetail  key.Binding
	
	// Number keys for shortcuts
	Num1 key.Binding
	Num2 key.Binding
	Num3 key.Binding
	Num4 key.Binding
	Num5 key.Binding
	Num6 key.Binding
	Num7 key.Binding
	Num8 key.Binding
	Num9 key.Binding
	
	// Copy
	Copy key.Binding
}

// DefaultKeyMap returns the default key bindings
func DefaultKeyMap() KeyMap {
	return KeyMap{
		// Global keys
		Quit: key.NewBinding(
			key.WithKeys("ctrl+c"),
			key.WithHelp("ctrl+c", "退出"),
		),
		Help: key.NewBinding(
			key.WithKeys("f1", "?"),
			key.WithHelp("f1/?", "帮助"),
		),
		Save: key.NewBinding(
			key.WithKeys("ctrl+s"),
			key.WithHelp("ctrl+s", "保存配置"),
		),
		
		// Navigation keys
		Up: key.NewBinding(
			key.WithKeys("up", "k"),
			key.WithHelp("↑/k", "上移"),
		),
		Down: key.NewBinding(
			key.WithKeys("down", "j"),
			key.WithHelp("↓/j", "下移"),
		),
		Left: key.NewBinding(
			key.WithKeys("left", "h"),
			key.WithHelp("←/h", "左移"),
		),
		Right: key.NewBinding(
			key.WithKeys("right", "l"),
			key.WithHelp("→/l", "右移"),
		),
		Enter: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "确认/选择"),
		),
		Escape: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "返回/取消"),
		),
		Tab: key.NewBinding(
			key.WithKeys("tab"),
			key.WithHelp("tab", "切换字段"),
		),
		
		// Function keys
		Config: key.NewBinding(
			key.WithKeys("f2"),
			key.WithHelp("f2", "编辑配置"),
		),
		TableList: key.NewBinding(
			key.WithKeys("f3"),
			key.WithHelp("f3", "表列表"),
		),
		FullScreen: key.NewBinding(
			key.WithKeys("f4"),
			key.WithHelp("f4", "全屏切换"),
		),
		Refresh: key.NewBinding(
			key.WithKeys("f5"),
			key.WithHelp("f5", "刷新"),
		),
		
		// Query execution
		Execute: key.NewBinding(
			key.WithKeys("ctrl+enter"),
			key.WithHelp("ctrl+enter", "执行查询"),
		),
		
		// Result view
		Export: key.NewBinding(
			key.WithKeys("e"),
			key.WithHelp("e", "导出数据"),
		),
		ToggleFormat: key.NewBinding(
			key.WithKeys("t"),
			key.WithHelp("t", "切换导出格式"),
		),
		CellDetail: key.NewBinding(
			key.WithKeys("space"),
			key.WithHelp("space", "查看单元格详情"),
		),
		
		// Number keys
		Num1: key.NewBinding(
			key.WithKeys("1"),
			key.WithHelp("1", "快捷选项1"),
		),
		Num2: key.NewBinding(
			key.WithKeys("2"),
			key.WithHelp("2", "快捷选项2"),
		),
		Num3: key.NewBinding(
			key.WithKeys("3"),
			key.WithHelp("3", "快捷选项3"),
		),
		Num4: key.NewBinding(
			key.WithKeys("4"),
			key.WithHelp("4", "快捷选项4"),
		),
		Num5: key.NewBinding(
			key.WithKeys("5"),
			key.WithHelp("5", "快捷选项5"),
		),
		Num6: key.NewBinding(
			key.WithKeys("6"),
			key.WithHelp("6", "快捷选项6"),
		),
		Num7: key.NewBinding(
			key.WithKeys("7"),
			key.WithHelp("7", "快捷选项7"),
		),
		Num8: key.NewBinding(
			key.WithKeys("8"),
			key.WithHelp("8", "快捷选项8"),
		),
		Num9: key.NewBinding(
			key.WithKeys("9"),
			key.WithHelp("9", "快捷选项9"),
		),
		
		// Copy
		Copy: key.NewBinding(
			key.WithKeys("c"),
			key.WithHelp("c", "复制内容"),
		),
	}
}

// InputKeys returns keys available in input state
func (k KeyMap) InputKeys() []key.Binding {
	return []key.Binding{
		k.Help,
		k.Config,
		k.TableList,
		k.FullScreen,
		k.Refresh,
		k.Execute,
		k.Num1, k.Num2, k.Num3, k.Num4, k.Num5, k.Num6,
		k.Save,
		k.Quit,
	}
}

// ShortHelp implements help.KeyMap interface
func (k KeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Help, k.Execute, k.Config, k.Quit}
}

// FullHelp implements help.KeyMap interface
func (k KeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Help, k.Config, k.TableList, k.FullScreen},
		{k.Refresh, k.Execute, k.Export, k.ToggleFormat},
		{k.Up, k.Down, k.Enter, k.Escape},
		{k.Save, k.Quit},
	}
}

// ResultKeys returns keys available in result state
func (k KeyMap) ResultKeys() []key.Binding {
	return []key.Binding{
		k.Help,
		k.FullScreen,
		k.Export,
		k.ToggleFormat,
		k.CellDetail,
		k.Up, k.Down,
		k.Escape,
		k.Quit,
	}
}

// ConfigKeys returns keys available in config editing state
func (k KeyMap) ConfigKeys() []key.Binding {
	return []key.Binding{
		k.Tab,
		k.Enter,
		k.Escape,
		k.Quit,
	}
}

// TableListKeys returns keys available in table list state
func (k KeyMap) TableListKeys() []key.Binding {
	return []key.Binding{
		k.Up, k.Down,
		k.Enter,
		k.Refresh,
		k.Num1, k.Num2, k.Num3, k.Num4, k.Num5, k.Num6, k.Num7, k.Num8, k.Num9,
		k.Escape,
		k.Quit,
	}
}

// ErrorKeys returns keys available in error state
func (k KeyMap) ErrorKeys() []key.Binding {
	return []key.Binding{
		k.Enter,
		k.Escape,
		k.Quit,
	}
}

// CellDetailKeys returns keys available in cell detail state
func (k KeyMap) CellDetailKeys() []key.Binding {
	return []key.Binding{
		k.Copy,
		k.Enter,
		k.Escape,
		k.Quit,
	}
}

// HelpKeys returns keys available in help state
func (k KeyMap) HelpKeys() []key.Binding {
	return []key.Binding{
		k.Help,
		k.Escape,
		k.Quit,
	}
}
