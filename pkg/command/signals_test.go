//go:build !windows

package command

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// startForwarding runs script through runForwardingSignals and waits for it to
// write the pid it reports to $PIDFILE. By then the signals are being
// forwarded, so sending one to this process is safe.
func startForwarding(t *testing.T, script string, ownGroup bool) (pid int, result chan os.Signal) {
	t.Helper()
	pidFile := filepath.Join(t.TempDir(), "pid")
	cmd := exec.Command(SHELL, "-c", script)
	cmd.Env = append(os.Environ(), "PIDFILE="+pidFile)

	result = make(chan os.Signal, 1)
	go func() {
		sig, _ := runForwardingSignals(cmd, ownGroup)
		result <- sig
	}()

	require.Eventually(t, func() bool {
		data, err := os.ReadFile(pidFile)
		if err != nil {
			return false
		}
		pid, err = strconv.Atoi(strings.TrimSpace(string(data)))
		return err == nil
	}, 5*time.Second, 10*time.Millisecond, "the command did not start")
	return pid, result
}

func requireGone(t *testing.T, pid int) {
	t.Helper()
	require.Eventually(t, func() bool {
		return processGone(pid)
	}, 5*time.Second, 10*time.Millisecond, "process %d is still running", pid)
}

// processGone reports whether pid is no longer running. On Linux a process
// that exited may never be reaped (a container whose PID 1 does not), and it
// answers to kill(2) for as long as it is a zombie.
func processGone(pid int) bool {
	if syscall.Kill(pid, 0) == syscall.ESRCH {
		return true
	}
	data, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return false
	}
	fields := strings.Fields(string(data[strings.LastIndexByte(string(data), ')')+1:]))
	return len(fields) > 0 && (fields[0] == "Z" || fields[0] == "X")
}

func requireForwarded(t *testing.T, result chan os.Signal, want os.Signal) {
	t.Helper()
	select {
	case sig := <-result:
		assert.Equal(t, want, sig)
	case <-time.After(5 * time.Second):
		t.Fatal("the command was not stopped")
	}
}

// Stopping the CLI stops what the command left running behind the shell, which
// is how the bundler's dev server is started.
func TestRunForwardingSignals_StopsTheWholeGroup(t *testing.T) {
	for _, sig := range []syscall.Signal{syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP} {
		t.Run(sig.String(), func(t *testing.T) {
			// The shell does not exec its command here, so sleep is a
			// grandchild that only the group signal reaches.
			grandchild, result := startForwarding(t, `sh -c 'echo $$ > "$PIDFILE"; exec sleep 60'; true`, true)

			require.NoError(t, syscall.Kill(os.Getpid(), sig))

			requireForwarded(t, result, sig)
			requireGone(t, grandchild)
		})
	}
}

// With a terminal the command stays in this process's group, and it is the
// command itself that receives the signal.
func TestRunForwardingSignals_SignalsTheCommandInTheSameGroup(t *testing.T) {
	child, result := startForwarding(t, `echo $$ > "$PIDFILE"; exec sleep 60`, false)

	pgid, err := syscall.Getpgid(child)
	require.NoError(t, err)
	assert.Equal(t, syscall.Getpgrp(), pgid)

	require.NoError(t, syscall.Kill(os.Getpid(), syscall.SIGTERM))

	requireForwarded(t, result, syscall.SIGTERM)
	requireGone(t, child)
}

func TestRunForwardingSignals_KillsACommandThatIgnoresTheSignal(t *testing.T) {
	previous := killGracePeriod
	killGracePeriod = 200 * time.Millisecond
	defer func() { killGracePeriod = previous }()

	child, result := startForwarding(t, `trap '' TERM; echo $$ > "$PIDFILE"; while :; do sleep 1; done`, true)

	require.NoError(t, syscall.Kill(os.Getpid(), syscall.SIGTERM))

	requireForwarded(t, result, syscall.SIGTERM)
	requireGone(t, child)
}

func TestRunForwardingSignals_WithoutSignal(t *testing.T) {
	sig, err := runForwardingSignals(exec.Command(SHELL, "-c", "exit 3"), true)
	assert.Nil(t, sig)
	var exitErr *exec.ExitError
	require.ErrorAs(t, err, &exitErr)
	assert.Equal(t, 3, exitErr.ExitCode())

	sig, err = runForwardingSignals(exec.Command(SHELL, "-c", "true"), false)
	assert.Nil(t, sig)
	assert.NoError(t, err)
}

// The shell exits as soon as it is signalled, but what it started ignores the
// signal: the group is still killed when the grace period ends.
func TestRunForwardingSignals_KillsWhatOutlivesTheShell(t *testing.T) {
	previous := killGracePeriod
	killGracePeriod = 300 * time.Millisecond
	defer func() { killGracePeriod = previous }()

	grandchild, result := startForwarding(t,
		`sh -c 'trap "" TERM; echo $$ > "$PIDFILE"; while :; do sleep 1; done'; true`, true)

	start := time.Now()
	require.NoError(t, syscall.Kill(os.Getpid(), syscall.SIGTERM))

	requireForwarded(t, result, syscall.SIGTERM)
	assert.GreaterOrEqual(t, time.Since(start), killGracePeriod, "returned before the grace period ended")
	requireGone(t, grandchild)
}

func TestNeedsOwnGroup(t *testing.T) {
	devNull, err := os.Open(os.DevNull)
	require.NoError(t, err)
	defer devNull.Close()

	withoutStdin := exec.Command(SHELL, "-c", "true")
	redirected := exec.Command(SHELL, "-c", "true")
	redirected.Stdin = devNull

	// The command stays in the CLI's group unless asked otherwise.
	for _, value := range []string{"", "0", "true"} {
		t.Setenv(isolateGroupEnv, value)
		assert.False(t, needsOwnGroup(withoutStdin), "%s=%q", isolateGroupEnv, value)
		assert.False(t, needsOwnGroup(redirected), "%s=%q", isolateGroupEnv, value)
	}

	// When asked, it is the controlling terminal that decides.
	t.Setenv(isolateGroupEnv, "1")
	assert.Equal(t, !hasControllingTerminal(), needsOwnGroup(withoutStdin))
	assert.Equal(t, !hasControllingTerminal(), needsOwnGroup(redirected))
}
