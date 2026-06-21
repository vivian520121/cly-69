package player

import (
	"fmt"
	"time"

	"canim/internal/canvas"
)

type Player struct {
	Animation    *canvas.Animation
	Speed        float64
	Running      bool
	Paused       bool
	CurrentFrame int
}

func NewPlayer(anim *canvas.Animation) *Player {
	return &Player{
		Animation:    anim,
		Speed:        1.0,
		Running:      false,
		Paused:       false,
		CurrentFrame: 0,
	}
}

func (p *Player) Play() {
	p.Running = true
	p.Paused = false

	fmt.Print("\033[?25l")
	fmt.Print("\033[2J")

	defer func() {
		fmt.Print("\033[?25h")
		p.Running = false
	}()

	loopCount := 0
	for p.Running {
		if p.Paused {
			time.Sleep(100 * time.Millisecond)
			continue
		}

		frame := p.Animation.GetFrame(p.CurrentFrame)
		if frame == nil {
			break
		}

		p.displayFrame(frame)

		delay := time.Duration(float64(p.Animation.FrameDelay)/p.Speed) * time.Millisecond
		time.Sleep(delay)

		p.CurrentFrame++

		if p.CurrentFrame >= p.Animation.FrameCount() {
			loopCount++
			if !p.Animation.Loop {
				break
			}
			if p.Animation.LoopCount > 0 && loopCount >= p.Animation.LoopCount {
				break
			}
			p.CurrentFrame = 0
		}
	}
}

func (p *Player) Stop() {
	p.Running = false
}

func (p *Player) TogglePause() {
	p.Paused = !p.Paused
}

func (p *Player) SetSpeed(speed float64) {
	if speed > 0 {
		p.Speed = speed
	}
}

func (p *Player) displayFrame(frame *canvas.Frame) {
	fmt.Print("\033[H")
	fmt.Println(frame.String())
	fmt.Printf("\n[帧 %d/%d | 速度: %.1fx | 按 q 退出]\n",
		p.CurrentFrame+1, p.Animation.FrameCount(), p.Speed)
}
