//go:build linux

package admin

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func readProc(name string) (string, error) {
	b, err := os.ReadFile("/proc/" + name)
	return string(b), err
}

func cpuTimes() (idle, total uint64, err error) {
	data, err := readProc("stat")
	if err != nil {
		return 0, 0, err
	}
	for _, line := range strings.Split(data, "\n") {
		if strings.HasPrefix(line, "cpu ") {
			f := strings.Fields(line)[1:]
			for i, v := range f {
				n, _ := strconv.ParseUint(v, 10, 64)
				total += n
				if i == 3 || i == 4 { // idle + iowait
					idle += n
				}
			}
			return idle, total, nil
		}
	}
	return 0, 0, fmt.Errorf("linha cpu ausente em /proc/stat")
}

func collectPlatform(s *Snapshot) {
	if idle1, total1, err := cpuTimes(); err != nil {
		s.note("cpu", err)
	} else {
		time.Sleep(100 * time.Millisecond)
		if idle2, total2, err := cpuTimes(); err == nil && total2 > total1 {
			pct := 100 * (1 - float64(idle2-idle1)/float64(total2-total1))
			s.CPUPercent = &pct
		} else if err != nil {
			s.note("cpu", err)
		}
	}
	if data, err := readProc("meminfo"); err != nil {
		s.note("ram", err)
	} else {
		var total, avail uint64
		for _, line := range strings.Split(data, "\n") {
			f := strings.Fields(line)
			if len(f) < 2 {
				continue
			}
			kb, _ := strconv.ParseUint(f[1], 10, 64)
			switch f[0] {
			case "MemTotal:":
				total = kb * 1024
			case "MemAvailable:":
				avail = kb * 1024
			}
		}
		if total > 0 {
			s.MemTotal, s.MemUsed = total, total-avail
		} else {
			s.note("ram", fmt.Errorf("MemTotal ausente"))
		}
	}
	if data, err := readProc("loadavg"); err != nil {
		s.note("load", err)
	} else if f := strings.Fields(data); len(f) > 0 {
		if v, err := strconv.ParseFloat(f[0], 64); err == nil {
			s.Load1 = &v
		}
	}
	if data, err := readProc("uptime"); err != nil {
		s.note("uptime", err)
	} else if f := strings.Fields(data); len(f) > 0 {
		if v, err := strconv.ParseFloat(f[0], 64); err == nil {
			s.Uptime = time.Duration(v) * time.Second
		}
	}
	var st syscall.Statfs_t
	if err := syscall.Statfs("/", &st); err != nil {
		s.note("disco", err)
	} else {
		s.DiskPath = "/"
		s.DiskTotal = st.Blocks * uint64(st.Bsize)
		s.DiskFree = st.Bavail * uint64(st.Bsize)
	}
}

func listProcesses() ([]Process, error) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, err
	}
	var out []Process
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		p := Process{PID: pid}
		if comm, err := readProc(e.Name() + "/comm"); err == nil {
			p.Name = strings.TrimSpace(comm)
		}
		if stat, err := readProc(e.Name() + "/stat"); err == nil {
			// comm entre parênteses pode ter espaço: campos após o último ')'
			if i := strings.LastIndex(stat, ")"); i >= 0 {
				f := strings.Fields(stat[i+1:])
				if len(f) >= 2 {
					p.State = f[0]
					p.PPID, _ = strconv.Atoi(f[1])
				}
			}
		}
		if status, err := readProc(e.Name() + "/status"); err == nil {
			for _, line := range strings.Split(status, "\n") {
				if strings.HasPrefix(line, "Uid:") {
					if f := strings.Fields(line); len(f) > 1 {
						p.User = f[1]
					}
				}
			}
		}
		if p.Name != "" {
			out = append(out, p)
		}
	}
	return out, nil
}
