//go:build windows

package localize

import (
	"syscall"
	"unsafe"
)

func platformLocale() string {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	getUserDefaultLocaleName := kernel32.NewProc("GetUserDefaultLocaleName")
	buf := make([]uint16, 85)

	ret, _, _ := getUserDefaultLocaleName.Call(
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
	)
	if ret == 0 {
		return ""
	}

	return syscall.UTF16ToString(buf)
}
