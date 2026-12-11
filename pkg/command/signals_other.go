//go:build !windows && !linux

package command

import "syscall"

// groupGone reports whether no process of the group is left.
func groupGone(pgid int) bool {
	return syscall.Kill(-pgid, 0) == syscall.ESRCH
}
