package main

type box struct {
	origin point
	height int
	width  int
	title  string
}

type point struct {
	x int
	y int
}

func newBox(o point, height int, width int, title string) box {
	return box{
		origin: point{x: o.x, y: o.y},
		height: height,
		width:  width,
		title:  title,
	}
}

func (b box) draw() ([][]rune, error) {
	// make output
	boxArray := make([][]rune, b.width+1)
	// initialise the array
	for i := range boxArray {
		boxArray[i] = make([]rune, b.height+1)
	}

	// corners at (offset, 0), (offset+width, 0), (offset, height), (offset+width, height)
	boxArray[0][b.height] = '╭'
	boxArray[b.width][b.height] = '╮'
	boxArray[0][0] = '╰'
	boxArray[b.width][0] = '╯'

	// loop through all values and print borders
	for x := range boxArray {
		for y := range boxArray[x] {
			if boxArray[x][y] != 0 {
				// don't print over borders
				continue
			}
			// if on top or bottom line
			if y == 0 || y == b.height {
				if x != 0 {
					boxArray[x][y] = '\u2500'
					continue
				}
			}
			if x == 0 || x == b.width {
				boxArray[x][y] = '\u2502'
				continue
			}
		}
	}

	// draw the title over top of the top border
	// loop over boxArray at y = 0
	xOffset := (b.width - len(b.title)) / 2
	for x := range b.title {
		boxArray[x+xOffset][b.height] = rune(b.title[x])
	}

	//set the data here
	rate := float64(b.height-2) / float64(b.width-2)
	rate *= -1
	for x := range boxArray {
		for y := range boxArray[x] {
			if y == int(rate*float64(x)) {
				yO := y + 5
				if x < 0 || x > b.width {
					continue
				}
				if yO < 0 || yO > b.height {
					continue
				}
				boxArray[x][yO] = '⣴'
				// w.cellColour[x+2][y+2].fg = colour{r: 50, g: 150, b: 150}
				// w.cellColour[x+2][y+2].bg = colour{r: 255, g: 10, b: 100}
			}
		}
	}

	return boxArray, nil
}

func (b *box) getOrigin() point {
	return b.origin
}

func (b *box) setSize(x int, y int) {
	if x < len(b.title)+2 || y < 4 {
		return
	}
	b.height = y
	b.width = x
}

// func (b *box) newData(val float64) {
// 	time := time.Now()
// 	b.data = append(b.data, dataPoint{time, val})
// 	if val > b.maxVal {
// 		b.maxVal = val
// 	}
// 	if b.minVal > val {
// 		b.minVal = val
// 	}
// }
