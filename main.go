package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type config struct {
	interval time.Duration
	topN     int
	sortBy   string
	alertCPU float64
	alertMem float64
	filter   string
}

func main() {
	var cfg config
	flag.DurationVar(&cfg.interval, "interval", 2*time.Second, "refresh interval (e.g. 1s, 500ms)")
	flag.IntVar(&cfg.topN, "top", 15, "number of processes to display")
	flag.StringVar(&cfg.sortBy, "sort", "cpu", "sort by: cpu | mem")
	flag.Float64Var(&cfg.alertCPU, "alert-cpu", 0, "alert when process CPU% ≥ value  (0 = off)")
	flag.Float64Var(&cfg.alertMem, "alert-mem", 0, "alert when process MEM MB ≥ value (0 = off)")
	flag.StringVar(&cfg.filter, "filter", "", "show only processes whose name contains this substring")
	flag.Parse()

	sortBy := SortByCPU
	if cfg.sortBy == "mem" {
		sortBy = SortByMem
	}

	m := NewMonitor("/proc")

	if _, err := m.Sample(sortBy); err != nil {
		fmt.Fprintf(os.Stderr, "error reading /proc: %v\n", err)
		os.Exit(1)
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	ticker := time.NewTicker(cfg.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			procs, err := m.Sample(sortBy)
			if err != nil {
				fmt.Fprintf(os.Stderr, "sample error: %v\n", err)
				continue
			}
			alerts := checkAlerts(procs, cfg.alertCPU, cfg.alertMem)
			render(procs, cfg, alerts)

		case <-stop:
			fmt.Print(ansiClear)
			fmt.Println("bye.")
			return
		}
	}
}
