//go:build !windows

package main

type TrayManager struct{}

func StartTray(onShow func(), onStatus func(string), onQuit func(), onWake func()) *TrayManager {
	return nil
}
func (tm *TrayManager) Notify(title, body string, urgent, compact bool) {}
func (tm *TrayManager) DismissToast()                                             {}
func (tm *TrayManager) SetTooltip(tip string)                                     {}
func (tm *TrayManager) SetDynamicIcon(windowTitle, theme, accentHex string)       {}
func (tm *TrayManager) SetUnreadBadge(count int)                                  {}
func (tm *TrayManager) Close()                                                    {}
func ApplyAppWindowIcon(windowTitle string)                                       {}
func FlashAppWindow(windowTitle string, urgent bool)                              {}
func BringAppWindowToFront(windowTitle string)                                    {}
func ForcePopWindowToFront(windowTitle string, keepAlwaysOnTop bool)              {}
func EnableTaskbarClickMinimize(windowTitle string)                               {}
func AcquireSingleInstance(windowTitle string, waitForUpdate bool) bool           { return true }
func ReleaseSingleInstance()                                                      {}
func InitWindowsAppIdentity()                                                     {}
func SetWindowsAutoStart(enabled bool)                                            {}
func copyFileToWindowsClipboard(filePath string) error                            { return nil }
