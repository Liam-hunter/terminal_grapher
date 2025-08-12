package main

import (
	"fmt"

	"golang.org/x/term"
)

type window struct {
	data       [][]rune
	cellColour [][]cellColour
	fd         uintptr
	width      int
	height     int
}

type cellColour struct {
	bg colour
	fg colour
}

type colour struct {
	r int
	g int
	b int
}

// create a newWindow for rendering to a file
// usually fd would be the file descripter of stdin
// `os.Stdin.Fd()`
func newWindow(fd uintptr) (window, error) {
	// create new window
	window := window{
		data:       nil,
		cellColour: nil,
		fd:         fd,
		width:      0,
		height:     0,
	}

	// set window size
	window.updateWindowSize()

	// erase screen
	fmt.Print("\033[2J")
	// move cursor to 0,0
	fmt.Print("\033[H")
	// hide cursor
	fmt.Print("\033[?25l")

	return window, nil
}

func (w *window) close() {
	// show cursor
	fmt.Print("\033[?25h")
}

func (w *window) updateWindowSize() error {
	x, y, err := term.GetSize(int(w.fd))
	if err != nil {
		return err
	}

	nw := make([][]rune, x)
	for i := range nw {
		nw[i] = make([]rune, y)
	}

	nc := make([][]cellColour, x)
	for i := range nc {
		nc[i] = make([]cellColour, y)
	}

	w.data = nw
	w.cellColour = nc
	w.width = x
	w.height = y

	return nil
}

func (w *window) insert(b box) error {
	boxArray, err := b.draw()
	if err != nil {
		return err
	}

	bOrigin := b.getOrigin()
	if bOrigin.x < 0 || (bOrigin.x+b.width) >= w.width {
		return fmt.Errorf("object out of bounds")
	}
	if bOrigin.y < 0 || (bOrigin.y+b.height) >= w.height {
		return fmt.Errorf("object out of bounds")
	}

	for x := range boxArray {
		for y := range boxArray[x] {
			wx := x + bOrigin.x
			wy := y + bOrigin.y
			if boxArray[x][y] == 0 {
			} else {
				w.data[wx][wy] = boxArray[x][y]
				w.cellColour[wx][wy].fg = colour{r: 50, g: 150, b: 150}
				// w.cellColour[wx][wy].bg = colour{r: 255, g: 10, b: 100}
				// fmt.Print("\033[38;5;80m")
				// fmt.Print(boxArray[y][x])
			}
		}
		fmt.Print("\033[E")
	}
	return nil
}

// draw function will print the window data to
// the terminal
func (w *window) draw() {

	for x := range w.data {
		for y := range w.data[x] {
			// y is flipped as y=1 on terminal is top row
			posY := len(w.data[x]) - y

			// the origin (top left) is at 1, 1. range is from 0-(n-1)
			// move cursor
			fmt.Printf("\033[%d;%dH", posY, x)
			if w.data[x][y] == 0 {
				// reset format and print space
				fmt.Print("\x1b[0m ")
			} else {
				// change background colour
				// fmt.Printf(
				// 	"\033[48;2;%d;%d;%dm",
				// 	w.cellColour[x][y].bg.r,
				// 	w.cellColour[x][y].bg.g,
				// 	w.cellColour[x][y].bg.b,
				// )
				// change foreground colour
				fmt.Printf(
					"\033[38;2;%d;%d;%dm",
					w.cellColour[x][y].fg.r,
					w.cellColour[x][y].fg.g,
					w.cellColour[x][y].fg.b,
				)
				fmt.Print(string(w.data[x][y]))
			}
		}
	}
}

type uiElement interface {
	// receiver function to get data as array
	draw() ([][]string, error)
	getOrigin() (int, int)
}
