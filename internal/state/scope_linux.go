package state

import (
	"bytes"
	"errors"
	"fmt"
	"os"
)

// processStart is field 22 of /proc/PID/stat, the start time in clock ticks
// since boot.
func processStart(pid int) (string, error) {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return "", err
	}

	// The command name, field 2, is in parentheses and can hold spaces.
	_, after, ok := bytes.CutLast(data, []byte{')'})
	if !ok {
		return "", errors.New("unexpected /proc stat format")
	}

	fields := bytes.Fields(after)
	// fields[0] is field 3, so field 22 is fields[19].
	if len(fields) < 20 {
		return "", errors.New("unexpected /proc stat format")
	}

	return string(fields[19]), nil
}
