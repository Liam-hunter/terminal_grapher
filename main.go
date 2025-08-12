package main

import (
	"fmt"
	"os"

	"golang.org/x/term"
)

func main() {
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		panic(err)
	}
	defer term.Restore(int(os.Stdin.Fd()), oldState)

	window, err := newWindow(os.Stdin.Fd())
	if err != nil {
		panic(err)
	}
	defer window.close()

	box := newBox(
		point{x: 10, y: 10},
		10,
		10,
		"hello",
	)

	b := make([]byte, 20)
	for {
		window.updateWindowSize()

		_ = window.insert(box)

		window.draw()

		_, err := os.Stdin.Read(b)
		if err != nil {
			fmt.Println(err)
			break
		}
		// check what button pressed
		switch b[0] {
		case byte('q'):
			//show cursor
			window.close()
			term.Restore(int(os.Stdin.Fd()), oldState)
			return
		case byte('j'):
			box.setSize(box.width, box.height-1)
		case byte('k'):
			box.setSize(box.width, box.height+1)
		case byte('l'):
			box.setSize(box.width+1, box.height)
		case byte('h'):
			box.setSize(box.width-1, box.height)
		case byte('J'):
			box.origin.y = box.origin.y - 1
		case byte('K'):
			box.origin.y = box.origin.y + 1
		case byte('L'):
			box.origin.x = box.origin.x + 1
		case byte('H'):
			box.origin.x = box.origin.x - 1
		}
	}
}
