package main

import (
	"sort"
	"time"
)

type ProcessInfo struct {
	PID    int
	Name   string
	CPUPct float64
	MemMB  float64
}

type SortBy int

const (
	SortByCPU SortBy = iota
	SortByMem
)

type prevSample struct {
	cpuTicks uint64
	at       time.Time
}

type Monitor struct {
	root string
	prev map[int]prevSample
}

func NewMonitor(root string) *Monitor {
	return &Monitor{root: root, prev: make(map[int]prevSample)}
}

func (m *Monitor) Sample(by SortBy) ([]ProcessInfo, error) {
	pids, err := listPIDs(m.root)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	next := make(map[int]prevSample, len(pids))
	procs := make([]ProcessInfo, 0, len(pids))

	for _, pid := range pids {
		stat, err := readRawStat(m.root, pid)
		if err != nil {
			continue
		}

		ticks := stat.utime + stat.stime
		next[pid] = prevSample{cpuTicks: ticks, at: now}

		var cpuPct float64
		if p, ok := m.prev[pid]; ok && ticks >= p.cpuTicks {
			if elapsed := now.Sub(p.at).Seconds(); elapsed > 0 {
				cpuPct = float64(ticks-p.cpuTicks) / clkTck / elapsed * 100
			}
		}

		procs = append(procs, ProcessInfo{
			PID:    pid,
			Name:   stat.name,
			CPUPct: cpuPct,
			MemMB:  float64(stat.vmRSS) / 1024,
		})
	}
	m.prev = next

	sort.Slice(procs, func(i, j int) bool {
		if by == SortByMem {
			return procs[i].MemMB > procs[j].MemMB
		}
		return procs[i].CPUPct > procs[j].CPUPct
	})
	return procs, nil
}
