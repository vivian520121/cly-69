package canvas

import (
	"strings"
)

type Frame struct {
	Width  int
	Height int
	Pixels [][]rune
}

func NewFrame(width, height int) *Frame {
	pixels := make([][]rune, height)
	for i := range pixels {
		pixels[i] = make([]rune, width)
		for j := range pixels[i] {
			pixels[i][j] = ' '
		}
	}
	return &Frame{
		Width:  width,
		Height: height,
		Pixels: pixels,
	}
}

func (f *Frame) Set(x, y int, char rune) {
	if x >= 0 && x < f.Width && y >= 0 && y < f.Height {
		f.Pixels[y][x] = char
	}
}

func (f *Frame) Get(x, y int) rune {
	if x >= 0 && x < f.Width && y >= 0 && y < f.Height {
		return f.Pixels[y][x]
	}
	return ' '
}

func (f *Frame) Clear() {
	for y := 0; y < f.Height; y++ {
		for x := 0; x < f.Width; x++ {
			f.Pixels[y][x] = ' '
		}
	}
}

func (f *Frame) Clone() *Frame {
	newFrame := NewFrame(f.Width, f.Height)
	for y := 0; y < f.Height; y++ {
		copy(newFrame.Pixels[y], f.Pixels[y])
	}
	return newFrame
}

func (f *Frame) String() string {
	var sb strings.Builder
	for y := 0; y < f.Height; y++ {
		sb.WriteString(string(f.Pixels[y]))
		if y < f.Height-1 {
			sb.WriteString("\n")
		}
	}
	return sb.String()
}

func (f *Frame) DrawText(x, y int, text string) {
	for i, char := range text {
		f.Set(x+i, y, char)
	}
}

func (f *Frame) DrawBox(x, y, w, h int, border rune) {
	for i := 0; i < w; i++ {
		f.Set(x+i, y, border)
		f.Set(x+i, y+h-1, border)
	}
	for i := 0; i < h; i++ {
		f.Set(x, y+i, border)
		f.Set(x+w-1, y+i, border)
	}
}

func (f *Frame) Fill(x, y, w, h int, char rune) {
	for dy := 0; dy < h; dy++ {
		for dx := 0; dx < w; dx++ {
			f.Set(x+dx, y+dy, char)
		}
	}
}

func (f *Frame) Brightness(level int) *Frame {
	chars := []rune(" .:-=+*#%@")
	result := f.Clone()
	for y := 0; y < f.Height; y++ {
		for x := 0; x < f.Width; x++ {
			current := f.Get(x, y)
			if current == ' ' {
				continue
			}
			idx := -1
			for i, c := range chars {
				if c == current {
					idx = i
					break
				}
			}
			if idx >= 0 {
				newIdx := idx + level
				if newIdx < 0 {
					newIdx = 0
				}
				if newIdx >= len(chars) {
					newIdx = len(chars) - 1
				}
				result.Set(x, y, chars[newIdx])
			}
		}
	}
	return result
}

type Animation struct {
	Frames     []*Frame
	FrameDelay int
	LoopCount  int
	Loop       bool
}

func NewAnimation() *Animation {
	return &Animation{
		Frames:     make([]*Frame, 0),
		FrameDelay: 100,
		LoopCount:  0,
		Loop:       true,
	}
}

func (a *Animation) AddFrame(frame *Frame) {
	a.Frames = append(a.Frames, frame)
}

func (a *Animation) GetFrame(index int) *Frame {
	if len(a.Frames) == 0 {
		return nil
	}
	if a.Loop {
		return a.Frames[index%len(a.Frames)]
	}
	if index >= len(a.Frames) {
		return a.Frames[len(a.Frames)-1]
	}
	return a.Frames[index]
}

func (a *Animation) FrameCount() int {
	return len(a.Frames)
}
