/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>

*/
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"sqlitehelper/internal/html"
)

// htmlCmd represents the html command
var htmlCmd = &cobra.Command{
	Use:   "html",
	Short: "启动 SQLite Web HTML 界面",
	Long: `启动 SQLite Web HTML 界面。

HTML 界面提供了一个基于 Web 的用户界面，让你可以：
- 通过浏览器访问 SQLite 查询工具
- 输入数据库路径和 SQL 查询
- 以表格形式查看结果
- 支持多种输出格式 (表格、JSON、CSV)
- 响应式设计，支持移动设备
- 数据库表列表浏览
- 点击表名快速查询数据

功能特性:
  - 实时 SQL 查询执行
  - 语法高亮的 SQL 编辑器
  - 表格结果显示
  - 查询历史记录
  - 数据库表结构浏览
  - 支持 SQLite 元命令 (.tables, .schema 等)
  - 表列表侧边栏，点击表名快速查询

使用示例:
  sqlitehelper html
  sqlitehelper html --port 8081
  sqlitehelper html --server http://localhost:9000 --port 8081
  sqlitehelper html --db /path/to/database.db --server http://localhost:9000`,
	Run: func(cmd *cobra.Command, args []string) {
		port, _ := cmd.Flags().GetString("port")
		serverURL, _ := cmd.Flags().GetString("server")
		dbPath, _ := cmd.Flags().GetString("db")
		
		// Create the HTML server with initial database path
		htmlServer := html.NewHTMLServer(port, serverURL)
		htmlServer.SetDefaultDB(dbPath)
		
		// Start the HTML server
		fmt.Printf("启动 HTML Web 界面在端口 %s\n", port)
		fmt.Printf("访问地址: http://localhost:%s\n", port)
		fmt.Printf("后端服务器: %s\n", serverURL)
		if dbPath != "" {
			fmt.Printf("默认数据库: %s\n", dbPath)
		}
		
		if err := htmlServer.Start(); err != nil {
			fmt.Printf("启动 HTML 服务器失败: %v\n", err)
			os.Exit(1)
		}
	},
}

func init() {
	rootCmd.AddCommand(htmlCmd)

	// Here you will define your flags and configuration settings.
	htmlCmd.Flags().StringP("port", "p", "8081", "HTML Web 界面监听端口号")
	htmlCmd.Flags().String("server", "http://localhost:8080", "SQLite 服务器 URL")
	htmlCmd.Flags().String("db", "", "默认 SQLite 数据库路径")
}
