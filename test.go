package main

// func main() {
// 	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
// 	if err != nil {
// 		fmt.Println(err)
// 		return
// 	}
// 	defer term.Restore(int(os.Stdin.Fd()), oldState)
//
// 	// erase entire screen
// 	fmt.Print("\033[2J")
// 	// home cursor
// 	fmt.Print("\033[H")
// 	// make cursor invisible and visible again
// 	fmt.Print("\033[?25l")
// 	defer fmt.Print("\033[?25h")
//
// 	time.Sleep(time.Second * 3)
//
// 	x, y, err := term.GetSize(int(os.Stdin.Fd()))
// 	if err != nil {
// 		return
// 	}
//
// 	runes := []rune{'a', 'b', 'c', 'd'}
// 	line := make([]rune, x*y)
//
// 	for _, r := range runes {
// 		for i := range line {
// 			line[i] = r
// 		}
// 		fmt.Print(string(line))
//
// 		time.Sleep(time.Second * 2)
// 	}
// }
