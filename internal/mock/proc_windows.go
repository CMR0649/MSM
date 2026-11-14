//go:build windows

package mock

import (
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

type processMemoryCounters struct {
	Cb                         uint32
	PageFaultCount             uint32
	PeakWorkingSetSize         uintptr
	WorkingSetSize             uintptr
	QuotaPeakPagedPoolUsage    uintptr
	QuotaPagedPoolUsage        uintptr
	QuotaPeakNonPagedPoolUsage uintptr
	QuotaNonPagedPoolUsage     uintptr
	PagefileUsage              uintptr
	PeakPagefileUsage          uintptr
}

var (
	psapi                    = windows.NewLazySystemDLL("psapi.dll")
	procGetProcessMemoryInfo = psapi.NewProc("GetProcessMemoryInfo")
)

func procUsage(p *process) (float64, int) {
	if p == nil || p.cmd == nil || p.cmd.Process == nil {
		return 0, 0
	}
	pids := processTree(uint32(p.cmd.Process.Pid))
	ticks, mem := processTotals(pids)
	now := time.Now()
	if p.lastAt.IsZero() || ticks < p.lastCPU {
		p.lastCPU, p.lastAt = ticks, now
		return 0, mem
	}
	delta := ticks - p.lastCPU
	elapsed := now.Sub(p.lastAt).Seconds()
	p.lastCPU, p.lastAt = ticks, now
	if elapsed <= 0 {
		return 0, mem
	}
	// FILETIME is in 100 ns units; one second is 10,000,000 units.
	return float64(delta) / (elapsed * 1e7) * 100, mem
}

func processTree(root uint32) []uint32 {
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return []uint32{root}
	}
	defer windows.CloseHandle(snapshot)
	children := make(map[uint32][]uint32)
	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	if err := windows.Process32First(snapshot, &entry); err != nil {
		return []uint32{root}
	}
	for {
		children[entry.ParentProcessID] = append(children[entry.ParentProcessID], entry.ProcessID)
		if err := windows.Process32Next(snapshot, &entry); err != nil {
			break
		}
	}
	out := []uint32{root}
	seen := map[uint32]bool{root: true}
	for i := 0; i < len(out); i++ {
		for _, child := range children[out[i]] {
			if !seen[child] {
				seen[child] = true
				out = append(out, child)
			}
		}
	}
	return out
}

func processTotals(pids []uint32) (uint64, int) {
	var ticks uint64
	mem := 0
	for _, pid := range pids {
		processTicks, processMem := processMetrics(pid)
		ticks += processTicks
		mem += processMem
	}
	return ticks, mem
}

func processMetrics(pid uint32) (uint64, int) {
	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_INFORMATION|windows.PROCESS_VM_READ, false, pid)
	if err != nil {
		handle, err = windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
		if err != nil {
			return 0, 0
		}
	}
	defer windows.CloseHandle(handle)
	var creation, exit, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(handle, &creation, &exit, &kernel, &user); err != nil {
		return 0, 0
	}
	return filetimeTicks(user) + filetimeTicks(kernel), processMemory(handle)
}

func filetimeTicks(ft windows.Filetime) uint64 {
	return uint64(ft.HighDateTime)<<32 | uint64(ft.LowDateTime)
}

func processMemory(handle windows.Handle) int {
	var counters processMemoryCounters
	counters.Cb = uint32(unsafe.Sizeof(counters))
	r1, _, _ := procGetProcessMemoryInfo.Call(
		uintptr(handle),
		uintptr(unsafe.Pointer(&counters)),
		uintptr(counters.Cb),
	)
	if r1 == 0 {
		return 0
	}
	return int(counters.WorkingSetSize / 1024 / 1024)
}
