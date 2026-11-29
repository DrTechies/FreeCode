package main

var mascot = []string{
	" ▐▛███▜▌",
	"▜█████▛▘",
	" ▘▘ ▝▝",
}

// chunky 5-row block font, just the letters FREECODE needs
var wfont = map[rune][]string{
	'F': {"████", "█   ", "███ ", "█   ", "█   "},
	'R': {"███ ", "█  █", "███ ", "█ █ ", "█  █"},
	'E': {"████", "█   ", "███ ", "█   ", "████"},
	'C': {" ███", "█   ", "█   ", "█   ", " ███"},
	'O': {" ██ ", "█  █", "█  █", "█  █", " ██ "},
	'D': {"███ ", "█  █", "█  █", "█  █", "███ "},
}

func wordmarkLines(word string) []string {
	rows := make([]string, 5)
	for _, c := range word {
		g := wfont[c]
		for r := 0; r < 5; r++ {
			rows[r] += g[r] + " "
		}
	}
	return rows
}

var wordmark = wordmarkLines("FREECODE")
