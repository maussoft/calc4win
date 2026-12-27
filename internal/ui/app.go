//go:build windows

package ui

import (
	"fmt"
	"strconv"
	"strings"
	"syscall"
	"unicode"

	"github.com/maussoft/calc4win/internal/calc"
	"github.com/maussoft/calc4win/internal/config"
	"github.com/maussoft/calc4win/internal/num"
	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"
)

const (
	appName = "calc4win"
	repoURL = "https://github.com/maussoft/calc4win"
	author  = "Maussoft B.V."
	iconId  = 1 // RT_GROUP_ICON "#1" in winres/winres.json
)

// Menu and accelerator commands.
const (
	cmdStandard uint16 = 0x9000 + iota
	cmdScientific
	cmdProgrammer
	cmdHistory
	cmdGrouping
	cmdOnTop
	cmdFormula
	cmdUndo
	cmdRedo
	cmdCopy
	cmdPaste
	cmdClearHistory
	cmdHelp
	cmdUpdate
	cmdAbout
	cmdMemStore
	cmdMemAdd
	cmdMemSub
	cmdMemRecall
	cmdMemClear
	cmdBits // and the ones after it, one for each of bitSizes
)

// cmdPrecision and the ones after it are one for each of config.Precisions.
const cmdPrecision = cmdBits + 16

// calculator is what direct and formula input have in common.
type calculator interface {
	Process(c calc.Cmd)
	Recall(v num.Num)
	Value() num.Num
	Text() string
	Err() string
	Expression() string
	Head(radix, digits int) (string, bool)
	Radix() int
	Bits() int
	Carry() bool
	Angle() num.Angle
	FE() bool
	Parens() int
	Digits() int
	SetDigits(digits int)
}

// App is the main window with its calculator.
type App struct {
	wnd     *ui.Main
	disp    *Display
	pad     *Keypad
	hist    *History
	menu    win.HMENU
	cfg     *config.Settings
	cfgDir  string
	demo    bool // made-up calculations, and no settings are kept
	version string

	eng     calculator
	direct  *calc.Engine  // eng with direct input, or nil
	formula *calc.Formula // eng with formula input, or nil
	mem     calc.Memory
	second  bool // the other functions of the keys
	hyp     bool // hyperbolic functions
	// altUsed is set when Alt was part of a shortcut: letting go of it
	// must not open the menu bar then.
	altUsed bool

	// The decimal point and the thousands separator of Windows.
	dec, sep string
}

// Options are the arguments of the program.
type Options struct {
	Demo bool // open with calculations that are made up, and keep no settings
}

// Run shows the main window and returns the exit code.
func Run(version string, opts Options) int {
	a := &App{version: version, demo: opts.Demo}
	if a.demo {
		a.cfg = demoSettings()
	} else {
		a.cfgDir, _ = config.Dir()
		a.cfg = config.Load(a.cfgDir)
	}
	initTheme()
	a.loadLocale()
	a.newEngine()

	a.menu = buildMenu()
	w, h := a.windowSize()
	a.wnd = ui.NewMain(ui.OptsMain().
		Title(appName).
		ClassIconId(iconId).
		ClassBrush(win.HBRUSH(0)).
		Menu(a.menu).
		AccelTable(accelerators()).
		Size(int(w), int(h)).
		Center(true).
		CmdShow(showCommand()).
		ProcessDlgMsgs(false). // Enter, Esc and Tab are keys of the calculator
		Style(co.WS_OVERLAPPEDWINDOW | co.WS_CLIPCHILDREN))

	a.disp = NewDisplay(a.wnd, a)
	a.pad = NewKeypad(a.wnd, a)
	a.hist = NewHistory(a.wnd, a)
	a.events()
	return a.wnd.RunAsMain()
}

// loadLocale reads how the region of the user writes numbers.
func (a *App) loadLocale() {
	a.dec = localeInfo(0x000E, ".") // LOCALE_SDECIMAL
	a.sep = localeInfo(0x000F, ",") // LOCALE_STHOUSAND
	if a.dec == a.sep {
		a.dec, a.sep = ".", ","
	}
}

func (a *App) mode() calc.Mode { return calc.Mode(a.cfg.Mode) }

// newEngine starts the calculator of the mode in the settings.
func (a *App) newEngine() {
	a.direct, a.formula = nil, nil
	if a.cfg.Formula {
		a.formula = calc.NewFormula(a.mode(), &a.mem, a.cfg.ModeDigits())
		a.formula.OnResult = a.addFormula
		a.eng = a.formula
	} else {
		a.direct = calc.New(a.mode(), &a.mem, a.cfg.ModeDigits())
		a.direct.OnResult = a.addHistory
		a.eng = a.direct
	}
	switch a.mode() {
	case calc.Scientific:
		a.eng.Process([]calc.Cmd{calc.Deg, calc.Rad, calc.Grad}[a.cfg.Angle])
	case calc.Programmer:
		a.eng.Process(radixCmd(a.cfg.Radix))
		a.eng.Process(calc.BitsCmd(a.cfg.Bits))
	}
}

func radixCmd(radix int) calc.Cmd {
	return map[int]calc.Cmd{2: calc.Bin, 8: calc.Oct, 10: calc.Dec, 16: calc.Hex}[radix]
}

func buildMenu() win.HMENU {
	bar, _ := win.CreateMenu()
	popup := func(title string, items ...any) win.HMENU {
		m, _ := win.CreatePopupMenu()
		for i := 0; i < len(items); i++ {
			switch v := items[i].(type) {
			case nil:
				appendMenu(m, mfSeparator, 0, "")
			case uint16:
				i++
				appendMenu(m, mfString, uintptr(v), items[i].(string))
			case win.HMENU:
				i++
				appendMenu(m, mfPopup, uintptr(v), items[i].(string))
			}
		}
		if title != "" {
			appendMenu(bar, mfPopup, uintptr(m), title)
		}
		return m
	}
	var digits []any
	for i, p := range config.Precisions {
		digits = append(digits, cmdPrecision+uint16(i), fmt.Sprintf("&%d Digits", p))
	}
	precision := popup("", digits...)
	bits := popup("", bitsItems()...)
	popup("&View",
		cmdStandard, "&Standard\tAlt+1",
		cmdScientific, "S&cientific\tAlt+2",
		cmdProgrammer, "&Programmer\tAlt+3",
		nil,
		cmdFormula, "&Formula Input\tCtrl+F",
		nil,
		cmdHistory, "&History\tCtrl+H",
		nil,
		cmdGrouping, "Digit &Grouping",
		precision, "P&recision",
		bits, "&Bits",
		nil,
		cmdOnTop, "Always on &Top")
	popup("&Edit",
		cmdUndo, "&Undo\tCtrl+Z",
		cmdRedo, "&Redo\tCtrl+Shift+Z",
		nil,
		cmdCopy, "&Copy\tCtrl+C",
		cmdPaste, "&Paste\tCtrl+V",
		nil,
		cmdClearHistory, "Clear &History\tCtrl+Shift+D")
	popup("&Help",
		cmdHelp, "View &Help\tF1",
		cmdUpdate, "Check for &Updates...",
		nil,
		cmdAbout, "&About "+appName)
	return bar
}

// bitsItems returns the sizes for a menu: the command and the text of
// each. The function keys are those of the Windows Calculator.
func bitsItems() []any {
	keys := map[int]string{8: "\tF4", 16: "\tF3", 32: "\tF2", 64: "\tF12"}
	var items []any
	for i, bits := range bitSizes {
		text := "&No Limit"
		if bits > 0 {
			text = "&" + strconv.Itoa(bits) + " Bit" + keys[bits]
		}
		items = append(items, cmdBits+uint16(i), text)
	}
	return items
}

// accelerators are the keys of the menus and of the memory. The keys of
// the calculator itself are in onChar and onKeyDown.
func accelerators() win.HACCEL {
	const ctrl = co.ACCELF_VIRTKEY | co.ACCELF_CONTROL
	const alt = co.ACCELF_VIRTKEY | co.ACCELF_ALT
	h, _ := win.CreateAcceleratorTable(
		win.ACCEL{FVirt: alt, Key: co.VK('1'), Cmd: cmdStandard},
		win.ACCEL{FVirt: alt, Key: co.VK('2'), Cmd: cmdScientific},
		win.ACCEL{FVirt: alt, Key: co.VK('3'), Cmd: cmdProgrammer},
		win.ACCEL{FVirt: ctrl, Key: co.VK('H'), Cmd: cmdHistory},
		win.ACCEL{FVirt: ctrl, Key: co.VK('F'), Cmd: cmdFormula},
		win.ACCEL{FVirt: ctrl, Key: co.VK('Z'), Cmd: cmdUndo},
		win.ACCEL{FVirt: ctrl | co.ACCELF_SHIFT, Key: co.VK('Z'), Cmd: cmdRedo},
		win.ACCEL{FVirt: ctrl, Key: co.VK('C'), Cmd: cmdCopy},
		win.ACCEL{FVirt: ctrl, Key: co.VK_INSERT, Cmd: cmdCopy},
		win.ACCEL{FVirt: ctrl, Key: co.VK('V'), Cmd: cmdPaste},
		win.ACCEL{FVirt: co.ACCELF_VIRTKEY | co.ACCELF_SHIFT, Key: co.VK_INSERT, Cmd: cmdPaste},
		win.ACCEL{FVirt: ctrl | co.ACCELF_SHIFT, Key: co.VK('D'), Cmd: cmdClearHistory},
		win.ACCEL{FVirt: co.ACCELF_VIRTKEY, Key: co.VK_F1, Cmd: cmdHelp},
		win.ACCEL{FVirt: ctrl, Key: co.VK('M'), Cmd: cmdMemStore},
		win.ACCEL{FVirt: ctrl, Key: co.VK('P'), Cmd: cmdMemAdd},
		win.ACCEL{FVirt: ctrl, Key: co.VK('Q'), Cmd: cmdMemSub},
		win.ACCEL{FVirt: ctrl, Key: co.VK('R'), Cmd: cmdMemRecall},
		win.ACCEL{FVirt: ctrl, Key: co.VK('L'), Cmd: cmdMemClear},
	)
	return h
}

func (a *App) events() {
	on := a.wnd.On()
	on.WmCreate(func(_ ui.WmCreate) int {
		a.restoreWindow()
		a.applyTheme()
		a.showHistory()
		a.setOnTop()
		a.update(false)
		if a.demo {
			a.demoKeys()
		}
		return 0
	})
	on.WmSize(func(p ui.WmSize) {
		if p.Request() != co.SIZE_REQ_MINIMIZED {
			a.layout()
		}
	})
	on.WmEraseBkgnd(func(_ ui.WmEraseBkgnd) int { return 1 })
	on.WmPaint(func() { // the line between the menu bar and the display
		var ps win.PAINTSTRUCT
		hdc, err := a.wnd.Hwnd().BeginPaint(&ps)
		if err != nil {
			return
		}
		rc, _ := a.wnd.Hwnd().GetClientRect()
		rc.Bottom = a.menuLine()
		fillRect(uintptr(hdc), &rc, colors.line)
		a.wnd.Hwnd().EndPaint(&ps)
	})
	on.WmSetFocus(func(_ ui.WmSetFocus) { a.focus() })
	on.WmClose(func() {
		a.saveSettings()
		a.wnd.Hwnd().DestroyWindow()
	})
	on.Wm(co.WM_QUERYENDSESSION, func(_ ui.Wm) uintptr {
		a.saveSettings()
		return 1
	})
	on.WmInitMenuPopup(func(_ ui.WmInitMenuPopup) { a.updateMenu(a.menu) })
	on.Wm(co.WM_SYSCOMMAND, func(p ui.Wm) uintptr {
		if p.WParam&0xFFF0 == 0xF100 && p.LParam == 0 && a.altUsed { // SC_KEYMENU, from Alt alone
			a.altUsed = false
			return 0
		}
		a.altUsed = false
		return a.wnd.Hwnd().DefWindowProc(p.Msg, p.WParam, p.LParam)
	})
	on.WmGetMinMaxInfo(func(p ui.WmGetMinMaxInfo) {
		w, h := a.minSize()
		p.Info().PtMinTrackSize = win.POINT{X: w, Y: h}
	})
	for _, msg := range []co.WM{wmSettingChange, co.WM_SYSCOLORCHANGE, co.WM_THEMECHANGED} {
		on.Wm(msg, func(p ui.Wm) uintptr {
			if loadTheme() || p.Msg != wmSettingChange {
				a.applyTheme()
			}
			a.loadLocale()
			a.update(false)
			return a.wnd.Hwnd().DefWindowProc(p.Msg, p.WParam, p.LParam)
		})
	}
	a.menuBarEvents()

	commands := map[uint16]func(){
		cmdStandard:     func() { a.setMode(calc.Standard) },
		cmdScientific:   func() { a.setMode(calc.Scientific) },
		cmdProgrammer:   func() { a.setMode(calc.Programmer) },
		cmdFormula:      a.toggleFormula,
		cmdUndo:         func() { a.undo((*calc.Formula).Undo) },
		cmdRedo:         func() { a.undo((*calc.Formula).Redo) },
		cmdHistory:      a.toggleHistory,
		cmdGrouping:     func() { a.cfg.Grouping = !a.cfg.Grouping; a.update(false) },
		cmdOnTop:        func() { a.cfg.OnTop = !a.cfg.OnTop; a.setOnTop() },
		cmdCopy:         a.copy,
		cmdPaste:        a.paste,
		cmdClearHistory: a.hist.Clear,
		cmdHelp:         func() { shellOpen(a.wnd.Hwnd(), repoURL+"#readme") },
		cmdUpdate:       a.checkForUpdates,
		cmdAbout:        func() { showAbout(a) },
		cmdMemStore:     func() { a.press(calc.MemStore) },
		cmdMemAdd:       func() { a.press(calc.MemAdd) },
		cmdMemSub:       func() { a.press(calc.MemSub) },
		cmdMemRecall:    func() { a.press(calc.MemRecall) },
		cmdMemClear:     func() { a.press(calc.MemClear) },
	}
	for i, digits := range config.Precisions {
		commands[cmdPrecision+uint16(i)] = func() { a.setPrecision(digits) }
	}
	for i, bits := range bitSizes {
		commands[cmdBits+uint16(i)] = func() { a.setBits(bits) }
	}
	for id, fn := range commands {
		on.WmCommandAccelMenu(id, fn)
	}
}

// ---- window ----

// menuLine is the height of the line between the menu bar and the display
// in dark mode, at the top of the client area. In light mode Windows draws
// a line under the menu bar.
func (a *App) menuLine() int32 {
	if ownBar {
		return 1
	}
	return 0
}

// focus gives the keyboard to the keypad, which has the keys.
func (a *App) focus() {
	if a.pad.Hwnd() != 0 && win.GetFocus() != a.pad.Hwnd() {
		a.pad.Hwnd().SetFocus()
	}
}

// focused reports whether what is typed goes to the calculator.
func (a *App) focused() bool { return win.GetFocus() == a.pad.Hwnd() }

// historyShown is the width that the history takes of the window.
func (a *App) historyShown() int32 {
	if a.cfg.History {
		return historyWidth()
	}
	return 0
}

func (a *App) layout() {
	if a.disp == nil || a.disp.Hwnd() == 0 {
		return
	}
	rc, _ := a.wnd.Hwnd().GetClientRect()
	top := a.menuLine()
	w, h := max(0, rc.Right-a.historyShown()), max(0, rc.Bottom-top)
	dispH := min(h, max(dpi(96), h*27/100))
	const flags = co.SWP_NOZORDER | co.SWP_NOACTIVATE
	a.disp.Hwnd().SetWindowPos(0, win.POINT{Y: top}, win.SIZE{Cx: w, Cy: dispH}, flags)
	a.pad.Hwnd().SetWindowPos(0, win.POINT{Y: top + dispH}, win.SIZE{Cx: w, Cy: h - dispH}, flags)
	a.hist.Hwnd().SetWindowPos(0, win.POINT{X: w, Y: top}, win.SIZE{Cx: rc.Right - w, Cy: h}, flags)
}

// gridSize returns the number of columns and rows of keys of a mode.
func gridSize(mode calc.Mode) (cols, rows int32) {
	return map[calc.Mode]int32{calc.Standard: 4, calc.Scientific: 8, calc.Programmer: 7}[mode], 6
}

// extraRows is the height of what the keypad of a mode has above its keys.
func extraRows(mode calc.Mode) int32 {
	h := memRowHeight()
	if mode == calc.Programmer {
		h += 4*baseRowHeight() + dpi(4)
	}
	return h
}

// defaultSize is the size of the calculator of a mode, without history,
// when nothing else is known.
func defaultSize(mode calc.Mode) (w, h int32) {
	cols, rows := gridSize(mode)
	colW := map[calc.Mode]int{calc.Standard: 81, calc.Scientific: 74, calc.Programmer: 76}[mode]
	return cols * dpi(colW), dpi(132) + extraRows(mode) + rows*dpi(54)
}

// windowSize is the size of the client area for the mode in the settings.
func (a *App) windowSize() (w, h int32) {
	w, h = defaultSize(a.mode())
	if cw, ch := a.cfg.Width[a.cfg.Mode], a.cfg.Height[a.cfg.Mode]; cw > 0 && ch > 0 {
		w, h = int32(cw), int32(ch)
	}
	return w + a.historyShown(), h
}

// frame returns what the title bar, the menu bar and the borders add to
// the size of the client area.
func (a *App) frame() (w, h int32) {
	var rc win.RECT
	win.AdjustWindowRectEx(&rc, co.WS_OVERLAPPEDWINDOW, true, 0)
	return rc.Right - rc.Left, rc.Bottom - rc.Top
}

func (a *App) minSize() (w, h int32) {
	cols, rows := gridSize(a.mode())
	fw, fh := a.frame()
	return fw + cols*dpi(44) + a.historyShown(), fh + dpi(96) + extraRows(a.mode()) + rows*dpi(30)
}

// resize gives the window the size that its mode and history ask for.
func (a *App) resize() {
	h := a.wnd.Hwnd()
	if h.IsZoomed() || h.IsIconic() {
		a.layout()
		return
	}
	cw, ch := a.windowSize()
	fw, fh := a.frame()
	h.SetWindowPos(0, win.POINT{}, win.SIZE{Cx: cw + fw, Cy: ch + fh}, co.SWP_NOMOVE|co.SWP_NOZORDER|co.SWP_NOACTIVATE)
	a.layout()
}

// keepSize remembers the size of the window for its mode.
func (a *App) keepSize() {
	h := a.wnd.Hwnd()
	if h.IsZoomed() || h.IsIconic() {
		return
	}
	if rc, err := h.GetClientRect(); err == nil && rc.Right > a.historyShown() {
		a.cfg.Width[a.cfg.Mode], a.cfg.Height[a.cfg.Mode] = int(rc.Right-a.historyShown()), int(rc.Bottom)
	}
}

// restoreWindow puts the window, which is still hidden, where it was.
func (a *App) restoreWindow() {
	h := a.wnd.Hwnd()
	wp, err := h.GetWindowPlacement()
	if err != nil {
		return
	}
	rc := &wp.RcNormalPosition
	// The size of the client area was asked for; the menu bar comes on top.
	cw, ch := a.windowSize()
	fw, fh := a.frame()
	rc.Right, rc.Bottom = rc.Left+cw+fw, rc.Top+ch+fh
	if a.cfg.Placed {
		rc.Right, rc.Bottom = int32(a.cfg.X)+rc.Right-rc.Left, int32(a.cfg.Y)+rc.Bottom-rc.Top
		rc.Left, rc.Top = int32(a.cfg.X), int32(a.cfg.Y)
	}
	wp.ShowCmd = co.SW_HIDE
	wp.SetLength()
	h.SetWindowPlacement(&wp) // moves it back on screen when needed
}

// showCommand tells how the window appears: as a shortcut asks for.
func showCommand() co.SW {
	var si syscall.StartupInfo
	if syscall.GetStartupInfo(&si) == nil && si.Flags&1 != 0 { // STARTF_USESHOWWINDOW
		switch co.SW(si.ShowWindow) {
		case co.SW_SHOWMINIMIZED, co.SW_SHOWMAXIMIZED, co.SW_MINIMIZE, co.SW_SHOWMINNOACTIVE:
			return co.SW(si.ShowWindow)
		}
	}
	return co.SW_SHOWNORMAL
}

func (a *App) saveSettings() {
	if a.demo {
		return
	}
	a.keepSize()
	if wp, err := a.wnd.Hwnd().GetWindowPlacement(); err == nil {
		a.cfg.X, a.cfg.Y, a.cfg.Placed = int(wp.RcNormalPosition.Left), int(wp.RcNormalPosition.Top), true
	}
	a.cfg.Save(a.cfgDir)
}

func (a *App) setOnTop() {
	after := win.HWND(^uintptr(1)) // HWND_NOTOPMOST
	if a.cfg.OnTop {
		after = win.HWND(^uintptr(0)) // HWND_TOPMOST
	}
	a.wnd.Hwnd().SetWindowPos(after, win.POINT{}, win.SIZE{}, co.SWP_NOMOVE|co.SWP_NOSIZE|co.SWP_NOACTIVATE)
}

func (a *App) showHistory() {
	show := co.SW_HIDE
	if a.cfg.History {
		show = co.SW_SHOW
	}
	a.hist.Hwnd().ShowWindow(show)
	a.layout()
}

func (a *App) toggleHistory() {
	a.keepSize()
	a.cfg.History = !a.cfg.History
	a.showHistory()
	a.resize()
}

func (a *App) updateMenu(m win.HMENU) {
	procCheckMenuRadioItem.Call(uintptr(m), uintptr(cmdStandard), uintptr(cmdProgrammer), uintptr(cmdStandard)+uintptr(a.cfg.Mode), 0) // MF_BYCOMMAND
	// The precision is that of the mode. Whole numbers are never rounded,
	// so the programmer mode has none. It has the size of its numbers.
	whole := a.mode() == calc.Programmer
	choose(m, cmdPrecision, config.Precisions, !whole, a.cfg.ModeDigits())
	choose(m, cmdBits, bitSizes, whole, a.eng.Bits())
	m.CheckMenuItemByCmd(a.cfg.Formula, cmdFormula)
	enableItems(m, a.formula != nil && a.formula.CanUndo(), cmdUndo)
	enableItems(m, a.formula != nil && a.formula.CanRedo(), cmdRedo)
	m.CheckMenuItemByCmd(a.cfg.History, cmdHistory)
	m.CheckMenuItemByCmd(a.cfg.Grouping, cmdGrouping)
	m.CheckMenuItemByCmd(a.cfg.OnTop, cmdOnTop)
	enableItems(m, canPaste(), cmdPaste)
	enableItems(m, len(a.hist.items) > 0, cmdClearHistory)
}

// choose marks the one that is set of the menu items that are a choice of
// values, the first of which has the command first. Without enable the
// items are grey and none is marked.
func choose(m win.HMENU, first uint16, values []int, enable bool, value int) {
	last := first + uint16(len(values)-1)
	for i, v := range values {
		id := first + uint16(i)
		enableItems(m, enable, id)
		m.CheckMenuItemByCmd(false, id)
		if enable && v == value {
			procCheckMenuRadioItem.Call(uintptr(m), uintptr(first), uintptr(last), uintptr(id), 0) // MF_BYCOMMAND
		}
	}
}

// contextMenu shows the menu of the display.
func (a *App) contextMenu(pt win.POINT) {
	m, _ := win.CreatePopupMenu()
	defer m.DestroyMenu()
	appendMenu(m, mfString, uintptr(cmdCopy), "&Copy")
	appendMenu(m, mfString, uintptr(cmdPaste), "&Paste")
	enableItems(m, canPaste(), cmdPaste)
	m.TrackPopupMenu(co.TPM_RIGHTBUTTON, int(pt.X), int(pt.Y), a.wnd.Hwnd())
}

// bitsMenu shows the sizes of a number, above the key that has the size.
func (a *App) bitsMenu(key win.RECT) {
	m, _ := win.CreatePopupMenu()
	defer m.DestroyMenu()
	items := bitsItems()
	for i := 0; i < len(items); i += 2 {
		appendMenu(m, mfString, uintptr(items[i].(uint16)), items[i+1].(string))
	}
	choose(m, cmdBits, bitSizes, true, a.eng.Bits())
	pt := win.POINT{X: key.Left, Y: key.Top}
	a.pad.Hwnd().ClientToScreenPt(&pt)
	m.TrackPopupMenu(co.TPM_BOTTOMALIGN|co.TPM_RIGHTBUTTON, int(pt.X), int(pt.Y), a.wnd.Hwnd())
}

// ---- the display ----

// separator returns what is between the digit groups of the display and
// the number of characters from one to the next; "" and 0 without grouping.
func (a *App) separator() (string, int) {
	if !a.cfg.Grouping {
		return "", 0
	}
	sep := " "
	if a.eng.Radix() == 10 {
		sep = a.sep
	}
	if len(utf16Of(sep)) != 1 {
		return sep, 0
	}
	return sep, groupSize(a.eng.Radix()) + 1
}

// longNumber is the number of digits from which the display says how many
// there are: more than a rounded number has, and more than the Windows
// Calculator shows.
func (a *App) longNumber() int { return max(a.eng.Digits(), 32) + 1 }

// shown returns a number of the engine as the display writes it: grouped,
// and with a real minus sign.
func (a *App) shown(text string, radix int) string {
	return strings.ReplaceAll(groupNumber(text, radix, a.cfg.Grouping, a.dec, a.sep), "-", "−")
}

// onWheel scrolls what the mouse is over: the history or the number.
func (a *App) onWheel(delta int) {
	if pt, err := win.GetCursorPos(); err == nil && a.cfg.History {
		if rc, err := a.hist.Hwnd().GetWindowRect(); err == nil && inRect(rc, pt) {
			a.hist.Wheel(delta)
			return
		}
	}
	a.disp.Scroll(-delta*3/120, 0)
}

// update shows the state of the calculator. toEnd keeps the end of a long
// number in view.
func (a *App) update(toEnd bool) {
	e := a.eng
	text, isErr := e.Text(), e.Err() != ""
	number := e.Err()
	var info []string
	if a.mem.Set {
		info = append(info, "M")
	}
	if e.Carry() {
		info = append(info, "carry")
	}
	if a.formula != nil {
		text, isErr = a.formula.Number()
		isErr = !isErr // a formula has no number of digits
	}
	if !isErr {
		number = a.shown(text, e.Radix())
		// A number that is longer than a rounded one can be: how long?
		if n := digitCount(text, e.Radix()); n > a.longNumber() {
			info = append(info, groupNumber(strconv.Itoa(n), 10, true, a.dec, a.sep)+" digits")
		}
	}
	expr := tailOf(e.Expression())
	if a.dec != "." {
		expr = strings.ReplaceAll(expr, ".", a.dec)
	}
	sep, group := a.separator()
	if f := a.formula; f != nil {
		if expr != "" {
			expr += " ="
		}
		shown, pos := formulaText(f, a.cfg.Grouping, a.dec, a.sep)
		start, end := f.Selection()
		a.disp.SetFormula(shown, pos, f.Cursor(), start, end, f.IsValue(), f.Err(), expr, strings.Join(info, "   "), sep, group, toEnd || !f.IsValue())
	} else {
		a.disp.Set(number, isErr, expr, strings.Join(info, "   "), sep, group, toEnd || a.direct.Recording())
	}
	a.pad.Rebuild()
}

// ---- the keys ----

// padKeys returns the keys of the keypad for the mode and the state the
// calculator is in: the bases, the memory and the grid.
func (a *App) padKeys() (bases, memory []keyDef, grid [][]keyDef) {
	e := a.eng
	fn := func(label string, cmd calc.Cmd) keyDef { return keyDef{label: label, cmd: cmd} }
	op := func(label string, cmd calc.Cmd) keyDef { return keyDef{label: label, cmd: cmd, big: true} }
	digit := func(v int) keyDef {
		return keyDef{label: "0123456789ABCDEF"[v : v+1], cmd: calc.Digit0 + calc.Cmd(v), style: styleDigit, off: v >= e.Radix()}
	}

	for _, m := range []keyDef{fn("MC", calc.MemClear), fn("MR", calc.MemRecall), fn("M+", calc.MemAdd), fn("M−", calc.MemSub), fn("MS", calc.MemStore)} {
		m.style = styleMemory
		m.off = !a.mem.Set && (m.cmd == calc.MemClear || m.cmd == calc.MemRecall)
		memory = append(memory, m)
	}

	// The keys that all modes have, in four columns.
	sign := keyDef{label: "±", cmd: calc.Sign, style: styleDigit}
	point := keyDef{label: a.dec, cmd: calc.Point, style: styleDigit, off: a.mode() == calc.Programmer}
	equals := keyDef{label: "=", cmd: calc.Equals, style: styleEquals, big: true}
	clear := []keyDef{fn("CE", calc.ClearEntry), fn("C", calc.Clear), fn(backspace, calc.Back)}
	numbers := [][]keyDef{
		{digit(7), digit(8), digit(9), op("×", calc.Mul)},
		{digit(4), digit(5), digit(6), op("−", calc.Sub)},
		{digit(1), digit(2), digit(3), op("+", calc.Add)},
		{sign, digit(0), point, equals},
	}
	standard := [][]keyDef{
		append([]keyDef{fn("%", calc.Percent)}, clear...),
		{fn("1/x", calc.Recip), fn("x^{2}", calc.Sqr), fn("√x", calc.Sqrt), op("÷", calc.Div)},
	}
	open := fn("(", calc.OpenParen)
	if n := e.Parens(); n > 0 {
		open.label = "(_{" + strconv.Itoa(n) + "}"
	}
	if a.formula != nil && a.mode() == calc.Standard {
		// A formula needs brackets more than CE and 1/x.
		standard = [][]keyDef{
			{open, fn(")", calc.CloseParen), clear[1], clear[2]},
			{fn("%", calc.Percent), fn("x^{2}", calc.Sqr), fn("√x", calc.Sqrt), op("÷", calc.Div)},
		}
	}

	var left [][]keyDef
	right := append(standard, numbers...)
	switch a.mode() {
	case calc.Scientific:
		// sin with the 2nd key is its inverse, with hyp the hyperbolic one.
		trig := func(name string, plain, inverse, hyperbolic, both calc.Cmd) keyDef {
			switch {
			case a.second && a.hyp:
				return fn(name+"h^{−1}", both)
			case a.hyp:
				return fn(name+"h", hyperbolic)
			case a.second:
				return fn(name+"^{−1}", inverse)
			}
			return fn(name, plain)
		}
		pick := func(first, other keyDef) keyDef {
			if a.second {
				return other
			}
			return first
		}
		angle := keyDef{label: []string{"DEG", "RAD", "GRAD"}[e.Angle()], act: actAngle}
		left = [][]keyDef{
			{{label: "2^{nd}", act: actSecond, on: a.second}, {label: "hyp", act: actHyp, on: a.hyp}, angle, {label: "F-E", cmd: calc.FE, on: e.FE()}},
			{trig("sin", calc.Sin, calc.Asin, calc.Sinh, calc.Asinh), trig("cos", calc.Cos, calc.Acos, calc.Cosh, calc.Acosh),
				trig("tan", calc.Tan, calc.Atan, calc.Tanh, calc.Atanh), fn("π", calc.Pi)},
			{pick(fn("x^{y}", calc.Pow), fn("^{y}√x", calc.Root)), pick(fn("x^{3}", calc.Cube), fn("^{3}√x", calc.CubeRoot)), fn("n!", calc.Fact), fn("e", calc.Euler)},
			{pick(fn("log", calc.Log), fn("10^{x}", calc.Pow10)), pick(fn("ln", calc.Ln), fn("e^{x}", calc.PowE)),
				pick(fn("log_{y}x", calc.LogBase), fn("2^{x}", calc.Pow2)), fn("|x|", calc.Abs)},
			{open, fn(")", calc.CloseParen), fn("exp", calc.Exp), fn("mod", calc.Mod)},
			{fn("floor", calc.Floor), fn("ceil", calc.Ceil), fn("rand", calc.Rand), pick(fn("dms", calc.DMS), fn("deg", calc.Degrees))},
		}
	case calc.Programmer:
		// The size of a number, and the keys that only a number with a size
		// has: without one there is no left bit to turn around.
		size := keyDef{label: bitsLabel(e.Bits()), act: actBits}
		sized := func(label string, cmd calc.Cmd) keyDef { return keyDef{label: label, cmd: cmd, off: e.Bits() == 0} }
		left = [][]keyDef{
			{digit(10), fn("AND", calc.And), fn("OR", calc.Or)},
			{digit(11), fn("XOR", calc.Xor), fn("NOT", calc.Not)},
			{digit(12), fn("Lsh", calc.Lsh), fn("Rsh", calc.Rsh)},
			{digit(13), sized("RoL", calc.RoL), sized("RoR", calc.RoR)},
			{digit(14), sized("RcL", calc.RcL), sized("RcR", calc.RcR)},
			{digit(15), size, sized(">>>", calc.URsh)},
		}
		right = append([][]keyDef{
			append([]keyDef{fn("mod", calc.Mod)}, clear...),
			{open, fn(")", calc.CloseParen), fn("x^{y}", calc.Pow), op("÷", calc.Div)},
		}, numbers...)
		for _, b := range []struct {
			name  string
			radix int
		}{{"HEX", 16}, {"DEC", 10}, {"OCT", 8}, {"BIN", 2}} {
			row := keyDef{label: b.name, cmd: radixCmd(b.radix), style: styleBase, on: e.Radix() == b.radix}
			if e.Err() == "" || a.formula != nil {
				head, more := e.Head(b.radix, 128) // all bits of the largest size
				row.value = a.shown(head, b.radix)
				if more {
					row.value += "…"
				}
			}
			bases = append(bases, row)
		}
	}
	for i, row := range right {
		if left != nil {
			row = append(append([]keyDef{}, left[i]...), row...)
		}
		grid = append(grid, row)
	}
	return bases, memory, grid
}

// keyPressed handles a key of the keypad.
func (a *App) keyPressed(key keyDef) {
	switch key.act {
	case actSecond:
		a.second = !a.second
		a.pad.Rebuild()
	case actHyp:
		a.hyp = !a.hyp
		a.pad.Rebuild()
	case actAngle:
		a.press([]calc.Cmd{calc.Rad, calc.Grad, calc.Deg}[a.eng.Angle()])
	case actBits:
		a.bitsMenu(key.rc)
	default:
		a.press(key.cmd)
	}
}

// press gives a key to the calculator and shows what came of it.
func (a *App) press(c calc.Cmd) {
	if c == calc.None {
		return
	}
	// Numbers of a million digits take a moment.
	if len(a.eng.Text()) > 50000 {
		defer waitCursor()()
	}
	a.eng.Process(c)
	if c >= calc.Percent && c <= calc.Degrees {
		a.second, a.hyp = false, false // they are for one key
	}
	// A mode keeps what is its own: the other modes do not have it.
	switch a.mode() {
	case calc.Scientific:
		a.cfg.Angle = int(a.eng.Angle())
	case calc.Programmer:
		a.cfg.Radix, a.cfg.Bits = a.eng.Radix(), a.eng.Bits()
	}
	a.update(false)
}

// onChar handles a character from the keyboard.
func (a *App) onChar(ch rune) {
	if a.formula != nil {
		a.typeFormula(ch)
		return
	}
	ctrl := false
	if ch < 32 && ch != '\r' && ch != '\b' && ch != 0x1B {
		// Ctrl with a letter gives the number of the letter.
		if !keyDown(co.VK_CONTROL) {
			return
		}
		ch, ctrl = ch+'a'-1, true
	}
	if unicode.IsLetter(ch) {
		// Shift makes the difference between sin and its inverse, Caps
		// Lock does not.
		ch = unicode.ToLower(ch)
		if keyDown(co.VK_SHIFT) {
			ch = unicode.ToUpper(ch)
		}
	}
	if c, ok := charKey(ch, a.mode(), a.eng.Radix(), ctrl); ok {
		a.press(c)
		a.pad.Flash(c)
	}
}

// onKeyDown handles the keys that are not characters.
func (a *App) onKeyDown(vk co.VK) {
	if a.formula != nil && a.moveFormula(vk) {
		return
	}
	c := calc.None
	switch vk {
	case co.VK_DELETE:
		c = calc.ClearEntry
	case co.VK_F9:
		c = calc.Sign
	case co.VK_UP:
		a.disp.Scroll(-1, 0)
	case co.VK_DOWN:
		a.disp.Scroll(1, 0)
	case co.VK_PRIOR:
		a.disp.Scroll(0, -1)
	case co.VK_NEXT:
		a.disp.Scroll(0, 1)
	}
	switch a.mode() {
	case calc.Scientific:
		switch vk {
		case co.VK_F3:
			c = calc.Deg
		case co.VK_F4:
			c = calc.Rad
		case co.VK_F5:
			c = calc.Grad
		}
	case calc.Programmer:
		switch vk {
		case co.VK_F5:
			c = calc.Hex
		case co.VK_F6:
			c = calc.Dec
		case co.VK_F7:
			c = calc.Oct
		case co.VK_F8:
			c = calc.Bin
		case co.VK_F2:
			c = calc.Bits32
		case co.VK_F3:
			c = calc.Bits16
		case co.VK_F4:
			c = calc.Bits8
		case co.VK_F12:
			c = calc.Bits64
		}
	}
	if c != calc.None {
		a.press(c)
		a.pad.Flash(c)
	}
}

// ---- commands ----

// setMode changes to another calculator. The number in the display goes
// along; in the programmer mode without what is behind the point.
func (a *App) setMode(mode calc.Mode) {
	a.altUsed = keyDown(co.VK_MENU)
	if mode == a.mode() {
		return
	}
	a.keepSize()
	// The standard and the scientific mode can have the same formulas.
	if f := a.formula; f != nil && mode != calc.Programmer && a.mode() != calc.Programmer {
		a.cfg.Mode = int(mode)
		a.newEngine()
		a.formula.Load(f.Content())
	} else {
		a.changeEngine(func() { a.cfg.Mode = int(mode) })
	}
	a.second, a.hyp = false, false
	a.resize()
	a.update(false)
}

// changeEngine starts another calculator after change, and takes the number
// in the display along.
func (a *App) changeEngine(change func()) {
	value, ok := a.eng.Value(), a.eng.Err() == ""
	change()
	a.newEngine()
	if ok && value.Sign() != 0 {
		a.eng.Recall(value)
	}
}

// toggleFormula changes between direct and formula input.
func (a *App) toggleFormula() {
	a.changeEngine(func() { a.cfg.Formula = !a.cfg.Formula })
	a.update(false)
}

// setPrecision sets the number of digits of a number that does not end,
// for the mode that the calculator is in.
func (a *App) setPrecision(digits int) {
	if a.mode() == calc.Programmer {
		return
	}
	a.cfg.SetModeDigits(digits)
	if len(a.eng.Text()) > 50000 || digits > 256 {
		defer waitCursor()()
	}
	a.eng.SetDigits(digits)
	a.update(false)
}

// setBits gives the numbers of the programmer mode a size in bits, or
// none with 0.
func (a *App) setBits(bits int) {
	if a.mode() == calc.Programmer {
		a.press(calc.BitsCmd(bits))
	}
}

// canLoad reports whether the formula of a line of the history can come
// back: with formula input, in a mode that has the same names.
func (a *App) canLoad(item histItem) bool {
	return a.formula != nil && item.line != nil && (item.mode == calc.Programmer) == (a.mode() == calc.Programmer)
}

// recall puts a number from the history in the display or, when the
// formula was clicked, the formula. A number that is in the display already
// gives its formula too: a click always does something.
func (a *App) recall(item histItem, formula bool) {
	if f := a.formula; f != nil && f.IsValue() && f.Cursor() == len(f.Runes()) && num.Cmp(f.Value(), item.value) == 0 {
		formula = true
	}
	if formula && a.canLoad(item) {
		a.formula.Load(*item.line)
	} else {
		a.eng.Recall(item.value)
	}
	a.update(false)
}

// addHistory is called by the calculator when a calculation is done.
func (a *App) addHistory(expression, result string, value num.Num) {
	a.addItem(expression, result, histItem{value: value})
}

// addFormula is called when a formula is worked out.
func (a *App) addFormula(expression, result string, value num.Num, line calc.Line) {
	a.addItem(tailOf(expression)+" =", result, histItem{value: value, line: &line, mode: a.mode()})
}

func (a *App) addItem(expression, result string, item histItem) {
	if a.hist == nil {
		return
	}
	radix := a.eng.Radix()
	note := ""
	if n := digitCount(result, radix); n > a.longNumber() {
		// The start of a long number, and how long it is.
		note = groupNumber(strconv.Itoa(n), 10, true, a.dec, a.sep) + " digits"
		result = result[:min(len(result), 64)]
	}
	result = a.shown(result, radix)
	if a.dec != "." {
		expression = strings.ReplaceAll(expression, ".", a.dec)
	}
	if item.line != nil && radix == 10 {
		result = calc.Raised(result)
	}
	item.expr, item.result, item.note = expression, result, note
	a.hist.Add(item)
}

// copy puts the number in the display on the clipboard: all its digits,
// without the grouping.
func (a *App) copy() {
	text := a.eng.Err()
	if a.formula != nil {
		text = a.formulaCopy()
	} else if text == "" {
		text = groupNumber(a.eng.Text(), a.eng.Radix(), false, a.dec, a.sep)
	}
	if !setClipboardText(a.wnd.Hwnd(), text) {
		beep()
	}
}

// paste types the text of the clipboard.
func (a *App) paste() {
	text, ok := clipboardText(a.wnd.Hwnd())
	if !ok {
		beep()
		return
	}
	if a.formula != nil {
		a.pasteFormula(text)
		return
	}
	keys := pasteKeys(text, a.mode(), a.eng.Radix(), []rune(a.dec)[0], []rune(a.sep)[0])
	if len(keys) == 0 {
		beep()
		return
	}
	if len(keys) > 50000 {
		defer waitCursor()()
	}
	a.direct.Paste(keys)
	a.update(false)
}
