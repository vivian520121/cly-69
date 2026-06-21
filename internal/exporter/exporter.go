package exporter

import (
	"fmt"
	"os"
	"strings"

	"canim/internal/canvas"
)

func ExportBash(anim *canvas.Animation, output string) error {
	var script strings.Builder

	script.WriteString("#!/bin/bash\n")
	script.WriteString("# canim 导出的 bash 动画脚本\n")
	script.WriteString("# 使用方法: bash " + output + "\n\n")

	script.WriteString("frames=(\n")
	for i, frame := range anim.Frames {
		frameStr := frame.String()
		escaped := strings.ReplaceAll(frameStr, "\\", "\\\\")
		escaped = strings.ReplaceAll(escaped, "'", "'\\''")
		script.WriteString(fmt.Sprintf("  $'%s'\n", strings.ReplaceAll(escaped, "\n", "\\n")))
		_ = i
	}
	script.WriteString(")\n\n")

	script.WriteString(fmt.Sprintf("delay=%d\n", anim.FrameDelay))
	script.WriteString(fmt.Sprintf("loop=%v\n", anim.Loop))
	if anim.LoopCount > 0 {
		script.WriteString(fmt.Sprintf("loop_count=%d\n", anim.LoopCount))
	}
	script.WriteString("\n")

	script.WriteString("clear\n")
	script.WriteString("tput civis\n")
	script.WriteString("trap 'tput cnorm; clear; exit' INT\n\n")

	script.WriteString("while true; do\n")
	script.WriteString("  for frame in \"${frames[@]}\"; do\n")
	script.WriteString("    printf '\\033[H%s' \"$frame\"\n")
	script.WriteString("    sleep \"$(echo \"scale=3; $delay / 1000\" | bc)\"\n")
	script.WriteString("  done\n")
	if !anim.Loop {
		script.WriteString("  break\n")
	}
	script.WriteString("done\n\n")

	script.WriteString("tput cnorm\n")

	return os.WriteFile(output, []byte(script.String()), 0755)
}

func ExportText(anim *canvas.Animation, output string) error {
	var text strings.Builder

	text.WriteString(fmt.Sprintf("# canim 纯文本动画\n"))
	text.WriteString(fmt.Sprintf("# 帧数: %d\n", anim.FrameCount()))
	text.WriteString(fmt.Sprintf("# 帧间隔: %dms\n", anim.FrameDelay))
	text.WriteString(fmt.Sprintf("# 循环: %v\n\n", anim.Loop))

	for i, frame := range anim.Frames {
		text.WriteString(fmt.Sprintf("=== 帧 %d ===\n", i+1))
		text.WriteString(frame.String())
		text.WriteString("\n\n")
	}

	return os.WriteFile(output, []byte(text.String()), 0644)
}

func ExportNode(anim *canvas.Animation, output string) error {
	var code strings.Builder

	code.WriteString("// canim 导出的 Node.js 动画脚本\n")
	code.WriteString("// 使用方法: node " + output + "\n\n")

	code.WriteString("const frames = [\n")
	for i, frame := range anim.Frames {
		frameStr := frame.String()
		escaped := strings.ReplaceAll(frameStr, "\\", "\\\\")
		escaped = strings.ReplaceAll(escaped, "`", "\\`")
		code.WriteString(fmt.Sprintf("  `%s`,\n", escaped))
		_ = i
	}
	code.WriteString("];\n\n")

	code.WriteString(fmt.Sprintf("const delay = %d;\n", anim.FrameDelay))
	code.WriteString(fmt.Sprintf("const loop = %v;\n", anim.Loop))
	if anim.LoopCount > 0 {
		code.WriteString(fmt.Sprintf("const loopCount = %d;\n", anim.LoopCount))
	}
	code.WriteString("\n")

	code.WriteString("let currentFrame = 0;\n")
	code.WriteString("let looped = 0;\n\n")

	code.WriteString("function play() {\n")
	code.WriteString("  if (currentFrame >= frames.length) {\n")
	code.WriteString("    if (!loop) return;\n")
	code.WriteString("    looped++;\n")
	if anim.LoopCount > 0 {
		code.WriteString("    if (looped >= loopCount) return;\n")
	}
	code.WriteString("    currentFrame = 0;\n")
	code.WriteString("  }\n\n")
	code.WriteString("  process.stdout.write('\\x1B[H' + frames[currentFrame]);\n")
	code.WriteString("  currentFrame++;\n")
	code.WriteString("  setTimeout(play, delay);\n")
	code.WriteString("}\n\n")

	code.WriteString("process.stdout.write('\\x1B[2J\\x1B[?25l');\n")
	code.WriteString("process.on('SIGINT', () => {\n")
	code.WriteString("  process.stdout.write('\\x1B[?25h');\n")
	code.WriteString("  process.exit(0);\n")
	code.WriteString("});\n\n")

	code.WriteString("play();\n")

	return os.WriteFile(output, []byte(code.String()), 0644)
}

func ExportPython(anim *canvas.Animation, output string) error {
	var code strings.Builder

	code.WriteString("#!/usr/bin/env python3\n")
	code.WriteString("# canim 导出的 Python 动画脚本\n")
	code.WriteString("# 使用方法: python3 " + output + "\n\n")

	code.WriteString("import sys\n")
	code.WriteString("import time\n")
	code.WriteString("import signal\n\n")

	code.WriteString("frames = [\n")
	for i, frame := range anim.Frames {
		frameStr := frame.String()
		escaped := strings.ReplaceAll(frameStr, "\\", "\\\\")
		escaped = strings.ReplaceAll(escaped, "\"", "\\\"")
		escaped = strings.ReplaceAll(escaped, "\n", "\\n")
		code.WriteString(fmt.Sprintf("    \"%s\",\n", escaped))
		_ = i
	}
	code.WriteString("]\n\n")

	code.WriteString(fmt.Sprintf("delay = %d / 1000.0\n", anim.FrameDelay))
	code.WriteString(fmt.Sprintf("loop = %s\n", strings.Title(fmt.Sprintf("%v", anim.Loop))))
	if anim.LoopCount > 0 {
		code.WriteString(fmt.Sprintf("loop_count = %d\n", anim.LoopCount))
	}
	code.WriteString("\n")

	code.WriteString("def signal_handler(sig, frame):\n")
	code.WriteString("    sys.stdout.write('\\x1b[?25h')\n")
	code.WriteString("    sys.exit(0)\n\n")

	code.WriteString("signal.signal(signal.SIGINT, signal_handler)\n\n")

	code.WriteString("def main():\n")
	code.WriteString("    sys.stdout.write('\\x1b[2J\\x1b[?25l')\n")
	code.WriteString("    current = 0\n")
	code.WriteString("    looped = 0\n\n")
	code.WriteString("    while True:\n")
	code.WriteString("        if current >= len(frames):\n")
	code.WriteString("            if not loop:\n")
	code.WriteString("                break\n")
	code.WriteString("            looped += 1\n")
	if anim.LoopCount > 0 {
		code.WriteString("            if looped >= loop_count:\n")
		code.WriteString("                break\n")
	}
	code.WriteString("            current = 0\n\n")
	code.WriteString("        sys.stdout.write('\\x1b[H' + frames[current])\n")
	code.WriteString("        sys.stdout.flush()\n")
	code.WriteString("        current += 1\n")
	code.WriteString("        time.sleep(delay)\n\n")

	code.WriteString("    sys.stdout.write('\\x1b[?25h')\n\n")

	code.WriteString("if __name__ == '__main__':\n")
	code.WriteString("    main()\n")

	return os.WriteFile(output, []byte(code.String()), 0755)
}
