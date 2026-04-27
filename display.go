package main

import (
	"fmt"
	"strings"
	"time"
)

const (
	ansiReset  = "\033[0m"
	ansiBold   = "\033[1m"
	ansiRed    = "\033[31m"
	ansiYellow = "\033[33m"
	ansiCyan   = "\033[36m"
	ansiClear  = "\033[H\033[2J"
)

func render(procs []ProcessInfo, cfg config, alerts []Alert) {
	fmt.Print(ansiClear)
	fmt.Printf("%sproc-monitor%s  %s  interval: %v  sort: %s\n\n",
		ansiBold+ansiCyan, ansiReset,
		time.Now().Format("15:04:05"),
		cfg.interval, cfg.sortBy,
	)
	fmt.Printf("%s%-8s  %-20s  %7s  %10s%s\n",
		ansiBold, "PID", "NAME", "CPU%", "MEM (MB)", ansiReset)
	fmt.Printf("%-8s  %-20s  %7s  %10s\n",
		"---", "----", "----", "--------")

	shown := 0
	for _, p := range procs {
		if shown >= cfg.topN {
			break
		}
		if cfg.filter != "" && !strings.Contains(strings.ToLower(p.Name), strings.ToLower(cfg.filter)) {
			continue
		}

		name := p.Name
		if len(name) > 20 {
			name = name[:17] + "..."
		}

		cpuColor := ""
		switch {
		case cfg.alertCPU > 0 && p.CPUPct >= cfg.alertCPU:
			cpuColor = ansiRed
		case p.CPUPct >= 50:
			cpuColor = ansiYellow
		}

		memColor := ""
		if cfg.alertMem > 0 && p.MemMB >= cfg.alertMem {
			memColor = ansiRed
		}

		fmt.Printf("%-8d  %-20s  %s%6.1f%%%s  %s%8.1f%s\n",
			p.PID, name,
			cpuColor, p.CPUPct, ansiReset,
			memColor, p.MemMB, ansiReset,
		)
		shown++
	}

	if len(alerts) > 0 {
		fmt.Printf("\n%s⚠  ALERTS:%s\n", ansiBold+ansiRed, ansiReset)
		for _, a := range alerts {
			fmt.Printf("  [%s] PID %-6d (%s): %.1f%s  (threshold: %.1f%s)\n",
				a.Metric, a.PID, a.Name, a.Value, a.Unit, a.Threshold, a.Unit)
		}
	}
}
