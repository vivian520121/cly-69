package cmd

import (
	"fmt"
	"os"

	"canim/internal/canvas"
	"canim/internal/player"
	"canim/internal/storage"
	"canim/internal/terminal"

	"github.com/spf13/cobra"
)

var (
	playSpeed  float64
	playLoops  int
	playNoLoop bool
)

var playCmd = &cobra.Command{
	Use:   "play [file]",
	Short: "播放动画预览",
	Long:  `终端实时播放动画，支持倍速调节和暂停控制`,
	Args:  cobra.MaximumNArgs(1),
	Run:   runPlay,
}

func init() {
	playCmd.Flags().Float64VarP(&playSpeed, "speed", "s", 1.0, "播放速度倍率")
	playCmd.Flags().IntVarP(&playLoops, "loops", "l", 0, "循环次数 (0为无限循环)")
	playCmd.Flags().BoolVar(&playNoLoop, "no-loop", false, "不循环播放")
	rootCmd.AddCommand(playCmd)
}

func runPlay(cmd *cobra.Command, args []string) {
	var anim *canvas.Animation
	var err error

	if len(args) > 0 {
		anim, err = storage.LoadAnimation(args[0])
		if err != nil {
			fmt.Println("加载动画失败:", err)
			os.Exit(1)
		}
	} else {
		anim = createDemoAnimation()
	}

	if playNoLoop {
		anim.Loop = false
	}
	if playLoops > 0 {
		anim.LoopCount = playLoops
		anim.Loop = true
	}

	p := player.NewPlayer(anim)
	p.SetSpeed(playSpeed)

	fmt.Println("=== 动画播放器 ===")
	fmt.Println("控制键:")
	fmt.Println("  空格 - 暂停/继续")
	fmt.Println("  +/=  - 加速")
	fmt.Println("  -/_  - 减速")
	fmt.Println("  q    - 退出")
	fmt.Println("按任意键开始播放...")

	waitForKey()

	go p.Play()

	listenKeys(p)
}

func createDemoAnimation() *canvas.Animation {
	anim := canvas.NewAnimation()
	anim.FrameDelay = 150

	for i := 0; i < 10; i++ {
		frame := canvas.NewFrame(30, 10)
		frame.DrawBox(0, 0, 30, 10, '*')
		ballX := i*2 + 2
		ballY := 4 + (i%2)*2
		frame.Set(ballX, ballY, 'O')
		frame.DrawText(2, 8, "Demo Animation")
		anim.AddFrame(frame)
	}

	return anim
}

func waitForKey() {
	terminal.ReadKey()
}

func listenKeys(p *player.Player) {
	state, err := terminal.MakeRaw(os.Stdin.Fd())
	if err != nil {
		return
	}
	defer state.Restore(os.Stdin.Fd())

	buf := make([]byte, 1)

	for {
		n, err := os.Stdin.Read(buf)
		if err != nil || n == 0 {
			continue
		}

		key := buf[0]

		switch key {
		case 'q', 'Q', 3:
			p.Stop()
			fmt.Println("\n已退出")
			return
		case ' ':
			p.TogglePause()
		case '+', '=':
			p.SetSpeed(p.Speed + 0.25)
		case '-', '_':
			p.SetSpeed(p.Speed - 0.25)
		}
	}
}
