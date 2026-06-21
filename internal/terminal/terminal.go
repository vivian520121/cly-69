package terminal

import (
	"os"
	"syscall"
	"unsafe"
)

type State struct {
	orig syscall.Termios
}

func MakeRaw(fd uintptr) (*State, error) {
	var state State

	_, _, err := syscall.Syscall(
		syscall.SYS_IOCTL,
		fd,
		syscall.TIOCGETA,
		uintptr(unsafe.Pointer(&state.orig)),
	)
	if err != 0 {
		return nil, err
	}

	raw := state.orig
	raw.Lflag &^= syscall.ECHO | syscall.ICANON | syscall.ISIG | syscall.IEXTEN
	raw.Iflag &^= syscall.BRKINT | syscall.ICRNL | syscall.INPCK | syscall.ISTRIP | syscall.IXON
	raw.Cflag &^= syscall.CSIZE | syscall.PARENB
	raw.Cflag |= syscall.CS8
	raw.Cc[syscall.VMIN] = 1
	raw.Cc[syscall.VTIME] = 0

	_, _, err = syscall.Syscall(
		syscall.SYS_IOCTL,
		fd,
		syscall.TIOCSETA,
		uintptr(unsafe.Pointer(&raw)),
	)
	if err != 0 {
		return nil, err
	}

	return &state, nil
}

func (s *State) Restore(fd uintptr) error {
	_, _, err := syscall.Syscall(
		syscall.SYS_IOCTL,
		fd,
		syscall.TIOCSETA,
		uintptr(unsafe.Pointer(&s.orig)),
	)
	if err != 0 {
		return err
	}
	return nil
}

func ReadKey() (byte, error) {
	state, err := MakeRaw(os.Stdin.Fd())
	if err != nil {
		return 0, err
	}
	defer state.Restore(os.Stdin.Fd())

	var buf [1]byte
	_, err = os.Stdin.Read(buf[:])
	return buf[0], err
}

func HideCursor() {
	os.Stdout.WriteString("\033[?25l")
}

func ShowCursor() {
	os.Stdout.WriteString("\033[?25h")
}

func ClearScreen() {
	os.Stdout.WriteString("\033[2J\033[H")
}

func MoveCursorHome() {
	os.Stdout.WriteString("\033[H")
}
