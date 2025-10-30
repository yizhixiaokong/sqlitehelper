/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>

*/
package cmd

import (
	"log"

	"github.com/spf13/cobra"
	"sqlitehelper/internal/server"
)

// serverCmd represents the server command
var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "启动 SQLite HTTP 服务器",
	Long: `启动可以接收和执行 SQL 查询的 SQLite HTTP 服务器。

服务器将在指定端口上监听，并接受包含对 SQLite 数据库执行 SQL 查询的 HTTP 请求。

使用示例:
  sqlitehelper server
  sqlitehelper server --port 8080
  sqlitehelper server -p 9000`,
	Run: func(cmd *cobra.Command, args []string) {
		port, _ := cmd.Flags().GetString("port")
		
		srv := server.NewServer(port)
		if err := srv.Start(); err != nil {
			log.Fatalf("服务器启动失败: %v", err)
		}
	},
}

func init() {
	rootCmd.AddCommand(serverCmd)

	// Here you will define your flags and configuration settings.
	serverCmd.Flags().StringP("port", "p", "8080", "监听端口号")
}
