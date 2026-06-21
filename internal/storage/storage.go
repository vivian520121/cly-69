package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"canim/internal/canvas"
)

type AnimationData struct {
	Width      int      `json:"width"`
	Height     int      `json:"height"`
	FrameDelay int      `json:"frame_delay"`
	LoopCount  int      `json:"loop_count"`
	Loop       bool     `json:"loop"`
	Frames     []string `json:"frames"`
}

func SaveAnimation(anim *canvas.Animation, filepath string) error {
	if len(anim.Frames) == 0 {
		return fmt.Errorf("动画没有帧数据")
	}

	data := AnimationData{
		Width:      anim.Frames[0].Width,
		Height:     anim.Frames[0].Height,
		FrameDelay: anim.FrameDelay,
		LoopCount:  anim.LoopCount,
		Loop:       anim.Loop,
		Frames:     make([]string, len(anim.Frames)),
	}

	for i, frame := range anim.Frames {
		data.Frames[i] = frame.String()
	}

	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filepath, jsonData, 0644)
}

func LoadAnimation(filepath string) (*canvas.Animation, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("读取文件失败: %w", err)
	}

	var animData AnimationData
	if err := json.Unmarshal(data, &animData); err != nil {
		return nil, fmt.Errorf("解析动画文件失败: %w", err)
	}

	anim := canvas.NewAnimation()
	anim.FrameDelay = animData.FrameDelay
	anim.LoopCount = animData.LoopCount
	anim.Loop = animData.Loop

	for _, frameStr := range animData.Frames {
		frame := canvas.NewFrame(animData.Width, animData.Height)
		lines := splitLines(frameStr)
		for y, line := range lines {
			if y >= animData.Height {
				break
			}
			for x, char := range line {
				if x >= animData.Width {
					break
				}
				frame.Set(x, y, char)
			}
		}
		anim.AddFrame(frame)
	}

	return anim, nil
}

func splitLines(s string) []string {
	var lines []string
	var current strings.Builder

	for _, char := range s {
		if char == '\n' {
			lines = append(lines, current.String())
			current.Reset()
		} else {
			current.WriteRune(char)
		}
	}
	if current.Len() > 0 {
		lines = append(lines, current.String())
	}

	return lines
}
