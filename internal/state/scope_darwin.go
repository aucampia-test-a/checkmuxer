package state

import (
	"fmt"

	"golang.org/x/sys/unix"
)

func processStart(pid int) (string, error) {
	info, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
	if err != nil {
		return "", err
	}

	if info.Proc.P_pid != int32(pid) {
		return "", fmt.Errorf("no process %d", pid)
	}

	t := info.Proc.P_starttime

	return fmt.Sprintf("%d.%06d", t.Sec, t.Usec), nil
}
