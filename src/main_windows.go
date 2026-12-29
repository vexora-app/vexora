//go:build windows && !fake

package main

import (
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/wailsapp/go-webview2/pkg/edge"
	"github.com/wailsapp/go-webview2/webviewloader"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var (
	gdi32  = windows.NewLazySystemDLL("gdi32.dll")
	dwmapi = windows.NewLazySystemDLL("dwmapi.dll")

	pRegisterClassExW      = user32.NewProc("RegisterClassExW")
	pCreateWindowExW       = user32.NewProc("CreateWindowExW")
	pDefWindowProcW        = user32.NewProc("DefWindowProcW")
	pShowWindow            = user32.NewProc("ShowWindow")
	pUpdateWindow          = user32.NewProc("UpdateWindow")
	pGetMessageW           = user32.NewProc("GetMessageW")
	pTranslateMessage      = user32.NewProc("TranslateMessage")
	pDispatchMessageW      = user32.NewProc("DispatchMessageW")
	pPostQuitMessage       = user32.NewProc("PostQuitMessage")
	pDestroyWindow         = user32.NewProc("DestroyWindow")
	pGetSystemMetrics      = user32.NewProc("GetSystemMetrics")
	pGetDpiForSystem       = user32.NewProc("GetDpiForSystem")
	pLoadCursorW           = user32.NewProc("LoadCursorW")
	pLoadIconW             = user32.NewProc("LoadIconW")
	pSetTimer              = user32.NewProc("SetTimer")
	pMessageBoxW           = user32.NewProc("MessageBoxW")
	pGetWindowRect         = user32.NewProc("GetWindowRect")
	pGetDC                 = user32.NewProc("GetDC")
	pReleaseDC             = user32.NewProc("ReleaseDC")
	pSetWindowPos          = user32.NewProc("SetWindowPos")
	pBitBlt                = gdi32.NewProc("BitBlt")
	pSetForegroundWindow   = user32.NewProc("SetForegroundWindow")
	pCreateSolidBrush      = gdi32.NewProc("CreateSolidBrush")
	pCreateCompatibleDC    = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatibleBmp   = gdi32.NewProc("CreateCompatibleBitmap")
	pSelectObject          = gdi32.NewProc("SelectObject")
	pDeleteObject          = gdi32.NewProc("DeleteObject")
	pDeleteDC              = gdi32.NewProc("DeleteDC")
	pGetDIBits             = gdi32.NewProc("GetDIBits")
	pDwmSetWindowAttribute = dwmapi.NewProc("DwmSetWindowAttribute")
	pGetModuleHandleW      = kernel32.NewProc("GetModuleHandleW")
)

const (
	wmDestroy       = 0x0002
	wmMove          = 0x0003
	wmSize          = 0x0005
	wmActivate      = 0x0006
	wmClose         = 0x0010
	wmGetMinMaxInfo = 0x0024
	wmTimer         = 0x0113
	wmMoving        = 0x0216
)

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

type winMsg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      struct{ X, Y int32 }
	Private uint32
}

type minMaxInfo struct {
	Reserved, MaxSize, MaxPosition, MinTrackSize, MaxTrackSize struct{ X, Y int32 }
}

type window struct {
	hwnd     uintptr
	chromium *edge.Chromium
	ready    atomic.Bool
	scale    float64
	onTimer  func()
}

var win window

func wndProc(hwnd, msg, wp, lp uintptr) uintptr {
	switch uint32(msg) {
	case wmSize:
		if win.ready.Load() {
			win.chromium.Resize()
		}
	case wmMove, wmMoving:
		if win.ready.Load() {
			_ = win.chromium.NotifyParentWindowPositionChanged()
		}
	case wmActivate:
		if win.ready.Load() && wp&0xffff != 0 {
			win.chromium.Focus()
		}
	case wmGetMinMaxInfo:
		mm := (*minMaxInfo)(unsafe.Pointer(lp))
		mm.MinTrackSize.X, mm.MinTrackSize.Y = int32(980*win.scale), int32(640*win.scale)
		return 0
	case wmTimer:
		if win.onTimer != nil {
			win.onTimer()
		}
		return 0
	case wmClose:
		if win.ready.Load() {
			win.chromium.ShuttingDown()
		}
		pDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		pPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, msg, wp, lp)
	return r
}

func createWindow(title string) (uintptr, error) {
	inst, _, _ := pGetModuleHandleW.Call(0)
	cls, _ := windows.UTF16PtrFromString("WinTunerWindow")
	ttl, _ := windows.UTF16PtrFromString(title)
	cursor, _, _ := pLoadCursorW.Call(0, 32512) // IDC_ARROW
	// go-winres stores the icon group under the name "APP", not under a number
	appName, _ := windows.UTF16PtrFromString("APP")
	icon, _, _ := pLoadIconW.Call(inst, uintptr(unsafe.Pointer(appName)))
	for id := uintptr(1); id < 16 && icon == 0; id++ {
		icon, _, _ = pLoadIconW.Call(inst, id)
	}
	dark, bg := uint32(1), uintptr(0x0011120f) // BGR of the UI background
	if systemLight() {
		dark, bg = 0, 0x00f4f5f3
	}
	brush, _, _ := pCreateSolidBrush.Call(bg)
	wc := wndClassEx{WndProc: windows.NewCallback(wndProc), Instance: inst, Cursor: cursor, Icon: icon, IconSm: icon,
		Background: brush, ClassName: cls}
	wc.Size = uint32(unsafe.Sizeof(wc))
	if a, _, err := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); a == 0 {
		return 0, fmt.Errorf("RegisterClassEx: %v", err)
	}
	dpi := uintptr(96)
	if pGetDpiForSystem.Find() == nil {
		dpi, _, _ = pGetDpiForSystem.Call()
	}
	win.scale = float64(dpi) / 96
	sw, _, _ := pGetSystemMetrics.Call(0)
	sh, _, _ := pGetSystemMetrics.Call(1)
	w, h := int(1320*win.scale), int(880*win.scale)
	if w > int(sw) {
		w = int(sw)
	}
	if h > int(sh)-40 {
		h = int(sh) - 40
	}
	x, y := (int(sw)-w)/2, (int(sh)-h)/2
	const wsOverlapped = 0x00CF0000 // WS_OVERLAPPEDWINDOW
	hwnd, _, err := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(ttl)), wsOverlapped,
		uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0, 0, inst, 0)
	if hwnd == 0 {
		return 0, fmt.Errorf("CreateWindowEx: %v", err)
	}
	pDwmSetWindowAttribute.Call(hwnd, 20, uintptr(unsafe.Pointer(&dark)), 4) // title bar follows the Windows theme
	return hwnd, nil
}

func messageLoop() {
	var m winMsg
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			return
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func msgBox(text string) {
	t, _ := windows.UTF16PtrFromString(text)
	c, _ := windows.UTF16PtrFromString(AppName)
	pMessageBoxW.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), 0x10)
}

func exePath() string {
	p, err := os.Executable()
	if err != nil {
		return os.Args[0]
	}
	return p
}

// relaunch starts this program again, optionally elevated.
func relaunch(elevated bool, args string) error {
	verb := "open"
	if elevated {
		verb = "runas"
	}
	v, _ := windows.UTF16PtrFromString(verb)
	exe, _ := windows.UTF16PtrFromString(exePath())
	a, _ := windows.UTF16PtrFromString(args)
	return windows.ShellExecute(0, v, exe, a, nil, windows.SW_SHOWNORMAL)
}

func hasArg(name string) bool {
	for _, a := range os.Args[1:] {
		if strings.EqualFold(a, name) {
			return true
		}
	}
	return false
}

// capture saves the screen area occupied by the window (the WebView is composed by the GPU,
// so it has to be read back from the screen).
func capture(hwnd uintptr, path string) error {
	var rc struct{ L, T, R, B int32 }
	pGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
	w, h := int(rc.R-rc.L), int(rc.B-rc.T)
	if w <= 0 || h <= 0 {
		return fmt.Errorf("empty window")
	}
	screen, _, _ := pGetDC.Call(0)
	defer pReleaseDC.Call(0, screen)
	dc, _, _ := pCreateCompatibleDC.Call(screen)
	defer pDeleteDC.Call(dc)
	bmp, _, _ := pCreateCompatibleBmp.Call(screen, uintptr(w), uintptr(h))
	defer pDeleteObject.Call(bmp)
	old, _, _ := pSelectObject.Call(dc, bmp)
	pBitBlt.Call(dc, 0, 0, uintptr(w), uintptr(h), screen, uintptr(rc.L), uintptr(rc.T), 0x00CC0020) // SRCCOPY from the composed screen
	pSelectObject.Call(dc, old)
	type bmih struct {
		Size          uint32
		Width, Height int32
		Planes, Bits  uint16
		Compression   uint32
		SizeImage     uint32
		XPPM, YPPM    int32
		Used, Imp     uint32
	}
	bi := bmih{Width: int32(w), Height: -int32(h), Planes: 1, Bits: 32}
	bi.Size = uint32(unsafe.Sizeof(bi))
	buf := make([]byte, w*h*4)
	if r, _, _ := pGetDIBits.Call(dc, bmp, 0, uintptr(h), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&bi)), 0); r == 0 {
		return fmt.Errorf("GetDIBits failed")
	}
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < w*h; i++ {
		img.Pix[i*4], img.Pix[i*4+1], img.Pix[i*4+2], img.Pix[i*4+3] = buf[i*4+2], buf[i*4+1], buf[i*4], 255
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

const probeJS = `window.chrome.webview.postMessage(JSON.stringify({w:innerWidth,h:innerHeight,dpr:devicePixelRatio,vis:document.visibilityState,nav:document.querySelectorAll('#nav a').length,lang:document.documentElement.lang}))`

type selfTest struct {
	Version   string        `json:"version"`
	Time      string        `json:"time"`
	Admin     bool          `json:"admin"`
	State     StateResp     `json:"state"`
	Startup   []StartupItem `json:"startup"`
	Cleanup   []CleanItem   `json:"cleanup"`
	CS2       CS2State      `json:"cs2"`
	Lab       LabResp       `json:"lab"`
	Snapshot  Snapshot      `json:"snapshot"`
	WhatIf    []Result      `json:"whatIf"`
	Net       NetInfo       `json:"net"`
	Apps      []StoreApp    `json:"apps"`
	WebView   string        `json:"webview"`
	Navigated bool          `json:"navigated"`
	Shot      string        `json:"shot"`
	Probe     string        `json:"probe"`
	Seconds   float64       `json:"seconds"`
	Errors    []string      `json:"errors"`
}

func main() {
	runtime.LockOSThread()
	selftest := hasArg("--selftest")
	sys := winSys{}

	if !selftest && !sys.IsAdmin() && !hasArg("--no-elevate") {
		if relaunch(true, strings.Join(os.Args[1:], " ")) == nil {
			return // the elevated copy takes over
		}
		// UAC declined: carry on in read-only mode
	}

	app := NewApp(sys)
	app.Logf("start v%s admin=%v selftest=%v", Version, sys.IsAdmin(), selftest)
	app.Elevate = func() error {
		if err := relaunch(true, ""); err != nil {
			return fmt.Errorf("elevation was declined")
		}
		go func() { time.Sleep(300 * time.Millisecond); os.Exit(0) }()
		return nil
	}
	url, err := app.Serve()
	if err != nil {
		msgBox("Cannot start the local interface server: " + err.Error())
		os.Exit(1)
	}

	var st selfTest
	started := time.Now()
	if selftest {
		app.Discover() // synchronous: the report needs it
		st = selfTest{Version: Version, Time: time.Now().Format(time.RFC3339), Admin: sys.IsAdmin()}
		st.State = app.State()
		st.Startup = app.eng.Startup()
		st.Cleanup = app.eng.CleanScan(CleanOpts{})
		st.CS2 = app.eng.CS2()
		st.Lab = Lab(st.State.Info, true, st.State.Tweaks)
		st.Snapshot = app.eng.Measure("selftest", true)
		var ids []string
		for _, t := range Catalog {
			ids = append(ids, t.ID)
		}
		st.WhatIf = app.eng.Apply(ids, true)
		st.Net = app.netInfo()
		if apps, err := app.eng.Apps(); err == nil {
			st.Apps = apps
		} else {
			st.Errors = append(st.Errors, "apps: "+err.Error())
		}
		if st.State.Info.Err != "" {
			st.Errors = append(st.Errors, st.State.Info.Err)
		}
	} else {
		go app.Discover()
	}

	finish := func() {
		if !selftest {
			return
		}
		st.Seconds = time.Since(started).Seconds()
		b, _ := json.MarshalIndent(st, "", " ")
		_ = os.WriteFile(filepath.Join(filepath.Dir(exePath()), "selftest.json"), b, 0o644)
	}

	// Without the WebView2 runtime (or when asked) the interface opens in the default browser.
	browserMode := func(reason string) {
		app.Logf("browser mode: %s", reason)
		if selftest {
			st.Errors = append(st.Errors, "webview: "+reason)
			finish()
			return
		}
		_ = sys.Open(url)
		for app.IdleFor() < 45*time.Second {
			time.Sleep(time.Second)
		}
	}
	if hasArg("--browser") {
		browserMode("requested")
		return
	}
	ver, err := webviewloader.GetAvailableCoreWebView2BrowserVersionString("")
	if err != nil || ver == "" {
		browserMode(fmt.Sprintf("WebView2 runtime not found (%v)", err))
		return
	}
	st.WebView = ver

	hwnd, err := createWindow(AppName)
	if err != nil {
		browserMode(err.Error())
		return
	}
	win.hwnd = hwnd
	ch := edge.NewChromium()
	win.chromium = ch
	ch.DataPath = filepath.Join(sys.DataDir(), "wv2")
	ch.SetErrorCallback(func(e error) {
		app.Logf("webview error: %v", e)
		if selftest {
			st.Errors = append(st.Errors, "webview: "+e.Error())
			finish()
			return
		}
		_ = relaunch(false, "--browser --no-elevate") // the library exits the process after this callback
	})
	ch.NavigationCompletedCallback = func(*edge.ICoreWebView2, *edge.ICoreWebView2NavigationCompletedEventArgs) {
		st.Navigated = true
	}
	ch.MessageCallback = func(msg string, _ *edge.ICoreWebView2, _ *edge.ICoreWebView2WebMessageReceivedEventArgs) {
		st.Probe = msg
	}
	pShowWindow.Call(hwnd, 5)
	pUpdateWindow.Call(hwnd)
	ch.Embed(hwnd)
	win.ready.Store(true)
	_ = ch.Show()
	ch.SetBackgroundColour(13, 14, 16, 255)
	if s, err := ch.GetSettings(); err == nil {
		_ = s.PutAreDefaultContextMenusEnabled(false)
		_ = s.PutAreDevToolsEnabled(hasArg("--devtools"))
		_ = s.PutIsStatusBarEnabled(false)
		_ = s.PutIsZoomControlEnabled(false)
		_ = s.PutAreBrowserAcceleratorKeysEnabled(false)
	}
	ch.Resize()
	ch.Navigate(url)
	pSetForegroundWindow.Call(hwnd)

	if selftest {
		// Walk through the pages, saving a picture of each, then write the report and close.
		pages := []string{"overview", "tweaks", "network", "legacy", "startup", "cleanup", "apps", "cs2", "lab", "history"}
		dir := filepath.Dir(exePath())
		ticks := 0
		win.onTimer = func() {
			ticks++
			if ticks < 4 {
				return // time for the interface to load
			}
			step, phase := (ticks-4)/2, (ticks-4)%2
			if step >= len(pages) {
				ch.Eval(probeJS)
				if ticks >= 4+2*len(pages)+1 {
					finish()
					pDestroyWindow.Call(hwnd)
				}
				return
			}
			if phase == 0 {
				ch.Eval(`document.querySelector('nav a[data-p="` + pages[step] + `"]').click()`)
				return
			}
			shot := filepath.Join(dir, "selftest_"+pages[step]+".png")
			if err := capture(hwnd, shot); err != nil {
				st.Errors = append(st.Errors, "capture: "+err.Error())
			} else {
				st.Shot = dir
			}
		}
		pSetWindowPos.Call(hwnd, ^uintptr(0), 0, 0, 0, 0, 3) // topmost, so the capture shows this window
		pSetTimer.Call(hwnd, 1, 1000, 0)
	}
	messageLoop()
	app.Logf("exit")
}

// systemLight reports whether Windows apps are set to the light theme.
func systemLight() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	v, _, err := k.GetIntegerValue("AppsUseLightTheme")
	return err == nil && v == 1
}
