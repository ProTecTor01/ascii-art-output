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

func ApplyAlignment(output string, termWidth int, alignType string, banner bannerMap) (string, error) {
	lines := strings.Split(output, "\n")
	result := make([]string, len(lines))

	for i := 0; i < len(lines); i += asciiBlockHeight {
		if i+7 >= len(lines) {
			copy(result[i:], lines[i:])
			break
		}

		maxLineWidth := len(lines[i]) + 1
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
			AlignLeft(result, lines, i)
		default:
			return "", fmt.Errorf("invalid align type: %q. Must be one of: left, right, center, justify", alignType)
		}
	}

	return strings.Join(result, "\n"), nil
}

func Justifying(str string, banner bannerMap, termWidth int) string {
	words := WordCount(str)
	if len(words) == 1 {
		return str
	}

	spaceWidth := recordedWidth(" ", banner)
	currentWidth := recordedWidth(str, banner)
	missingSpaces := (termWidth - currentWidth) / spaceWidth
	numOfGaps := len(words) - 1

	if numOfGaps == 0 || missingSpaces <= 0 {
		return str
	}

	betweenWords := missingSpaces / numOfGaps
	extraSpaces := missingSpaces % numOfGaps

	result := ""
	for i, word := range words {
		result += word
		if i < numOfGaps {
			// Distribute extra spaces starting from the left
			spacesToAdd := betweenWords + 1
			if i < extraSpaces {
				spacesToAdd++
			}
			result += strings.Repeat(" ", spacesToAdd)
		}
	}
	fmt.Println("betweenWords:", betweenWords, "extraSpaces:", extraSpaces)
	fmt.Println("result:", result)
	return result
}

// func AlignJustify(result, lines []string, i, termWidth, maxLineWidth int, banner bannerMap) {
// 	// Calculate the total padding needed
// 	fmt.Println(termWidth, maxLineWidth)
// 	totalPadding := (termWidth - maxLineWidth) / getCharWidth(' ', banner)
// 	if totalPadding <= 0 {
// 		// If no padding needed or negative, just copy the lines
// 		copy(result[i:i+8], lines[i:i+8])
// 		return
// 	}

// 	// For each of the 8 lines in this character
// 	for j := 0; j < 8; j++ {
// 		lineIndex := i + j
// 		if lineIndex >= len(lines) {
// 			continue
// 		}

// 		originalLine := lines[lineIndex]

// 		// If only one word or empty line, left align
// 		if wordCount <= 1 {
// 			result[lineIndex] = originalLine
// 			continue
// 		}

// 		// Calculate spaces to distribute
// 		totalSpaces := wordCount - 1
// 		spacePerGap := totalPadding / totalSpaces
// 		extraSpaces := totalPadding % totalSpaces
// 		fmt.Println(wordCount, totalSpaces, spacePerGap, extraSpaces)

// 		var justified strings.Builder
// 		for _, char := range originalLine {
// 			charStr := string(char)
// 			justified.WriteString(charStr)
// 		}
// 		for k := 1; k < wordCount; k++ {
// 			spaces := spacePerGap
// 			if k <= extraSpaces {
// 				spaces++
// 			}

// 			justified.WriteString(strings.Repeat(" ", spaces+1)) // +1 for the original space
// 		}

// 		// Distribute spaces between words

// 		result[lineIndex] = justified.String()
// 	}
// }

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
