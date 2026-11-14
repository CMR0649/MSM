//go:build linux

package mock

import (
	"os"
	"strconv"
	"strings"
	"time"
)

func procUsage(p *process) (float64, int) {
	if p == nil || p.cmd == nil || p.cmd.Process == nil {
		return 0, 0
	}
	pid := p.cmd.Process.Pid
	mem := readRSS(pid)
	stat, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return 0, mem
	}
	fields := strings.Fields(string(stat))
	if len(fields) < 15 {
		return 0, mem
	}
	utime, _ := strconv.ParseUint(fields[13], 10, 64)
	stime, _ := strconv.ParseUint(fields[14], 10, 64)
	now := time.Now()
	if p.lastAt.IsZero() {
		p.lastCPU, p.lastAt = utime+stime, now
		return 0, mem
	}
	delta := (utime + stime) - p.lastCPU
	elapsed := now.Sub(p.lastAt).Seconds()
	p.lastCPU, p.lastAt = utime+stime, now
	if elapsed <= 0 {
		return 0, mem
	}
	// Linux USER_HZ is 100 on virtually all distributions.
	return float64(delta) / 100 / elapsed * 100, mem
}

func readRSS(pid int) int {
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/status")
	if err != nil {
		return 0
	}
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "VmRSS:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				kb, _ := strconv.Atoi(fields[1])
				return kb / 1024
			}
		}
	}
	return 0
}
