/*
Copyright © 2025 NAME HE快捷键:
  F2         - 编辑配置 (服务器和数据库)
  Ctrl+Enter - 执行 SQL 查询
  ↑/↓        - 在结果表格中导航
  Esc/R      - 从结果返回到输入界面
  Ctrl+C     - 退出程序

使用示例:
  sqlitehelper tui
  sqlitehelper tui --server http://localhost:9000
  sqlitehelper tui --db /path/to/database.sqlite
  sqlitehelper tui --server http://localhost:9000 --db test.db`,ADDRESS>

*/
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	tea "github.com/charmbracelet/bubbletea"
	"sqlitehelper/internal/tui"
)

// tuiCmd represents the tui command
var tuiCmd = &cobra.Command{
	Use:   "tui",
	Short: "启动 SQLite TUI 界面",
	Long: `启动 SQLite TUI (Terminal User Interface) 界面。

TUI 提供了一个交互式的终端界面，让你可以：
- 输入数据库路径
- 编写和执行 SQL 查询
- 以表格形式查看结果
- 使用键盘快捷键进行导航

快捷键:
  Tab        - 在输入字段间切换
  Ctrl+Enter - 执行 SQL 查询
  ↑/↓        - 在结果表格中导航
  Esc/R      - 从结果返回到输入界面
  Ctrl+C     - 退出程序

使用示例:
  sqlitehelper tui
  sqlitehelper tui --server http://localhost:9000`,
	Run: func(cmd *cobra.Command, args []string) {
		serverURL, _ := cmd.Flags().GetString("server")
		dbPath, _ := cmd.Flags().GetString("db")
		
		// Create the TUI model
		model := tui.NewModel(serverURL, dbPath)
		
		// Create the Bubble Tea program
		p := tea.NewProgram(
			model,
			tea.WithAltScreen(),       // Use the full terminal screen
			tea.WithMouseCellMotion(), // Enable mouse support
		)
		
		// Run the program
		if _, err := p.Run(); err != nil {
			fmt.Printf("启动 TUI 失败: %v\n", err)
			os.Exit(1)
		}
	},
}

func init() {
	rootCmd.AddCommand(tuiCmd)

	// Here you will define your flags and configuration settings.
	tuiCmd.Flags().String("server", "http://localhost:8080", "服务器 URL")
	tuiCmd.Flags().String("db", "", "SQLite 数据库路径")
}
