//go:build !windows

package qsdl

func installPlatformShutdownHook(_ *QApplication) (func(), error) {
	return nil, nil
}
