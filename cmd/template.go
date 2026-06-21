package cmd

import (
	"fmt"
	"os"

	"canim/internal/canvas"
	"canim/internal/storage"
	"canim/internal/templates"

	"github.com/spf13/cobra"
)

var (
	tmplType   string
	tmplText   string
	tmplWidth  int
	tmplHeight int
	tmplOutput string
	tmplStars  int
	tmplStyle  string
)

var templateCmd = &cobra.Command{
	Use:   "template",
	Short: "生成预设模板动画",
	Long:  `内置多种动画模板：打字机文字、点阵加载、星空流星等`,
	Run:   runTemplate,
}

func init() {
	templateCmd.Flags().StringVarP(&tmplType, "type", "t", "typewriter", "模板类型: typewriter, dots, stars, meteor, matrix")
	templateCmd.Flags().StringVar(&tmplText, "text", "Hello, World!", "打字机文字内容")
	templateCmd.Flags().IntVarP(&tmplWidth, "width", "w", 40, "画布宽度")
	templateCmd.Flags().IntVarP(&tmplHeight, "height", "H", 10, "画布高度")
	templateCmd.Flags().StringVarP(&tmplOutput, "output", "o", "animation.json", "输出文件")
	templateCmd.Flags().IntVar(&tmplStars, "stars", 50, "星星数量")
	templateCmd.Flags().StringVar(&tmplStyle, "style", "dots", "加载动画样式: dots, spinner, pulse, bounce")
	rootCmd.AddCommand(templateCmd)
}

func runTemplate(cmd *cobra.Command, args []string) {
	var anim *canvas.Animation

	switch tmplType {
	case "typewriter", "tw":
		anim = templates.Typewriter(tmplText, tmplWidth, tmplHeight)
		fmt.Println("生成打字机文字动画...")

	case "dots", "loader", "loading":
		anim = templates.DotLoader(tmplWidth, tmplHeight, tmplStyle)
		fmt.Println("生成点阵加载动画...")

	case "stars", "starfield", "sf":
		anim = templates.StarField(tmplWidth, tmplHeight, tmplStars)
		fmt.Println("生成星空动画...")

	case "meteor", "meteorshower", "ms":
		anim = templates.MeteorShower(tmplWidth, tmplHeight, tmplStars/5)
		fmt.Println("生成流星动画...")

	case "matrix", "rain":
		anim = templates.MatrixRain(tmplWidth, tmplHeight)
		fmt.Println("生成矩阵雨动画...")

	default:
		fmt.Printf("未知模板类型: %s\n", tmplType)
		fmt.Println("可用类型: typewriter, dots, stars, meteor, matrix")
		os.Exit(1)
	}

	fmt.Printf("共 %d 帧\n", anim.FrameCount())

	if err := storage.SaveAnimation(anim, tmplOutput); err != nil {
		fmt.Println("保存失败:", err)
		os.Exit(1)
	}

	fmt.Printf("动画已保存到: %s\n", tmplOutput)
}
