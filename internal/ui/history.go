//go:build windows

package ui

// The history: the calculations that were done, the last one on top, next
// to the calculator. A click on one puts its outcome in the display or, on
// the formula with formula input, the formula. It is kept while the window
// is open and nowhere else.

import (
	"github.com/mevdschee/calc4win/internal/calc"
	"github.com/mevdschee/calc4win/internal/num"
	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"
)

// maxHistory is the number of calculations that are kept.
const maxHistory = 100

// histItem is a calculation that was done.
type histItem struct {
	expr   string
	result string // as shown in the list: the start of a long one
	note   string // what there is to tell about it: the number of digits
	value  num.Num
	line   *calc.Line // the formula, with formula input
	mode   calc.Mode  // that the formula is of
}

// History is the list next to the calculator.
type History struct {
	ctl *ui.Control
	app *App
	cv  canvas
	cw  int32
	ch  int32

	items    []histItem // the last one first
	hot      int        // the item under the mouse, or -1
	hotExpr  bool       // the mouse is on its formula, not on its outcome
	scroll   int32      // pixels that the list is scrolled down
	tracking bool

	exprFont   uintptr
	resultFont uintptr
}

// NewHistory creates the history as a child of parent.
func NewHistory(parent ui.Parent, app *App) *History {
	h := &History{app: app, hot: -1}
	h.ctl = ui.NewControl(parent, ui.OptsControl().
		ClassCursor(win.HCURSOR(loadCursor(idcArrow))).
		ClassBrush(win.HBRUSH(0)).
		Style(co.WS_CHILD).
		ExStyle(co.WS_EX_LEFT))
	h.events()
	return h
}

// Hwnd returns the window of the history.
func (h *History) Hwnd() win.HWND { return h.ctl.Hwnd() }

// historyWidth is the width of the list.
func historyWidth() int32 { return dpi(250) }

func (h *History) itemHeight() int32 { return dpi(58) }

// Add puts a calculation on top of the list.
func (h *History) Add(item histItem) {
	h.items = append([]histItem{item}, h.items...)
	if len(h.items) > maxHistory {
		h.items = h.items[:maxHistory]
	}
	h.scroll = 0
	h.refresh()
}

// Clear empties the list.
func (h *History) Clear() {
	h.items, h.scroll, h.hot = nil, 0, -1
	h.refresh()
}

func (h *History) refresh() {
	if h.Hwnd() != 0 {
		h.Hwnd().InvalidateRect(nil, false)
	}
}

// Wheel scrolls the list by a turn of the mouse wheel.
func (h *History) Wheel(delta int) {
	h.scroll -= int32(delta) * h.itemHeight() / 120
	h.clampScroll()
	h.refresh()
}

func (h *History) clampScroll() {
	h.scroll = max(0, min(h.scroll, int32(len(h.items))*h.itemHeight()+dpi(8)-h.ch))
}

func (h *History) hit(pt win.POINT) int {
	i := int((pt.Y + h.scroll - dpi(4)) / h.itemHeight())
	if pt.Y+h.scroll < dpi(4) || i >= len(h.items) {
		return -1
	}
	return i
}

// onExpr reports whether a point is on the formula of item i, which is the
// top line of the item.
func (h *History) onExpr(pt win.POINT, i int) bool {
	return i >= 0 && pt.Y+h.scroll-dpi(4)-int32(i)*h.itemHeight() < dpi(26)
}

func (h *History) setHot(i int, expr bool) {
	if i != h.hot || expr != h.hotExpr {
		h.hot, h.hotExpr = i, expr
		h.refresh()
	}
}

func (h *History) events() {
	on := h.ctl.On()
	on.WmCreate(func(_ ui.WmCreate) int {
		rc, _ := h.Hwnd().GetClientRect()
		h.cw, h.ch = rc.Right, rc.Bottom
		h.exprFont = uiFont(dpi(14), 400)
		h.resultFont = uiFont(dpi(20), 600)
		return 0
	})
	on.WmDestroy(func() {
		h.cv.free()
		deleteObject(h.exprFont)
		deleteObject(h.resultFont)
	})
	on.WmSize(func(p ui.WmSize) {
		sz := p.ClientAreaSize()
		h.cw, h.ch = sz.Cx, sz.Cy
		h.clampScroll()
		h.refresh()
	})
	on.WmEraseBkgnd(func(_ ui.WmEraseBkgnd) int { return 1 })
	on.WmPaint(h.paint)
	on.Wm(wmMouseWheel, func(p ui.Wm) uintptr {
		h.app.onWheel(int(int16(p.WParam >> 16)))
		return 0
	})
	on.WmMouseMove(func(p ui.WmMouse) {
		if !h.tracking {
			tme := win.TRACKMOUSEEVENT{DwFlags: co.TME_LEAVE, HwndTrack: h.Hwnd()}
			tme.SetCbSize()
			h.tracking = win.TrackMouseEvent(&tme) == nil
		}
		i := h.hit(p.Pos())
		h.setHot(i, h.onExpr(p.Pos(), i))
	})
	on.WmMouseLeave(func() {
		h.tracking = false
		h.setHot(-1, false)
	})
	on.WmLButtonDown(func(_ ui.WmMouse) { h.app.focus() })
	on.WmLButtonUp(func(p ui.WmMouse) {
		if i := h.hit(p.Pos()); i >= 0 {
			h.app.recall(h.items[i], h.onExpr(p.Pos(), i))
		}
	})
	on.WmSetFocus(func(_ ui.WmSetFocus) { h.app.focus() })
	on.WmContextMenu(func(p ui.WmContextMenu) {
		pt := p.CursorPos()
		if pt.X == -1 && pt.Y == -1 {
			pt = win.POINT{X: dpi(14), Y: dpi(14)}
			h.Hwnd().ClientToScreenPt(&pt)
		}
		m, _ := win.CreatePopupMenu()
		defer m.DestroyMenu()
		appendMenu(m, mfString, uintptr(cmdClearHistory), "&Clear History")
		enableItems(m, len(h.items) > 0, cmdClearHistory)
		m.TrackPopupMenu(co.TPM_RIGHTBUTTON, int(pt.X), int(pt.Y), h.app.wnd.Hwnd())
	})
}

func (h *History) paint() {
	var ps win.PAINTSTRUCT
	hdcW, err := h.Hwnd().BeginPaint(&ps)
	if err != nil {
		return
	}
	defer h.Hwnd().EndPaint(&ps)
	if h.cw <= 0 || h.ch <= 0 {
		return
	}
	hdc := h.cv.begin(uintptr(hdcW), h.cw, h.ch)
	full := win.RECT{Right: h.cw, Bottom: h.ch}
	fillRect(hdc, &full, colors.window)
	pad := dpi(14)
	if len(h.items) == 0 {
		selectObject(hdc, h.exprFont)
		setTextColor(hdc, colors.textDim)
		drawText(hdc, "There's no history yet.", win.RECT{Left: pad, Top: dpi(8), Right: h.cw - pad, Bottom: dpi(30)}, 0)
	}
	for i, item := range h.items {
		rc := win.RECT{Left: 1, Right: h.cw, Top: dpi(4) + int32(i)*h.itemHeight() - h.scroll}
		rc.Bottom = rc.Top + h.itemHeight()
		if rc.Bottom <= 0 || rc.Top >= h.ch {
			continue
		}
		// The line under the mouse, or both when they do the same.
		exprHot, resultHot := i == h.hot, i == h.hot
		if i == h.hot {
			hot := rc
			if h.app.canLoad(item) {
				exprHot, resultHot = h.hotExpr, !h.hotExpr
				if h.hotExpr {
					hot.Bottom = rc.Top + dpi(26)
				} else {
					hot.Top = rc.Top + dpi(26)
				}
			}
			fillRect(hdc, &hot, colors.keyHot)
		}
		rc.Left, rc.Right = pad, h.cw-pad
		selectObject(hdc, h.exprFont)
		setTextColor(hdc, colors.textDim)
		if exprHot {
			setTextColor(hdc, colors.hotText)
		}
		top := win.RECT{Left: rc.Left, Right: rc.Right, Top: rc.Top + dpi(6), Bottom: rc.Top + dpi(26)}
		if note := plainSpaces(utf16Of(item.note)); len(note) > 0 {
			textOut(hdc, top.Left, top.Top, note)
			top.Left += textWidth(hdc, note) + dpi(12)
		}
		if u := fitTail(hdc, plainSpaces(utf16Of(item.expr)), top.Right-top.Left); len(u) > 0 {
			textOut(hdc, top.Right-textWidth(hdc, u), top.Top, u)
		}
		selectObject(hdc, h.resultFont)
		setTextColor(hdc, colors.text)
		if resultHot {
			setTextColor(hdc, colors.hotText)
		}
		drawText(hdc, item.result, win.RECT{Left: rc.Left, Right: rc.Right, Top: rc.Top + dpi(24), Bottom: rc.Bottom - dpi(4)}, dtRight|dtVCenter|dtEndEllipsis)
	}
	// The line between the calculator and the history.
	edge := win.RECT{Right: 1, Bottom: h.ch}
	fillRect(hdc, &edge, colors.line)
	h.cv.end(uintptr(hdcW), h.cw, h.ch)
}
