package tui

import (
	"strings"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/key"
)

// handleShortcuts handles global shortcuts that work across different states
func (m Model) handleShortcuts(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Quit):
		// Save config before quitting
		config := DefaultConfig()
		config.UpdateFromModel(&m)
		config.Save()
		return m, tea.Quit

	case key.Matches(msg, m.keys.Save):
		// Quick save config
		config := DefaultConfig()
		config.UpdateFromModel(&m)
		if err := config.Save(); err == nil {
			m.successMsg = "配置已保存"
		} else {
			m.errorMsg = "保存配置失败"
		}
		return m, nil
	}
	
	return m, nil
}

// handleNumberKeys handles number key shortcuts for table/command selection
func (m Model) handleNumberKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var index int = -1
	
	switch {
	case key.Matches(msg, m.keys.Num1):
		index = 0
	case key.Matches(msg, m.keys.Num2):
		index = 1
	case key.Matches(msg, m.keys.Num3):
		index = 2
	case key.Matches(msg, m.keys.Num4):
		index = 3
	case key.Matches(msg, m.keys.Num5):
		index = 4
	case key.Matches(msg, m.keys.Num6):
		index = 5
	case key.Matches(msg, m.keys.Num7):
		index = 6
	case key.Matches(msg, m.keys.Num8):
		index = 7
	case key.Matches(msg, m.keys.Num9):
		index = 8
	}
	
	if index >= 0 {
		switch m.state {
		case StateInput:
			// In input state, number keys can select quick commands
			commands := GetQuickCommands()
			if index < len(commands) {
				m.sqlInput.SetValue(commands[index].SQL)
				m.currentQuery = commands[index].SQL
				m.successMsg = "已设置命令: " + commands[index].Label
				return m, nil
			}
			
		case StateTableList:
			// In table list state, number keys can select tables
			if index < len(m.tables) {
				return m, m.selectTableByIndex(index)
			}
		}
	}
	
	return m, nil
}

// handleMetaCommands handles SQLite meta commands
func (m Model) handleMetaCommands(query string) (tea.Model, tea.Cmd) {
	trimmed := strings.TrimSpace(query)
	
	// Check if it's a meta command
	if strings.HasPrefix(trimmed, ".") {
		switch {
		case trimmed == ".help":
			m.state = StateHelp
			return m, nil
			
		case trimmed == ".tables":
			return m, m.loadTables()
			
		case strings.HasPrefix(trimmed, ".schema"):
			// Handle .schema command
			return m, m.executeCurrentQuery()
			
		case trimmed == ".databases":
			// Handle .databases command
			return m, m.executeCurrentQuery()
			
		case trimmed == ".indexes":
			// Handle .indexes command
			return m, m.executeCurrentQuery()
			
		default:
			// Let other meta commands pass through to the server
			return m, m.executeCurrentQuery()
		}
	}
	
	return m, m.executeCurrentQuery()
}

// getContextualKeyMap returns the key map for the current state
func (m Model) getContextualKeyMap() KeyMap {
	// Return the full keymap - the help component will filter based on state
	return m.keys
}
