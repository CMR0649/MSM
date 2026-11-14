//go:build !linux && !windows

package mock

func procUsage(p *process) (float64, int) { return 0, 0 }
