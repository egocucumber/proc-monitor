package main

type Alert struct {
	PID       int
	Name      string
	Metric    string
	Value     float64
	Threshold float64
	Unit      string
}

func checkAlerts(procs []ProcessInfo, alertCPU, alertMem float64) []Alert {
	var alerts []Alert
	for _, p := range procs {
		if alertCPU > 0 && p.CPUPct >= alertCPU {
			alerts = append(alerts, Alert{
				PID: p.PID, Name: p.Name,
				Metric: "CPU", Value: p.CPUPct, Threshold: alertCPU, Unit: "%",
			})
		}
		if alertMem > 0 && p.MemMB >= alertMem {
			alerts = append(alerts, Alert{
				PID: p.PID, Name: p.Name,
				Metric: "MEM", Value: p.MemMB, Threshold: alertMem, Unit: "MB",
			})
		}
	}
	return alerts
}
