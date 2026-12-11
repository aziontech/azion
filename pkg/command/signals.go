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
// With ownGroup, cmd gets its own process group and the whole group is
// signalled, which reaches every process it spawned; the group is given until
// the grace period ends to be gone, even after cmd itself has exited.
// Otherwise cmd stays in this process's group, which is the default (see
// needsOwnGroup): only cmd itself is signalled and it is up to it to stop its
// children. SIGINT and SIGQUIT are left alone there, since Ctrl+C and Ctrl+\
// already reach the whole group.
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
			// cmd is the shell. What it started may outlive it, while it
			// cleans up or because it ignores the signal.
			if ownGroup && deadline != nil {
				waitForGroup(cmd.Process.Pid, signals, deadline)
			}
			return received, err
		case sig := <-signals:
			if received == nil {
				received = sig
				deadline = time.After(killGracePeriod)
			}
			_ = syscall.Kill(target, sig.(syscall.Signal))
		case <-deadline:
			_ = syscall.Kill(target, syscall.SIGKILL)
			deadline = nil
		}
	}
}

// waitForGroup returns once the process group is gone, killing it if it is
// still there at the deadline. Signals that arrive meanwhile are forwarded.
func waitForGroup(pgid int, signals <-chan os.Signal, deadline <-chan time.Time) {
	poll := time.NewTicker(50 * time.Millisecond)
	defer poll.Stop()

	for !groupGone(pgid) {
		select {
		case <-poll.C:
		case sig := <-signals:
			_ = syscall.Kill(-pgid, sig.(syscall.Signal))
		case <-deadline:
			_ = syscall.Kill(-pgid, syscall.SIGKILL)
			return
		}
	}
}

// isolateGroupEnv, set to "1", runs commands in their own process group when no
// terminal is involved, so that a signal sent to the CLI alone reaches every
// process they spawned. It is opt-in because whoever started the CLI may stop
// it by killing the process group it was given: SIGKILL cannot be forwarded,
// and a command in another group would be left running.
const isolateGroupEnv = "AZIONCLI_ISOLATE_PROCESS_GROUP"

// needsOwnGroup reports whether cmd should run in its own process group: only
// when isolateGroupEnv asks for it and no terminal is involved. A command that
// reads from a terminal has to stay in its foreground group to keep using it,
// and while this process has a controlling terminal at all, even with stdin
// redirected, job control (Ctrl+Z) only reaches what is in its group.
func needsOwnGroup(cmd *exec.Cmd) bool {
	if os.Getenv(isolateGroupEnv) != "1" {
		return false
	}
	if file, ok := cmd.Stdin.(*os.File); ok && term.IsTerminal(int(file.Fd())) {
		return false
	}
	return !hasControllingTerminal()
}

// hasControllingTerminal reports whether this process has a controlling
// terminal, which is what /dev/tty opens.
func hasControllingTerminal() bool {
	tty, err := os.Open("/dev/tty")
	if err != nil {
		return false
	}
	_ = tty.Close()
	return true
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
