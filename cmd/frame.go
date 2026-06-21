package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"canim/internal/canvas"
	"canim/internal/storage"

	"github.com/spf13/cobra"
)

var (
	frameWidth  int
	frameHeight int
	frameOutput string
)

var frameCmd = &cobra.Command{
	Use:   "frame",
	Short: "逐帧编辑字符动画",
	Long:  `交互式逐帧绘制字符图案，支持自定义画布宽高`,
	Run:   runFrameEditor,
}

func init() {
	frameCmd.Flags().IntVarP(&frameWidth, "width", "w", 40, "画布宽度")
	frameCmd.Flags().IntVarP(&frameHeight, "height", "H", 15, "画布高度")
	frameCmd.Flags().StringVarP(&frameOutput, "output", "o", "animation.json", "输出文件")
	rootCmd.AddCommand(frameCmd)
}

func runFrameEditor(cmd *cobra.Command, args []string) {
	anim := canvas.NewAnimation()
	anim.FrameDelay = 100

	currentFrame := canvas.NewFrame(frameWidth, frameHeight)
	anim.AddFrame(currentFrame)

	reader := bufio.NewReader(os.Stdin)
	currentFrameIdx := 0
	cursorX := 0
	cursorY := 0
	currentChar := '#'

	fmt.Println("=== 字符动画帧编辑器 ===")
	fmt.Println("命令:")
	fmt.Println("  draw <char>     - 设置当前绘制字符")
	fmt.Println("  put <x> <y>     - 在指定位置放置字符")
	fmt.Println("  text <x> <y> <text> - 绘制文字")
	fmt.Println("  box <x> <y> <w> <h> <char> - 绘制矩形边框")
	fmt.Println("  fill <x> <y> <w> <h> <char> - 填充矩形")
	fmt.Println("  clear           - 清空当前帧")
	fmt.Println("  next            - 下一帧（新建）")
	fmt.Println("  prev            - 上一帧")
	fmt.Println("  goto <n>        - 跳转到第n帧")
	fmt.Println("  list            - 列出所有帧")
	fmt.Println("  delete          - 删除当前帧")
	fmt.Println("  clone           - 克隆当前帧为新帧")
	fmt.Println("  show            - 显示当前帧")
	fmt.Println("  save            - 保存动画")
	fmt.Println("  quit            - 退出")
	fmt.Println("========================")

	for {
		displayFrameWithCursor(currentFrame, cursorX, cursorY)
		fmt.Printf("\n[帧 %d/%d] 当前字符: '%c' > ", currentFrameIdx+1, len(anim.Frames), currentChar)

		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("读取输入失败:", err)
			continue
		}
		input = strings.TrimSpace(input)

		if input == "" {
			continue
		}

		parts := strings.Fields(input)
		command := strings.ToLower(parts[0])

		switch command {
		case "quit", "q", "exit":
			fmt.Print("保存更改? (y/n): ")
			answer, _ := reader.ReadString('\n')
			if strings.ToLower(strings.TrimSpace(answer)) == "y" {
				saveAnimation(anim, frameOutput)
			}
			fmt.Println("退出编辑器")
			return

		case "draw", "d":
			if len(parts) > 1 {
				currentChar = rune(parts[1][0])
				fmt.Printf("绘制字符设置为: '%c'\n", currentChar)
			}

		case "put", "p":
			if len(parts) >= 3 {
				x, _ := strconv.Atoi(parts[1])
				y, _ := strconv.Atoi(parts[2])
				currentFrame.Set(x, y, currentChar)
			}

		case "text", "t":
			if len(parts) >= 4 {
				x, _ := strconv.Atoi(parts[1])
				y, _ := strconv.Atoi(parts[2])
				text := strings.Join(parts[3:], " ")
				currentFrame.DrawText(x, y, text)
			}

		case "box", "b":
			if len(parts) >= 6 {
				x, _ := strconv.Atoi(parts[1])
				y, _ := strconv.Atoi(parts[2])
				w, _ := strconv.Atoi(parts[3])
				h, _ := strconv.Atoi(parts[4])
				border := rune(parts[5][0])
				currentFrame.DrawBox(x, y, w, h, border)
			}

		case "fill", "f":
			if len(parts) >= 6 {
				x, _ := strconv.Atoi(parts[1])
				y, _ := strconv.Atoi(parts[2])
				w, _ := strconv.Atoi(parts[3])
				h, _ := strconv.Atoi(parts[4])
				char := rune(parts[5][0])
				currentFrame.Fill(x, y, w, h, char)
			}

		case "clear", "c":
			currentFrame.Clear()
			fmt.Println("当前帧已清空")

		case "next", "n":
			if currentFrameIdx < len(anim.Frames)-1 {
				currentFrameIdx++
				currentFrame = anim.Frames[currentFrameIdx]
			} else {
				newFrame := canvas.NewFrame(frameWidth, frameHeight)
				anim.AddFrame(newFrame)
				currentFrameIdx = len(anim.Frames) - 1
				currentFrame = newFrame
				fmt.Println("已创建新帧")
			}

		case "prev", "pg":
			if currentFrameIdx > 0 {
				currentFrameIdx--
				currentFrame = anim.Frames[currentFrameIdx]
			}

		case "goto", "g":
			if len(parts) > 1 {
				n, _ := strconv.Atoi(parts[1])
				n--
				if n >= 0 && n < len(anim.Frames) {
					currentFrameIdx = n
					currentFrame = anim.Frames[currentFrameIdx]
				}
			}

		case "list", "ls":
			fmt.Println("帧列表:")
			for i := range anim.Frames {
				marker := " "
				if i == currentFrameIdx {
					marker = ">"
				}
				fmt.Printf(" %s 帧 %d\n", marker, i+1)
			}

		case "delete", "del":
			if len(anim.Frames) > 1 {
				anim.Frames = append(anim.Frames[:currentFrameIdx], anim.Frames[currentFrameIdx+1:]...)
				if currentFrameIdx >= len(anim.Frames) {
					currentFrameIdx = len(anim.Frames) - 1
				}
				currentFrame = anim.Frames[currentFrameIdx]
				fmt.Println("已删除当前帧")
			} else {
				fmt.Println("至少保留一帧")
			}

		case "clone":
			clone := currentFrame.Clone()
			anim.Frames = append(anim.Frames[:currentFrameIdx+1], append([]*canvas.Frame{clone}, anim.Frames[currentFrameIdx+1:]...)...)
			currentFrameIdx++
			currentFrame = anim.Frames[currentFrameIdx]
			fmt.Println("已克隆当前帧")

		case "show", "s":
			fmt.Println("\n" + currentFrame.String())

		case "save", "w":
			saveAnimation(anim, frameOutput)

		case "help", "h":
			fmt.Println("=== 命令帮助 ===")
			fmt.Println("draw <char>     - 设置当前绘制字符")
			fmt.Println("put <x> <y>     - 在指定位置放置字符")
			fmt.Println("text <x> <y> <text> - 绘制文字")
			fmt.Println("box <x> <y> <w> <h> <char> - 绘制矩形边框")
			fmt.Println("fill <x> <y> <w> <h> <char> - 填充矩形")
			fmt.Println("clear           - 清空当前帧")
			fmt.Println("next            - 下一帧")
			fmt.Println("prev            - 上一帧")
			fmt.Println("goto <n>        - 跳转到第n帧")
			fmt.Println("list            - 列出所有帧")
			fmt.Println("delete          - 删除当前帧")
			fmt.Println("clone           - 克隆当前帧")
			fmt.Println("show            - 显示当前帧")
			fmt.Println("save            - 保存动画")
			fmt.Println("quit            - 退出")

		default:
			fmt.Println("未知命令，输入 help 查看帮助")
		}
	}
}

func displayFrameWithCursor(frame *canvas.Frame, cursorX, cursorY int) {
	fmt.Println()
	border := strings.Repeat("-", frame.Width+2)
	fmt.Println("+" + border + "+")
	for y := 0; y < frame.Height; y++ {
		fmt.Print("| ")
		for x := 0; x < frame.Width; x++ {
			if x == cursorX && y == cursorY {
				fmt.Print("\033[7m" + string(frame.Get(x, y)) + "\033[0m")
			} else {
				fmt.Print(string(frame.Get(x, y)))
			}
		}
		fmt.Println(" |")
	}
	fmt.Println("+" + border + "+")
}

func saveAnimation(anim *canvas.Animation, output string) {
	if err := storage.SaveAnimation(anim, output); err != nil {
		fmt.Println("保存失败:", err)
	} else {
		fmt.Printf("动画已保存到 %s\n", output)
	}
}
