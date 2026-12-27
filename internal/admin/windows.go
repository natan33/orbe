//go:build windows

package admin

import (
	"fmt"
	"os"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var (
	kernel32               = syscall.NewLazyDLL("kernel32.dll")
	procGlobalMemoryStatus = kernel32.NewProc("GlobalMemoryStatusEx")
	procGetSystemTimes     = kernel32.NewProc("GetSystemTimes")
	procGetTickCount64     = kernel32.NewProc("GetTickCount64")
	procGetDiskFreeSpaceEx = kernel32.NewProc("GetDiskFreeSpaceExW")
	procCreateSnapshot     = kernel32.NewProc("CreateToolhelp32Snapshot")
	procProcess32First     = kernel32.NewProc("Process32FirstW")
	procProcess32Next      = kernel32.NewProc("Process32NextW")
	procCloseHandle        = kernel32.NewProc("CloseHandle")
)

type filetime struct{ Low, High uint32 }

func (f filetime) u64() uint64 { return uint64(f.High)<<32 | uint64(f.Low) }

func systemTimes() (idle, total uint64, err error) {
	var i, k, u filetime
	r, _, e := procGetSystemTimes.Call(
		uintptr(unsafe.Pointer(&i)), uintptr(unsafe.Pointer(&k)), uintptr(unsafe.Pointer(&u)))
	if r == 0 {
		return 0, 0, e
	}
	return i.u64(), k.u64() + u.u64(), nil
}

func collectPlatform(s *Snapshot) {
	if idle1, total1, err := systemTimes(); err != nil {
		s.note("cpu", err)
	} else {
		time.Sleep(100 * time.Millisecond)
		if idle2, total2, err := systemTimes(); err == nil && total2 > total1 {
			pct := 100 * (1 - float64(idle2-idle1)/float64(total2-total1))
			s.CPUPercent = &pct
		} else if err != nil {
			s.note("cpu", err)
		}
	}
	var mem struct {
		Length               uint32
		MemoryLoad           uint32
		TotalPhys, AvailPhys uint64
		TotalPage, AvailPage uint64
		TotalVirt, AvailVirt uint64
		AvailExtendedVirt    uint64
	}
	mem.Length = uint32(unsafe.Sizeof(mem))
	if r, _, e := procGlobalMemoryStatus.Call(uintptr(unsafe.Pointer(&mem))); r == 0 {
		s.note("ram", e)
	} else {
		s.MemTotal, s.MemUsed = mem.TotalPhys, mem.TotalPhys-mem.AvailPhys
	}
	if r, _, _ := procGetTickCount64.Call(); r > 0 {
		s.Uptime = time.Duration(r) * time.Millisecond
	}
	drive := os.Getenv("SystemDrive")
	if len(drive) != 2 || drive[1] != ':' {
		drive = "C:"
	}
	path, _ := syscall.UTF16PtrFromString(drive + `\`)
	var freeAvail, total, free uint64
	r, _, e := procGetDiskFreeSpaceEx.Call(uintptr(unsafe.Pointer(path)),
		uintptr(unsafe.Pointer(&freeAvail)), uintptr(unsafe.Pointer(&total)),
		uintptr(unsafe.Pointer(&free)))
	if r == 0 {
		s.note("disco", e)
	} else {
		s.DiskPath, s.DiskTotal, s.DiskFree = drive+`\`, total, freeAvail
	}
}

type processEntry struct {
	Size            uint32
	Usage           uint32
	ProcessID       uint32
	DefaultHeapID   uintptr
	ModuleID        uint32
	Threads         uint32
	ParentProcessID uint32
	PriorityClass   int32
	Flags           uint32
	ExeFile         [260]uint16
}

func listProcesses() ([]Process, error) {
	const th32csSnapProcess = 0x2
	snap, _, e := procCreateSnapshot.Call(th32csSnapProcess, 0)
	if snap == uintptr(^uintptr(0)) { // INVALID_HANDLE_VALUE
		return nil, fmt.Errorf("snapshot de processos: %v", e)
	}
	defer procCloseHandle.Call(snap)
	var out []Process
	entry := processEntry{Size: uint32(unsafe.Sizeof(processEntry{}))}
	r, _, _ := procProcess32First.Call(snap, uintptr(unsafe.Pointer(&entry)))
	for r != 0 {
		name := syscall.UTF16ToString(entry.ExeFile[:])
		out = append(out, Process{
			PID: int(entry.ProcessID), PPID: int(entry.ParentProcessID),
			Name: strings.TrimSpace(name),
		})
		entry.Size = uint32(unsafe.Sizeof(processEntry{}))
		r, _, _ = procProcess32Next.Call(snap, uintptr(unsafe.Pointer(&entry)))
	}
	return out, nil
}
