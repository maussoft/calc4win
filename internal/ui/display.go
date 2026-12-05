//go:build windows

package ui

// The display: the expression and under it the number. A calculator
// shows a number of some thirty digits. This one has no such limit, so:
//
//   - A number that fits is drawn large, on one line.
//   - A longer one is drawn smaller, down to a size that still reads well.
//   - A longer one still is laid out over lines in a fixed pitch font, the
//     end of the number at the bottom right. The lines hold a whole number
//     of digit groups, so the groups are under each other. More lines than
//     fit are scrolled with the mouse wheel or the arrow keys.
//
// Nothing is measured or drawn per digit of the whole number: the lines
// follow from its length, and only the lines in view are drawn. A number of
// a million digits works like one of ten.
//
// With formula input the display has a formula in the place of the number,
// with a cursor and a selection. The app keeps those; the display draws them
// and tells where the mouse is.

import (
	"sort"

	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"
)

const (
	// maxOneLine is the longest number that is tried on one line.
	maxOneLine = 2048
	timerCaret = 1
	caretBlink = 530 // milliseconds
)

// Display is the top part of the calculator.
type Display struct {
	ctl *ui.Control
	app *App
	cv  canvas
	mdc uintptr // to measure text with
	cw  int32
	ch  int32

	number  []uint16 // as shown, with its separators
	isError bool
	expr    []uint16
	info    []uint16 // left of the expression: the memory, the number of digits

	// With formula input. caret, selStart and selEnd are places in number.
	formula          bool
	outcome          bool  // the formula is only a number that was worked out
	pos              []int // where the characters of the formula are in number
	caret            int
	selStart, selEnd int
	caretOn          bool // the part of the blinking where it is seen
	selecting        bool // with the mouse

	font      uintptr // of a number on one line
	smallFont uintptr // of the expression
	monoFont  uintptr // of a number over lines
	cellW     int32
	lineH     int32

	sep     uint16 // the separator between the digit groups, or 0
	group   int    // characters from one separator to the next
	wrapped bool
	step    int // characters of the number per line
	lines   int
	visible int
	top     int // the first line in view
}

// NewDisplay creates the display as a child of parent.
func NewDisplay(parent ui.Parent, app *App) *Display {
	d := &Display{app: app}
	d.ctl = ui.NewControl(parent, ui.OptsControl().
		ClassCursor(win.HCURSOR(loadCursor(idcArrow))).
		ClassBrush(win.HBRUSH(0)).
		Style(co.WS_CHILD|co.WS_VISIBLE).
		ExStyle(co.WS_EX_LEFT))
	d.events()
	return d
}

// Hwnd returns the window of the display.
func (d *Display) Hwnd() win.HWND { return d.ctl.Hwnd() }

// plainSpaces replaces the spaces that some regions group digits with by
// the common one, which every font has.
func plainSpaces(u []uint16) []uint16 {
	for i, c := range u {
		if c == 0x00A0 || c == 0x202F || c == 0x2009 {
			u[i] = ' '
		}
	}
	return u
}

// Set shows a number, or an error, with the expression above it. sep is
// the separator of the digit groups and group the number of characters from
// one separator to the next; "" and 0 without grouping. toEnd brings the
// end of a long number in view, where it is typed; otherwise its start is.
func (d *Display) Set(number string, isError bool, expr, info, sep string, group int, toEnd bool) {
	d.formula = false
	d.number, d.isError = plainSpaces(utf16Of(number)), isError
	d.expr, d.info = plainSpaces(utf16Of(expr)), utf16Of(info)
	d.sep, d.group = 0, group
	if u := plainSpaces(utf16Of(sep)); len(u) == 1 {
		d.sep = u[0]
	}
	d.layout()
	d.top = 0
	if toEnd {
		d.top = max(0, d.lines-d.visible)
	}
	if d.Hwnd() != 0 {
		d.Hwnd().InvalidateRect(nil, false)
	}
}

// SetFormula shows a formula. pos is as formulaText gives it and caret,
// selStart and selEnd are characters of the formula. err is what is wrong
// with it. outcome is for a number that was worked out; sep and group are of
// that number. follow brings the cursor in view.
func (d *Display) SetFormula(text []rune, pos []int, caret, selStart, selEnd int, outcome bool, err, expr, info, sep string, group int, follow bool) {
	d.formula, d.outcome, d.isError = true, outcome, err != ""
	d.number, d.pos = plainSpaces(utf16Of(string(text))), pos
	d.caret, d.selStart, d.selEnd = pos[caret], pos[selStart], pos[selEnd]
	if d.isError {
		expr = err
	}
	d.expr, d.info = plainSpaces(utf16Of(expr)), utf16Of(info)
	d.sep, d.group = 0, 0
	if u := plainSpaces(utf16Of(sep)); outcome && len(u) == 1 {
		d.sep, d.group = u[0], group
	}
	d.layout()
	if !follow {
		d.top = 0
	} else if line := d.lineOf(d.caret); line < d.top {
		d.top = line
	} else if line >= d.top+d.visible {
		d.top = line - d.visible + 1
	}
	d.top = max(0, min(d.top, d.lines-d.visible))
	d.caretOn = true
	if d.Hwnd() != 0 {
		d.Hwnd().SetTimer(timerCaret, caretBlink)
		d.Hwnd().InvalidateRect(nil, false)
	}
}

// Scrolls reports whether there are more lines than are in view.
func (d *Display) Scrolls() bool { return d.lines > d.visible }

// span returns the characters of a line. Line 0 is the top one, which may
// be shorter.
func (d *Display) span(line int) (start, end int) {
	if !d.wrapped {
		return 0, len(d.number)
	}
	end = len(d.number) - (d.lines-line-1)*d.step
	start = max(0, end-d.step)
	if line > 0 && start < end && d.sep != 0 && d.number[start] == d.sep {
		start++ // the line break replaces the separator
	}
	return start, end
}

// lineOf returns the line that a character is on.
func (d *Display) lineOf(at int) int {
	if !d.wrapped {
		return 0
	}
	return max(0, d.lines-1-max(0, len(d.number)-at-1)/d.step)
}

// charAt returns the character of the formula that is nearest to a point.
func (d *Display) charAt(pt win.POINT) int {
	if len(d.pos) == 0 {
		return 0
	}
	pad, _, _, numBottom := d.geometry()
	line, font := 0, d.font
	if d.wrapped {
		count := min(d.visible, d.lines)
		row := int((pt.Y - numBottom + int32(count)*d.lineH) / d.lineH)
		line, font = d.top+max(0, min(row, count-1)), d.monoFont
	}
	if font == 0 {
		return 0
	}
	selectObject(d.mdc, font)
	start, end := d.span(line)
	seg := d.number[start:end]
	x := pt.X - (d.cw - pad - textWidth(d.mdc, seg))
	// The first character with its middle right of the point.
	n := sort.Search(len(seg), func(i int) bool {
		return textWidth(d.mdc, seg[:i])+textWidth(d.mdc, seg[:i+1]) > 2*x
	})
	return min(sort.SearchInts(d.pos, start+n), len(d.pos)-1)
}

// Scroll moves a long number by a number of lines; pages is in screens.
func (d *Display) Scroll(lines, pages int) {
	top := max(0, min(d.top+lines+pages*max(1, d.visible-1), d.lines-d.visible))
	if top != d.top {
		d.top = top
		d.Hwnd().InvalidateRect(nil, false)
	}
}

// The parts of the display, from the top: the expression, the number.
func (d *Display) geometry() (pad, exprTop, numTop, numBottom int32) {
	pad, exprTop = dpi(14), dpi(8)
	numTop = exprTop + dpi(22)
	numBottom = d.ch - dpi(8)
	return
}

// layout chooses the font of the number, or the lines when it is too long
// for one.
func (d *Display) layout() {
	if d.mdc == 0 || d.cw <= 0 {
		return
	}
	pad, _, numTop, numBottom := d.geometry()
	availW, availH := d.cw-2*pad, numBottom-numTop
	deleteObject(d.font)
	d.font, d.wrapped, d.lines, d.visible = 0, false, 1, 1
	maxH, minH, weight := min(availH, dpi(46)), dpi(18), int32(600)
	if d.formula {
		if !d.outcome {
			weight = 400
		}
	} else if d.isError {
		maxH, weight = min(availH, dpi(26)), 400
	}
	if len(d.number) <= maxOneLine && availW > 0 {
		for h, try := maxH, 0; h >= minH && try < 8; try++ {
			f := uiFont(h, weight)
			selectObject(d.mdc, f)
			w := textWidth(d.mdc, d.number)
			if w <= availW {
				d.font = f
				return
			}
			deleteObject(f)
			h = min(h-1, h*availW/w)
		}
	}
	// Lines of a whole number of digit groups, counted from the end.
	d.wrapped = true
	cols := max(1, int(availW/d.cellW))
	d.step = cols
	if d.group > 0 && (cols+1)/d.group > 0 {
		d.step = (cols + 1) / d.group * d.group
	}
	d.lines = (len(d.number) + d.step - 1) / d.step
	d.visible = max(1, int(availH/d.lineH))
}

func (d *Display) createFonts() {
	deleteObject(d.smallFont)
	deleteObject(d.monoFont)
	d.smallFont = uiFont(dpi(15), 400)
	d.monoFont = faceFont("Consolas", dpi(17), 400)
	selectObject(d.mdc, d.monoFont)
	tm := metrics(d.mdc)
	if tm.PitchAndFamily&0x01 != 0 { // not a fixed pitch font: Consolas is missing
		deleteObject(d.monoFont)
		lf := logFont{Height: -dpi(17), Weight: 400, CharSet: 1, Quality: 5, Pitch: 0x31} // FIXED_PITCH | FF_MODERN
		lf.setFace("Courier New")
		d.monoFont = createFont(&lf)
		selectObject(d.mdc, d.monoFont)
		tm = metrics(d.mdc)
	}
	d.cellW, d.lineH = max(1, tm.AveCharWidth), max(1, tm.Height+dpi(1))
}

func (d *Display) events() {
	on := d.ctl.On()
	on.WmCreate(func(_ ui.WmCreate) int {
		d.mdc, _, _ = procCreateCompatibleDC.Call(0)
		rc, _ := d.Hwnd().GetClientRect()
		d.cw, d.ch = rc.Right, rc.Bottom
		d.createFonts()
		return 0
	})
	on.WmDestroy(func() {
		d.cv.free()
		deleteObject(d.font)
		deleteObject(d.smallFont)
		deleteObject(d.monoFont)
		procDeleteDC.Call(d.mdc)
	})
	on.WmSize(func(p ui.WmSize) {
		sz := p.ClientAreaSize()
		if sz.Cx == d.cw && sz.Cy == d.ch {
			return
		}
		d.cw, d.ch = sz.Cx, sz.Cy
		// The same part of the number stays in view.
		fromEnd := d.lines - d.visible - d.top
		d.layout()
		d.top = max(0, d.lines-d.visible-max(0, fromEnd))
		d.Hwnd().InvalidateRect(nil, false)
	})
	on.WmEraseBkgnd(func(_ ui.WmEraseBkgnd) int { return 1 })
	on.WmPaint(d.paint)
	on.WmGetDlgCode(func(_ ui.WmGetDlgCode) co.DLGC {
		return co.DLGC_WANTALLKEYS | co.DLGC_WANTCHARS | co.DLGC_WANTARROWS | co.DLGC_WANTTAB
	})
	on.Wm(wmMouseWheel, func(p ui.Wm) uintptr {
		d.app.onWheel(int(int16(p.WParam >> 16)))
		return 0
	})
	on.WmLButtonDown(func(p ui.WmMouse) {
		d.app.focus()
		if d.formula {
			d.selecting = true
			d.Hwnd().SetCapture()
			d.app.clickFormula(d.charAt(p.Pos()), keyDown(co.VK_SHIFT))
		}
	})
	on.WmMouseMove(func(p ui.WmMouse) {
		if d.selecting && d.formula {
			d.app.clickFormula(d.charAt(p.Pos()), true)
		}
	})
	on.WmLButtonUp(func(_ ui.WmMouse) {
		if d.selecting {
			win.ReleaseCapture()
		}
	})
	on.WmCaptureChanged(func(_ ui.WmCaptureChanged) { d.selecting = false })
	on.Wm(co.WM_SETCURSOR, func(p ui.Wm) uintptr {
		if !d.formula {
			return d.Hwnd().DefWindowProc(p.Msg, p.WParam, p.LParam)
		}
		procSetCursor.Call(loadCursor(idcIBeam))
		return 1
	})
	on.WmTimer(timerCaret, func() {
		if !d.formula {
			d.Hwnd().KillTimer(timerCaret)
			return
		}
		d.caretOn = !d.caretOn
		d.Hwnd().InvalidateRect(nil, false)
	})
	on.WmSetFocus(func(_ ui.WmSetFocus) { d.app.focus() })
	on.WmContextMenu(func(p ui.WmContextMenu) {
		pt := p.CursorPos()
		if pt.X == -1 && pt.Y == -1 { // from the keyboard
			pt = win.POINT{X: dpi(14), Y: dpi(14)}
			d.Hwnd().ClientToScreenPt(&pt)
		}
		d.app.contextMenu(pt)
	})
}

// fitTail returns the end of a text that fits in a width, with … in front
// of it when it is not all of it.
func fitTail(hdc uintptr, u []uint16, width int32) []uint16 {
	if textWidth(hdc, u) <= width {
		return u
	}
	lo, hi := 0, len(u) // the number of characters that are kept
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if textWidth(hdc, append([]uint16{0x2026}, u[len(u)-mid:]...)) <= width {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return append([]uint16{0x2026}, u[len(u)-lo:]...)
}

func (d *Display) paint() {
	var ps win.PAINTSTRUCT
	hdcW, err := d.Hwnd().BeginPaint(&ps)
	if err != nil {
		return
	}
	defer d.Hwnd().EndPaint(&ps)
	if d.cw <= 0 || d.ch <= 0 {
		return
	}
	hdc := d.cv.begin(uintptr(hdcW), d.cw, d.ch)
	full := win.RECT{Right: d.cw, Bottom: d.ch}
	fillRect(hdc, &full, colors.window)
	pad, exprTop, _, numBottom := d.geometry()

	// The expression, and left of it what there is to tell.
	selectObject(hdc, d.smallFont)
	setTextColor(hdc, colors.textDim)
	if d.formula && d.isError {
		setTextColor(hdc, colors.text)
	}
	infoW := int32(0)
	if len(d.info) > 0 {
		textOut(hdc, pad, exprTop, d.info)
		infoW = textWidth(hdc, d.info) + dpi(12)
	}
	if expr := fitTail(hdc, d.expr, d.cw-2*pad-infoW); len(expr) > 0 {
		textOut(hdc, d.cw-pad-textWidth(hdc, expr), exprTop, expr)
	}

	if !d.wrapped {
		if d.font != 0 {
			selectObject(hdc, d.font)
			tm := metrics(hdc)
			d.paintLine(hdc, 0, d.cw-pad, numBottom-tm.Height, tm.Height)
		}
	} else {
		selectObject(hdc, d.monoFont)
		count := min(d.visible, d.lines)
		y := numBottom - int32(count)*d.lineH
		for i := 0; i < count; i++ {
			d.paintLine(hdc, d.top+i, d.cw-pad, y+int32(i)*d.lineH, d.lineH)
		}
		if d.lines > d.visible {
			// Where the lines in view are in the number.
			area := int32(count) * d.lineH
			h := max(dpi(12), area*int32(d.visible)/int32(d.lines))
			bar := win.RECT{Left: d.cw - dpi(6), Right: d.cw - dpi(3)}
			bar.Top = y + (area-h)*int32(d.top)/int32(d.lines-d.visible)
			bar.Bottom = bar.Top + h
			fillRect(hdc, &bar, colors.textOff)
		}
	}
	d.cv.end(uintptr(hdcW), d.cw, d.ch)
}

// paintLine draws a line of the number that ends at right, with the
// selection and the cursor of a formula.
func (d *Display) paintLine(hdc uintptr, line int, right, y, height int32) {
	start, end := d.span(line)
	seg := d.number[start:end]
	x := right - textWidth(hdc, seg)
	setTextColor(hdc, colors.text)
	textOut(hdc, x, y, seg)
	if !d.formula {
		return
	}
	if from, to := max(start, d.selStart), min(end, d.selEnd); from < to {
		rc := win.RECT{Left: x + textWidth(hdc, seg[:from-start]), Top: y, Right: x + textWidth(hdc, seg[:to-start]), Bottom: y + height}
		fillRect(hdc, &rc, colors.accent)
		setTextColor(hdc, colors.accentText)
		textOut(hdc, rc.Left, y, d.number[from:to])
	}
	if d.caretOn && d.app.focused() && line == d.lineOf(d.caret) {
		at := x + textWidth(hdc, seg[:max(0, min(d.caret, end)-start)])
		rc := win.RECT{Left: at, Top: y, Right: at + max(1, dpi(1)), Bottom: y + height}
		fillRect(hdc, &rc, colors.text)
	}
}
