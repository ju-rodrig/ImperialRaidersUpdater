package main

import (
	"image"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32  = syscall.NewLazyDLL("user32.dll")
	gdi32   = syscall.NewLazyDLL("gdi32.dll")
	shell32 = syscall.NewLazyDLL("shell32.dll")
	ole32   = syscall.NewLazyDLL("ole32.dll")
)

// call is for functions where a failure needs no answer: at worst the window looks a little different.
func call(dll *syscall.LazyDLL, name string, args ...uintptr) uintptr {
	result, _, _ := dll.NewProc(name).Call(args...)
	return result
}

func utf16(text string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(text)
	return p
}

const (
	wmDestroy     = 0x0002
	wmPaint       = 0x000F
	wmClose       = 0x0010
	wmEraseBkgnd  = 0x0014
	wmSetCursor   = 0x0020
	wmNcHitTest   = 0x0084
	wmNcMouseMove = 0x00A0
	wmKeyDown     = 0x0100
	wmTimer       = 0x0113
	wmMouseMove   = 0x0200
	wmLButtonDown = 0x0201
	wmLButtonUp   = 0x0202
	wmMouseLeave  = 0x02A3
	wmChanged     = 0x8000 // the worker has something new to show
)

type point struct{ x, y int32 }
type rect struct{ left, top, right, bottom int32 }

type windowClass struct {
	size, style                        uint32
	proc                               uintptr
	classExtra, windowExtra            int32
	instance, icon, cursor, background uintptr
	menu, name                         *uint16
	smallIcon                          uintptr
}

type message struct {
	window         uintptr
	id             uint32
	wParam, lParam uintptr
	time           uint32
	at             point
	private        uint32
}

type paintInfo struct {
	dc              uintptr
	erase           int32
	area            rect
	restore, update int32
	reserved        [32]byte
}

type bitmapInfo struct {
	size                   uint32
	width, height          int32
	planes, bits           uint16
	compression, imageSize uint32
	xMeter, yMeter         int32
	used, important        uint32
	colors                 [4]byte
}

type app struct {
	handle  uintptr
	painter *painter
	started time.Time
	hover   int // as in painter.paint
	pressed int
	pixels  []byte

	lock sync.Mutex // the worker changes what follows
	now  view
}

var theApp app

func (a *app) view() view {
	a.lock.Lock()
	defer a.lock.Unlock()
	return a.now
}

func (a *app) show(v view) {
	a.lock.Lock()
	a.now = v
	a.lock.Unlock()
	call(user32, "PostMessageW", a.handle, wmChanged, 0, 0)
}

// work looks for WoW and updates the addon, away from the window so that it never freezes.
func (a *app) work() {
	game := findGame()
	if game == "" {
		a.show(folderView(false))
		return
	}
	done, err := update(game, a.show)
	if err != nil {
		a.show(errorView(err))
		return
	}
	a.show(doneView(done))
}

func (a *app) press(what action) {
	switch what {
	case doClose:
		call(user32, "DestroyWindow", a.handle)
	case doRetry:
		a.show(searchingView())
		go a.work()
	case doChoose:
		place, chosen := a.chooseFolder()
		if !chosen {
			return
		}
		game := retail(place)
		if game == "" {
			a.show(folderView(true))
			return
		}
		remember(game)
		a.show(searchingView())
		go a.work()
	}
}

func (a *app) chooseFolder() (string, bool) {
	info := struct {
		owner, root uintptr
		name, title *uint16
		flags       uint32
		callback    uintptr
		extra       uintptr
		image       int32
	}{owner: a.handle, name: &make([]uint16, 260)[0], title: utf16(say("Choose the World of Warcraft folder", "Elige la carpeta World of Warcraft")), flags: 0x1 | 0x40}
	list := call(shell32, "SHBrowseForFolderW", uintptr(unsafe.Pointer(&info)))
	if list == 0 {
		return "", false
	}
	defer call(ole32, "CoTaskMemFree", list)
	path := make([]uint16, 1024)
	call(shell32, "SHGetPathFromIDListW", list, uintptr(unsafe.Pointer(&path[0])))
	return syscall.UTF16ToString(path), true
}

// under says what is at that point of the window: a button, -2 for the cross, -1 for nothing.
func (a *app) under(lParam uintptr) int {
	x, y := float32(int16(lParam))/a.painter.scale, float32(int16(lParam>>16))/a.painter.scale
	if closeBox.has(x, y) {
		return -2
	}
	for i, b := range buttonBoxes(a.view().buttons) {
		if b.has(x, y) {
			return i
		}
	}
	return -1
}

func (a *app) point(at int) {
	if at != a.hover {
		a.hover = at
		call(user32, "InvalidateRect", a.handle, 0, 0)
	}
}

func (a *app) paint() {
	var info paintInfo
	dc := call(user32, "BeginPaint", a.handle, uintptr(unsafe.Pointer(&info)))
	defer call(user32, "EndPaint", a.handle, uintptr(unsafe.Pointer(&info)))
	beat := float32(time.Since(a.started).Milliseconds()%2400) / 1200
	if beat > 1 {
		beat = 2 - beat
	}
	img := a.painter.paint(a.view(), a.hover, beat)
	a.blit(dc, img)
}

func (a *app) blit(dc uintptr, img *image.RGBA) {
	if a.pixels == nil {
		a.pixels = make([]byte, len(img.Pix))
	}
	for i := 0; i < len(img.Pix); i += 4 { // Windows wants blue first
		a.pixels[i], a.pixels[i+1], a.pixels[i+2] = img.Pix[i+2], img.Pix[i+1], img.Pix[i]
	}
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	info := bitmapInfo{size: 40, width: int32(w), height: int32(-h), planes: 1, bits: 32}
	call(gdi32, "SetDIBitsToDevice", dc, 0, 0, uintptr(w), uintptr(h), 0, 0, 0, uintptr(h),
		uintptr(unsafe.Pointer(&a.pixels[0])), uintptr(unsafe.Pointer(&info)), 0)
}

func (a *app) handleMessage(window, id, wParam, lParam uintptr) uintptr {
	switch id {
	case wmPaint:
		a.paint()
		return 0
	case wmEraseBkgnd:
		return 1
	case wmChanged:
		call(user32, "InvalidateRect", a.handle, 0, 0)
		return 0
	case wmTimer:
		if v := a.view(); v.busy && v.progress == 0 {
			call(user32, "InvalidateRect", a.handle, 0, 0)
		}
		return 0
	case wmNcHitTest: // the header moves the window
		at := point{int32(int16(lParam)), int32(int16(lParam >> 16))}
		call(user32, "ScreenToClient", a.handle, uintptr(unsafe.Pointer(&at)))
		x, y := float32(at.x)/a.painter.scale, float32(at.y)/a.painter.scale
		if y >= 0 && y < headerH && !closeBox.has(x, y) {
			return 2
		}
		return 1
	case wmNcMouseMove, wmMouseLeave:
		a.point(-1)
	case wmMouseMove:
		track := struct {
			size, flags uint32
			window      uintptr
			time        uint32
		}{flags: 2, window: a.handle}
		track.size = uint32(unsafe.Sizeof(track))
		call(user32, "TrackMouseEvent", uintptr(unsafe.Pointer(&track)))
		a.point(a.under(lParam))
		return 0
	case wmSetCursor:
		if uint16(lParam) == 1 && a.hover != -1 {
			call(user32, "SetCursor", call(user32, "LoadCursorW", 0, 32649))
			return 1
		}
	case wmLButtonDown:
		a.pressed = a.under(lParam)
		return 0
	case wmLButtonUp:
		at := a.under(lParam)
		if at == a.pressed {
			if v := a.view(); at == -2 {
				a.press(doClose)
			} else if at >= 0 && at < len(v.buttons) {
				a.press(v.buttons[at].do)
			}
		}
		a.pressed = -1
		return 0
	case wmKeyDown:
		if wParam == 0x1B { // Esc
			a.press(doClose)
		} else if v := a.view(); wParam == 0x0D && len(v.buttons) > 0 { // Enter
			a.press(v.buttons[0].do)
		}
		return 0
	case wmClose:
		a.press(doClose)
		return 0
	case wmDestroy:
		call(user32, "PostQuitMessage", 0)
		return 0
	}
	return call(user32, "DefWindowProcW", window, id, wParam, lParam)
}

func window() {
	runtime.LockOSThread()
	a := &theApp
	a.started, a.hover, a.pressed, a.now = time.Now(), -1, -1, searchingView()
	call(ole32, "OleInitialize", 0)
	call(user32, "SetProcessDPIAware")
	screen := call(user32, "GetDC", 0)
	scale := float32(call(gdi32, "GetDeviceCaps", screen, 88)) / 96
	call(user32, "ReleaseDC", 0, screen)
	a.painter = newPainter(max(scale, 1))

	instance, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)
	icon := call(user32, "LoadIconW", instance, uintptr(unsafe.Pointer(utf16("APP"))))
	class := windowClass{style: 0x20000, instance: instance, icon: icon, smallIcon: icon, cursor: call(user32, "LoadCursorW", 0, 32512), name: utf16("ImperialRaidersUpdater"),
		proc: syscall.NewCallback(func(window, id, wParam, lParam uintptr) uintptr {
			if a.handle == 0 { // Windows already asks things while it makes the window
				return call(user32, "DefWindowProcW", window, id, wParam, lParam)
			}
			return a.handleMessage(window, id&0xFFFFFFFF, wParam, lParam)
		})}
	class.size = uint32(unsafe.Sizeof(class))
	call(user32, "RegisterClassExW", uintptr(unsafe.Pointer(&class)))
	size := a.painter.img.Bounds()
	x := (int(call(user32, "GetSystemMetrics", 0)) - size.Dx()) / 2
	y := (int(call(user32, "GetSystemMetrics", 1)) - size.Dy()) / 2
	const popupMenuMinimize, inTaskbar = 0x80000000 | 0x80000 | 0x20000, 0x40000
	a.handle = call(user32, "CreateWindowExW", inTaskbar, uintptr(unsafe.Pointer(class.name)), uintptr(unsafe.Pointer(utf16("Imperial Raiders EPGP"))),
		popupMenuMinimize, uintptr(x), uintptr(y), uintptr(size.Dx()), uintptr(size.Dy()), 0, 0, instance, 0)
	if a.handle == 0 {
		console()
		return
	}
	call(user32, "ShowWindow", a.handle, 5)
	call(user32, "SetForegroundWindow", a.handle)
	call(user32, "SetTimer", a.handle, 1, 30, 0)
	go a.work()
	var m message
	for int32(call(user32, "GetMessageW", uintptr(unsafe.Pointer(&m)), 0, 0, 0)) > 0 {
		call(user32, "TranslateMessage", uintptr(unsafe.Pointer(&m)))
		call(user32, "DispatchMessageW", uintptr(unsafe.Pointer(&m)))
	}
}
