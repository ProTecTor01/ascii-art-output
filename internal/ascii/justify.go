package ascii

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
)

const defaultTermWidth = 80

func AlignJustify(lines []string) {

}

func GetTermWidth() int {
	cmd := exec.Command("stty", "size")
	cmd.Stdin = os.Stdin
	out, err := cmd.Output()
	if err != nil {
		return defaultTermWidth
	}
	parts := strings.Split(strings.TrimSpace(string(out)), " ")
	if len(parts) != 2 {
		return defaultTermWidth
	}
	// первый аргумент высота, второй ширина
	width, err := strconv.Atoi(parts[1])
	if err != nil {
		return defaultTermWidth
	}
	return width
}

func getCharWidth(char rune, font bannerMap) int {
	return len(font[char][0])
}
