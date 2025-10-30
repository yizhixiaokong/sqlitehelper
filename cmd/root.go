/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>

*/
package cmd

import (
	"os"

	"github.com/spf13/cobra"
)



// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "sqlitehelper",
	Short: "轻量级 SQLite 查询转发 HTTP 服务器",
	Long: `SQLiteHelper 是一个轻量级的 SQLite 查询转发 HTTP 服务器。

它提供多种界面和功能:
- 服务器: 启动一个可以执行 SQLite 查询的 HTTP 服务器
- CLI: 命令行界面，向服务器发送 SQL 查询并显示结果
- TUI: 终端用户界面，提供交互式的查询环境
- HTML: Web 界面，通过浏览器进行 SQLite 查询操作

使用示例:
  sqlitehelper server --port 8080
  sqlitehelper cli --server http://localhost:8080 --db test.db --sql "SELECT * FROM users"
  sqlitehelper tui --server http://localhost:8080
  sqlitehelper html --port 8081 --server http://localhost:8080`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.

	// rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.sqlitehelper.yaml)")

	// Cobra also supports local flags, which will only run
	// when this action is called directly.
	// rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}


