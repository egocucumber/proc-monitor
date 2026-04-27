package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const clkTck = 100.0

type rawStat struct {
	pid   int
	name  string
	utime uint64
	stime uint64
	vmRSS uint64
}

func listPIDs(root string) ([]int, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, fmt.Errorf("readdir %s: %w", root, err)
	}
	pids := make([]int, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if pid, err := strconv.Atoi(e.Name()); err == nil {
			pids = append(pids, pid)
		}
	}
	return pids, nil
}

func readRawStat(root string, pid int) (rawStat, error) {
	data, err := os.ReadFile(fmt.Sprintf("%s/%d/stat", root, pid))
	if err != nil {
		return rawStat{}, err
	}
	s := string(data)
	lo := strings.Index(s, "(")
	hi := strings.LastIndex(s, ")")
	if lo < 0 || hi < 0 || hi <= lo {
		return rawStat{}, fmt.Errorf("pid %d: malformed stat", pid)
	}

	name := s[lo+1 : hi]

	fields := strings.Fields(s[hi+2:])
	if len(fields) < 13 {
		return rawStat{}, fmt.Errorf("pid %d: too few fields in stat", pid)
	}
	utime, _ := strconv.ParseUint(fields[11], 10, 64)
	stime, _ := strconv.ParseUint(fields[12], 10, 64)

	return rawStat{
		pid:   pid,
		name:  name,
		utime: utime,
		stime: stime,
		vmRSS: readVmRSS(root, pid),
	}, nil
}

func readVmRSS(root string, pid int) uint64 {
	data, err := os.ReadFile(fmt.Sprintf("%s/%d/status", root, pid))
	if err != nil {
		return 0
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "VmRSS:") {
			f := strings.Fields(line)
			if len(f) >= 2 {
				v, _ := strconv.ParseUint(f[1], 10, 64)
				return v
			}
		}
	}
	return 0
}
