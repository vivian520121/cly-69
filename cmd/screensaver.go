package cmd

import (
	"fmt"
	"os"

	"canim/internal/canvas"
	"canim/internal/player"
	"canim/internal/storage"
	"canim/internal/templates"
	"canim/internal/terminal"

	"github.com/spf13/cobra"
)

var (
	saverMode   string
	saverWidth  int
	saverHeight int
	saverFile   string
)

var screensaverCmd = &cobra.Command{
	Use:     "screensaver",
	Aliases: []string{"ss", "saver"},
	Short:   "终端屏保模式",
	Long:    `后台轻量运行动画作为终端屏保，按任意键退出`,
	Run:     runScreensaver,
}

func init() {
	screensaverCmd.Flags().StringVarP(&saverMode, "mode", "m", "stars", "屏保模式: stars, meteor, matrix, file")
	screensaverCmd.Flags().IntVarP(&saverWidth, "width", "w", 60, "画布宽度")
	screensaverCmd.Flags().IntVarP(&saverHeight, "height", "H", 20, "画布高度")
	screensaverCmd.Flags().StringVarP(&saverFile, "file", "f", "", "使用指定动画文件作为屏保")
	rootCmd.AddCommand(screensaverCmd)
}

func runScreensaver(cmd *cobra.Command, args []string) {
	var anim *canvas.Animation

	if saverMode == "file" && saverFile != "" {
		var err error
		anim, err = storage.LoadAnimation(saverFile)
		if err != nil {
			fmt.Println("加载动画失败:", err)
			os.Exit(1)
		}
	} else {
		switch saverMode {
		case "stars":
			anim = templates.StarField(saverWidth, saverHeight, 80)
		case "meteor":
			anim = templates.MeteorShower(saverWidth, saverHeight, 15)
		case "matrix":
			anim = templates.MatrixRain(saverWidth, saverHeight)
		default:
			anim = templates.StarField(saverWidth, saverHeight, 80)
		}
	}

	anim.Loop = true
	anim.FrameDelay = 80

	fmt.Println("=== 终端屏保模式 ===")
	fmt.Println("按任意键退出...")

	terminal.ReadKey()

	p := player.NewPlayer(anim)

	go func() {
		terminal.ReadKey()
		p.Stop()
	}()

	p.Play()

	fmt.Println("\n屏保已退出")
}
