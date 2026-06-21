package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"canim/internal/exporter"
	"canim/internal/storage"

	"github.com/spf13/cobra"
)

var (
	exportFormat string
	exportOutput string
)

var exportCmd = &cobra.Command{
	Use:   "export [file]",
	Short: "导出动画为多种格式",
	Long:  `支持导出 bash 脚本、纯文本、Node.js 代码、Python 代码`,
	Args:  cobra.ExactArgs(1),
	Run:   runExport,
}

func init() {
	exportCmd.Flags().StringVarP(&exportFormat, "format", "f", "bash", "导出格式: bash, text, node, python")
	exportCmd.Flags().StringVarP(&exportOutput, "output", "o", "", "输出文件 (默认根据格式自动命名)")
	rootCmd.AddCommand(exportCmd)
}

func runExport(cmd *cobra.Command, args []string) {
	inputFile := args[0]

	anim, err := storage.LoadAnimation(inputFile)
	if err != nil {
		fmt.Println("加载动画失败:", err)
		os.Exit(1)
	}

	baseName := stringsTrimSuffix(inputFile, filepath.Ext(inputFile))

	var outputFile string
	if exportOutput != "" {
		outputFile = exportOutput
	} else {
		switch exportFormat {
		case "bash":
			outputFile = baseName + ".sh"
		case "text", "txt":
			outputFile = baseName + ".txt"
		case "node", "js":
			outputFile = baseName + ".js"
		case "python", "py":
			outputFile = baseName + ".py"
		default:
			outputFile = baseName + ".out"
		}
	}

	switch exportFormat {
	case "bash", "sh":
		if err := exporter.ExportBash(anim, outputFile); err != nil {
			fmt.Println("导出失败:", err)
			os.Exit(1)
		}
		fmt.Printf("Bash 脚本已导出到: %s\n", outputFile)
		fmt.Println("运行: bash " + outputFile)

	case "text", "txt":
		if err := exporter.ExportText(anim, outputFile); err != nil {
			fmt.Println("导出失败:", err)
			os.Exit(1)
		}
		fmt.Printf("纯文本动画已导出到: %s\n", outputFile)

	case "node", "js":
		if err := exporter.ExportNode(anim, outputFile); err != nil {
			fmt.Println("导出失败:", err)
			os.Exit(1)
		}
		fmt.Printf("Node.js 代码已导出到: %s\n", outputFile)
		fmt.Println("运行: node " + outputFile)

	case "python", "py":
		if err := exporter.ExportPython(anim, outputFile); err != nil {
			fmt.Println("导出失败:", err)
			os.Exit(1)
		}
		fmt.Printf("Python 脚本已导出到: %s\n", outputFile)
		fmt.Println("运行: python3 " + outputFile)

	default:
		fmt.Printf("未知导出格式: %s\n", exportFormat)
		fmt.Println("可用格式: bash, text, node, python")
		os.Exit(1)
	}
}

func stringsTrimSuffix(s, suffix string) string {
	if len(s) >= len(suffix) && s[len(s)-len(suffix):] == suffix {
		return s[:len(s)-len(suffix)]
	}
	return s
}
