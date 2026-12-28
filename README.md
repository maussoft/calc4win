# calc4win

The Calculator of Windows, without converters, graphs or anything from the
internet, that also calculates with numbers of any size. Written in Go with
[Windigo](https://github.com/rodrigocfd/windigo).

It looks and works like the Calculator: a Standard, a Scientific and a
Programmer mode, the same keys and shortcuts, a history and a memory, and a
menu bar like the Calculator of old. There is no account, and nothing is sent
anywhere. The difference is under the hood. Calculator shows 16 digits, or 32
in its scientific mode, and counts in words of 64 bits in its programmer mode;
calc4win has no machine words and no floating point numbers anywhere. Every number is an exact fraction
of two whole numbers of any size, and is shown with all its digits: 100! has
158 of them, 2^4096 has 1234, and a hex number is as long as you type it.
When a number has to wrap around as it does in a processor, the programmer
mode can give its numbers 8, 16, 32, 64 or 128 bits.

If you would rather type 2×(3+4) and press Enter, as in the calculator of
GNOME, turn on [formula input](#formula-input) with Ctrl+F.

![calc4win](screenshot1.png)

## Features

- Standard mode: the four operations, %, 1/x, x², √x and ±, worked out as you
  type them (1 + 2 × 3 is 9), with = repeating the last operation. With
  formula input × goes before + here too, and there are brackets.
- Scientific mode: the order of operations (1 + 2 × 3 is 7) and brackets,
  powers and roots, logarithms, sin, cos and tan with their inverse and
  hyperbolic forms, in degrees, radians or gradians, n!, π and e, mod, |x|,
  floor and ceil, rand, numbers with an exponent (exp) and the F-E notation.
- Programmer mode: whole numbers in hex, decimal, octal and binary, shown in
  all four at once, with AND, OR, XOR, NOT, Lsh, Rsh, mod and powers. The
  numbers have no size, or one of 8, 16, 32, 64 or 128 bits. With a size
  there are also >>>, RoL, RoR, RcL and RcR, see below.
- Two ways of typing, in all modes: direct input, where every key does its
  work at once as in Calculator, and [formula input](#formula-input), where
  you type and edit a whole formula and = works it out.
- The expression above the number, and a history (Ctrl+H) of what was
  calculated; a click on a line brings its outcome back or, with formula
  input, the formula.
- A memory: MS, MR, M+, M− and MC. It is shared by the three modes.
- Copy and Paste. Copy gives all digits, without the grouping. Pasted text is
  typed in: numbers with or without grouping, a sign and an exponent, and the
  operators + - * / ^ % ( ) =. A prefix like 0x is fine in the programmer
  mode. With formula input a pasted formula can have functions too.
- Digit grouping and the decimal point of your region; View, Digit Grouping
  turns the grouping off.
- Always on Top, in the View menu.
- Follows the light and dark app mode of Windows.
- Checks for a newer release on request (Help, Check for Updates) and installs
  it, or opens the download page in a portable copy. Nothing is checked
  automatically.

Where it differs from Calculator on purpose: numbers have no fixed size unless
the programmer mode is given one, which can be 128 bits too, the shifts and
rotations are all keys and the rotations take a number of bits as Lsh and Rsh
do, the functions of the scientific mode are all on the keypad instead of in
menus, a number typed after a closing bracket multiplies (as one before an
opening bracket does), the expression stays when you change the base, and
there are no converters, no date calculation, no graphs and no currency rates.

![calc4win in dark mode](screenshot-dark1.png)

## Formula input

View, Formula Input (Ctrl+F) changes between direct and formula input. The
choice is remembered, and the number in the display goes along. Direct input
is what you start with: it works as Calculator does, with one number at a
time in the display and a function after its number.

With formula input the display is a line of text with a cursor, and works as
the one of gnome-calculator. You type a formula as it is written, and = or
Enter puts the outcome in its place:

| You type | The display  |                                                 |
| -------- | ------------ | ----------------------------------------------- |
| 1+2*3    | 1+2×3        |                                                 |
| Enter    | 7            | The formula is above it, and in the history     |
| +4       | 7+4          | An operator goes on with the outcome            |
| Enter    | 11           |                                                 |
| Enter    | 7+4          | Enter again brings the formula back, to edit it |
| Enter    | 11           |                                                 |
| 1/0      | 1÷0          | A digit starts a new formula                    |
| Enter    | 1÷0          | "Cannot divide by zero", and the 0 is selected  |
| 4        | 1÷4          | What you type replaces the selection            |

### Editing

- The arrow keys, Home, End and the mouse move the cursor, with Shift they
  select. The keys of the keypad type at the cursor as well.
- Ctrl+Z undoes every step, also = and C. Ctrl+Shift+Z does it again.
- An outcome stands for the number and not for the digits you see: 1÷3 = and
  then ×3 = is 1. It becomes plain digits when you change them.
- ± changes the sign of the number at the cursor. CE removes the number, the
  name or the operator before it.
- In the history a click on a formula brings the formula back, and a click on
  its outcome puts that at the cursor. When that outcome is in the display
  already, the formula comes back.
- MS, M+ and M− work out the formula and use its outcome, and leave the
  formula as it is. MR puts the number at the cursor.
- The standard mode has the keys ( and ) in the place of CE and 1/x.

### What a formula means

- Powers go first, then × and ÷, then + and −. 2^3^2 is 2^9 and −2^2 is −4.
- Two values next to each other multiply: 2π, 2(3+4), 3√2. This has the order
  of ×, so 1÷2(3) is 1.5.
- Brackets that are still open at the end are closed there.
- A function without brackets takes the next value only: sin 30×2 is
  (sin 30)×2, and sin 30² is (sin 30)².
- % is a percentage in the standard and the scientific mode: 100+10% is 110,
  200×10% is 20. The remainder of a division is mod there: 7 mod 3 is 1. In
  the programmer mode % is the remainder, as in C.
- The bit operators have the order that they have with direct input: 1+2 AND 3
  is (1+2) AND 3. This is not the order of gnome-calculator, which does the
  AND first. Mod has the order of ×.
- With a size in bits, a number that does not fit is an error when the formula
  is worked out.

### Names

Letters are not shortcuts with formula input: they spell names, in capitals or
not.

| In the standard and the scientific mode        |                                 |
| ---------------------------------------------- | ------------------------------- |
| sqrt, cbrt                                     | Square root, cube root          |
| sin, cos, tan                                  | In the unit of angles that is set |
| asin, acos, atan                               | Their inverses, or sin⁻¹        |
| sinh, cosh, tanh, asinh, acosh, atanh          | The hyperbolic ones             |
| ln, log                                        | Logarithms with base e and 10   |
| logbase, yroot                                 | 1024 logbase 2 is 10, 8 yroot 3 is 2 |
| abs, sgn, floor, ceil, round, int, frac        | Also \|x\| for abs              |
| dms, deg                                       | Degrees to minutes and seconds, and back |
| mod                                            | The remainder of a division     |
| pi, tau, e, rand                               | Also π and τ                    |
| ans                                            | The last outcome                |

The programmer mode has and, or, xor, not, lsh, rsh, mod, abs, sgn and ans
and, for numbers with a size, rol, ror, rcl and rcr. &, |, ~, << and >> can be
pasted; typing < or > gives Lsh or Rsh. The four bases show the number that the
cursor is at.

## Numbers

- A number is kept as a fraction of two whole numbers, so nothing is lost on
  the way: 1 ÷ 3 × 3 is 1 and 0.1 + 0.2 is 0.3.
- A whole number is shown in full, whatever its size. So is a fraction that
  ends, like 1 ÷ 1024 = 0.0009765625.
- A number that does not end, like 1 ÷ 3 or √2, is shown rounded: to 16
  digits in the standard mode and to 32 in the scientific mode, as in
  Calculator, with an exponent when it is larger or smaller than that many
  digits can show. View, Precision sets it for the mode you are in, up to
  1024 digits; the number in the display follows. Inside, 1 ÷ 3 stays a
  third.
- Roots, logarithms and the other functions give an exact number where there
  is one: √16 is 4, the cube root of −27 is −3, log 1000 is 3, sin 30° is 0.5
  and 5! is 120. Where there is none, as for √2 or sin 1, the number is worked
  out to 19 digits more than are shown, and what is left of that rounding goes
  when it cancels out: √2 × √2 − 2 is 0 and sin π is 0.
- A long number is first shown smaller. When that is not enough it is laid
  out over lines, the end at the bottom right and the digit groups under each
  other, and the mouse wheel or the arrow keys scroll it. The number of digits
  is above it.
- In the programmer mode a number has no size, until it is given one. A
  negative number then has a minus sign in every base, because there is no
  left bit to keep the sign in. The bit operators take a negative number as
  two's complement with ones without end in front: NOT 0 is −1, −1 AND FF is
  FF, and Rsh keeps the sign. A division drops its remainder.
- The key that reads "∞ bit", or View, Bits, gives the numbers a size of 8,
  16, 32, 64 or 128 bits. A number is then what a processor has: two's
  complement, where the left bit is the sign and what does not fit is
  dropped. In 8 bits 127 + 1 is −128 and 2^8 is 0. Decimal shows a number
  with its sign, the other bases show its bits: −1 is FF. With direct input a
  digit that makes a typed number too large is refused; a pasted number that does not fit is
  cut to size, as one from the memory is. ± on a number in hex, octal or
  binary gives the bits of the negative one: 5 becomes FB. With less bits a
  number loses the ones on the left, with more it keeps its sign.
- Some keys need a size to work in. >>> shifts to the right as Rsh does, but
  brings in zeros where Rsh keeps the sign: 80 Rsh 1 is C0 in 8 bits, 80 >>>
  1 is 40. RoL and RoR turn the bits around by the number that follows: what
  leaves on one side comes back on the other, so 81 RoL 1 is 3. RcL and RcR
  do so through the carry, a bit more on the left, which the display shows
  as "carry" when it is set; C and another size clear it.

![calc4win in the programmer mode](screenshot-programmer.png)

Limits to know about:

- A whole number can have 4 million bits: a million hex digits, or 1.26
  million decimal ones. Adding, multiplying, dividing and showing numbers of
  that size takes a fraction of a second, a root that comes out even about a
  second. A larger outcome becomes an approximation with an exponent, like
  1.0661218558898819681081822315214e+2525222, and in the programmer mode,
  where every digit counts, an Overflow. With a size there is no overflow.
- The denominator of a fraction can have 262,144 bits. Past that the number
  is an approximation as well, and so is the outcome of dividing two numbers
  of more than half a million bits each, unless it is whole.
- An approximation can be as large as 10 to the power 323 million, and as
  small as one divided by that. Past that it is an Overflow.
- n! is worked out in full up to 200,000!, which has 973,351 digits. For a
  larger n, and for an n that is not whole, it is an approximation.
- The functions of the scientific mode take a moment at 1024 digits.

## Keyboard

The keys are those of the Calculator. With formula input the letters are the
names of functions, and some keys differ, see the last table.

| Key                                   | Action                                   |
| ------------------------------------- | ---------------------------------------- |
| 0-9, point or comma                   | Digits, decimal point                    |
| + - * /                               | The operators                            |
| Enter or =                            | Equals                                   |
| Esc, Del, Backspace                   | C, CE, remove a digit                    |
| F9                                    | ±                                        |
| Alt+1, Alt+2, Alt+3                   | Standard, Scientific, Programmer         |
| Ctrl+H, Ctrl+Shift+D                  | History, Clear History                   |
| Ctrl+C, Ctrl+V                        | Copy, Paste                              |
| Ctrl+M, Ctrl+R, Ctrl+P, Ctrl+Q, Ctrl+L | MS, MR, M+, M−, MC                      |
| Up, Down, Page Up, Page Down          | Scroll a long number                     |
| %, R, Q, @                            | %, 1/x, x², √x (not in Programmer)       |

In the scientific mode:

| Key                                   | Action                                   |
| ------------------------------------- | ---------------------------------------- |
| ( )                                   | Brackets                                 |
| ^ or Y, Ctrl+Y                        | x to the power y, y-th root of x         |
| #, B                                  | x³, cube root                            |
| S, O, T                               | sin, cos, tan                            |
| Shift+S, Shift+O, Shift+T             | Their inverses                           |
| Ctrl+S, Ctrl+O, Ctrl+T                | sinh, cosh, tanh; with Shift the inverses |
| L, Shift+L, N                         | log, log with base y, ln                 |
| Ctrl+G, G, Ctrl+N                     | 10 to the power x, 2 to it, e to it      |
| !, vertical bar, [ ]                  | n!, absolute value, floor and ceil       |
| P, Shift+E, Shift+R                   | π, e, rand                               |
| X, V, M                               | exp, F-E, dms                            |
| F3, F4, F5                            | Degrees, radians, gradians               |

In the programmer mode:

| Key                                   | Action                                   |
| ------------------------------------- | ---------------------------------------- |
| A-F                                   | The digits of hex                        |
| F5, F6, F7, F8                        | Hex, decimal, octal, binary              |
| F4, F3, F2, F12                       | 8, 16, 32, 64 bits                       |
| &, vertical bar, ^, ~                 | AND, OR, XOR, NOT                        |
| < >                                   | Lsh, Rsh                                 |
| J, K, Shift+J, Shift+K                | RoL, RoR, RcL, RcR                       |
| %, Y, ( )                             | mod, x to the power y, brackets          |

With formula input:

| Key                                   | Action                                   |
| ------------------------------------- | ---------------------------------------- |
| Left, Right, Home, End                | Move the cursor, with Shift select       |
| Up, Down                              | To the start, the end; scroll a long formula |
| Backspace, Del                        | Remove the character before, after the cursor |
| Ctrl+A, Ctrl+X                        | Select all, cut                          |
| Ctrl+Z, Ctrl+Shift+Z                  | Undo, redo                               |
| ^ or **                               | Power, in every mode                     |
| Ctrl+0-9                              | A raised digit: 5²                       |
| Ctrl+I, Ctrl+E                        | ⁻¹, ×10 to the power                     |
| @                                     | √                                        |

## Install

Download `calc4win-<version>-amd64.msi` from the
[releases](https://github.com/maussoft/calc4win/releases) and run it. It
installs `calc4win.exe` in `%LOCALAPPDATA%\Programs\calc4win` and adds a
"calc4win" shortcut to the Start menu. It installs for the current user only,
so it does not need admin rights. Newer versions replace older ones. The
installer is signed by Maussoft B.V., see "Code signing" below.

After the install `calc4win` works in the Run box. The Calculator of Windows
stays where it is.

To use it without installing, download `calc4win-<version>-amd64.exe`
instead and run it from anywhere. It is the same program the installer
installs. For Windows on ARM there is `calc4win-<version>-arm64.exe`, a
native build that is only available as a portable exe; the installer works
there too, but runs the amd64 build emulated. The settings still go to
`%APPDATA%\calc4win`, and Check for Updates opens the download page instead of
installing.

Each release has a `SHA256SUMS` file. To check a download, compare its hash
with the one listed there, for example in PowerShell:

    Get-FileHash calc4win-<version>-amd64.exe

### Code signing

The installer and the exes are signed with a Certum code signing certificate
issued to Maussoft B.V. To check, right-click the file in Explorer, choose
Properties and open the "Digital Signatures" tab. SmartScreen may still warn
about a new release until enough people have downloaded it ("More info", "Run
anyway"). Do not run a file that is not signed by Maussoft B.V. The source and
the build script are in this repository, so you can also build the exe
yourself.

It runs on 64-bit Windows 10 and 11.

## Data

Settings (mode, direct or formula input, precision per mode, digit grouping, history, always on top,
angle unit, base, the bits of the programmer mode and the window position and
size per mode) are in
`%APPDATA%\calc4win\settings.json`.
The history and the memory are kept while the window is open and nowhere else.
The only network access is the update check you start yourself.

calc4win keeps no log. When you record a problem in bugs4win, calc4win sends to
it what you do and what it does, with pictures of its windows, until you stop the
recording. What you type in password boxes is left out.

## Build (on Linux)

Install the tools once:

    sudo apt install jq wixl msitools wine
    go install github.com/tc-hib/go-winres@latest

The icon, manifest (visual styles, DPI awareness) and version info are compiled
from `winres/` into `cmd/calc4win/rsrc_windows_<arch>.syso`, which is not
committed. `run.sh` and `release.sh` generate it.

    go test ./...
    ./run.sh

`run.sh` builds `calc4win.exe` and runs it with Wine. Wine has its own
`%APPDATA%`, so the settings there are kept apart from a real install.
`./run.sh --demo` opens it with calculations that are made up, for
screenshots: the settings are the defaults, and nothing is read or saved.
`CALC4WIN_THEME=dark ./run.sh` shows the dark colours. Wine draws the menu bar
itself, always white, and has no dark menus.

`./screenshot.sh` makes the pictures in this readme, with `--demo`
in Wine and the title bar of Windows 11 drawn around it.

The numbers and the calculator have no Windows in them, so their tests run
anywhere. `internal/num/reference_test.go` holds the outcome of every function
in 150 digits, made with [mpmath](https://mpmath.org); the tests compare all
digits that are shown, at 5 to 120 digits.

The icon is `winres/icon.svg`. After changing it, run `go run ./tools/genicon`
(needs Inkscape) to render the PNG files next to it.

## Release

    ./release.sh          # 0.1.0 -> 0.1.1 (build, the default)
    ./release.sh minor    # 0.1.1 -> 0.2.0
    ./release.sh major    # 0.2.0 -> 1.0.0
    ./release.sh msi      # only build the MSI of the current version

`release.sh` needs a clean working tree. It raises the version in
`winres/winres.json` (`file_version`, as `major.minor.build.revision`; the
revision goes up on every release), runs the tests, builds
`dist/calc4win-<version>-amd64.msi`, the portable
`dist/calc4win-<version>-amd64.exe` and `dist/calc4win-<version>-arm64.exe` and
`dist/SHA256SUMS`, commits and pushes the version bump and creates the GitHub
release with those four files. wixl cannot build an arm64 MSI, so arm64 is only
a portable exe. Besides the build tools above it needs the GitHub CLI (`gh`).
The installer is defined in `installer/calc4win.wxs`. `release.sh` signs the
exes and the MSI with [ssctl](https://github.com/mevdschee/simplysign-go) and
the Certum certificate in SimplySign; run `ssctl login` first and log in with a
token from the SimplySign mobile app. SimplySign Desktop is not needed.

## Layout

- `internal/num`: the numbers. Exact fractions and approximations on
  `math/big`, the functions, whole numbers of a size in bits, and numbers as
  text in base 2, 8, 10 and 16. No user interface, tested on any platform.
- `internal/calc`: the calculator. `engine.go` is direct input: it takes one
  key at a time and keeps the number and the expression that the display
  shows. `formula.go` is the line of formula input and `parse.go` works it
  out. No user interface, tested on any platform.
- `internal/ui`: the window. `display.go` is the number and the expression,
  `keypad.go` the keys, `history.go` the history, `app.go` the menus, the
  keyboard and the commands, `formula.go` the keys, the mouse and the
  clipboard with formula input, `theme.go` light and dark, `text.go` the grouping
  of digits and what is pasted.
- `internal/config`, `internal/update`: settings and the update check.

## Credits

How the calculator reacts to its keys follows the calculation engine of the
[Windows Calculator](https://github.com/microsoft/calculator), Copyright (c)
Microsoft Corporation, which is open source under the MIT License: an
operator that replaces the one before it, = that repeats, % that works on the
number before it, the expression that is built while you type. Formula input
was made to behave like [gnome-calculator](https://gitlab.gnome.org/GNOME/gnome-calculator),
by using it; it has no code from there. The arithmetic is not from there: it is `math/big` of Go with the functions in
`internal/num`.
