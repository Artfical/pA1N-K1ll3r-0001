//go:build windows

package mem

import (
	"encoding/binary"
	"fmt"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

func FindProcessByName(name string) (uint32, error) {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return 0, err
	}
	defer windows.CloseHandle(snap)
	want := strings.ToLower(name)
	wantNoExt := strings.TrimSuffix(want, ".exe")
	e := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(snap, &e); err == nil; err = windows.Process32Next(snap, &e) {
		n := strings.ToLower(windows.UTF16ToString(e.ExeFile[:]))
		if n == want || strings.TrimSuffix(n, ".exe") == wantNoExt {
			return e.ProcessID, nil
		}
	}
	return 0, fmt.Errorf("no process named %s is running", name)
}

type Values struct {
	Diff  byte
	Score uint32
}

func readAt(h windows.Handle, addr uint64, n int) ([]byte, error) {
	buf := make([]byte, n)
	var done uintptr
	err := windows.ReadProcessMemory(h, uintptr(addr), &buf[0], uintptr(n), &done)
	if err != nil {
		return nil, err
	}
	if int(done) != n {
		return nil, fmt.Errorf("short read at %#x: got %d of %d bytes", addr, done, n)
	}
	return buf, nil
}

func Snapshot(h windows.Handle, diffAddr, scoreAddr uint64) Values {
	v := Values{}
	if b, err := readAt(h, diffAddr, 1); err == nil {
		v.Diff = b[0]
	}
	if b, err := readAt(h, scoreAddr, 4); err == nil {
		v.Score = binary.LittleEndian.Uint32(b)
	}
	return v
}

// WriteWinCondition writes the difficulty byte and score the real rensenWare
// code (per its own published RansomNote.cs) reads from a process named th12.
func WriteWinCondition(h windows.Handle, diffAddr, scoreAddr uint64, diff byte, score uint32) error {
	var n uintptr
	if err := windows.WriteProcessMemory(h, uintptr(diffAddr), &diff, 1, &n); err != nil || n != 1 {
		return fmt.Errorf("writing difficulty at %#x: %w", diffAddr, err)
	}
	b := make([]byte, 4)
	binary.LittleEndian.PutUint32(b, score)
	if err := windows.WriteProcessMemory(h, uintptr(scoreAddr), &b[0], 4, &n); err != nil || n != 4 {
		return fmt.Errorf("writing score at %#x: %w", scoreAddr, err)
	}
	return nil
}
