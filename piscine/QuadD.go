package piscine

import "github.com/01-edu/z01"

func QuadD(x, y int) {
	if x <= 0 || y <= 0 {
		return
	}

	for row := 1; row <= y; row++ {
		for col := 1; col <= x; col++ {

			// Top row
			if row == 1 {
				if col == 1 {
					z01.PrintRune('A')
				} else if col == x {
					z01.PrintRune('C')
				} else {
					z01.PrintRune('B')
				}

			// Bottom row
			} else if row == y {
				if col == 1 {
					z01.PrintRune('A')
				} else if col == x {
					z01.PrintRune('C')
				} else {
					z01.PrintRune('B')
				}

			// Middle rows
			} else {
				if col == 1 || col == x {
					z01.PrintRune('B')
				} else {
					z01.PrintRune(' ')
				}
			}
		}
		z01.PrintRune('\n')
	}
}
