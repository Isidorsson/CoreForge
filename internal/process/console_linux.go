//go:build linux

package process

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

const (
	// Wide so readline does not scroll a long command sideways.
	ptyCols = 1024
	ptyRows = 1000
	// drainTimeout bounds how long output is read after the server exits, in case
	// a process it left behind still holds the terminal open.
	drainTimeout = 2 * time.Second
)

// ptyConsole is a server running in its own session on a pseudo terminal.
type ptyConsole struct {
	cmd *exec.Cmd
	pty *os.File
}

func startConsole(exe, workDir string, env []string) (console, error) {
	pty, tty, err := openPTY()
	if err != nil {
		return nil, err
	}
	defer tty.Close()

	cmd := exec.Command(exe)
	cmd.Dir = workDir
	// A dumb terminal keeps readline from emitting cursor movement and paste modes.
	cmd.Env = append(append(os.Environ(), "TERM=dumb"), env...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = tty, tty, tty
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
	if err := cmd.Start(); err != nil {
		_ = pty.Close()
		return nil, fmt.Errorf("failed to start %s: %w", exe, err)
	}
	return &ptyConsole{cmd: cmd, pty: pty}, nil
}

func openPTY() (pty, tty *os.File, err error) {
	pty, err = os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, nil, fmt.Errorf("open pseudo terminal: %w", err)
	}
	// SyscallConn rather than Fd, which would switch the file to blocking mode and
	// disable read deadlines.
	raw, err := pty.SyscallConn()
	if err == nil {
		var num int
		ctlErr := raw.Control(func(fd uintptr) {
			if err = unix.IoctlSetPointerInt(int(fd), unix.TIOCSPTLCK, 0); err != nil {
				return
			}
			if num, err = unix.IoctlGetInt(int(fd), unix.TIOCGPTN); err != nil {
				return
			}
			err = unix.IoctlSetWinsize(int(fd), unix.TIOCSWINSZ, &unix.Winsize{Col: ptyCols, Row: ptyRows})
		})
		if err == nil {
			err = ctlErr
		}
		if err == nil {
			tty, err = os.OpenFile("/dev/pts/"+strconv.Itoa(num), os.O_RDWR|syscall.O_NOCTTY, 0)
		}
	}
	if err != nil {
		_ = pty.Close()
		return nil, nil, fmt.Errorf("set up pseudo terminal: %w", err)
	}
	return pty, tty, nil
}

func (c *ptyConsole) Output() io.ReadCloser { return c.pty }
func (c *ptyConsole) Input() io.Writer      { return c.pty }
func (c *ptyConsole) Pid() int              { return c.cmd.Process.Pid }
func (c *ptyConsole) Wait() error           { return c.cmd.Wait() }

// Interrupt signals the server directly: readline turns off the terminal's own
// Ctrl+C handling at times, so typing it would not always arrive.
func (c *ptyConsole) Interrupt() error { return c.cmd.Process.Signal(os.Interrupt) }

// Close lets the reader finish. Reading ends by itself once the last process on the
// terminal is gone; closing the file here instead would discard the final lines.
func (c *ptyConsole) Close() error {
	return c.pty.SetReadDeadline(time.Now().Add(drainTimeout))
}
