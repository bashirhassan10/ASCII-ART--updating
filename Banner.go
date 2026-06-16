package main

import(
	"fmt"
	"os"
	"strings"
)
func loadBanner() []string {
	banner := "standard.txt"
	if len(os.Args) == 3 {
		banner = os.Args[2] + ".txt"
	}
	content, err := os.ReadFile(banner)
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
	if len(content) == 0 {
		fmt.Println("empty file")
		os.Exit(1)
	}
	clean := strings.TrimRight(string(content), "\n")
	lines := strings.Split(clean, "\n")

	if len(lines) != 855 {
		fmt.Println("invalid banner file")
		os.Exit(1)
	}
	return lines
}