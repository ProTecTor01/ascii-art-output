package ascii

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

const defaultTermWidth = 80

func AlignOutput(output string, termWidth int, alignType string, input string, font parse.Font) string {
	lines := strings.Split(output, "\n")
	result := make([]string, len(lines))
	inputLines := strings.Split(input, "\n")
	for i := 0; i < len(lines); i += 8 {
		if i/8+(i%8) < len(inputLines) && len(inputLines[i/8+(i%8)]) == 0 {
			result[i] = lines[i]
			i -= 7
			continue
		}
		if i+7 >= len(lines) {
			for j := i; j < len(lines); j++ {
				result[j] = lines[j]
			}
			break
		}
		inputLineIdx := i/8 + (i % 8)
		if inputLineIdx >= len(inputLines) {
			for j := 0; j < 8; j++ {
				result[i+j] = lines[i+j]
			}
			continue
		}
		inputLine := inputLines[inputLineIdx]
		if strings.TrimSpace(inputLine) == "" {
			for j := 0; j < 8; j++ {
				result[i+j] = lines[i+j]
			}
			continue
		}
		maxLineWidth := len(lines[i])
		if maxLineWidth > termWidth {
			fmt.Println("error: the width of line is longer than the width of terminal")
			os.Exit(1)
		}
		switch alignType {
		case "left":
			AlignLeft(result, lines, i)
		case "center":
			AlignCenter(result, lines, i, termWidth, maxLineWidth)
		case "right":
			AlignRight(result, lines, i, termWidth, maxLineWidth)
		case "justify":
			AlignJustify(result, lines, i, termWidth, maxLineWidth, inputLine, font)
		default:
			AlignLeft(result, lines, i)
		}
	}
	return strings.Join(result, "\n")
}

func AlignJustify(result, lines []string, i, TermWidth, maxLineWidth int, input string, font bannerMap){
	fmt.Println("hui")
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
