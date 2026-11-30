//go:build windows

package main

// Icône de la zone de notification (près de l'horloge), écrite directement avec l'API Windows.

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	pRegisterClassExW = user32.NewProc("RegisterClassExW")
	pCreateWindowExW  = user32.NewProc("CreateWindowExW")
	pDefWindowProcW   = user32.NewProc("DefWindowProcW")
	pGetMessageW      = user32.NewProc("GetMessageW")
	pTranslateMessage = user32.NewProc("TranslateMessage")
	pDispatchMessageW = user32.NewProc("DispatchMessageW")
	pPostMessageW     = user32.NewProc("PostMessageW")
	pPostQuitMessage  = user32.NewProc("PostQuitMessage")
	pCreatePopupMenu  = user32.NewProc("CreatePopupMenu")
	pAppendMenuW      = user32.NewProc("AppendMenuW")
	pTrackPopupMenu   = user32.NewProc("TrackPopupMenu")
	pDestroyMenu      = user32.NewProc("DestroyMenu")
	pGetCursorPos     = user32.NewProc("GetCursorPos")
	pSetForegroundWnd = user32.NewProc("SetForegroundWindow")
	pLoadImageW       = user32.NewProc("LoadImageW")
	pMessageBoxW      = user32.NewProc("MessageBoxW")
	pShellNotifyIconW = shell32.NewProc("Shell_NotifyIconW")
	pShellExecuteW    = shell32.NewProc("ShellExecuteW")
	pGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
)

const (
	wmUser         = 0x0400
	wmTray         = wmUser + 1
	wmRefresh      = wmUser + 2
	wmQuitApp      = wmUser + 3
	wmLButtonUp    = 0x0202
	wmRButtonUp    = 0x0205
	wmLBDblClk     = 0x0203
	nimAdd         = 0
	nimModify      = 1
	nimDelete      = 2
	nifMessage     = 1
	nifIcon        = 2
	nifTip         = 4
	nifInfo        = 0x10
	mfString       = 0
	mfSeparator    = 0x800
	mfGrayed       = 1
	mfChecked      = 8
	tpmReturnCmd   = 0x100
	tpmNoNotify    = 0x80
	tpmRightAlign  = 0x8
	tpmBottomAlign = 0x20
)

type notifyIconData struct {
	CbSize           uint32
	HWnd             uintptr
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            uintptr
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UVersion         uint32
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
	GuidItem         [16]byte
	HBalloonIcon     uintptr
}

type wndClassEx struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type msg struct {
	HWnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      struct{ X, Y int32 }
}

type MenuItem struct {
	Label    string
	Disabled bool
	Checked  bool
	Sep      bool
	Action   func()
}

var tray struct {
	sync.Mutex
	hwnd    uintptr
	icons   map[string]uintptr
	big     map[string]uintptr // icônes 32 px pour les notifications
	tip     string
	icon    string
	menu    func() []MenuItem
	pending *[4]string // bulle à afficher (titre, texte, icône, page à ouvrir au clic)
	target  string     // page ouverte au clic sur la dernière bulle
}

func u16(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }

func copyU16(dst []uint16, s string) {
	r, _ := syscall.UTF16FromString(s)
	if len(r) > len(dst) {
		r = r[:len(dst)]
		r[len(r)-1] = 0
	}
	copy(dst, r)
}

func loadIcon(data []byte, name string) uintptr {
	p := filepath.Join(os.TempDir(), "printmonitor-"+name+".ico")
	os.WriteFile(p, data, 0644)
	h, _, _ := pLoadImageW.Call(0, uintptr(unsafe.Pointer(u16(p))), 1 /*IMAGE_ICON*/, 0, 0, 0x10|0x40 /*LR_LOADFROMFILE|LR_DEFAULTSIZE*/)
	return h
}

func loadIconSize(data []byte, name string, px int) uintptr {
	p := filepath.Join(os.TempDir(), "printmonitor-"+name+".ico")
	os.WriteFile(p, data, 0644)
	h, _, _ := pLoadImageW.Call(0, uintptr(unsafe.Pointer(u16(p))), 1, uintptr(px), uintptr(px), 0x10 /*LR_LOADFROMFILE*/)
	return h
}

func nid(flags uint32) *notifyIconData {
	n := &notifyIconData{UID: 1, UFlags: flags, HWnd: tray.hwnd, UCallbackMessage: wmTray}
	n.CbSize = uint32(unsafe.Sizeof(*n))
	n.HIcon = tray.icons[tray.icon]
	copyU16(n.SzTip[:], tray.tip)
	return n
}

// TraySet met à jour l'icône ("ok", "err", "app") et l'infobulle, depuis n'importe quel fil.
func TraySet(icon, tip string) {
	tray.Lock()
	tray.icon, tray.tip = icon, tip
	h := tray.hwnd
	tray.Unlock()
	if h != 0 {
		pPostMessageW.Call(h, wmRefresh, 0, 0)
	}
}

// TrayNotify affiche une notification Windows (bulle).
func TrayNotify(title, text, kind, target string) {
	tray.Lock()
	tray.pending = &[4]string{title, text, kind, target}
	h := tray.hwnd
	tray.Unlock()
	if h != 0 {
		pPostMessageW.Call(h, wmRefresh, 0, 0)
	}
}

func showMenu(hwnd uintptr) {
	items := tray.menu()
	m, _, _ := pCreatePopupMenu.Call()
	for i, it := range items {
		if it.Sep {
			pAppendMenuW.Call(m, mfSeparator, 0, 0)
			continue
		}
		f := uintptr(mfString)
		if it.Disabled {
			f |= mfGrayed
		}
		if it.Checked {
			f |= mfChecked
		}
		pAppendMenuW.Call(m, f, uintptr(i+1), uintptr(unsafe.Pointer(u16(it.Label))))
	}
	var pt struct{ X, Y int32 }
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	pSetForegroundWnd.Call(hwnd)
	cmd, _, _ := pTrackPopupMenu.Call(m, tpmReturnCmd|tpmNoNotify|tpmRightAlign|tpmBottomAlign, uintptr(pt.X), uintptr(pt.Y), 0, hwnd, 0)
	pDestroyMenu.Call(m)
	if cmd > 0 && int(cmd) <= len(items) && items[cmd-1].Action != nil {
		go items[cmd-1].Action()
	}
}

func wndProc(hwnd uintptr, m uint32, wp, lp uintptr) uintptr {
	switch m {
	case wmTray:
		switch lp & 0xFFFF {
		case wmRButtonUp, wmLButtonUp:
			showMenu(hwnd)
		case wmLBDblClk:
			go openDashboard()
		case 0x405: // NIN_BALLOONUSERCLICK : clic sur la notification
			tray.Lock()
			t := tray.target
			tray.Unlock()
			go openURL(notifyBase + "/" + t)
		}
		return 0
	case wmQuitApp:
		pPostQuitMessage.Call(0)
		return 0
	case wmRefresh:
		tray.Lock()
		n := nid(nifIcon | nifTip)
		if p := tray.pending; p != nil {
			n.UFlags |= nifInfo
			copyU16(n.SzInfoTitle[:], p[0])
			copyU16(n.SzInfo[:], p[1])
			n.DwInfoFlags = 1 // NIIF_INFO
			if ic := tray.big[p[2]]; ic != 0 {
				n.HBalloonIcon = ic
				n.DwInfoFlags = 0x4 | 0x20 // NIIF_USER | NIIF_LARGE_ICON : notre icône, en grand
			}
			tray.target = p[3]
			tray.pending = nil
		}
		tray.Unlock()
		pShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(n)))
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(m), wp, lp)
	return r
}

// TrayRun bloque jusqu'à TrayQuit. À appeler depuis main.
func TrayRun(menu func() []MenuItem, ready func()) {
	runtime.LockOSThread()
	tray.menu = menu
	tray.icons = map[string]uintptr{"app": loadIcon(iconApp, "app"), "ok": loadIcon(iconOK, "ok"), "err": loadIcon(iconErr, "err")}
	tray.big = map[string]uintptr{"app": loadIconSize(iconApp, "app", 48), "ok": loadIconSize(iconOK, "ok", 48), "err": loadIconSize(iconErr, "err", 48)}
	if tray.icon == "" {
		tray.icon, tray.tip = "app", appName
	}
	hinst, _, _ := pGetModuleHandleW.Call(0)
	cls := u16("PrintMonitorTray")
	wc := wndClassEx{LpfnWndProc: syscall.NewCallback(wndProc), HInstance: hinst, LpszClassName: cls}
	wc.CbSize = uint32(unsafe.Sizeof(wc))
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	hwnd, _, _ := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(u16(appName))), 0, 0, 0, 0, 0, ^uintptr(2) /*HWND_MESSAGE*/, 0, hinst, 0)
	tray.Lock()
	tray.hwnd = hwnd
	n := nid(nifMessage | nifIcon | nifTip)
	tray.Unlock()
	pShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(n)))
	if ready != nil {
		go ready()
	}
	var mm msg
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&mm)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&mm)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&mm)))
	}
	tray.Lock()
	n = nid(0)
	tray.Unlock()
	pShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(n)))
}

func TrayQuit() {
	tray.Lock()
	h := tray.hwnd
	tray.Unlock()
	if h != 0 {
		pPostMessageW.Call(h, wmQuitApp, 0, 0)
	}
}

func openURL(u string) {
	pShellExecuteW.Call(0, uintptr(unsafe.Pointer(u16("open"))), uintptr(unsafe.Pointer(u16(u))), 0, 0, 1)
}

func alertBox(title, text string) {
	pMessageBoxW.Call(0, uintptr(unsafe.Pointer(u16(text))), uintptr(unsafe.Pointer(u16(title))), 0x40 /*MB_ICONINFORMATION*/)
}

func hiddenCmd(name string, args ...string) *exec.Cmd {
	c := exec.Command(name, args...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000 /*CREATE_NO_WINDOW*/}
	return c
}
