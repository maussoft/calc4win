//go:build windows

package ui

// The keypad: flat keys in a grid, drawn here, as the Calculator of Windows
// 10 has them. Above the keys is the row of the memory and, in the
// programmer mode, the number in the four bases. The window says which keys
// there are (App.padKeys); this control places, draws and presses them.

import (
	"strings"

	"github.com/mevdschee/calc4win/internal/calc"
	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"
)

type keyStyle int

const (
	styleKey    keyStyle = iota // a function or an operator
	styleDigit                  // a digit
	styleEquals                 // the = key
	styleMemory                 // text only, in the row above the keys
	styleBase                   // a row with the number in a base
)

// action is a key of the window itself, not of the calculator.
type action int

const (
	actNone   action = iota
	actSecond        // the other functions of the keys
	actHyp           // hyperbolic functions
	actAngle         // degrees, radians, gradians
	actBits          // the size of a number in bits
)

// keyDef is a key. In a label ^{..} is written raised and _{..} lowered;
// backspace is the name of a drawing.
type keyDef struct {
	label string
	cmd   calc.Cmd
	act   action
	style keyStyle
	big   bool   // an operator sign, which is drawn larger
	on    bool   // a toggle that is on, the base in use
	off   bool   // does nothing now
	value string // of a base: the number
	rc    win.RECT
}

const (
	backspace  = "⌫"
	timerFlash = 1
)

// Keypad is the lower part of the calculator.
type Keypad struct {
	ctl *ui.Control
	app *App
	cv  canvas
	cw  int32
	ch  int32

	keys     []keyDef
	hot      int // the key under the mouse, or -1
	down     int // the key that the mouse holds down, or -1
	flash    int // the key that the keyboard pressed, for a moment, or -1
	tracking bool

	cellH     int32 // what the fonts were made for
	keyFont   uintptr
	supFont   uintptr
	digitFont uintptr
	opFont    uintptr
	symFont   uintptr
	memFont   uintptr
	baseFont  uintptr
	baseBold  uintptr
	symbol    bool // symFont has the backspace sign
	symKnown  bool // symbol was looked up for the fonts there are
}

// NewKeypad creates the keypad as a child of parent.
func NewKeypad(parent ui.Parent, app *App) *Keypad {
	k := &Keypad{app: app, hot: -1, down: -1, flash: -1}
	k.ctl = ui.NewControl(parent, ui.OptsControl().
		ClassCursor(win.HCURSOR(loadCursor(idcArrow))).
		ClassBrush(win.HBRUSH(0)).
		Style(co.WS_CHILD|co.WS_VISIBLE|co.WS_TABSTOP).
		ExStyle(co.WS_EX_LEFT))
	k.events()
	return k
}

// Hwnd returns the window of the keypad.
func (k *Keypad) Hwnd() win.HWND { return k.ctl.Hwnd() }

// The heights of the rows above the keys.
func baseRowHeight() int32 { return dpi(26) }
func memRowHeight() int32  { return dpi(32) }

// Rebuild asks the window for the keys and places them.
func (k *Keypad) Rebuild() {
	if k.Hwnd() == 0 || k.cw <= 0 {
		return
	}
	bases, memory, grid := k.app.padKeys()
	k.keys = k.keys[:0]
	y := int32(0)
	for _, b := range bases {
		b.rc = win.RECT{Left: 0, Top: y, Right: k.cw, Bottom: y + baseRowHeight()}
		y = b.rc.Bottom
		k.keys = append(k.keys, b)
	}
	if len(bases) > 0 {
		y += dpi(4)
	}
	gap := dpi(2)
	for i, m := range memory {
		n := int32(len(memory))
		m.rc = win.RECT{Left: gap + (k.cw-2*gap)*int32(i)/n, Top: y, Right: gap + (k.cw-2*gap)*int32(i+1)/n, Bottom: y + memRowHeight()}
		k.keys = append(k.keys, m)
	}
	y += memRowHeight()
	rows := int32(len(grid))
	cellH := int32(0)
	for r, row := range grid {
		cols := int32(len(row))
		for c, key := range row {
			// The space is divided so that the gaps are equal and the keys
			// fill the window to the pixel.
			key.rc = win.RECT{
				Left:   gap + (k.cw-gap)*int32(c)/cols,
				Right:  (k.cw - gap) * int32(c+1) / cols,
				Top:    y + (k.ch-y)*int32(r)/rows,
				Bottom: y + (k.ch-y)*int32(r+1)/rows - gap,
			}
			key.rc.Right = max(key.rc.Right, key.rc.Left)
			key.rc.Bottom = max(key.rc.Bottom, key.rc.Top)
			cellH = key.rc.Bottom - key.rc.Top
			k.keys = append(k.keys, key)
		}
	}
	if k.hot >= len(k.keys) {
		k.hot = -1
	}
	if k.down >= len(k.keys) {
		k.down = -1
	}
	k.flash = -1
	k.createFonts(cellH)
	k.Hwnd().InvalidateRect(nil, false)
}

func clamp(v, lo, hi int32) int32 { return max(lo, min(v, hi)) }

func (k *Keypad) createFonts(cellH int32) {
	if cellH == k.cellH && k.keyFont != 0 {
		return
	}
	k.freeFonts()
	k.cellH = cellH
	keyH := clamp(cellH*32/100, dpi(13), dpi(19))
	k.keyFont = uiFont(keyH, 400)
	k.supFont = uiFont(keyH*72/100, 400)
	k.digitFont = uiFont(clamp(cellH*40/100, dpi(15), dpi(24)), 600)
	k.opFont = uiFont(clamp(cellH*50/100, dpi(18), dpi(30)), 300)
	k.symFont = faceFont("Segoe UI Symbol", keyH*115/100, 400)
	k.memFont = uiFont(dpi(13), 600)
	k.baseFont = uiFont(dpi(14), 400)
	k.baseBold = uiFont(dpi(14), 600)
	k.symKnown = false
}

func (k *Keypad) freeFonts() {
	for _, f := range []*uintptr{&k.keyFont, &k.supFont, &k.digitFont, &k.opFont, &k.symFont, &k.memFont, &k.baseFont, &k.baseBold} {
		deleteObject(*f)
		*f = 0
	}
}

// Flash shows a key as pressed for a moment, when the keyboard pressed it.
func (k *Keypad) Flash(cmd calc.Cmd) {
	for i, key := range k.keys {
		if key.cmd == cmd && key.style != styleBase && !key.off {
			k.flash = i
			k.Hwnd().InvalidateRect(&k.keys[i].rc, false)
			k.Hwnd().SetTimer(timerFlash, 110)
			return
		}
	}
}

func (k *Keypad) hit(pt win.POINT) int {
	for i := range k.keys {
		if inRect(k.keys[i].rc, pt) {
			return i
		}
	}
	return -1
}

func (k *Keypad) invalidate(i int) {
	if i >= 0 && i < len(k.keys) {
		k.Hwnd().InvalidateRect(&k.keys[i].rc, false)
	}
}

func (k *Keypad) setHot(i int) {
	if i != k.hot {
		k.invalidate(k.hot)
		k.hot = i
		k.invalidate(i)
	}
}

func (k *Keypad) events() {
	on := k.ctl.On()
	on.WmCreate(func(_ ui.WmCreate) int {
		rc, _ := k.Hwnd().GetClientRect()
		k.cw, k.ch = rc.Right, rc.Bottom
		return 0
	})
	on.WmDestroy(func() {
		k.cv.free()
		k.freeFonts()
	})
	on.WmSize(func(p ui.WmSize) {
		sz := p.ClientAreaSize()
		if sz.Cx != k.cw || sz.Cy != k.ch {
			k.cw, k.ch = sz.Cx, sz.Cy
			k.Rebuild()
		}
	})
	on.WmEraseBkgnd(func(_ ui.WmEraseBkgnd) int { return 1 })
	on.WmPaint(k.paint)
	on.WmGetDlgCode(func(_ ui.WmGetDlgCode) co.DLGC {
		return co.DLGC_WANTALLKEYS | co.DLGC_WANTCHARS | co.DLGC_WANTARROWS | co.DLGC_WANTTAB
	})
	on.WmKeyDown(func(p ui.WmKey) { k.app.onKeyDown(p.VirtualKeyCode()) })
	on.WmChar(func(p ui.WmChar) { k.app.onChar(p.CharCode()) })
	on.Wm(wmMouseWheel, func(p ui.Wm) uintptr {
		k.app.onWheel(int(int16(p.WParam >> 16)))
		return 0
	})
	on.WmMouseMove(func(p ui.WmMouse) {
		if !k.tracking {
			tme := win.TRACKMOUSEEVENT{DwFlags: co.TME_LEAVE, HwndTrack: k.Hwnd()}
			tme.SetCbSize()
			k.tracking = win.TrackMouseEvent(&tme) == nil
		}
		k.setHot(k.hit(p.Pos()))
	})
	on.WmMouseLeave(func() {
		k.tracking = false
		k.setHot(-1)
	})
	on.WmLButtonDown(func(p ui.WmMouse) {
		k.Hwnd().SetFocus()
		i := k.hit(p.Pos())
		k.setHot(i)
		if i >= 0 && !k.keys[i].off {
			k.down = i
			k.Hwnd().SetCapture()
			k.invalidate(i)
		}
	})
	on.WmLButtonUp(func(p ui.WmMouse) {
		i := k.down
		if i < 0 {
			return
		}
		win.ReleaseCapture() // clears down
		k.setHot(k.hit(p.Pos()))
		if k.hot == i && i < len(k.keys) {
			k.app.keyPressed(k.keys[i])
		}
	})
	on.WmCaptureChanged(func(_ ui.WmCaptureChanged) {
		k.invalidate(k.down)
		k.down = -1
	})
	on.WmTimer(timerFlash, func() {
		k.Hwnd().KillTimer(timerFlash)
		k.invalidate(k.flash)
		k.flash = -1
	})
	on.WmContextMenu(func(p ui.WmContextMenu) {
		pt := p.CursorPos()
		if pt.X == -1 && pt.Y == -1 {
			pt = win.POINT{X: dpi(14), Y: dpi(14)}
			k.app.disp.Hwnd().ClientToScreenPt(&pt)
		}
		k.app.contextMenu(pt)
	})
}

// ---- painting ----

// keyColors returns the background and the text colour of a key in the
// state it is in.
func (k *Keypad) keyColors(i int) (bg, fg uint32) {
	key := &k.keys[i]
	pressed := i == k.flash || (i == k.down && i == k.hot)
	hot := i == k.hot && k.down < 0
	switch {
	case key.off:
		bg, fg = colors.key, colors.textOff
		if key.style == styleMemory || key.style == styleBase {
			bg = colors.window
		}
	case key.style == styleEquals || (key.on && key.style != styleBase):
		bg, fg = colors.accent, colors.accentText
		if pressed {
			bg = colors.accentDown
		} else if hot {
			bg = colors.accentHot
		}
	default:
		bg, fg = colors.key, colors.text
		switch key.style {
		case styleDigit:
			bg = colors.keyDigit
		case styleMemory:
			bg = colors.window
		case styleBase:
			bg = colors.window
			if !key.on {
				fg = colors.textDim
			}
		}
		if pressed {
			bg, fg = colors.keyDown, colors.hotText
		} else if hot {
			bg, fg = colors.keyHot, colors.hotText
		}
	}
	return bg, fg
}

func (k *Keypad) paint() {
	var ps win.PAINTSTRUCT
	hdcW, err := k.Hwnd().BeginPaint(&ps)
	if err != nil {
		return
	}
	defer k.Hwnd().EndPaint(&ps)
	if k.cw <= 0 || k.ch <= 0 {
		return
	}
	hdc := k.cv.begin(uintptr(hdcW), k.cw, k.ch)
	if !k.symKnown {
		selectObject(hdc, k.symFont)
		k.symbol, k.symKnown = hasGlyph(hdc, 0x232B), true
	}
	full := win.RECT{Right: k.cw, Bottom: k.ch}
	fillRect(hdc, &full, colors.window)
	for i := range k.keys {
		key := &k.keys[i]
		if key.rc.Bottom <= ps.RcPaint.Top || key.rc.Top >= ps.RcPaint.Bottom {
			continue
		}
		bg, fg := k.keyColors(i)
		fillRect(hdc, &key.rc, bg)
		if colors.frame && key.style != styleMemory && key.style != styleBase {
			rc := key.rc
			polyline(hdc, colors.text, 1, win.POINT{X: rc.Left, Y: rc.Top}, win.POINT{X: rc.Right - 1, Y: rc.Top},
				win.POINT{X: rc.Right - 1, Y: rc.Bottom - 1}, win.POINT{X: rc.Left, Y: rc.Bottom - 1}, win.POINT{X: rc.Left, Y: rc.Top})
		}
		setTextColor(hdc, fg)
		switch {
		case key.style == styleBase:
			k.paintBase(hdc, key, fg)
		case key.label == backspace:
			k.paintBackspace(hdc, key.rc, fg)
		default:
			font := k.keyFont
			switch {
			case key.style == styleMemory:
				font = k.memFont
			case key.style == styleDigit:
				font = k.digitFont
			case key.big:
				font = k.opFont
			}
			k.paintLabel(hdc, key.label, key.rc, font)
		}
	}
	k.cv.end(uintptr(hdcW), k.cw, k.ch)
}

// paintBase draws a row with the number in a base: a mark for the base in
// use, the name of the base and the start of the number.
func (k *Keypad) paintBase(hdc uintptr, key *keyDef, fg uint32) {
	rc := key.rc
	if key.on {
		mark := win.RECT{Left: rc.Left, Top: rc.Top + dpi(5), Right: rc.Left + dpi(3), Bottom: rc.Bottom - dpi(5)}
		fillRect(hdc, &mark, colors.accent)
		selectObject(hdc, k.baseBold)
	} else {
		selectObject(hdc, k.baseFont)
	}
	rc.Left += dpi(14)
	drawText(hdc, key.label, rc, dtVCenter)
	rc.Left += dpi(44)
	rc.Right -= dpi(14)
	selectObject(hdc, k.baseFont)
	drawText(hdc, key.value, rc, dtVCenter|dtEndEllipsis)
}

// labelPart is a piece of a label: normal, raised (1) or lowered (-1).
type labelPart struct {
	text  []uint16
	level int
}

func parseLabel(label string) []labelPart {
	var parts []labelPart
	for label != "" {
		level := 0
		if strings.HasPrefix(label, "^{") {
			level = 1
		} else if strings.HasPrefix(label, "_{") {
			level = -1
		}
		var text string
		if level != 0 {
			end := strings.IndexByte(label, '}')
			if end < 0 {
				end = len(label)
			}
			text, label = label[2:end], label[min(end+1, len(label)):]
		} else {
			end := len(label)
			if i := strings.Index(label, "^{"); i > 0 {
				end = i
			}
			if i := strings.Index(label, "_{"); i > 0 && i < end {
				end = i
			}
			text, label = label[:end], label[end:]
		}
		parts = append(parts, labelPart{utf16Of(text), level})
	}
	return parts
}

// paintLabel draws a label in the middle of a key.
func (k *Keypad) paintLabel(hdc uintptr, label string, rc win.RECT, font uintptr) {
	parts := parseLabel(label)
	selectObject(hdc, k.supFont)
	sup := metrics(hdc)
	selectObject(hdc, font)
	tm := metrics(hdc)
	widths := make([]int32, len(parts))
	total := int32(0)
	for i, p := range parts {
		if p.level != 0 {
			selectObject(hdc, k.supFont)
		} else {
			selectObject(hdc, font)
		}
		widths[i] = textWidth(hdc, p.text)
		total += widths[i]
	}
	x := rc.Left + (rc.Right-rc.Left-total)/2
	top := rc.Top + (rc.Bottom-rc.Top-tm.Height)/2
	base := top + tm.Ascent
	for i, p := range parts {
		switch p.level {
		case 1:
			selectObject(hdc, k.supFont)
			textOut(hdc, x, base-tm.Ascent*45/100-sup.Ascent, p.text)
		case -1:
			selectObject(hdc, k.supFont)
			textOut(hdc, x, base+tm.Descent*40/100-sup.Ascent*70/100, p.text)
		default:
			selectObject(hdc, font)
			textOut(hdc, x, top, p.text)
		}
		x += widths[i]
	}
}

// paintBackspace draws the sign of the backspace key: the character where
// Windows has a font with it, lines otherwise.
func (k *Keypad) paintBackspace(hdc uintptr, rc win.RECT, color uint32) {
	if k.symbol {
		selectObject(hdc, k.symFont)
		drawText(hdc, backspace, rc, dtCenter|dtVCenter)
		return
	}
	// A box with a point to the left and a cross in it.
	h := clamp(k.cellH*26/100, dpi(10), dpi(16)) / 2 * 2
	w := h * 3 / 2
	cx, cy := (rc.Left+rc.Right)/2, (rc.Top+rc.Bottom)/2
	left, right, top, bottom := cx-w/2, cx+w/2, cy-h/2, cy+h/2
	pen := max(1, dpi(1))
	polyline(hdc, color, pen,
		win.POINT{X: left, Y: cy}, win.POINT{X: left + h/2, Y: top}, win.POINT{X: right, Y: top},
		win.POINT{X: right, Y: bottom}, win.POINT{X: left + h/2, Y: bottom}, win.POINT{X: left, Y: cy})
	d := h / 5
	mx := left + h/2 + (right-left-h/2)/2
	polyline(hdc, color, pen, win.POINT{X: mx - d, Y: cy - d}, win.POINT{X: mx + d + 1, Y: cy + d + 1})
	polyline(hdc, color, pen, win.POINT{X: mx - d, Y: cy + d}, win.POINT{X: mx + d + 1, Y: cy - d - 1})
}
