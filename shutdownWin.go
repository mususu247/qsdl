//go:build windows

package qsdl

import (
	"fmt"
	"syscall"

	"golang.org/x/sys/windows"
)

const wmQueryEndSession = 0x0011

type windowsMessage struct {
	hwnd    uintptr
	message uint32
}

// isWindows11 は OS のバージョン情報から Windows 11（Build 22000 以上）かどうかを判定します。
func isWindows11() bool {
	ver := windows.RtlGetVersion()
	if ver == nil {
		return false
	}
	return ver.MajorVersion > 10 || (ver.MajorVersion == 10 && ver.BuildNumber >= 22000)
}

func installPlatformShutdownHook(app *QApplication) (func(), error) {
	// Windows 11 以外（Windows 10 等）ではフックを登録しない
	if !isWindows11() {
		return nil, nil
	}

	moduleName, err := windows.UTF16PtrFromString("SDL3.dll")
	if err != nil {
		return nil, err
	}

	var module windows.Handle
	if err := windows.GetModuleHandleEx(windows.GET_MODULE_HANDLE_EX_FLAG_UNCHANGED_REFCOUNT, moduleName, &module); err != nil {
		return nil, fmt.Errorf("find SDL3.dll: %w", err)
	}

	setMessageHook, err := windows.GetProcAddress(module, "SDL_SetWindowsMessageHook")
	if err != nil {
		return nil, fmt.Errorf("find SDL_SetWindowsMessageHook: %w", err)
	}

	callback := windows.NewCallback(func(_ uintptr, message *windowsMessage) uintptr {
		if message != nil && message.message == wmQueryEndSession {
			app.Quit()
		}
		return 1
	})
	syscall.SyscallN(setMessageHook, callback, 0)

	return func() {
		syscall.SyscallN(setMessageHook, 0, 0)
	}, nil
}
