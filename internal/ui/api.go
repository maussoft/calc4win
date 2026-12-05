//go:build windows

// Package ui is the calc4win window: a menu, a display that shows numbers
// of any length and a keypad, all drawn with GDI.
package ui

import (
	"syscall"
	"unicode/utf16"
	"unsafe"

	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"
	"golang.org/x/sys/windows"
)

// Win32 functions that windigo does not wrap, or not in the form needed.
var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	uxtheme  = windows.NewLazySystemDLL("uxtheme.dll")
	dwmapi   = windows.NewLazySystemDLL("dwmapi.dll")
	ntdll    = windows.NewLazySystemDLL("ntdll.dll")

	procAppendMenuW           = user32.NewProc("AppendMenuW")
	procEnableMenuItem        = user32.NewProc("EnableMenuItem")
	procCheckMenuRadioItem    = user32.NewProc("CheckMenuRadioItem")
	procSetMenuInfo           = user32.NewProc("SetMenuInfo")
	procSystemParametersInfoW = user32.NewProc("SystemParametersInfoW")
	procGetSysColor           = user32.NewProc("GetSysColor")
	procLoadImageW            = user32.NewProc("LoadImageW")
	procDrawIconEx            = user32.NewProc("DrawIconEx")
	procDestroyIcon           = user32.NewProc("DestroyIcon")
	procMessageBeep           = user32.NewProc("MessageBeep")
	procGetMenuBarInfo        = user32.NewProc("GetMenuBarInfo")
	procGetMenuItemInfoW      = user32.NewProc("GetMenuItemInfoW")
	procDrawTextW             = user32.NewProc("DrawTextW")
	procFillRect              = user32.NewProc("FillRect")
	procSetCursor             = user32.NewProc("SetCursor")
	procLoadCursorW           = user32.NewProc("LoadCursorW")
	procRedrawWindow          = user32.NewProc("RedrawWindow")

	procOpenClipboard              = user32.NewProc("OpenClipboard")
	procCloseClipboard             = user32.NewProc("CloseClipboard")
	procEmptyClipboard             = user32.NewProc("EmptyClipboard")
	procSetClipboardData           = user32.NewProc("SetClipboardData")
	procGetClipboardData           = user32.NewProc("GetClipboardData")
	procIsClipboardFormatAvailable = user32.NewProc("IsClipboardFormatAvailable")

	procExtTextOutW            = gdi32.NewProc("ExtTextOutW")
	procGetTextExtentPoint32W  = gdi32.NewProc("GetTextExtentPoint32W")
	procCreateFontIndirectW    = gdi32.NewProc("CreateFontIndirectW")
	procGetTextMetricsW        = gdi32.NewProc("GetTextMetricsW")
	procGetGlyphIndicesW       = gdi32.NewProc("GetGlyphIndicesW")
	procSelectObject           = gdi32.NewProc("SelectObject")
	procDeleteObject           = gdi32.NewProc("DeleteObject")
	procCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	procCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	procDeleteDC               = gdi32.NewProc("DeleteDC")
	procBitBlt                 = gdi32.NewProc("BitBlt")
	procSetTextColor           = gdi32.NewProc("SetTextColor")
	procSetBkColor             = gdi32.NewProc("SetBkColor")
	procSetBkMode              = gdi32.NewProc("SetBkMode")
	procCreateSolidBrush       = gdi32.NewProc("CreateSolidBrush")
	procCreatePen              = gdi32.NewProc("CreatePen")
	procPolyline               = gdi32.NewProc("Polyline")

	procGlobalAlloc    = kernel32.NewProc("GlobalAlloc")
	procGlobalLock     = kernel32.NewProc("GlobalLock")
	procGlobalUnlock   = kernel32.NewProc("GlobalUnlock")
	procGlobalFree     = kernel32.NewProc("GlobalFree")
	procGlobalSize     = kernel32.NewProc("GlobalSize")
	procGetLocaleInfoW = kernel32.NewProc("GetLocaleInfoW")

	procShellExecuteW = shell32.NewProc("ShellExecuteW")

	procSetWindowTheme   = uxtheme.NewProc("SetWindowTheme")
	procDwmSetWindowAttr = dwmapi.NewProc("DwmSetWindowAttribute")
	procWineGetVersion   = ntdll.NewProc("wine_get_version")
)

func isWine() bool { return procWineGetVersion.Find() == nil }

// logFont is LOGFONTW.
type logFont struct {
	Height, Width, Escapement, Orientation, Weight int32
	Italic, Underline, StrikeOut, CharSet          byte
	OutPrecision, ClipPrecision, Quality, Pitch    byte
	FaceName                                       [32]uint16
}

func (lf *logFont) setFace(name string) {
	lf.FaceName = [32]uint16{}
	u, _ := syscall.UTF16FromString(name)
	copy(lf.FaceName[:31], u)
}

// textMetric is TEXTMETRICW.
type textMetric struct {
	Height, Ascent, Descent, InternalLeading, ExternalLeading int32
	AveCharWidth, MaxCharWidth, Weight, Overhang              int32
	DigitizedAspectX, DigitizedAspectY                        int32
	FirstChar, LastChar, DefaultChar, BreakChar               uint16
	Italic, Underlined, StruckOut, PitchAndFamily, CharSet    byte
}

type size struct{ cx, cy int32 }

const (
	mfString    = 0x0000
	mfGrayed    = 0x0001
	mfPopup     = 0x0010
	mfSeparator = 0x0800

	srcCopy = 0x00CC0020

	gmemMoveable  = 0x0002
	cfUnicodeText = 13

	wmMouseWheel       = 0x020A
	wmSettingChange    = 0x001A
	spiNonClientMetric = 0x0029
	spiGetHighContrast = 0x0042

	dtCenter      = 0x0001
	dtRight       = 0x0002
	dtVCenter     = 0x0004
	dtSingleLine  = 0x0020
	dtNoPrefix    = 0x0800
	dtHidePrefix  = 0x00100000
	dtEndEllipsis = 0x8000

	idcArrow = 32512
	idcIBeam = 32513
	idcWait  = 32514
	idcHand  = 32649
)

func utf16Ptr(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

// utf16Of returns a string as UTF-16, without the zero at the end.
func utf16Of(s string) []uint16 { return utf16.Encode([]rune(s)) }

func rgb(r, g, b uint32) uint32 { return r | g<<8 | b<<16 }

func sysColor(index co.COLOR) uint32 {
	c, _, _ := procGetSysColor.Call(uintptr(index))
	return uint32(c)
}

// brushes caches one solid brush per colour; there are only a few.
var brushes = map[uint32]uintptr{}

func solidBrush(c uint32) uintptr {
	b, ok := brushes[c]
	if !ok {
		b, _, _ = procCreateSolidBrush.Call(uintptr(c))
		brushes[c] = b
	}
	return b
}

func fillRect(hdc uintptr, rc *win.RECT, color uint32) {
	procFillRect.Call(hdc, uintptr(unsafe.Pointer(rc)), solidBrush(color))
}

func appendMenu(h win.HMENU, flags uintptr, id uintptr, text string) {
	var p *uint16
	if text != "" {
		p = utf16Ptr(text)
	}
	procAppendMenuW.Call(uintptr(h), flags, id, uintptr(unsafe.Pointer(p)))
}

// enableItems enables menu items, or greys them.
func enableItems(m win.HMENU, enable bool, ids ...uint16) {
	flags := uintptr(mfGrayed)
	if enable {
		flags = 0
	}
	for _, id := range ids {
		procEnableMenuItem.Call(uintptr(m), uintptr(id), flags)
	}
}

func keyDown(vk co.VK) bool {
	down, _ := win.GetKeyState(vk)
	return down
}

func beep() { procMessageBeep.Call(0xFFFFFFFF) }

func boolArg(b bool) uintptr {
	if b {
		return 1
	}
	return 0
}

func loadCursor(id uintptr) uintptr {
	h, _, _ := procLoadCursorW.Call(0, id)
	return h
}

// waitCursor shows the hourglass until the returned function is called.
func waitCursor() func() {
	old, _, _ := procSetCursor.Call(loadCursor(idcWait))
	return func() { procSetCursor.Call(old) }
}

// shellOpen opens a file or URL with its default application.
func shellOpen(owner win.HWND, target string) {
	procShellExecuteW.Call(uintptr(owner), uintptr(unsafe.Pointer(utf16Ptr("open"))),
		uintptr(unsafe.Pointer(utf16Ptr(target))), 0, 0, 1) // SW_SHOWNORMAL
}

// nonClientMetrics is NONCLIENTMETRICSW.
type nonClientMetrics struct {
	size                                   uint32
	borderWidth, scrollWidth, scrollHeight int32
	captionWidth, captionHeight            int32
	captionFont                            logFont
	smCaptionWidth, smCaptionHeight        int32
	smCaptionFont                          logFont
	menuWidth, menuHeight                  int32
	menuFont, statusFont, messageFont      logFont
	paddedBorderWidth                      int32
}

// messageFont returns the font of Windows for text in windows: Segoe UI.
func messageFont() logFont {
	var ncm nonClientMetrics
	ncm.size = uint32(unsafe.Sizeof(ncm))
	procSystemParametersInfoW.Call(spiNonClientMetric, uintptr(ncm.size), uintptr(unsafe.Pointer(&ncm)), 0)
	return ncm.messageFont
}

func createFont(lf *logFont) uintptr {
	h, _, _ := procCreateFontIndirectW.Call(uintptr(unsafe.Pointer(lf)))
	return h
}

// uiFont returns the font of Windows in a height in pixels and a weight
// (400 is normal, 600 semibold).
func uiFont(height, weight int32) uintptr {
	lf := messageFont()
	lf.Height, lf.Width, lf.Weight = -height, 0, weight
	lf.Quality = 5 // CLEARTYPE_QUALITY
	return createFont(&lf)
}

// faceFont returns a font by name.
func faceFont(face string, height, weight int32) uintptr {
	lf := logFont{Height: -height, Weight: weight, CharSet: 1, Quality: 5}
	lf.setFace(face)
	return createFont(&lf)
}

func deleteObject(h uintptr) {
	if h != 0 {
		procDeleteObject.Call(h)
	}
}

func selectObject(hdc, obj uintptr) uintptr {
	old, _, _ := procSelectObject.Call(hdc, obj)
	return old
}

func metrics(hdc uintptr) textMetric {
	var tm textMetric
	procGetTextMetricsW.Call(hdc, uintptr(unsafe.Pointer(&tm)))
	return tm
}

// textWidth measures text in the font that is selected.
func textWidth(hdc uintptr, u []uint16) int32 {
	if len(u) == 0 {
		return 0
	}
	var sz size
	procGetTextExtentPoint32W.Call(hdc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)), uintptr(unsafe.Pointer(&sz)))
	return sz.cx
}

// textOut draws text with its top left corner at x, y.
func textOut(hdc uintptr, x, y int32, u []uint16) {
	if len(u) > 0 {
		procExtTextOutW.Call(hdc, uintptr(x), uintptr(y), 0, 0, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)), 0)
	}
}

// drawText draws one line of text in a rectangle.
func drawText(hdc uintptr, s string, rc win.RECT, flags uintptr) {
	u := utf16Of(s)
	if len(u) > 0 {
		procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)), uintptr(unsafe.Pointer(&rc)), flags|dtSingleLine|dtNoPrefix)
	}
}

func setTextColor(hdc uintptr, color uint32) { procSetTextColor.Call(hdc, uintptr(color)) }

// hasGlyph reports whether the font that is selected can draw a character.
func hasGlyph(hdc uintptr, ch uint16) bool {
	var index uint16
	r, _, _ := procGetGlyphIndicesW.Call(hdc, uintptr(unsafe.Pointer(&ch)), 1, uintptr(unsafe.Pointer(&index)), 1) // GGI_MARK_NONEXISTING_GLYPHS
	return r == 1 && index != 0xFFFF
}

// polyline draws lines from point to point with a pen of a colour.
func polyline(hdc uintptr, color uint32, width int32, pts ...win.POINT) {
	pen, _, _ := procCreatePen.Call(0, uintptr(width), uintptr(color)) // PS_SOLID
	old := selectObject(hdc, pen)
	procPolyline.Call(hdc, uintptr(unsafe.Pointer(&pts[0])), uintptr(len(pts)))
	selectObject(hdc, old)
	deleteObject(pen)
}

func inRect(rc win.RECT, pt win.POINT) bool {
	return pt.X >= rc.Left && pt.X < rc.Right && pt.Y >= rc.Top && pt.Y < rc.Bottom
}

// canvas is a bitmap to paint on, which goes to the window in one piece, so
// that nothing flickers.
type canvas struct {
	dc, bmp, old uintptr
	w, h         int32
}

// begin returns a device context to paint a window of w by h pixels on.
func (c *canvas) begin(hdc uintptr, w, h int32) uintptr {
	if c.dc == 0 {
		c.dc, _, _ = procCreateCompatibleDC.Call(0)
		procSetBkMode.Call(c.dc, 1) // TRANSPARENT
	}
	if c.bmp == 0 || c.w < w || c.h < h {
		if c.bmp != 0 {
			selectObject(c.dc, c.old)
			deleteObject(c.bmp)
		}
		c.w, c.h = max(c.w, w), max(c.h, h)
		c.bmp, _, _ = procCreateCompatibleBitmap.Call(hdc, uintptr(c.w), uintptr(c.h))
		c.old = selectObject(c.dc, c.bmp)
	}
	return c.dc
}

// end copies what was painted to the window.
func (c *canvas) end(hdc uintptr, w, h int32) {
	procBitBlt.Call(hdc, 0, 0, uintptr(w), uintptr(h), c.dc, 0, 0, srcCopy)
}

func (c *canvas) free() {
	if c.bmp != 0 {
		selectObject(c.dc, c.old)
		deleteObject(c.bmp)
	}
	if c.dc != 0 {
		procDeleteDC.Call(c.dc)
	}
	*c = canvas{}
}

// ---- the clipboard ----

func setClipboardText(owner win.HWND, s string) bool {
	u := append(utf16Of(s), 0)
	h, _, _ := procGlobalAlloc.Call(gmemMoveable, uintptr(len(u)*2))
	if h == 0 {
		return false
	}
	p, _, _ := procGlobalLock.Call(h)
	if p == 0 {
		procGlobalFree.Call(h)
		return false
	}
	copy(unsafe.Slice(*(**uint16)(unsafe.Pointer(&p)), len(u)), u)
	procGlobalUnlock.Call(h)
	if r, _, _ := procOpenClipboard.Call(uintptr(owner)); r == 0 {
		procGlobalFree.Call(h)
		return false
	}
	defer procCloseClipboard.Call()
	procEmptyClipboard.Call()
	if r, _, _ := procSetClipboardData.Call(cfUnicodeText, h); r == 0 {
		procGlobalFree.Call(h)
		return false
	}
	return true
}

// canPaste reports whether the clipboard holds text.
func canPaste() bool {
	r, _, _ := procIsClipboardFormatAvailable.Call(cfUnicodeText)
	return r != 0
}

func clipboardText(owner win.HWND) (string, bool) {
	if r, _, _ := procOpenClipboard.Call(uintptr(owner)); r == 0 {
		return "", false
	}
	defer procCloseClipboard.Call()
	h, _, _ := procGetClipboardData.Call(cfUnicodeText)
	if h == 0 {
		return "", false
	}
	p, _, _ := procGlobalLock.Call(h)
	if p == 0 {
		return "", false
	}
	defer procGlobalUnlock.Call(h)
	n, _, _ := procGlobalSize.Call(h)
	u := unsafe.Slice(*(**uint16)(unsafe.Pointer(&p)), n/2)
	for i, c := range u {
		if c == 0 {
			u = u[:i]
			break
		}
	}
	return syscall.UTF16ToString(u), true
}

// localeInfo returns a setting of the user's region, like the decimal
// point.
func localeInfo(lctype uintptr, fallback string) string {
	var buf [16]uint16
	n, _, _ := procGetLocaleInfoW.Call(0x0400, lctype, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf))) // LOCALE_USER_DEFAULT
	if n < 2 {
		return fallback
	}
	return syscall.UTF16ToString(buf[:n])
}

// dpi scales a number of pixels at 96 dpi to the screen.
func dpi(px int) int32 { return int32(ui.DpiX(px)) }
