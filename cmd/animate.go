package cmd

import (
	"fmt"
	"os"

	"canim/internal/canvas"
	"canim/internal/storage"

	"github.com/spf13/cobra"
)

var (
	animDelay     int
	animLoop      int
	animNoLoop    bool
	animFade      bool
	animFadeSteps int
	animOutput    string
)

var animateCmd = &cobra.Command{
	Use:   "animate [file]",
	Short: "配置动画参数",
	Long:  `设置帧间隔、循环次数、明暗渐变等动态效果`,
	Args:  cobra.ExactArgs(1),
	Run:   runAnimate,
}

func init() {
	animateCmd.Flags().IntVarP(&animDelay, "delay", "d", 0, "帧间隔(毫秒)")
	animateCmd.Flags().IntVarP(&animLoop, "loop", "l", 0, "循环次数 (0为无限)")
	animateCmd.Flags().BoolVar(&animNoLoop, "no-loop", false, "禁用循环")
	animateCmd.Flags().BoolVar(&animFade, "fade", false, "生成明暗渐变色帧")
	animateCmd.Flags().IntVar(&animFadeSteps, "fade-steps", 5, "渐变步数")
	animateCmd.Flags().StringVarP(&animOutput, "output", "o", "", "输出文件 (默认覆盖原文件)")
	rootCmd.AddCommand(animateCmd)
}

func runAnimate(cmd *cobra.Command, args []string) {
	inputFile := args[0]

	anim, err := storage.LoadAnimation(inputFile)
	if err != nil {
		fmt.Println("加载动画失败:", err)
		os.Exit(1)
	}

	modified := false

	if animDelay > 0 {
		anim.FrameDelay = animDelay
		modified = true
		fmt.Printf("帧间隔设置为: %dms\n", animDelay)
	}

	if animNoLoop {
		anim.Loop = false
		modified = true
		fmt.Println("已禁用循环")
	} else if animLoop > 0 {
		anim.LoopCount = animLoop
		anim.Loop = true
		modified = true
		fmt.Printf("循环次数设置为: %d\n", animLoop)
	}

	if animFade {
		anim = generateFadeAnimation(anim, animFadeSteps)
		modified = true
		fmt.Printf("已生成 %d 步明暗渐变效果\n", animFadeSteps)
	}

	if !modified {
		fmt.Println("当前动画配置:")
		fmt.Printf("  帧数: %d\n", anim.FrameCount())
		fmt.Printf("  帧间隔: %dms\n", anim.FrameDelay)
		fmt.Printf("  循环: %v\n", anim.Loop)
		if anim.Loop && anim.LoopCount > 0 {
			fmt.Printf("  循环次数: %d\n", anim.LoopCount)
		}
		return
	}

	outputFile := inputFile
	if animOutput != "" {
		outputFile = animOutput
	}

	if err := storage.SaveAnimation(anim, outputFile); err != nil {
		fmt.Println("保存失败:", err)
		os.Exit(1)
	}

	fmt.Printf("动画已保存到: %s\n", outputFile)
}

func generateFadeAnimation(orig *canvas.Animation, steps int) *canvas.Animation {
	result := canvas.NewAnimation()
	result.FrameDelay = orig.FrameDelay / steps
	if result.FrameDelay < 10 {
		result.FrameDelay = 10
	}
	result.Loop = orig.Loop
	result.LoopCount = orig.LoopCount

	for _, frame := range orig.Frames {
		for i := 0; i < steps; i++ {
			brightness := i - steps/2
			fadedFrame := frame.Brightness(brightness)
			result.AddFrame(fadedFrame)
		}
		for i := steps - 2; i >= 0; i-- {
			brightness := i - steps/2
			fadedFrame := frame.Brightness(brightness)
			result.AddFrame(fadedFrame)
		}
	}

	return result
}
