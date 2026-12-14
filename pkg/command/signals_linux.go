//go:build linux

package command

import (
	"bytes"
	"os"
	"strconv"
	"syscall"
)

// groupGone reports whether no process of the group is still running. A
// process that has exited but was not reaped yet still answers to kill(2), and
// under an init that never reaps (a container whose PID 1 is not one) it does
// so forever, so those are told apart by their state in /proc.
func groupGone(pgid int) bool {
	if syscall.Kill(-pgid, 0) == syscall.ESRCH {
		return true
	}

	entries, err := os.ReadDir("/proc")
	if err != nil {
		return false
	}
	for _, entry := range entries {
		pid, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue
		}
		state, group, ok := procStat(pid)
		if ok && group == pgid && state != 'Z' && state != 'X' {
			return false
		}
	}
	return true
}

// procStat reads the state and the process group of pid from /proc/pid/stat,
// "pid (comm) state ppid pgrp ...", where comm may itself hold spaces and
// parentheses.
func procStat(pid int) (state byte, pgid int, ok bool) {
	data, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return 0, 0, false
	}
	end := bytes.LastIndexByte(data, ')')
	if end < 0 {
		return 0, 0, false
	}
	fields := bytes.Fields(data[end+1:])
	if len(fields) < 3 || len(fields[0]) != 1 {
		return 0, 0, false
	}
	pgid, err = strconv.Atoi(string(fields[2]))
	if err != nil {
		return 0, 0, false
	}
	return fields[0][0], pgid, true
}
