package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "canim",
	Short: "Character Animation Tool - 纯字符终端动画生成工具",
	Long: `canim 是一个轻量级的纯字符终端动画生成工具，
支持逐帧编辑、模板生成、多格式导出和实时预览。`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("canim - 字符终端动画生成工具")
		fmt.Println("使用 'canim --help' 查看所有可用命令")
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
