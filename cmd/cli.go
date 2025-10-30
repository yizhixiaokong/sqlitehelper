/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>

*/
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"sqlitehelper/internal/client"
	"sqlitehelper/pkg/formatter"
)

// cliCmd represents the cli command
var cliCmd = &cobra.Command{
	Use:   "cli",
	Short: "对 SQLite 服务器执行 SQL 查询",
	Long: `对 SQLite 服务器执行 SQL 查询。

客户端向指定的服务器发送 SQL 查询并显示结果。
数据库路径和 SQL 查询都是必需参数。

支持多种输出格式:
  table - 表格格式 (默认)
  line  - 行格式，每个字段一行
  json  - JSON 格式
  csv   - CSV 格式

使用示例:
  sqlitehelper cli --db test.db --sql "SELECT * FROM users"
  sqlitehelper cli --server http://localhost:9000 --db /path/to/db.sqlite --sql "SELECT COUNT(*) FROM products"
  sqlitehelper cli --db test.db --sql "SELECT * FROM users LIMIT 5" --format line
  sqlitehelper cli --db test.db --sql "SELECT * FROM users" --format json --color=false`,
	Run: func(cmd *cobra.Command, args []string) {
		serverURL, _ := cmd.Flags().GetString("server")
		dbPath, _ := cmd.Flags().GetString("db")
		sqlQuery, _ := cmd.Flags().GetString("sql")
		outputFormat, _ := cmd.Flags().GetString("format")
		colors, _ := cmd.Flags().GetBool("color")

		if dbPath == "" || sqlQuery == "" {
			fmt.Println("错误: --db 和 --sql 参数都是必需的")
			cmd.Help()
			os.Exit(1)
		}

		c := client.NewClient(serverURL)
		response, err := c.ExecuteQuery(dbPath, sqlQuery, nil)
		if err != nil {
			fmt.Printf("错误: %v\n", err)
			os.Exit(1)
		}

		// Use the new formatter
		format := formatter.ParseFormat(outputFormat)
		f := formatter.NewFormatter(format, colors)
		if err := f.Format(response); err != nil {
			fmt.Printf("格式化错误: %v\n", err)
			os.Exit(1)
		}
	},
}

func init() {
	rootCmd.AddCommand(cliCmd)

	// Here you will define your flags and configuration settings.
	cliCmd.Flags().String("server", "http://localhost:8080", "服务器 URL")
	cliCmd.Flags().String("db", "", "SQLite 数据库路径 (必需)")
	cliCmd.Flags().String("sql", "", "要执行的 SQL 查询 (必需)")
	cliCmd.Flags().String("format", "table", "输出格式 (table, line, json, csv)")
	cliCmd.Flags().Bool("color", true, "启用彩色输出")
	
	// Mark required flags
	cliCmd.MarkFlagRequired("db")
	cliCmd.MarkFlagRequired("sql")
}
