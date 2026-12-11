//go:build !windows

package command

import (
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/term"
)

// killGracePeriod is how long a command has to exit after a signal was
// forwarded to it before it is killed.
var killGracePeriod = 10 * time.Second

// runForwardingSignals runs cmd and, while it runs, passes the signals that
// would stop this process on to it, so that stopping the CLI also stops what
// it started (a dev server holding a port, for instance) instead of leaving it
// orphaned. It returns the signal that was forwarded, if any, once cmd exits.
//
// Away from a terminal, cmd gets its own process group and the whole group is
// signalled, which reaches every process it spawned. When cmd reads from a
// terminal it has to stay in the terminal's foreground group to keep using it,
// so only cmd itself is signalled and it is up to it to stop its children;
// SIGINT and SIGQUIT are left alone there, since Ctrl+C and Ctrl+\ already
// reach the whole group.
func runForwardingSignals(cmd *exec.Cmd, ownGroup bool) (os.Signal, error) {
	forwarded := []os.Signal{syscall.SIGTERM, syscall.SIGHUP}
	if ownGroup {
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		forwarded = append(forwarded, syscall.SIGINT, syscall.SIGQUIT)
	}

	signals := make(chan os.Signal, 1)
	for _, sig := range forwarded {
		// A signal this process was started ignoring stays ignored.
		if !signal.Ignored(sig) {
			signal.Notify(signals, sig)
		}
	}
	defer signal.Stop(signals)

	if err := cmd.Start(); err != nil {
		return nil, err
	}

	target := cmd.Process.Pid
	if ownGroup {
		target = -target
	}

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	var received os.Signal
	var deadline <-chan time.Time
	for {
		select {
		case err := <-done:
			return received, err
		case sig := <-signals:
			if received == nil {
				received = sig
				deadline = time.After(killGracePeriod)
			}
			_ = syscall.Kill(target, sig.(syscall.Signal))
		case <-deadline:
			_ = syscall.Kill(target, syscall.SIGKILL)
		}
	}
}

// readsFromTerminal reports whether cmd's stdin is a terminal.
func readsFromTerminal(cmd *exec.Cmd) bool {
	file, ok := cmd.Stdin.(*os.File)
	return ok && term.IsTerminal(int(file.Fd()))
}

// exitBySignal ends this process the way sig would have, had it not been
// caught to be forwarded, so that whoever sent it sees the usual exit status.
func exitBySignal(sig os.Signal) {
	signal.Reset(sig)
	_ = syscall.Kill(os.Getpid(), sig.(syscall.Signal))
	// The signal is delivered asynchronously.
	time.Sleep(time.Second)
	os.Exit(1)
}
