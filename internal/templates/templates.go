package templates

import (
	"math/rand"
	"strings"
	"time"

	"canim/internal/canvas"
)

func Typewriter(text string, width, height int) *canvas.Animation {
	anim := canvas.NewAnimation()
	anim.FrameDelay = 100
	anim.Loop = false

	lines := wrapText(text, width-4)
	totalChars := 0
	for _, line := range lines {
		totalChars += len(line)
	}

	startY := (height - len(lines)) / 2
	if startY < 1 {
		startY = 1
	}

	displayed := 0
	currentLine := 0
	currentCol := 0

	for i := 0; i <= totalChars; i++ {
		frame := canvas.NewFrame(width, height)
		frame.DrawBox(0, 0, width, height, '#')

		charsLeft := i
		for lineIdx := 0; lineIdx < len(lines) && charsLeft > 0; lineIdx++ {
			line := lines[lineIdx]
			charsToShow := charsLeft
			if charsToShow > len(line) {
				charsToShow = len(line)
			}
			frame.DrawText(2, startY+lineIdx, line[:charsToShow])
			charsLeft -= charsToShow
		}

		if i < totalChars {
			cursorLine := 0
			cursorCol := i
			for cursorLine < len(lines) && cursorCol > len(lines[cursorLine]) {
				cursorCol -= len(lines[cursorLine])
				cursorLine++
			}
			if cursorLine < len(lines) {
				frame.Set(2+cursorCol, startY+cursorLine, '_')
			}
		}

		anim.AddFrame(frame)
	}

	_ = currentLine
	_ = currentCol
	_ = displayed

	return anim
}

func wrapText(text string, maxWidth int) []string {
	var lines []string
	words := strings.Fields(text)

	if len(words) == 0 {
		return []string{text}
	}

	currentLine := words[0]
	for _, word := range words[1:] {
		if len(currentLine)+1+len(word) <= maxWidth {
			currentLine += " " + word
		} else {
			lines = append(lines, currentLine)
			currentLine = word
		}
	}
	lines = append(lines, currentLine)

	return lines
}

func DotLoader(width, height int, style string) *canvas.Animation {
	anim := canvas.NewAnimation()
	anim.FrameDelay = 200
	anim.Loop = true

	styles := map[string][]string{
		"dots":    {".  ", ".. ", "...", " ..", "  .", "   "},
		"spinner": {"|", "/", "-", "\\"},
		"pulse":   {"o", "O", "0", "O"},
		"bounce":  {"__*-", "_*--", "*---", "_*--"},
	}

	frames, ok := styles[style]
	if !ok {
		frames = styles["dots"]
	}

	centerY := height / 2
	label := "Loading"
	labelX := (width - len(label) - len(frames[0]) - 1) / 2
	if labelX < 1 {
		labelX = 1
	}

	for _, f := range frames {
		frame := canvas.NewFrame(width, height)
		frame.DrawText(labelX, centerY, label+" "+f)
		anim.AddFrame(frame)
	}

	return anim
}

func StarField(width, height int, stars int) *canvas.Animation {
	anim := canvas.NewAnimation()
	anim.FrameDelay = 50
	anim.Loop = true

	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	starChars := []rune{'.', '*', '+', 'x', 'X', '#', '%', '@'}
	numFrames := 20

	type star struct {
		x     int
		y     int
		speed int
		char  rune
	}

	starField := make([]star, stars)
	for i := range starField {
		starField[i] = star{
			x:     r.Intn(width),
			y:     r.Intn(height),
			speed: r.Intn(3) + 1,
			char:  starChars[r.Intn(len(starChars))],
		}
	}

	for frameIdx := 0; frameIdx < numFrames; frameIdx++ {
		frame := canvas.NewFrame(width, height)

		for i := range starField {
			s := &starField[i]
			s.x -= s.speed
			if s.x < 0 {
				s.x = width - 1
				s.y = r.Intn(height)
				s.speed = r.Intn(3) + 1
				s.char = starChars[r.Intn(len(starChars))]
			}
			frame.Set(s.x, s.y, s.char)

			if s.speed >= 2 && s.x+1 < width {
				frame.Set(s.x+1, s.y, '.')
			}
			if s.speed >= 3 && s.x+2 < width {
				frame.Set(s.x+2, s.y, '.')
			}
		}

		anim.AddFrame(frame)
	}

	return anim
}

func MeteorShower(width, height int, count int) *canvas.Animation {
	anim := canvas.NewAnimation()
	anim.FrameDelay = 80
	anim.Loop = true

	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	numFrames := 30

	type meteor struct {
		x     int
		y     int
		speed int
		len   int
	}

	meteors := make([]meteor, count)
	for i := range meteors {
		meteors[i] = meteor{
			x:     r.Intn(width),
			y:     r.Intn(height * 2),
			speed: r.Intn(2) + 2,
			len:   r.Intn(5) + 3,
		}
	}

	for frameIdx := 0; frameIdx < numFrames; frameIdx++ {
		frame := canvas.NewFrame(width, height)

		for i := 0; i < 30; i++ {
			sx := r.Intn(width)
			sy := r.Intn(height)
			frame.Set(sx, sy, '.')
		}

		for i := range meteors {
			m := &meteors[i]
			m.x -= m.speed
			m.y += m.speed / 2

			if m.y > height+m.len || m.x < -m.len {
				m.x = width + r.Intn(20)
				m.y = r.Intn(height/2) - height/4
				m.speed = r.Intn(2) + 2
				m.len = r.Intn(5) + 3
			}

			for j := 0; j < m.len; j++ {
				px := m.x + j
				py := m.y - j
				if px >= 0 && px < width && py >= 0 && py < height {
					if j == 0 {
						frame.Set(px, py, '*')
					} else if j < 3 {
						frame.Set(px, py, '+')
					} else {
						frame.Set(px, py, '.')
					}
				}
			}
		}

		anim.AddFrame(frame)
	}

	return anim
}

func MatrixRain(width, height int) *canvas.Animation {
	anim := canvas.NewAnimation()
	anim.FrameDelay = 100
	anim.Loop = true

	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	numFrames := 30

	type column struct {
		x      int
		speed  int
		length int
		offset int
	}

	columns := make([]column, width/3)
	for i := range columns {
		columns[i] = column{
			x:      i * 3,
			speed:  r.Intn(2) + 1,
			length: r.Intn(10) + 5,
			offset: r.Intn(height * 2),
		}
	}

	chars := []rune("0123456789ABCDEFアイウエオカキクケコサシスセソ")

	for frameIdx := 0; frameIdx < numFrames; frameIdx++ {
		frame := canvas.NewFrame(width, height)

		for _, col := range columns {
			headY := (frameIdx*col.speed + col.offset) % (height + col.length)
			headY -= col.length

			for j := 0; j < col.length; j++ {
				y := headY + j
				if y >= 0 && y < height {
					char := chars[r.Intn(len(chars))]
					if j == col.length-1 {
						frame.Set(col.x, y, char)
					} else if j > col.length-3 {
						frame.Set(col.x, y, char)
					} else {
						frame.Set(col.x, y, '.')
					}
				}
			}
		}

		anim.AddFrame(frame)
	}

	return anim
}
