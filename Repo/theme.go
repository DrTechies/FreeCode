package main

var (
	colBg      = [3]int{14, 13, 20}    // void behind everything
	colPanel   = [3]int{30, 28, 42}    // sidebar/chat panel fill, lighter than void
	colCard    = [3]int{38, 35, 54}    // floating dialog fill, lighter still (pops off bg)
	colShadow  = [3]int{8, 7, 12}      // drop-shadow behind cards
	colAccent  = [3]int{224, 122, 85}  // freecode rust-orange
	colAccent2 = [3]int{235, 168, 120} // lighter accent, for highlighted text on accent bg
	colOk      = [3]int{120, 210, 150}
	colErr     = [3]int{240, 95, 95}
	colDim     = [3]int{128, 126, 142}
	colText    = [3]int{235, 233, 242}
	colBorder  = [3]int{70, 66, 92} // dim border for passive panels
)

func cf(c [3]int) string { return fg(c[0], c[1], c[2]) }
func cb(c [3]int) string { return bg(c[0], c[1], c[2]) }
