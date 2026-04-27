package main

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func makeFakeProcEntry(t *testing.T, root string, pid int, statLine, statusContent string) {
	t.Helper()
	dir := filepath.Join(root, itoa(pid))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	must(t, os.WriteFile(filepath.Join(dir, "stat"), []byte(statLine), 0o644))
	must(t, os.WriteFile(filepath.Join(dir, "status"), []byte(statusContent), 0o644))
}

func itoa(n int) string {
	return strconv.Itoa(n)
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestListPIDs_OnlyDirs(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "1"), 0o755)
	os.MkdirAll(filepath.Join(root, "42"), 0o755)
	os.MkdirAll(filepath.Join(root, "notapid"), 0o755)
	os.WriteFile(filepath.Join(root, "version"), []byte("Linux"), 0o644)

	pids, err := listPIDs(root)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(pids) != 2 {
		t.Fatalf("want 2 PIDs, got %d: %v", len(pids), pids)
	}
}

func TestReadRawStat_Fields(t *testing.T) {
	root := t.TempDir()
	statLine := "1234 (myprocess) S 1 1234 1234 0 -1 4194304 100 0 0 0 42 17 0 0 20 0 1 0 0 0 0 0"
	statusContent := "Name:\tmyprocess\nVmRSS:\t4096 kB\n"
	makeFakeProcEntry(t, root, 1234, statLine, statusContent)

	s, err := readRawStat(root, 1234)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.name != "myprocess" {
		t.Errorf("name: got %q, want %q", s.name, "myprocess")
	}
	if s.utime != 42 {
		t.Errorf("utime: got %d, want 42", s.utime)
	}
	if s.stime != 17 {
		t.Errorf("stime: got %d, want 17", s.stime)
	}
	if s.vmRSS != 4096 {
		t.Errorf("vmRSS: got %d, want 4096", s.vmRSS)
	}
}

func TestReadRawStat_NameWithSpacesAndParens(t *testing.T) {
	root := t.TempDir()
	statLine := "99 (my (proc)) S 1 99 99 0 -1 0 0 0 0 0 10 5 0 0 20 0 1 0 0 0 0 0"
	makeFakeProcEntry(t, root, 99, statLine, "VmRSS:\t2048 kB\n")

	s, err := readRawStat(root, 99)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.name != "my (proc)" {
		t.Errorf("name: got %q, want %q", s.name, "my (proc)")
	}
	if s.utime != 10 {
		t.Errorf("utime: got %d, want 10", s.utime)
	}
}

func TestReadRawStat_MissingProcess(t *testing.T) {
	root := t.TempDir()
	_, err := readRawStat(root, 9999)
	if err == nil {
		t.Fatal("expected error for non-existent PID, got nil")
	}
}

func TestCheckAlerts_CPU(t *testing.T) {
	procs := []ProcessInfo{
		{PID: 1, Name: "hungry", CPUPct: 95.0, MemMB: 10},
		{PID: 2, Name: "idle", CPUPct: 1.0, MemMB: 5},
	}
	alerts := checkAlerts(procs, 80.0, 0)
	if len(alerts) != 1 || alerts[0].PID != 1 {
		t.Fatalf("expected 1 CPU alert for PID 1, got %v", alerts)
	}
}

func TestCheckAlerts_Mem(t *testing.T) {
	procs := []ProcessInfo{
		{PID: 1, Name: "bloat", CPUPct: 1.0, MemMB: 512},
		{PID: 2, Name: "lean", CPUPct: 1.0, MemMB: 10},
	}
	alerts := checkAlerts(procs, 0, 256.0)
	if len(alerts) != 1 || alerts[0].PID != 1 {
		t.Fatalf("expected 1 MEM alert for PID 1, got %v", alerts)
	}
}

func TestCheckAlerts_BothDisabled(t *testing.T) {
	procs := []ProcessInfo{
		{PID: 1, Name: "proc", CPUPct: 99.0, MemMB: 9999},
	}
	if alerts := checkAlerts(procs, 0, 0); len(alerts) != 0 {
		t.Fatalf("expected 0 alerts when thresholds are 0, got %d", len(alerts))
	}
}

func TestCheckAlerts_NoneBreaching(t *testing.T) {
	procs := []ProcessInfo{
		{PID: 1, Name: "normal", CPUPct: 5.0, MemMB: 50},
	}
	if alerts := checkAlerts(procs, 80.0, 256.0); len(alerts) != 0 {
		t.Fatalf("expected 0 alerts, got %d", len(alerts))
	}
}
