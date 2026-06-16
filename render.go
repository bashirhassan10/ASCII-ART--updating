package main

import(
	"fmt"
)
func renderASCII(text string, lines []string) {
	if text == "" {
		fmt.Println()
		return
	}
	for row := 0; row < 8; row++ {
		for _, ch := range text {

			if ch < 32 || ch > 126 {
				spaceStart := (int(ch) -32) *9
				fmt.Print(lines[spaceStart+row])
				continue
			}
			start := (int(ch) -32) *9
			if start >= 0 && start+7 < len(lines) {
				fmt.Print(lines[start+row])
			}
		}
		fmt.Println()
	}
}