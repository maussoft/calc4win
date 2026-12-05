//go:build windows

package ui

// Formula input: what the keyboard, the mouse and the clipboard do to the
// formula in the display.

import (
	"strings"

	"github.com/mevdschee/calc4win/internal/calc"
	"github.com/rodrigocfd/windigo/co"
)

// typeFormula handles a character from the keyboard.
func (a *App) typeFormula(ch rune) {
	f := a.formula
	if ch < 32 && ch != '\r' && ch != '\b' && ch != 0x1B || ch == '\b' && keyDown(co.VK_CONTROL) {
		if !keyDown(co.VK_CONTROL) {
			return
		}
		switch ch + 'a' - 1 {
		case 'a':
			f.SelectAll()
			a.update(true)
		case 'e':
			a.press(calc.Exp)
		case 'i':
			if a.mode() != calc.Programmer {
				a.press(calc.Recip)
			}
		case 'x':
			a.copy()
			if start, end := f.Selection(); start == end {
				f.SelectAll()
			}
			f.Delete()
			a.update(true)
		}
		return
	}
	// Numbers of a million digits take a moment.
	if len(f.Runes()) > 50000 {
		defer waitCursor()()
	}
	if !f.Type(ch) {
		return
	}
	a.update(false)
	if c, ok := charKey(ch, a.mode(), a.eng.Radix(), false); ok && ch != '^' && !(ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z') {
		a.pad.Flash(c)
	}
}

// moveFormula handles the keys that move the cursor and the ones that only
// formula input has. It reports whether it was one of those.
func (a *App) moveFormula(vk co.VK) bool {
	f := a.formula
	shift := keyDown(co.VK_SHIFT)
	switch vk {
	case co.VK_LEFT:
		f.Move(-1, shift)
	case co.VK_RIGHT:
		f.Move(1, shift)
	case co.VK_UP, co.VK_DOWN:
		if a.disp.Scrolls() {
			return false
		}
		if vk == co.VK_UP {
			f.MoveTo(0, shift)
		} else {
			f.MoveTo(len(f.Runes()), shift)
		}
	case co.VK_HOME:
		f.MoveTo(0, shift)
	case co.VK_END:
		f.MoveTo(len(f.Runes()), shift)
	case co.VK_DELETE:
		f.Delete()
	default:
		// Ctrl with a digit raises it. AltGr is Ctrl and Alt, and gives a
		// character of its own.
		if vk < '0' || vk > '9' || !keyDown(co.VK_CONTROL) || keyDown(co.VK_MENU) {
			return false
		}
		f.Superscript(int(vk - '0'))
	}
	a.update(true)
	return true
}

// clickFormula puts the cursor where the mouse is.
func (a *App) clickFormula(at int, selecting bool) {
	if selecting && at == a.formula.Cursor() {
		return
	}
	a.formula.MoveTo(at, selecting)
	a.update(true)
}

func (a *App) undo(step func(*calc.Formula)) {
	if a.formula != nil {
		step(a.formula)
		a.update(true)
	}
}

// formulaCopy returns the selection, or all of the formula. An outcome is
// written as other programs read it, with e for an exponent.
func (a *App) formulaCopy() string {
	f := a.formula
	if start, end := f.Selection(); start == end || end-start == len(f.Runes()) {
		if text, ok := f.Number(); ok {
			return groupNumber(text, f.Radix(), false, a.dec, a.sep)
		}
	}
	return strings.NewReplacer("−", "-", ".", a.dec).Replace(f.Selected())
}

// pasteFormula puts the text of the clipboard at the cursor.
func (a *App) pasteFormula(text string) {
	f := a.formula
	start, end := f.Selection()
	alone := end-start == len(f.Runes()) || f.IsValue() && f.Cursor() == len(f.Runes())
	text, solve := pasteFormula(text, a.mode(), f.Radix(), []rune(a.dec)[0], []rune(a.sep)[0], alone)
	if text == "" {
		beep()
		return
	}
	if len(text) > 50000 {
		defer waitCursor()()
	}
	f.Insert(text)
	if solve {
		f.Process(calc.Equals)
	}
	a.update(!solve)
}
