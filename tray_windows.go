//go:build windows

package main

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

//go:embed assets/outpost.ico
var outpostICO []byte

//go:embed assets/outpost-phoenix-mask.png
var phoenixGlyphMaskPNG []byte

var (
	phoenixGlyphMaskOnce sync.Once
	phoenixGlyphMask     *image.Gray
)

func loadPhoenixGlyphMask() *image.Gray {
	phoenixGlyphMaskOnce.Do(func() {
		img, err := png.Decode(bytes.NewReader(phoenixGlyphMaskPNG))
		if err != nil {
			return
		}
		if g, ok := img.(*image.Gray); ok {
			phoenixGlyphMask = g
			return
		}
		b := img.Bounds()
		g := image.NewGray(image.Rect(0, 0, b.Dx(), b.Dy()))
		for y := 0; y < b.Dy(); y++ {
			for x := 0; x < b.Dx(); x++ {
				g.SetGray(x, y, color.GrayModel.Convert(img.At(b.Min.X+x, b.Min.Y+y)).(color.Gray))
			}
		}
		phoenixGlyphMask = g
	})
	return phoenixGlyphMask
}

// phoenixGlyphSample bilinearly samples the traced phoenix mark mask at icon
// coordinates u,v in [-1,1] (matching the 1024-unit SVG canvas).
func phoenixGlyphSample(mask *image.Gray, u, v float64) float64 {
	if mask == nil {
		return 0
	}
	b := mask.Bounds()
	w, h := b.Dx(), b.Dy()
	if w == 0 || h == 0 {
		return 0
	}
	fx := (u+1.0)*0.5*float64(w) - 0.5
	fy := (v+1.0)*0.5*float64(h) - 0.5
	if fx < -0.5 || fy < -0.5 || fx > float64(w)-0.5 || fy > float64(h)-0.5 {
		return 0
	}
	x0 := int(math.Floor(fx))
	y0 := int(math.Floor(fy))
	tx := fx - float64(x0)
	ty := fy - float64(y0)
	at := func(x, y int) float64 {
		if x < 0 {
			x = 0
		} else if x >= w {
			x = w - 1
		}
		if y < 0 {
			y = 0
		} else if y >= h {
			y = h - 1
		}
		return float64(mask.Pix[(y-b.Min.Y)*mask.Stride+(x-b.Min.X)]) / 255.0
	}
	top := at(x0, y0)*(1-tx) + at(x0+1, y0)*tx
	bottom := at(x0, y0+1)*(1-tx) + at(x0+1, y0+1)*tx
	return top*(1-ty) + bottom*ty
}

const (
	wmDestroy         = 0x0002
	wmPaint           = 0x000F
	wmClose           = 0x0010
	wmSetCursor       = 0x0020
	wmSetIcon         = 0x0080
	idcHand           = 32649
	wmCommand         = 0x0111
	wmTimer           = 0x0113
	wmLButtonUp       = 0x0202
	wmLButtonDblClk   = 0x0203
	wmRButtonUp       = 0x0205
	wmPowerBroadcast  = 0x0218
	pbtResumeSuspend  = 0x0007
	pbtResumeAuto     = 0x0012
	wmContextMenu     = 0x007B
	wmUser            = 0x0400
	wmTrayCallback    = wmUser + 42
	wmShowToast       = wmUser + 43
	wmHideToast       = wmUser + 44
	spiGetWorkArea    = 0x0030
	wsPopup           = 0x80000000
	wsExTopmost       = 0x00000008
	wsExToolWindow    = 0x00000080
	wsExNoActivate    = 0x08000000
	swpShowWindow     = 0x0040
	dtLeft            = 0x0000
	dtVCenter         = 0x0004
	dtSingleLine      = 0x0020
	dtNoPrefix        = 0x0800
	dtEndEllipsis     = 0x8000
	diNormal          = 0x0003
	transparentBkMode = 1
	fwRegular         = 400
	fwSemiBold        = 600
	cleartypeQuality  = 5
	ninBalloonClick   = wmUser + 5
	nimAdd            = 0x00000000
	nimModify         = 0x00000001
	nimDelete         = 0x00000002
	nifMessage        = 0x00000001
	nifIcon           = 0x00000002
	nifTip            = 0x00000004
	nifInfo           = 0x00000010
	niifInfo          = 0x00000001
	niifWarning       = 0x00000002
	niifUser          = 0x00000004
	niifLargeIcon     = 0x00000020
	mfString          = 0x00000000
	mfSeparator       = 0x00000800
	tpmRightButton    = 0x0002
	tpmReturnCmd      = 0x0100
	tpmNonotify       = 0x0080
	flashwCaption     = 0x00000001
	flashwTray        = 0x00000002
	flashwAll         = flashwCaption | flashwTray
	flashwTimerNoFG   = 0x0000000C
	iconSmall         = 0
	iconBig           = 1
	iconSmall2        = 2
	wsCaption         = 0x00C00000
	swpNoSize         = 0x0001
	swpNoMove         = 0x0002
	swpNoZOrder       = 0x0004
	swpNoActivate     = 0x0010
	swpFrameChanged   = 0x0020
	cmdTrayOpen       = 1001
	cmdTrayOnline     = 1002
	cmdTrayAway       = 1003
	cmdTrayBusy       = 1004
	cmdTrayInvisible  = 1005
	cmdTrayQuit       = 1099
)

type wndClassExW struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type winPoint struct {
	x int32
	y int32
}

type winMsg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      winPoint
}

type notifyIconDataW struct {
	cbSize            uint32
	hWnd              uintptr
	uID               uint32
	uFlags            uint32
	uCallbackMessage  uint32
	hIcon             uintptr
	szTip             [128]uint16
	dwState           uint32
	dwStateMask       uint32
	szInfo            [256]uint16
	uTimeoutOrVersion uint32
	szInfoTitle       [64]uint16
	dwInfoFlags       uint32
	guidItem          [16]byte
	hBalloonIcon      uintptr
}

type flashWInfo struct {
	cbSize    uint32
	hwnd      uintptr
	dwFlags   uint32
	uCount    uint32
	dwTimeout uint32
}

type winRect struct {
	left   int32
	top    int32
	right  int32
	bottom int32
}

type paintStruct struct {
	hdc         uintptr
	fErase      int32
	rcPaint     winRect
	fRestore    int32
	fIncUpdate  int32
	rgbReserved [32]byte
}

var (
	modUser32                  = syscall.NewLazyDLL("user32.dll")
	modGdi32                   = syscall.NewLazyDLL("gdi32.dll")
	modShell32                 = syscall.NewLazyDLL("shell32.dll")
	modKernel32                = syscall.NewLazyDLL("kernel32.dll")
	modAdvapi32                = syscall.NewLazyDLL("advapi32.dll")
	modOle32                   = syscall.NewLazyDLL("ole32.dll")
	procCoInitializeEx         = modOle32.NewProc("CoInitializeEx")
	procCoUninitialize         = modOle32.NewProc("CoUninitialize")
	procCoCreateInstance       = modOle32.NewProc("CoCreateInstance")
	procGetForegroundWindow    = modUser32.NewProc("GetForegroundWindow")
	procSetWindowLongPtrW      = modUser32.NewProc("SetWindowLongPtrW")
	procAttachThreadInput      = modUser32.NewProc("AttachThreadInput")
	procBringWindowToTop       = modUser32.NewProc("BringWindowToTop")
	procGetCurrentThreadId     = modKernel32.NewProc("GetCurrentThreadId")
	procRegOpenKeyExW          = modAdvapi32.NewProc("RegOpenKeyExW")
	procRegSetValueExW         = modAdvapi32.NewProc("RegSetValueExW")
	procRegDeleteValueW        = modAdvapi32.NewProc("RegDeleteValueW")
	procRegCloseKey            = modAdvapi32.NewProc("RegCloseKey")
	procRegisterClassExW       = modUser32.NewProc("RegisterClassExW")
	procRegisterWindowMessageW = modUser32.NewProc("RegisterWindowMessageW")
	procCreateWindowExW        = modUser32.NewProc("CreateWindowExW")
	procDefWindowProcW         = modUser32.NewProc("DefWindowProcW")
	procDestroyWindow          = modUser32.NewProc("DestroyWindow")
	procGetMessageW            = modUser32.NewProc("GetMessageW")
	procTranslateMessage       = modUser32.NewProc("TranslateMessage")
	procDispatchMessageW       = modUser32.NewProc("DispatchMessageW")
	procPostQuitMessage        = modUser32.NewProc("PostQuitMessage")
	procPostMessageW           = modUser32.NewProc("PostMessageW")
	procSendMessageW           = modUser32.NewProc("SendMessageW")
	procBeginPaint             = modUser32.NewProc("BeginPaint")
	procEndPaint               = modUser32.NewProc("EndPaint")
	procFillRect               = modUser32.NewProc("FillRect")
	procDrawTextW              = modUser32.NewProc("DrawTextW")
	procDrawIconEx             = modUser32.NewProc("DrawIconEx")
	procInvalidateRect         = modUser32.NewProc("InvalidateRect")
	procSetTimer               = modUser32.NewProc("SetTimer")
	procKillTimer              = modUser32.NewProc("KillTimer")
	procSetWindowRgn           = modUser32.NewProc("SetWindowRgn")
	procSystemParametersInfoW  = modUser32.NewProc("SystemParametersInfoW")
	procCreateSolidBrush       = modGdi32.NewProc("CreateSolidBrush")
	procCreateRoundRectRgn     = modGdi32.NewProc("CreateRoundRectRgn")
	procCreateFontW            = modGdi32.NewProc("CreateFontW")
	procSelectObject           = modGdi32.NewProc("SelectObject")
	procDeleteObject           = modGdi32.NewProc("DeleteObject")
	procSetBkMode              = modGdi32.NewProc("SetBkMode")
	procSetTextColor           = modGdi32.NewProc("SetTextColor")
	procCreatePopupMenu        = modUser32.NewProc("CreatePopupMenu")
	procAppendMenuW            = modUser32.NewProc("AppendMenuW")
	procSetMenuDefaultItem     = modUser32.NewProc("SetMenuDefaultItem")
	procTrackPopupMenu         = modUser32.NewProc("TrackPopupMenu")
	procDestroyMenu            = modUser32.NewProc("DestroyMenu")
	procGetCursorPos           = modUser32.NewProc("GetCursorPos")
	procLoadCursorW            = modUser32.NewProc("LoadCursorW")
	procSetCursor              = modUser32.NewProc("SetCursor")
	procOpenClipboard          = modUser32.NewProc("OpenClipboard")
	procEmptyClipboard         = modUser32.NewProc("EmptyClipboard")
	procSetClipboardData       = modUser32.NewProc("SetClipboardData")
	procCloseClipboard         = modUser32.NewProc("CloseClipboard")
	procGlobalAlloc            = modKernel32.NewProc("GlobalAlloc")
	procGlobalLock             = modKernel32.NewProc("GlobalLock")
	procGlobalUnlock           = modKernel32.NewProc("GlobalUnlock")
	procGlobalFree             = modKernel32.NewProc("GlobalFree")
	procRtlMoveMemory          = modKernel32.NewProc("RtlMoveMemory")
	procSetForegroundWindow    = modUser32.NewProc("SetForegroundWindow")
	procShowWindow             = modUser32.NewProc("ShowWindow")
	procIsIconic               = modUser32.NewProc("IsIconic")
	procIsWindowVisible        = modUser32.NewProc("IsWindowVisible")
	procFindWindowW            = modUser32.NewProc("FindWindowW")
	procEnumWindows            = modUser32.NewProc("EnumWindows")
	procGetWindowThreadProcID  = modUser32.NewProc("GetWindowThreadProcessId")
	procGetWindowTextW         = modUser32.NewProc("GetWindowTextW")
	procGetWindowLongPtrW      = modUser32.NewProc("GetWindowLongPtrW")
	procSetClassLongPtrW       = modUser32.NewProc("SetClassLongPtrW")
	procSetWindowPos           = modUser32.NewProc("SetWindowPos")
	procGetSystemMetrics       = modUser32.NewProc("GetSystemMetrics")
	procGetDpiForWindow        = modUser32.NewProc("GetDpiForWindow")
	procFlashWindowEx          = modUser32.NewProc("FlashWindowEx")
	procCreateIconFromResEx    = modUser32.NewProc("CreateIconFromResourceEx")
	procCreateIconIndirect     = modUser32.NewProc("CreateIconIndirect")
	procCreateDIBSection       = modGdi32.NewProc("CreateDIBSection")
	procCreateBitmap           = modGdi32.NewProc("CreateBitmap")
	procDestroyIcon            = modUser32.NewProc("DestroyIcon")
	procLoadIconW              = modUser32.NewProc("LoadIconW")
	procShellNotifyIconW       = modShell32.NewProc("Shell_NotifyIconW")
	procSetCurrentProcessAUMID = modShell32.NewProc("SetCurrentProcessExplicitAppUserModelID")
	procSHChangeNotify         = modShell32.NewProc("SHChangeNotify")
	procGetModuleHandleW       = modKernel32.NewProc("GetModuleHandleW")
	procGetCurrentProcessId    = modKernel32.NewProc("GetCurrentProcessId")
	procCreateMutexW           = modKernel32.NewProc("CreateMutexW")
	procCloseHandle            = modKernel32.NewProc("CloseHandle")
	globalTray                 *TrayManager
	singleInstanceHandle       uintptr
	wmTaskbarCreated           uint32
)

type TrayManager struct {
	mu           sync.Mutex
	hwnd         uintptr
	toastHwnd    uintptr
	hIconBig     uintptr
	hIconSm      uintptr
	overlayIcon  uintptr
	theme        string
	accent       string
	toastTitle   string
	toastBody    string
	toastUrgent  bool
	toastCompact bool
	toastW       int32
	toastH       int32
	toastDPI     int
	onShow       func()
	onStatus     func(string)
	onQuit       func()
	onWake       func()
	ready        chan struct{}
	closed       bool
}

func extractICOFrame(ico []byte, desiredSize int) []byte {
	if len(ico) < 6 {
		return nil
	}
	count := int(binary.LittleEndian.Uint16(ico[4:6]))
	var best []byte
	bestDiff := 1 << 30
	for i := 0; i < count; i++ {
		off := 6 + i*16
		if off+16 > len(ico) {
			break
		}
		w := int(ico[off])
		if w == 0 {
			w = 256
		}
		bytesInRes := int(binary.LittleEndian.Uint32(ico[off+8 : off+12]))
		imgOffset := int(binary.LittleEndian.Uint32(ico[off+12 : off+16]))
		if imgOffset < 0 || bytesInRes <= 0 || imgOffset+bytesInRes > len(ico) {
			continue
		}
		diff := w - desiredSize
		if diff < 0 {
			diff = -diff
		}
		if diff < bestDiff {
			bestDiff = diff
			best = ico[imgOffset : imgOffset+bytesInRes]
		}
	}
	return best
}

var (
	appWinIconMu  sync.Mutex
	appWinIconBig uintptr
	appWinIconSm  uintptr
	stdAppIconH   uintptr
)

func destroyOwnedIcon(h uintptr) {
	if h == 0 || (stdAppIconH != 0 && h == stdAppIconH) {
		return
	}
	procDestroyIcon.Call(h)
}

func createHIcon(desired int) uintptr {
	frame := extractICOFrame(outpostICO, desired)
	if len(frame) > 0 {
		h, _, _ := procCreateIconFromResEx.Call(
			uintptr(unsafe.Pointer(&frame[0])),
			uintptr(len(frame)),
			1,
			0x00030000,
			uintptr(desired),
			uintptr(desired),
			0,
		)
		if h != 0 {
			return h
		}
	}
	// Fallback to standard application icon (shared handle; do not DestroyIcon)
	h, _, _ := procLoadIconW.Call(0, 32512)
	if h != 0 && stdAppIconH == 0 {
		stdAppIconH = h
	}
	return h
}

func copyUTF16(dst []uint16, s string) {
	u, err := syscall.UTF16FromString(s)
	if err != nil {
		return
	}
	n := len(u)
	if n > len(dst) {
		n = len(dst)
		u[n-1] = 0
	}
	copy(dst[:n], u[:n])
}

func StartTray(onShow func(), onStatus func(string), onQuit func(), onWake func()) *TrayManager {
	tm := &TrayManager{
		onShow:   onShow,
		onStatus: onStatus,
		onQuit:   onQuit,
		onWake:   onWake,
		theme:    "dark",
		accent:   "#38bdf8",
		ready:    make(chan struct{}),
	}
	globalTray = tm
	go tm.runLoop()
	return tm
}

func (tm *TrayManager) runLoop() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hInst, _, _ := procGetModuleHandleW.Call(0)
	className, _ := syscall.UTF16PtrFromString("OutpostPhoenixTrayHiddenWnd")
	wndTitle, _ := syscall.UTF16PtrFromString("Outpost Phoenix Tray")

	tm.hIconBig = createHIcon(32)
	tm.hIconSm = createHIcon(16)

	if p, err := syscall.UTF16PtrFromString("TaskbarCreated"); err == nil {
		id, _, _ := procRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(p)))
		wmTaskbarCreated = uint32(id)
	}

	wc := wndClassExW{
		cbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		lpfnWndProc:   syscall.NewCallback(trayWndProc),
		hInstance:     hInst,
		lpszClassName: className,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	handCursor, _, _ := procLoadCursorW.Call(0, idcHand)
	toastClassName, _ := syscall.UTF16PtrFromString("OutpostPhoenixCompactToastWnd")
	toastWC := wndClassExW{
		cbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		lpfnWndProc:   syscall.NewCallback(toastWndProc),
		hInstance:     hInst,
		hCursor:       handCursor,
		lpszClassName: toastClassName,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&toastWC)))

	hwnd, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(wndTitle)),
		0,
		0, 0, 0, 0,
		0, 0, hInst, 0,
	)
	toastTitle, _ := syscall.UTF16PtrFromString("Outpost Phoenix Notification")
	toastHwnd, _, _ := procCreateWindowExW.Call(
		wsExTopmost|wsExToolWindow|wsExNoActivate,
		uintptr(unsafe.Pointer(toastClassName)),
		uintptr(unsafe.Pointer(toastTitle)),
		wsPopup,
		0, 0, 240, 48,
		0, 0, hInst, 0,
	)
	tm.mu.Lock()
	tm.hwnd = hwnd
	tm.toastHwnd = toastHwnd
	tm.mu.Unlock()
	close(tm.ready)

	if hwnd != 0 {
		tm.addTrayIcon(hwnd)
	}

	var msg winMsg
	for {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

func (tm *TrayManager) addTrayIcon(hwnd uintptr) {
	tm.mu.Lock()
	hSm := tm.hIconSm
	tm.mu.Unlock()
	nid := notifyIconDataW{
		cbSize:           uint32(unsafe.Sizeof(notifyIconDataW{})),
		hWnd:             hwnd,
		uID:              1,
		uFlags:           nifMessage | nifIcon | nifTip,
		uCallbackMessage: wmTrayCallback,
		hIcon:            hSm,
	}
	copyUTF16(nid.szTip[:], "Outpost Phoenix")
	procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&nid)))
}

func rgbColorRef(r, g, b float64) uintptr {
	ri := uint32(math.Max(0, math.Min(255, r)))
	gi := uint32(math.Max(0, math.Min(255, g)))
	bi := uint32(math.Max(0, math.Min(255, b)))
	return uintptr(ri | (gi << 8) | (bi << 16))
}

func (tm *TrayManager) showCompactToastOnThread() {
	tm.mu.Lock()
	th := tm.toastHwnd
	compact := tm.toastCompact || strings.TrimSpace(tm.toastBody) == ""
	tm.mu.Unlock()
	if th == 0 {
		return
	}
	dpi := 96
	if procGetDpiForWindow.Find() == nil {
		if d, _, _ := procGetDpiForWindow.Call(th); d >= 96 && d <= 480 {
			dpi = int(d)
		}
	}
	scale := float64(dpi) / 96.0
	var w, h int32
	if compact {
		// Ultra-compact privacy pill when message preview is hidden
		w = int32(math.Round(216 * scale))
		h = int32(math.Round(38 * scale))
	} else {
		// Compact 2-line toast card
		w = int32(math.Round(272 * scale))
		h = int32(math.Round(58 * scale))
	}
	var wa winRect
	procSystemParametersInfoW.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&wa)), 0)
	if wa.right <= wa.left || wa.bottom <= wa.top {
		wa = winRect{left: 0, top: 0, right: 1280, bottom: 720}
	}
	margin := int32(math.Round(12 * scale))
	x := wa.right - w - margin
	y := wa.bottom - h - margin
	rad := int32(math.Round(10 * scale))

	tm.mu.Lock()
	tm.toastW = w
	tm.toastH = h
	tm.toastDPI = dpi
	tm.mu.Unlock()

	rgn, _, _ := procCreateRoundRectRgn.Call(0, 0, uintptr(w+1), uintptr(h+1), uintptr(rad), uintptr(rad))
	if rgn != 0 {
		if ok, _, _ := procSetWindowRgn.Call(th, rgn, 1); ok == 0 {
			procDeleteObject.Call(rgn)
		}
	}
	const hwndTopmost = ^uintptr(0)
	procSetWindowPos.Call(th, hwndTopmost, uintptr(x), uintptr(y), uintptr(w), uintptr(h), swpNoActivate|swpShowWindow)
	procInvalidateRect.Call(th, 0, 1)
	// Sticky until user clicks it, clicks its close (×) zone, right-clicks it, or focuses Outpost
	procKillTimer.Call(th, 1)
}

func (tm *TrayManager) DismissToast() {
	if tm == nil {
		return
	}
	tm.mu.Lock()
	hwnd := tm.hwnd
	tm.mu.Unlock()
	if hwnd != 0 {
		procPostMessageW.Call(hwnd, wmHideToast, 0, 0)
	}
}

func toastWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	tm := globalTray
	switch msg {
	case wmSetCursor:
		hCur, _, _ := procLoadCursorW.Call(0, idcHand)
		if hCur != 0 {
			procSetCursor.Call(hCur)
		}
		return 1
	case wmPaint:
		var ps paintStruct
		hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		if hdc != 0 && tm != nil {
			tm.paintCompactToast(hdc)
		}
		procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0
	case wmLButtonUp:
		procKillTimer.Call(hwnd, 1)
		procShowWindow.Call(hwnd, 0)
		xPos := int32(int16(lParam & 0xFFFF))
		closeZone := false
		if tm != nil {
			tm.mu.Lock()
			w := tm.toastW
			dpi := tm.toastDPI
			tm.mu.Unlock()
			if dpi <= 0 {
				dpi = 96
			}
			closeW := int32(math.Round(26 * float64(dpi) / 96.0))
			if w > 0 && xPos >= w-closeW {
				closeZone = true
			}
		}
		if !closeZone && tm != nil && tm.onShow != nil {
			go tm.onShow()
		}
		return 0
	case wmRButtonUp:
		procKillTimer.Call(hwnd, 1)
		procShowWindow.Call(hwnd, 0)
		return 0
	case wmTimer:
		procKillTimer.Call(hwnd, 1)
		procShowWindow.Call(hwnd, 0)
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func (tm *TrayManager) paintCompactToast(hdc uintptr) {
	tm.mu.Lock()
	title := tm.toastTitle
	body := tm.toastBody
	urgent := tm.toastUrgent
	compact := tm.toastCompact || strings.TrimSpace(body) == ""
	w, h := tm.toastW, tm.toastH
	dpi := tm.toastDPI
	theme := tm.theme
	accent := tm.accent
	hIcon := tm.hIconBig
	if hIcon == 0 {
		hIcon = tm.hIconSm
	}
	tm.mu.Unlock()
	if dpi <= 0 {
		dpi = 96
	}
	scale := float64(dpi) / 96.0

	r1, g1, b1, _, _, _, isLight := themeTileRGB(theme)
	ar, ag, ab := parseHexColor(accent)
	if urgent {
		ar, ag, ab = 239, 68, 68
	}

	// Background & border
	bgCol := rgbColorRef(r1, g1, b1)
	borderCol := rgbColorRef(r1+28, g1+32, b1+42)
	titleCol := rgbColorRef(241, 245, 249)
	bodyCol := rgbColorRef(156, 163, 175)
	if isLight {
		bgCol = rgbColorRef(255, 255, 255)
		borderCol = rgbColorRef(216, 222, 232)
		titleCol = rgbColorRef(17, 24, 39)
		bodyCol = rgbColorRef(100, 116, 139)
	}
	accentCol := rgbColorRef(ar, ag, ab)

	borderBrush, _, _ := procCreateSolidBrush.Call(borderCol)
	fullRc := winRect{left: 0, top: 0, right: w, bottom: h}
	procFillRect.Call(hdc, uintptr(unsafe.Pointer(&fullRc)), borderBrush)
	procDeleteObject.Call(borderBrush)

	bgBrush, _, _ := procCreateSolidBrush.Call(bgCol)
	innerRc := winRect{left: 1, top: 1, right: w - 1, bottom: h - 1}
	procFillRect.Call(hdc, uintptr(unsafe.Pointer(&innerRc)), bgBrush)
	procDeleteObject.Call(bgBrush)

	// Thin left accent bar
	barW := int32(math.Max(3, math.Round(3*scale)))
	accentBrush, _, _ := procCreateSolidBrush.Call(accentCol)
	barRc := winRect{left: 0, top: 0, right: barW, bottom: h}
	procFillRect.Call(hdc, uintptr(unsafe.Pointer(&barRc)), accentBrush)
	procDeleteObject.Call(accentBrush)

	// App icon
	iconSz := int32(math.Round(22 * scale))
	if compact {
		iconSz = int32(math.Round(18 * scale))
	}
	iconX := barW + int32(math.Round(9*scale))
	iconY := (h - iconSz) / 2
	if hIcon != 0 {
		procDrawIconEx.Call(hdc, uintptr(iconX), uintptr(iconY), hIcon, uintptr(iconSz), uintptr(iconSz), 0, 0, diNormal)
	}

	procSetBkMode.Call(hdc, transparentBkMode)
	face, _ := syscall.UTF16PtrFromString("Segoe UI")
	textLeft := iconX + iconSz + int32(math.Round(9*scale))
	closeW := int32(math.Round(24 * scale))
	textRight := w - closeW - int32(math.Round(4*scale))

	createFont := func(pt float64, weight uintptr) uintptr {
		lfH := -int32(math.Round(pt * float64(dpi) / 72.0))
		f, _, _ := procCreateFontW.Call(
			uintptr(lfH), 0, 0, 0, weight, 0, 0, 0,
			1, 0, 0, cleartypeQuality, 0, uintptr(unsafe.Pointer(face)),
		)
		return f
	}

	// Subtle close (×) glyph on the right edge
	closeFont := createFont(9.5, fwRegular)
	oldCloseFont, _, _ := procSelectObject.Call(hdc, closeFont)
	procSetTextColor.Call(hdc, bodyCol)
	if u16, err := syscall.UTF16FromString("×"); err == nil && len(u16) > 1 {
		closeRc := winRect{left: w - closeW, top: 0, right: w - int32(math.Round(4*scale)), bottom: h}
		procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(&u16[0])), uintptr(len(u16)-1), uintptr(unsafe.Pointer(&closeRc)), dtVCenter|dtSingleLine|dtNoPrefix|0x0001)
	}
	procSelectObject.Call(hdc, oldCloseFont)
	procDeleteObject.Call(closeFont)

	if compact {
		font := createFont(9.0, fwSemiBold)
		oldFont, _, _ := procSelectObject.Call(hdc, font)
		procSetTextColor.Call(hdc, titleCol)
		label := title
		if urgent {
			label = title + "  ·  BUZZ!"
		} else {
			label = title + "  ·  New message"
		}
		if u16, err := syscall.UTF16FromString(label); err == nil && len(u16) > 1 {
			rc := winRect{left: textLeft, top: 0, right: textRight, bottom: h}
			procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(&u16[0])), uintptr(len(u16)-1), uintptr(unsafe.Pointer(&rc)), dtLeft|dtVCenter|dtSingleLine|dtNoPrefix|dtEndEllipsis)
		}
		procSelectObject.Call(hdc, oldFont)
		procDeleteObject.Call(font)
		return
	}

	titleFont := createFont(9.5, fwSemiBold)
	oldFont, _, _ := procSelectObject.Call(hdc, titleFont)
	procSetTextColor.Call(hdc, titleCol)
	padTop := int32(math.Round(9 * scale))
	midY := int32(math.Round(29 * scale))
	if u16, err := syscall.UTF16FromString(title); err == nil && len(u16) > 1 {
		rc := winRect{left: textLeft, top: padTop, right: textRight, bottom: midY}
		procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(&u16[0])), uintptr(len(u16)-1), uintptr(unsafe.Pointer(&rc)), dtLeft|dtVCenter|dtSingleLine|dtNoPrefix|dtEndEllipsis)
	}
	procSelectObject.Call(hdc, oldFont)
	procDeleteObject.Call(titleFont)

	bodyFont := createFont(8.5, fwRegular)
	oldFont, _, _ = procSelectObject.Call(hdc, bodyFont)
	procSetTextColor.Call(hdc, bodyCol)
	if u16, err := syscall.UTF16FromString(body); err == nil && len(u16) > 1 {
		rc := winRect{left: textLeft, top: midY, right: textRight, bottom: h - int32(math.Round(8*scale))}
		procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(&u16[0])), uintptr(len(u16)-1), uintptr(unsafe.Pointer(&rc)), dtLeft|dtVCenter|dtSingleLine|dtNoPrefix|dtEndEllipsis)
	}
	procSelectObject.Call(hdc, oldFont)
	procDeleteObject.Call(bodyFont)
}

func trayWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	tm := globalTray
	if wmTaskbarCreated != 0 && msg == wmTaskbarCreated {
		if tm != nil {
			tm.addTrayIcon(hwnd)
		}
		return 0
	}
	switch msg {
	case wmTrayCallback:
		ev := uint32(lParam & 0xFFFF)
		switch ev {
		case wmLButtonUp, wmLButtonDblClk, ninBalloonClick:
			if tm != nil && tm.onShow != nil {
				go tm.onShow()
			}
		case wmRButtonUp, wmContextMenu:
			if tm != nil {
				tm.showContextMenu(hwnd)
			}
		}
		return 0
	case wmShowToast:
		if tm != nil {
			tm.showCompactToastOnThread()
		}
		return 0
	case wmHideToast:
		if tm != nil {
			tm.mu.Lock()
			th := tm.toastHwnd
			tm.mu.Unlock()
			if th != 0 {
				procKillTimer.Call(th, 1)
				procShowWindow.Call(th, 0)
			}
		}
		return 0
	case wmPowerBroadcast:
		if wParam == pbtResumeAuto || wParam == pbtResumeSuspend {
			if tm != nil && tm.onWake != nil {
				go tm.onWake()
			}
		}
		return 1
	case wmClose:
		if tm != nil {
			tm.mu.Lock()
			th := tm.toastHwnd
			tm.toastHwnd = 0
			tm.mu.Unlock()
			if th != 0 {
				procDestroyWindow.Call(th)
			}
		}
		procDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func (tm *TrayManager) showContextMenu(hwnd uintptr) {
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)

	addItem := func(id uintptr, label string) {
		p, _ := syscall.UTF16PtrFromString(label)
		procAppendMenuW.Call(menu, mfString, id, uintptr(unsafe.Pointer(p)))
	}
	addSep := func() {
		procAppendMenuW.Call(menu, mfSeparator, 0, 0)
	}

	addItem(cmdTrayOpen, "Open Outpost Phoenix")
	procSetMenuDefaultItem.Call(menu, cmdTrayOpen, 0)
	addSep()
	addItem(cmdTrayOnline, "Status: Online")
	addItem(cmdTrayAway, "Status: Away")
	addItem(cmdTrayBusy, "Status: Busy")
	addItem(cmdTrayInvisible, "Status: Invisible")
	addSep()
	addItem(cmdTrayQuit, "Quit Outpost Phoenix")

	var pt winPoint
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	procSetForegroundWindow.Call(hwnd)
	cmd, _, _ := procTrackPopupMenu.Call(
		menu,
		tpmRightButton|tpmReturnCmd|tpmNonotify,
		uintptr(pt.x),
		uintptr(pt.y),
		0,
		hwnd,
		0,
	)
	switch cmd {
	case cmdTrayOpen:
		if tm.onShow != nil {
			go tm.onShow()
		}
	case cmdTrayOnline:
		if tm.onStatus != nil {
			go tm.onStatus("Online")
		}
	case cmdTrayAway:
		if tm.onStatus != nil {
			go tm.onStatus("Away")
		}
	case cmdTrayBusy:
		if tm.onStatus != nil {
			go tm.onStatus("Busy")
		}
	case cmdTrayInvisible:
		if tm.onStatus != nil {
			go tm.onStatus("Invisible")
		}
	case cmdTrayQuit:
		if tm.onQuit != nil {
			go tm.onQuit()
		}
	}
}

func (tm *TrayManager) Notify(title, body string, urgent, compact bool) {
	if tm == nil {
		return
	}
	<-tm.ready
	tm.mu.Lock()
	hwnd := tm.hwnd
	closed := tm.closed
	if !closed {
		tm.toastTitle = title
		tm.toastBody = body
		tm.toastUrgent = urgent
		tm.toastCompact = compact
	}
	tm.mu.Unlock()
	if closed || hwnd == 0 {
		return
	}
	procPostMessageW.Call(hwnd, wmShowToast, 0, 0)
}

func (tm *TrayManager) SetTooltip(tip string) {
	if tm == nil {
		return
	}
	<-tm.ready
	tm.mu.Lock()
	hwnd := tm.hwnd
	closed := tm.closed
	tm.mu.Unlock()
	if closed || hwnd == 0 {
		return
	}
	nid := notifyIconDataW{
		cbSize: uint32(unsafe.Sizeof(notifyIconDataW{})),
		hWnd:   hwnd,
		uID:    1,
		uFlags: nifTip,
	}
	copyUTF16(nid.szTip[:], tip)
	procShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(&nid)))
}

func (tm *TrayManager) Close() {
	if tm == nil {
		return
	}
	tm.mu.Lock()
	if tm.closed {
		tm.mu.Unlock()
		return
	}
	tm.closed = true
	hwnd := tm.hwnd
	hBig := tm.hIconBig
	hSm := tm.hIconSm
	hOverlay := tm.overlayIcon
	tm.hIconBig = 0
	tm.hIconSm = 0
	tm.overlayIcon = 0
	tm.mu.Unlock()

	if hwnd != 0 {
		nid := notifyIconDataW{
			cbSize: uint32(unsafe.Sizeof(notifyIconDataW{})),
			hWnd:   hwnd,
			uID:    1,
		}
		procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
		procPostMessageW.Call(hwnd, wmClose, 0, 0)
	}
	destroyOwnedIcon(hBig)
	destroyOwnedIcon(hSm)
	destroyOwnedIcon(hOverlay)

	appWinIconMu.Lock()
	winBig, winSm := appWinIconBig, appWinIconSm
	appWinIconBig, appWinIconSm = 0, 0
	appWinIconMu.Unlock()
	if winBig != hBig {
		destroyOwnedIcon(winBig)
	}
	if winSm != hSm {
		destroyOwnedIcon(winSm)
	}
}

func parseHexColor(hexStr string) (r, g, b float64) {
	s := strings.TrimPrefix(strings.TrimSpace(hexStr), "#")
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	if len(s) != 6 {
		return 99, 140, 255
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return 99, 140, 255
	}
	return float64((v >> 16) & 0xFF), float64((v >> 8) & 0xFF), float64(v & 0xFF)
}

func themeTileRGB(theme string) (r1, g1, b1, r2, g2, b2 float64, isLight bool) {
	switch strings.ToLower(strings.TrimSpace(theme)) {
	case "porcelain":
		return 255, 255, 255, 244, 241, 236, true
	case "ember":
		return 18, 18, 22, 28, 27, 32, false
	case "light":
		return 255, 255, 255, 236, 242, 250, true
	case "latte":
		return 239, 241, 245, 224, 228, 238, true
	case "solarized":
		return 253, 246, 227, 238, 232, 213, true
	case "sakura":
		return 255, 247, 250, 249, 232, 239, true
	case "midnight":
		return 11, 18, 34, 22, 35, 68, false
	case "warm":
		return 28, 25, 23, 44, 39, 35, false
	case "nord":
		return 36, 41, 51, 46, 52, 64, false
	case "rosepine":
		return 25, 23, 36, 38, 35, 58, false
	case "catppuccin":
		return 30, 30, 46, 49, 50, 68, false
	case "tokyonight":
		return 22, 22, 30, 36, 40, 59, false
	case "dracula":
		return 33, 34, 44, 48, 50, 66, false
	case "gruvbox":
		return 40, 40, 40, 60, 56, 54, false
	case "forest":
		return 30, 35, 38, 45, 53, 59, false
	default: // obsidian
		return 18, 20, 26, 30, 34, 44, false
	}
}

func smoothstepIcon(e0, e1, x float64) float64 {
	t := (x - e0) / (e1 - e0)
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	return t * t * (3 - 2*t)
}

func renderDynamicIconPNG(size int, theme, accentHex string) []byte {
	ss := 4
	w := size * ss
	pxSize := 2.0 / float64(size)
	aa := pxSize * 0.35
	rimW := math.Max(pxSize*1.0, 0.035)
	ar, ag, ab := parseHexColor(accentHex)
	r1, g1, b1, r2, g2, b2, isLight := themeTileRGB(theme)
	// Slightly tint top-left tile surface with accent for depth
	r1 = r1*0.86 + ar*0.14
	g1 = g1*0.86 + ag*0.14
	b1 = b1*0.86 + ab*0.14

	glyphMask := loadPhoenixGlyphMask()
	img := image.NewNRGBA(image.Rect(0, 0, size, size))

	for py := 0; py < size; py++ {
		for px := 0; px < size; px++ {
			var sr, sg, sb, sa float64
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					u := (float64(px*ss+sx)+0.5)/float64(w)*2.0 - 1.0
					v := (float64(py*ss+sy)+0.5)/float64(w)*2.0 - 1.0

					qx := math.Abs(u) - 0.50
					qy := math.Abs(v) - 0.50
					sdfBg := math.Hypot(math.Max(qx, 0), math.Max(qy, 0)) + math.Min(math.Max(qx, qy), 0) - 0.44
					if sdfBg > aa {
						continue
					}
					bgAlpha := 1.0 - smoothstepIcon(-aa, aa, sdfBg)

					t := (u*0.6 + v*0.8 + 1.2) / 2.4
					if t < 0 {
						t = 0
					} else if t > 1 {
						t = 1
					}
					r := r1*(1-t) + r2*t
					g := g1*(1-t) + g2*t
					b := b1*(1-t) + b2*t

					// Crisp 1px accent-tinted inner rim without outer halo blur
					if sdfBg > -rimW && sdfBg < 0.0 {
						rim := 0.28
						if !isLight {
							rim = 0.36
						}
						r = r*(1-rim) + ar*rim
						g = g*(1-rim) + ag*rim
						b = b*(1-rim) + ab*rim
					}

					if ga := phoenixGlyphSample(glyphMask, u, v); ga > 0 {
						r = r*(1-ga) + ar*ga
						g = g*(1-ga) + ag*ga
						b = b*(1-ga) + ab*ga
					}

					sr += r * bgAlpha
					sg += g * bgAlpha
					sb += b * bgAlpha
					sa += bgAlpha
				}
			}
			if sa > 0 {
				img.SetNRGBA(px, py, color.NRGBA{
					R: uint8(math.Min(255, sr/sa)),
					G: uint8(math.Min(255, sg/sa)),
					B: uint8(math.Min(255, sb/sa)),
					A: uint8(math.Min(255, sa/float64(ss*ss)*255.0)),
				})
			}
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil
	}
	return buf.Bytes()
}

func createDynamicHIcon(desired int, theme, accentHex string) uintptr {
	pngBytes := renderDynamicIconPNG(desired, theme, accentHex)
	if len(pngBytes) > 0 {
		h, _, _ := procCreateIconFromResEx.Call(
			uintptr(unsafe.Pointer(&pngBytes[0])),
			uintptr(len(pngBytes)),
			1,
			0x00030000,
			uintptr(desired),
			uintptr(desired),
			0,
		)
		if h != 0 {
			return h
		}
	}
	return createHIcon(desired)
}

const outpostAUMID = "OutpostPhoenix.Desktop.Client"

// InitWindowsAppIdentity sets an explicit AppUserModelID before the window is created
// so Windows 11 stops binding the running taskbar button to the static Start Menu .lnk icon
// and honors live WM_SETICON / GCLP_HICON updates immediately in-place without jumping.
// It also stamps the matching AUMID onto Start Menu, Desktop, and pinned taskbar .lnk files
// so Windows 10/11 pinned shortcuts group cleanly instead of spawning a second taskbar icon.
func InitWindowsAppIdentity() {
	if p, err := syscall.UTF16PtrFromString(outpostAUMID); err == nil {
		procSetCurrentProcessAUMID.Call(uintptr(unsafe.Pointer(p)))
	}
	go syncShortcutAUMIDs(outpostAUMID)
}

type comGUID struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

type comPropertyKey struct {
	fmtid comGUID
	pid   uint32
}

type propVariantLPWSTR struct {
	vt   uint16
	res1 uint16
	res2 uint16
	res3 uint16
	ptr  *uint16
	pad  uintptr
}

type iPersistFileVtbl struct {
	QueryInterface uintptr
	AddRef         uintptr
	Release        uintptr
	GetClassID     uintptr
	IsDirty        uintptr
	Load           uintptr
	Save           uintptr
	SaveCompleted  uintptr
	GetCurFile     uintptr
}

type iPersistFile struct {
	lpVtbl *iPersistFileVtbl
}

type iPropertyStoreVtbl struct {
	QueryInterface uintptr
	AddRef         uintptr
	Release        uintptr
	GetCount       uintptr
	GetAt          uintptr
	GetValue       uintptr
	SetValue       uintptr
	Commit         uintptr
}

type iPropertyStore struct {
	lpVtbl *iPropertyStoreVtbl
}

func stampLnkAUMID(lnkPath, aumid string) {
	pathPtr, err := syscall.UTF16PtrFromString(lnkPath)
	if err != nil {
		return
	}
	aumidPtr, err := syscall.UTF16PtrFromString(aumid)
	if err != nil {
		return
	}
	clsidShellLink := comGUID{0x00021401, 0x0000, 0x0000, [8]byte{0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
	iidPersistFile := comGUID{0x0000010B, 0x0000, 0x0000, [8]byte{0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
	iidPropStore := comGUID{0x886D8EEB, 0x8CF2, 0x4446, [8]byte{0x8D, 0x02, 0xCD, 0xBA, 0x1D, 0xBD, 0xCF, 0x99}}
	pkeyAUMID := comPropertyKey{
		fmtid: comGUID{0x9F4C2855, 0x9F79, 0x4B39, [8]byte{0xA8, 0xD0, 0xE1, 0xD4, 0x2D, 0xE1, 0xD5, 0xF3}},
		pid:   5,
	}

	var pf *iPersistFile
	// CLSCTX_INPROC_SERVER = 1
	hr, _, _ := procCoCreateInstance.Call(
		uintptr(unsafe.Pointer(&clsidShellLink)),
		0,
		1,
		uintptr(unsafe.Pointer(&iidPersistFile)),
		uintptr(unsafe.Pointer(&pf)),
	)
	if int32(hr) < 0 || pf == nil || pf.lpVtbl == nil {
		return
	}
	defer syscall.SyscallN(pf.lpVtbl.Release, uintptr(unsafe.Pointer(pf)))

	// STGM_READWRITE = 2
	hr, _, _ = syscall.SyscallN(pf.lpVtbl.Load, uintptr(unsafe.Pointer(pf)), uintptr(unsafe.Pointer(pathPtr)), 2)
	if int32(hr) < 0 {
		return
	}
	var ps *iPropertyStore
	hr, _, _ = syscall.SyscallN(pf.lpVtbl.QueryInterface, uintptr(unsafe.Pointer(pf)), uintptr(unsafe.Pointer(&iidPropStore)), uintptr(unsafe.Pointer(&ps)))
	if int32(hr) < 0 || ps == nil || ps.lpVtbl == nil {
		return
	}
	defer syscall.SyscallN(ps.lpVtbl.Release, uintptr(unsafe.Pointer(ps)))

	pv := propVariantLPWSTR{vt: 31, ptr: aumidPtr} // VT_LPWSTR = 31
	hr, _, _ = syscall.SyscallN(ps.lpVtbl.SetValue, uintptr(unsafe.Pointer(ps)), uintptr(unsafe.Pointer(&pkeyAUMID)), uintptr(unsafe.Pointer(&pv)))
	if int32(hr) < 0 {
		return
	}
	hr, _, _ = syscall.SyscallN(ps.lpVtbl.Commit, uintptr(unsafe.Pointer(ps)))
	if int32(hr) < 0 {
		return
	}
	syscall.SyscallN(pf.lpVtbl.Save, uintptr(unsafe.Pointer(pf)), uintptr(unsafe.Pointer(pathPtr)), 1)
}

func syncShortcutAUMIDs(aumid string) {
	appData := os.Getenv("APPDATA")
	userProfile := os.Getenv("USERPROFILE")
	var paths []string
	if appData != "" {
		paths = append(paths,
			filepath.Join(appData, "Microsoft", "Windows", "Start Menu", "Programs", "Outpost Phoenix", "Outpost Phoenix.lnk"),
			filepath.Join(appData, "Microsoft", "Windows", "Start Menu", "Programs", "Outpost Phoenix.lnk"),
		)
		pinnedDir := filepath.Join(appData, "Microsoft", "Internet Explorer", "Quick Launch", "User Pinned", "TaskBar")
		if matches, err := filepath.Glob(filepath.Join(pinnedDir, "Outpost Phoenix*.lnk")); err == nil {
			paths = append(paths, matches...)
		}
	}
	if userProfile != "" {
		paths = append(paths, filepath.Join(userProfile, "Desktop", "Outpost Phoenix.lnk"))
	}

	var existing []string
	for _, p := range paths {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			existing = append(existing, p)
		}
	}
	if len(existing) == 0 {
		return
	}

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := procCoInitializeEx.Call(0, 0x2) // COINIT_APARTMENTTHREADED
	if int32(hr) >= 0 {
		defer procCoUninitialize.Call()
	}
	for _, p := range existing {
		stampLnkAUMID(p, aumid)
	}
}

func buildDynamicICO(theme, accentHex string) []byte {
	sizes := []int{16, 20, 24, 32, 40, 48, 64, 256}
	frames := make([][]byte, 0, len(sizes))
	validSizes := make([]int, 0, len(sizes))
	for _, sz := range sizes {
		if b := renderDynamicIconPNG(sz, theme, accentHex); len(b) > 0 {
			frames = append(frames, b)
			validSizes = append(validSizes, sz)
		}
	}
	if len(frames) == 0 {
		return nil
	}
	count := len(frames)
	var buf bytes.Buffer
	// ICONDIR header (6 bytes)
	_ = binary.Write(&buf, binary.LittleEndian, uint16(0))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(count))
	offset := uint32(6 + count*16)
	for i, f := range frames {
		dim := byte(validSizes[i])
		if validSizes[i] >= 256 {
			dim = 0
		}
		buf.WriteByte(dim)
		buf.WriteByte(dim)
		buf.WriteByte(0) // color count
		buf.WriteByte(0) // reserved
		_ = binary.Write(&buf, binary.LittleEndian, uint16(1))
		_ = binary.Write(&buf, binary.LittleEndian, uint16(32))
		_ = binary.Write(&buf, binary.LittleEndian, uint32(len(f)))
		_ = binary.Write(&buf, binary.LittleEndian, offset)
		offset += uint32(len(f))
	}
	for _, f := range frames {
		buf.Write(f)
	}
	return buf.Bytes()
}

// syncInstalledICO updates the installer's outpost.ico next to Outpost.exe so Start Menu /
// Desktop .lnk shortcuts stay in sync with the active theme & accent.
func syncInstalledICO(theme, accentHex string) {
	exePath, err := os.Executable()
	if err != nil {
		return
	}
	icoPath := filepath.Join(filepath.Dir(exePath), "outpost.ico")
	if _, err := os.Stat(icoPath); err != nil {
		return
	}
	data := buildDynamicICO(theme, accentHex)
	if len(data) == 0 {
		return
	}
	tmpPath := icoPath + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0o644); err != nil {
		return
	}
	if err := os.Rename(tmpPath, icoPath); err != nil {
		_ = os.Remove(tmpPath)
		return
	}
	if p, err := syscall.UTF16PtrFromString(icoPath); err == nil {
		const shcneUpdateItem = 0x00002000
		const shcneAssocChanged = 0x08000000
		const shcnfPathW = 0x0005
		const shcnfIdList = 0x0000
		procSHChangeNotify.Call(shcneUpdateItem, shcnfPathW, uintptr(unsafe.Pointer(p)), 0)
		// Flush Explorer's pinned taskbar shortcut icon cache so pinned Outpost.lnk reflects theme changes
		procSHChangeNotify.Call(shcneAssocChanged, shcnfIdList, 0, 0)
	}
}

var (
	enumWndMu       sync.Mutex
	enumWndPID      uintptr
	enumWndExclude  uintptr
	enumWndExclude2 uintptr
	enumWndTitle    string
	enumWndFound    uintptr
	enumWndFallback uintptr
)

var enumMainWndCB = syscall.NewCallback(func(hwnd uintptr, lParam uintptr) uintptr {
	if hwnd == enumWndExclude || hwnd == enumWndExclude2 {
		return 1
	}
	var pid uint32
	procGetWindowThreadProcID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if uintptr(pid) == enumWndPID {
		const gwlExStyle = ^uintptr(19) // -20
		const wsExToolWindow = 0x00000080
		exStyle, _, _ := procGetWindowLongPtrW.Call(hwnd, gwlExStyle)
		if exStyle&wsExToolWindow != 0 {
			return 1
		}
		var buf [256]uint16
		n, _, _ := procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
		if n > 0 {
			title := syscall.UTF16ToString(buf[:n])
			if title == enumWndTitle || strings.Contains(title, enumWndTitle) {
				vis, _, _ := procIsWindowVisible.Call(hwnd)
				if vis != 0 {
					enumWndFound = hwnd
					return 0
				}
				if enumWndFallback == 0 {
					enumWndFallback = hwnd
				}
			}
		}
	}
	return 1
})

func findMainAppHWND(windowTitle string, excludeHWND, excludeHWND2 uintptr) uintptr {
	myPID, _, _ := procGetCurrentProcessId.Call()
	enumWndMu.Lock()
	enumWndPID = myPID
	enumWndExclude = excludeHWND
	enumWndExclude2 = excludeHWND2
	enumWndTitle = windowTitle
	enumWndFound = 0
	enumWndFallback = 0
	procEnumWindows.Call(enumMainWndCB, 0)
	found := enumWndFound
	if found == 0 {
		found = enumWndFallback
	}
	enumWndMu.Unlock()
	if found != 0 {
		return found
	}
	if titlePtr, err := syscall.UTF16PtrFromString(windowTitle); err == nil {
		h, _, _ := procFindWindowW.Call(0, uintptr(unsafe.Pointer(titlePtr)))
		return h
	}
	return 0
}

func (tm *TrayManager) SetDynamicIcon(windowTitle, theme, accentHex string) {
	var trayHWND, toastHWND uintptr
	if tm != nil {
		<-tm.ready
		tm.mu.Lock()
		if tm.closed || tm.hwnd == 0 {
			tm.mu.Unlock()
			return
		}
		trayHWND = tm.hwnd
		toastHWND = tm.toastHwnd
		tm.mu.Unlock()
	}

	hwnd := findMainAppHWND(windowTitle, trayHWND, toastHWND)
	dpi := 96
	if hwnd != 0 && procGetDpiForWindow.Find() == nil {
		if d, _, _ := procGetDpiForWindow.Call(hwnd); d >= 96 && d <= 480 {
			dpi = int(d)
		}
	}
	// Render ICON_BIG at >=64px (or 48px * DPI scale) so Windows never upscales it into
	// SM_CXICON (32-64px) before downscaling onto the taskbar/Alt-Tab.
	bigSize := int(math.Round(48.0 * float64(dpi) / 96.0))
	if bigSize < 64 {
		bigSize = 64
	}
	smSize := int(math.Round(16.0 * float64(dpi) / 96.0))
	hBig := createDynamicHIcon(bigSize, theme, accentHex)
	hSm := createDynamicHIcon(smSize, theme, accentHex)

	// Update Windows Taskbar & Alt-Tab window icon immediately (WM_SETICON + class icon + frame refresh)
	if hwnd != 0 {
		if hBig != 0 {
			procSendMessageW.Call(hwnd, wmSetIcon, iconBig, hBig)
			procSetClassLongPtrW.Call(hwnd, ^uintptr(13), hBig) // GCLP_HICON = -14
		}
		if hSm != 0 {
			procSendMessageW.Call(hwnd, wmSetIcon, iconSmall, hSm)
			procSetClassLongPtrW.Call(hwnd, ^uintptr(33), hSm) // GCLP_HICONSM = -34
		}
		procSetWindowPos.Call(hwnd, 0, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoZOrder|swpNoActivate|swpFrameChanged)
	}

	// Write outpost.ico first, then recreate the taskbar button so Explorer picks up the new icon with zero 1-step delay
	go func(targetHWND uintptr, th, ac string) {
		taskbarRefreshMu.Lock()
		defer taskbarRefreshMu.Unlock()
		syncInstalledICO(th, ac)
		if targetHWND != 0 {
			refreshTaskbarButtonLocked(targetHWND)
		}
	}(hwnd, theme, accentHex)

	if tm == nil {
		if hwnd == 0 {
			destroyOwnedIcon(hBig)
			destroyOwnedIcon(hSm)
			return
		}
		appWinIconMu.Lock()
		oldWinBig, oldWinSm := appWinIconBig, appWinIconSm
		appWinIconBig, appWinIconSm = hBig, hSm
		appWinIconMu.Unlock()
		if oldWinBig != hBig {
			destroyOwnedIcon(oldWinBig)
		}
		if oldWinSm != hSm {
			destroyOwnedIcon(oldWinSm)
		}
		return
	}
	tm.mu.Lock()
	if tm.closed || tm.hwnd == 0 {
		tm.mu.Unlock()
		if hwnd == 0 {
			destroyOwnedIcon(hBig)
			destroyOwnedIcon(hSm)
		}
		return
	}
	oldBig, oldSm := tm.hIconBig, tm.hIconSm
	tm.hIconBig = hBig
	tm.hIconSm = hSm
	tm.theme = theme
	tm.accent = accentHex
	trayH := tm.hwnd
	tm.mu.Unlock()

	if hSm != 0 {
		nid := notifyIconDataW{
			cbSize: uint32(unsafe.Sizeof(notifyIconDataW{})),
			hWnd:   trayH,
			uID:    1,
			uFlags: nifIcon,
			hIcon:  hSm,
		}
		procShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(&nid)))
	}
	// Release any earlier standalone icons set by ApplyAppWindowIcon.
	appWinIconMu.Lock()
	oldWinBig, oldWinSm := appWinIconBig, appWinIconSm
	appWinIconBig, appWinIconSm = 0, 0
	appWinIconMu.Unlock()
	if oldBig != hBig {
		destroyOwnedIcon(oldBig)
	}
	if oldSm != hSm {
		destroyOwnedIcon(oldSm)
	}
	if oldWinBig != hBig && oldWinBig != oldBig {
		destroyOwnedIcon(oldWinBig)
	}
	if oldWinSm != hSm && oldWinSm != oldSm {
		destroyOwnedIcon(oldWinSm)
	}
}

type iTaskbarListVtbl struct {
	QueryInterface uintptr
	AddRef         uintptr
	Release        uintptr
	HrInit         uintptr
	AddTab         uintptr
	DeleteTab      uintptr
	ActivateTab    uintptr
	SetActiveAlt   uintptr
}

type iTaskbarList struct {
	lpVtbl *iTaskbarListVtbl
}

var taskbarRefreshMu sync.Mutex

func refreshTaskbarButtonLocked(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	vis, _, _ := procIsWindowVisible.Call(hwnd)
	if vis == 0 {
		return
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hr, _, _ := procCoInitializeEx.Call(0, 0x2) // COINIT_APARTMENTTHREADED
	if int32(hr) >= 0 {
		defer procCoUninitialize.Call()
	}

	clsid := comGUID{0x56FDF344, 0xFD6D, 0x11D0, [8]byte{0x95, 0x8A, 0x00, 0x60, 0x97, 0xC9, 0xA0, 0x90}}
	iid := comGUID{0x56FDF342, 0xFD6D, 0x11D0, [8]byte{0x95, 0x8A, 0x00, 0x60, 0x97, 0xC9, 0xA0, 0x90}}
	var tb *iTaskbarList
	hr, _, _ = procCoCreateInstance.Call(
		uintptr(unsafe.Pointer(&clsid)),
		0,
		1,
		uintptr(unsafe.Pointer(&iid)),
		uintptr(unsafe.Pointer(&tb)),
	)
	if int32(hr) < 0 || tb == nil || tb.lpVtbl == nil {
		return
	}
	defer syscall.SyscallN(tb.lpVtbl.Release, uintptr(unsafe.Pointer(tb)))

	hr, _, _ = syscall.SyscallN(tb.lpVtbl.HrInit, uintptr(unsafe.Pointer(tb)))
	if int32(hr) < 0 {
		return
	}
	fg, _, _ := procGetForegroundWindow.Call()
	syscall.SyscallN(tb.lpVtbl.DeleteTab, uintptr(unsafe.Pointer(tb)), hwnd)
	syscall.SyscallN(tb.lpVtbl.AddTab, uintptr(unsafe.Pointer(tb)), hwnd)
	if fg == hwnd {
		syscall.SyscallN(tb.lpVtbl.ActivateTab, uintptr(unsafe.Pointer(tb)), hwnd)
	}
}

type iTaskbarList3Vtbl struct {
	QueryInterface        uintptr // 0
	AddRef                uintptr // 1
	Release               uintptr // 2
	HrInit                uintptr // 3
	AddTab                uintptr // 4
	DeleteTab             uintptr // 5
	ActivateTab           uintptr // 6
	SetActiveAlt          uintptr // 7
	MarkFullscreenWindow  uintptr // 8
	SetProgressValue      uintptr // 9
	SetProgressState      uintptr // 10
	RegisterTab           uintptr // 11
	UnregisterTab         uintptr // 12
	SetTabOrder           uintptr // 13
	SetTabActive          uintptr // 14
	ThumbBarAddButtons    uintptr // 15
	ThumbBarUpdateButtons uintptr // 16
	ThumbBarSetImageList  uintptr // 17
	SetOverlayIcon        uintptr // 18
}

type iTaskbarList3 struct {
	lpVtbl *iTaskbarList3Vtbl
}

type bitmapInfoHeader struct {
	biSize          uint32
	biWidth         int32
	biHeight        int32
	biPlanes        uint16
	biBitCount      uint16
	biCompression   uint32
	biSizeImage     uint32
	biXPelsPerMeter int32
	biYPelsPerMeter int32
	biClrUsed       uint32
	biClrImportant  uint32
}

type iconInfo struct {
	fIcon    uint32
	xHotspot uint32
	yHotspot uint32
	hbmMask  uintptr
	hbmColor uintptr
}

var badgeDigits4x7 = map[byte][7]uint8{
	'0': {0x6, 0x9, 0x9, 0x9, 0x9, 0x9, 0x6},
	'1': {0x2, 0x6, 0x2, 0x2, 0x2, 0x2, 0x7},
	'2': {0x6, 0x9, 0x1, 0x2, 0x4, 0x8, 0xF},
	'3': {0x6, 0x9, 0x1, 0x6, 0x1, 0x9, 0x6},
	'4': {0x1, 0x3, 0x5, 0x9, 0xF, 0x1, 0x1},
	'5': {0xF, 0x8, 0xE, 0x1, 0x1, 0x9, 0x6},
	'6': {0x6, 0x8, 0xE, 0x9, 0x9, 0x9, 0x6},
	'7': {0xF, 0x1, 0x2, 0x2, 0x4, 0x4, 0x4},
	'8': {0x6, 0x9, 0x9, 0x6, 0x9, 0x9, 0x6},
	'9': {0x6, 0x9, 0x9, 0x7, 0x1, 0x1, 0x6},
}

var badgeDigits3x5 = map[byte][5]uint8{
	'0': {0x7, 0x5, 0x5, 0x5, 0x7},
	'1': {0x2, 0x6, 0x2, 0x2, 0x7},
	'2': {0x7, 0x1, 0x7, 0x4, 0x7},
	'3': {0x7, 0x1, 0x7, 0x1, 0x7},
	'4': {0x5, 0x5, 0x7, 0x1, 0x1},
	'5': {0x7, 0x4, 0x7, 0x1, 0x7},
	'6': {0x7, 0x4, 0x7, 0x5, 0x7},
	'7': {0x7, 0x1, 0x2, 0x2, 0x2},
	'8': {0x7, 0x5, 0x7, 0x5, 0x7},
	'9': {0x7, 0x5, 0x7, 0x1, 0x7},
	'+': {0x0, 0x2, 0x7, 0x2, 0x0},
}

// renderUnreadBadgeBGRA renders a 16x16 32-bit premultiplied BGRA taskbar overlay
// badge in #e04f38 with crisp white pixel digits for 1..99 or "99+".
func renderUnreadBadgeBGRA(count int) []byte {
	const size = 16
	pix := make([]byte, size*size*4)
	if count <= 0 {
		return pix
	}

	const (
		bgR = 0xE0
		bgG = 0x4F
		bgB = 0x38
	)

	label := "99+"
	if count <= 99 {
		label = strconv.Itoa(count)
	}
	usePill := len(label) >= 3

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			fx := float64(x) + 0.5 - 8.0
			fy := float64(y) + 0.5 - 8.0
			var dist float64
			if usePill {
				// Rounded pill spanning full width with slightly trimmed top/bottom
				qx := math.Abs(fx) - 2.0
				qy := math.Abs(fy) - 0.5
				dist = math.Hypot(math.Max(qx, 0), math.Max(qy, 0)) + math.Min(math.Max(qx, qy), 0) - 5.8
			} else {
				dist = math.Hypot(fx, fy) - 7.4
			}
			alpha := 1.0 - smoothstepIcon(-0.6, 0.6, dist)
			if alpha <= 0 {
				continue
			}
			a := uint8(math.Round(alpha * 255.0))
			off := (y*size + x) * 4
			pix[off+0] = uint8(math.Round(float64(bgB) * alpha))
			pix[off+1] = uint8(math.Round(float64(bgG) * alpha))
			pix[off+2] = uint8(math.Round(float64(bgR) * alpha))
			pix[off+3] = a
		}
	}

	setWhite := func(x, y int) {
		if x < 0 || x >= size || y < 0 || y >= size {
			return
		}
		off := (y*size + x) * 4
		pix[off+0] = 255
		pix[off+1] = 255
		pix[off+2] = 255
		pix[off+3] = 255
	}

	if usePill {
		// 3x5 glyphs: 3 chars * 3px + 2 * 1px gap = 11px
		totalW := len(label)*3 + (len(label) - 1)
		startX := (size - totalW) / 2
		startY := (size - 5) / 2
		for i := 0; i < len(label); i++ {
			glyph, ok := badgeDigits3x5[label[i]]
			if !ok {
				continue
			}
			gx := startX + i*4
			for row := 0; row < 5; row++ {
				bits := glyph[row]
				for col := 0; col < 3; col++ {
					if bits&(1<<uint(2-col)) != 0 {
						setWhite(gx+col, startY+row)
					}
				}
			}
		}
	} else {
		// 4x7 glyphs: 1 char = 4px, 2 chars = 9px
		totalW := len(label)*4 + (len(label) - 1)
		startX := (size - totalW) / 2
		startY := (size - 7) / 2
		for i := 0; i < len(label); i++ {
			glyph, ok := badgeDigits4x7[label[i]]
			if !ok {
				continue
			}
			gx := startX + i*5
			for row := 0; row < 7; row++ {
				bits := glyph[row]
				for col := 0; col < 4; col++ {
					if bits&(1<<uint(3-col)) != 0 {
						setWhite(gx+col, startY+row)
					}
				}
			}
		}
	}

	return pix
}

func createUnreadBadgeHIcon(count int) uintptr {
	pix := renderUnreadBadgeBGRA(count)
	if len(pix) == 0 {
		return 0
	}
	bmi := bitmapInfoHeader{
		biSize:        uint32(unsafe.Sizeof(bitmapInfoHeader{})),
		biWidth:       16,
		biHeight:      -16, // top-down DIB
		biPlanes:      1,
		biBitCount:    32,
		biCompression: 0, // BI_RGB
	}
	var bitsPtr uintptr
	hbmColor, _, _ := procCreateDIBSection.Call(
		0,
		uintptr(unsafe.Pointer(&bmi)),
		0,
		uintptr(unsafe.Pointer(&bitsPtr)),
		0,
		0,
	)
	if hbmColor == 0 || bitsPtr == 0 {
		if hbmColor != 0 {
			procDeleteObject.Call(hbmColor)
		}
		return 0
	}
	defer procDeleteObject.Call(hbmColor)

	procRtlMoveMemory.Call(bitsPtr, uintptr(unsafe.Pointer(&pix[0])), uintptr(len(pix)))

	hbmMask, _, _ := procCreateBitmap.Call(16, 16, 1, 1, 0)
	if hbmMask == 0 {
		return 0
	}
	defer procDeleteObject.Call(hbmMask)

	ii := iconInfo{
		fIcon:    1,
		hbmMask:  hbmMask,
		hbmColor: hbmColor,
	}
	hIcon, _, _ := procCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
	return hIcon
}

// SetUnreadBadge updates the Windows taskbar overlay icon for the main window
// using ITaskbarList3::SetOverlayIcon. Counts <= 0 clear the overlay icon.
func (tm *TrayManager) SetUnreadBadge(count int) {
	if tm == nil {
		return
	}
	tm.mu.Lock()
	if tm.closed {
		tm.mu.Unlock()
		return
	}
	trayHWND := tm.hwnd
	toastHWND := tm.toastHwnd
	tm.mu.Unlock()

	hwnd := findMainAppHWND("Outpost Phoenix", trayHWND, toastHWND)
	if hwnd == 0 {
		return
	}

	taskbarRefreshMu.Lock()
	defer taskbarRefreshMu.Unlock()

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hr, _, _ := procCoInitializeEx.Call(0, 0x2) // COINIT_APARTMENTTHREADED
	if int32(hr) >= 0 {
		defer procCoUninitialize.Call()
	}

	clsid := comGUID{0x56FDF344, 0xFD6D, 0x11D0, [8]byte{0x95, 0x8A, 0x00, 0x60, 0x97, 0xC9, 0xA0, 0x90}}
	iid := comGUID{0xEA1AFB91, 0x9E28, 0x4B86, [8]byte{0x90, 0xE9, 0x9E, 0x9F, 0x8A, 0x5E, 0xEF, 0xAF}}
	var tb *iTaskbarList3
	hr, _, _ = procCoCreateInstance.Call(
		uintptr(unsafe.Pointer(&clsid)),
		0,
		1,
		uintptr(unsafe.Pointer(&iid)),
		uintptr(unsafe.Pointer(&tb)),
	)
	if int32(hr) < 0 || tb == nil || tb.lpVtbl == nil {
		return
	}
	defer syscall.SyscallN(tb.lpVtbl.Release, uintptr(unsafe.Pointer(tb)))

	hr, _, _ = syscall.SyscallN(tb.lpVtbl.HrInit, uintptr(unsafe.Pointer(tb)))
	if int32(hr) < 0 {
		return
	}

	var newIcon uintptr
	var descPtr uintptr
	if count > 0 {
		newIcon = createUnreadBadgeHIcon(count)
		if newIcon == 0 {
			return
		}
		desc := fmt.Sprintf("%d unread messages", count)
		if count == 1 {
			desc = "1 unread message"
		}
		if p, err := syscall.UTF16PtrFromString(desc); err == nil {
			descPtr = uintptr(unsafe.Pointer(p))
		}
	}

	hr, _, _ = syscall.SyscallN(tb.lpVtbl.SetOverlayIcon, uintptr(unsafe.Pointer(tb)), hwnd, newIcon, descPtr)
	if int32(hr) < 0 {
		if newIcon != 0 {
			destroyOwnedIcon(newIcon)
		}
		return
	}

	tm.mu.Lock()
	oldIcon := tm.overlayIcon
	tm.overlayIcon = newIcon
	tm.mu.Unlock()
	if oldIcon != 0 && oldIcon != newIcon {
		destroyOwnedIcon(oldIcon)
	}
}

func ApplyAppWindowIcon(windowTitle string) {
	titlePtr, err := syscall.UTF16PtrFromString(windowTitle)
	if err != nil {
		return
	}
	hwnd, _, _ := procFindWindowW.Call(0, uintptr(unsafe.Pointer(titlePtr)))
	if hwnd == 0 {
		return
	}
	hBig := createHIcon(32)
	hSm := createHIcon(16)
	if hBig != 0 {
		procSendMessageW.Call(hwnd, wmSetIcon, iconBig, hBig)
	}
	if hSm != 0 {
		procSendMessageW.Call(hwnd, wmSetIcon, iconSmall, hSm)
	}
	appWinIconMu.Lock()
	oldBig, oldSm := appWinIconBig, appWinIconSm
	appWinIconBig, appWinIconSm = hBig, hSm
	appWinIconMu.Unlock()
	if oldBig != hBig {
		destroyOwnedIcon(oldBig)
	}
	if oldSm != hSm {
		destroyOwnedIcon(oldSm)
	}
}

func FlashAppWindow(windowTitle string, urgent bool) {
	var exclude, exclude2 uintptr
	if globalTray != nil {
		globalTray.mu.Lock()
		exclude = globalTray.hwnd
		exclude2 = globalTray.toastHwnd
		globalTray.mu.Unlock()
	}
	hwnd := findMainAppHWND(windowTitle, exclude, exclude2)
	if hwnd == 0 {
		return
	}
	count := uint32(3)
	if urgent {
		count = 8
	}
	fwi := flashWInfo{
		cbSize:    uint32(unsafe.Sizeof(flashWInfo{})),
		hwnd:      hwnd,
		dwFlags:   flashwAll | flashwTimerNoFG,
		uCount:    count,
		dwTimeout: 0,
	}
	procFlashWindowEx.Call(uintptr(unsafe.Pointer(&fwi)))
}

// EnableTaskbarClickMinimize restores WS_MINIMIZEBOX | WS_SYSMENU on frameless Wails windows
// without adding WS_CAPTION, so clicking the focused Outpost taskbar icon minimizes it natively.
func EnableTaskbarClickMinimize(windowTitle string) {
	var exclude, exclude2 uintptr
	if globalTray != nil {
		globalTray.mu.Lock()
		exclude = globalTray.hwnd
		exclude2 = globalTray.toastHwnd
		globalTray.mu.Unlock()
	}
	hwnd := findMainAppHWND(windowTitle, exclude, exclude2)
	if hwnd == 0 {
		return
	}
	const gwlStyle = ^uintptr(15) // -16
	const wsMinimizeBox = 0x00020000
	const wsSysMenu = 0x00080000
	style, _, _ := procGetWindowLongPtrW.Call(hwnd, gwlStyle)
	newStyle := style | wsMinimizeBox | wsSysMenu
	if newStyle != style {
		procSetWindowLongPtrW.Call(hwnd, gwlStyle, newStyle)
		procSetWindowPos.Call(hwnd, 0, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoZOrder|swpNoActivate|swpFrameChanged)
	}
}

func BringAppWindowToFront(windowTitle string) {
	ForcePopWindowToFront(windowTitle, false)
}

func ForcePopWindowToFront(windowTitle string, keepAlwaysOnTop bool) {
	var exclude, exclude2 uintptr
	if globalTray != nil {
		globalTray.mu.Lock()
		exclude = globalTray.hwnd
		exclude2 = globalTray.toastHwnd
		globalTray.mu.Unlock()
	}
	hwnd := findMainAppHWND(windowTitle, exclude, exclude2)
	if hwnd == 0 {
		return
	}
	iconic, _, _ := procIsIconic.Call(hwnd)
	if iconic != 0 {
		procShowWindow.Call(hwnd, 9) // SW_RESTORE only when minimized
	} else {
		procShowWindow.Call(hwnd, 5) // SW_SHOW preserves maximized state
	}

	// Bypass Windows foreground lock cleanly via AttachThreadInput + temporary HWND_TOPMOST bump
	fgHwnd, _, _ := procGetForegroundWindow.Call()
	var fgPID uint32
	var fgTID uintptr
	if fgHwnd != 0 && fgHwnd != hwnd {
		fgTID, _, _ = procGetWindowThreadProcID.Call(fgHwnd, uintptr(unsafe.Pointer(&fgPID)))
	}
	myTID, _, _ := procGetCurrentThreadId.Call()
	attached := false
	if fgTID != 0 && fgTID != myTID {
		res, _, _ := procAttachThreadInput.Call(myTID, fgTID, 1)
		attached = res != 0
	}

	const hwndTopMost = ^uintptr(0)   // -1
	const hwndNoTopMost = ^uintptr(1) // -2
	procSetWindowPos.Call(hwnd, hwndTopMost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpShowWindow)
	if !keepAlwaysOnTop {
		procSetWindowPos.Call(hwnd, hwndNoTopMost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpShowWindow)
	}
	procBringWindowToTop.Call(hwnd)
	procSetForegroundWindow.Call(hwnd)

	if attached {
		procAttachThreadInput.Call(myTID, fgTID, 0)
	}
}

func AcquireSingleInstance(windowTitle string, waitForUpdate bool) bool {
	namePtr, err := syscall.UTF16PtrFromString("Local\\OutpostPhoenixSingleInstanceMutex")
	if err != nil {
		return true
	}
	attempts := 1
	if waitForUpdate {
		attempts = 20 // wait up to 4s for previous version to exit during self-update
	}
	for i := 0; i < attempts; i++ {
		h, _, lastErr := procCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(namePtr)))
		if h != 0 {
			if lastErr == syscall.Errno(183) { // ERROR_ALREADY_EXISTS
				procCloseHandle.Call(h)
				if waitForUpdate && i+1 < attempts {
					time.Sleep(200 * time.Millisecond)
					continue
				}
				BringAppWindowToFront(windowTitle)
				return false
			}
			singleInstanceHandle = h
			return true
		}
		break
	}
	return true
}

func ReleaseSingleInstance() {
	if singleInstanceHandle != 0 {
		procCloseHandle.Call(singleInstanceHandle)
		singleInstanceHandle = 0
	}
}

func SetWindowsAutoStart(enabled bool) {
	const (
		hkeyCurrentUser = uintptr(0x80000001)
		keySetValue     = uintptr(0x0002)
		regSZ           = uintptr(1)
	)
	subKey, err := syscall.UTF16PtrFromString(`Software\Microsoft\Windows\CurrentVersion\Run`)
	if err != nil {
		return
	}
	var hKey uintptr
	r, _, _ := procRegOpenKeyExW.Call(hkeyCurrentUser, uintptr(unsafe.Pointer(subKey)), 0, keySetValue, uintptr(unsafe.Pointer(&hKey)))
	if r != 0 {
		return
	}
	defer procRegCloseKey.Call(hKey)

	valName, err := syscall.UTF16PtrFromString("OutpostPhoenix")
	if err != nil {
		return
	}
	if !enabled {
		procRegDeleteValueW.Call(hKey, uintptr(unsafe.Pointer(valName)))
		return
	}
	exePath, err := os.Executable()
	if err != nil || exePath == "" {
		return
	}
	cmdLine, err := syscall.UTF16FromString(`"` + exePath + `"`)
	if err != nil || len(cmdLine) == 0 {
		return
	}
	procRegSetValueExW.Call(
		hKey,
		uintptr(unsafe.Pointer(valName)),
		0,
		regSZ,
		uintptr(unsafe.Pointer(&cmdLine[0])),
		uintptr(len(cmdLine)*2),
	)
}

// copyFileToWindowsClipboard places a file path on the Windows clipboard using CF_HDROP
// (the same lightweight path-reference format Windows Explorer uses for Ctrl+C).
func copyFileToWindowsClipboard(filePath string) error {
	abs, err := filepath.Abs(filePath)
	if err != nil {
		abs = filepath.Clean(filePath)
	}
	u16, err := syscall.UTF16FromString(abs)
	if err != nil {
		return err
	}
	// DROPFILES header (20 bytes: pFiles=20, pt={0,0}, fNC=0, fWide=1) + UTF-16 path + double NUL
	u16 = append(u16, 0)
	const hdrSize = 20
	buf := make([]byte, hdrSize+len(u16)*2)
	binary.LittleEndian.PutUint32(buf[0:4], hdrSize)
	binary.LittleEndian.PutUint32(buf[16:20], 1) // fWide = TRUE
	for i, ch := range u16 {
		binary.LittleEndian.PutUint16(buf[hdrSize+i*2:hdrSize+i*2+2], ch)
	}

	const (
		gmemMoveable = 0x0002
		gmemZeroInit = 0x0040
		cfHDrop      = 15
	)
	hMem, _, allocErr := procGlobalAlloc.Call(gmemMoveable|gmemZeroInit, uintptr(len(buf)))
	if hMem == 0 {
		return fmt.Errorf("GlobalAlloc failed: %v", allocErr)
	}
	ptr, _, lockErr := procGlobalLock.Call(hMem)
	if ptr == 0 {
		procGlobalFree.Call(hMem)
		return fmt.Errorf("GlobalLock failed: %v", lockErr)
	}
	procRtlMoveMemory.Call(ptr, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	procGlobalUnlock.Call(hMem)

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	opened := false
	for attempt := 0; attempt < 5; attempt++ {
		r, _, _ := procOpenClipboard.Call(0)
		if r != 0 {
			opened = true
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if !opened {
		procGlobalFree.Call(hMem)
		return fmt.Errorf("clipboard is currently locked by another application")
	}
	defer procCloseClipboard.Call()

	procEmptyClipboard.Call()
	r, _, setErr := procSetClipboardData.Call(cfHDrop, hMem)
	if r == 0 {
		procGlobalFree.Call(hMem)
		return fmt.Errorf("SetClipboardData failed: %v", setErr)
	}
	// Clipboard now owns hMem; do not free it.
	return nil
}
