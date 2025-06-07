package ascii

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

const asciiBlockHeight = 8
const defaultTermWidth = 80

func ApplyAlignment(output string, termWidth int, alignType string, font bannerMap, inputLines []string) (string, error) {
	lines := strings.Split(output, "\n")
	result := make([]string, len(lines))

	for i := 0; i < len(lines); i += asciiBlockHeight {
		if i+7 >= len(lines) {
			copy(result[i:], lines[i:])
			break
		}

		maxLineWidth := len(lines[i])
		if maxLineWidth > termWidth {
			return "", fmt.Errorf("line width (%d) exceeds terminal width (%d), cannot apply alignment", maxLineWidth, termWidth)
		}

		switch alignType {
		case "left":
			AlignLeft(result, lines, i)
		case "center":
			AlignCenter(result, lines, i, termWidth, maxLineWidth)
		case "right":
			AlignRight(result, lines, i, termWidth, maxLineWidth)
		case "justify":
			AlignJustify(result, lines, i, font, inputLines, termWidth)
		default:
			return "", fmt.Errorf("invalid align type: %q. Must be one of: left, right, center, justify", alignType)
		}
	}

	return strings.Join(result, "\n"), nil
}

func AlignJustify(result, lines []string, i int, font bannerMap, inputLines []string, termWidth int) {

}

func AlignLeft(result, lines []string, i int) {
	copy(result[i:i+8], lines[i:i+8])
}

func AlignCenter(result, lines []string, i, termWidth, maxLineWidth int) {
	pad := (termWidth - maxLineWidth) / 2
	if pad < 0 {
		pad = 0
	}
	for j := 0; j < 8; j++ {
		result[i+j] = strings.Repeat(" ", pad) + lines[i+j]
	}
}

func AlignRight(result, lines []string, i, termWidth, maxLineWidth int) {
	pad := termWidth - maxLineWidth
	if pad < 0 {
		pad = 0
	}
	for j := 0; j < 8; j++ {
		result[i+j] = strings.Repeat(" ", pad) + lines[i+j]
	}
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
