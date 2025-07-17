package ascii

import (
	"fmt"
	"path/filepath"
	"strings"
)

// bannerMap хранит отображение символов на их ASCII-представления.
type bannerMap map[rune][]string

// supportedBanners содержит список доступных баннеров.
var supportedBanners = map[string]bool{
	"standard":   true,
	"shadow":     true,
	"thinkertoy": true,
}

// Generate создаёт ASCII-арт для входной строки, используя указанный баннер.
func Generate(input, bannerName string, alignFlag string) (string, error) {
	if !supportedBanners[bannerName] {
		return "", fmt.Errorf("generate: %w: %s", ErrUnsupportedBanner, bannerName)
	}

	processedInput := processInput(input)
	if !validateInput(processedInput) {
		return "", fmt.Errorf("generate: %w", ErrInvalidInput)
	}

	bannerPath := filepath.Join("banners", bannerName+".txt")
	banner, err := loadBanner(bannerPath)
	if err != nil {
		return "", fmt.Errorf("generate: %w", err)
	}

	return printAsciiArt(processedInput, banner, alignFlag), nil
}

// processInput заменяет "\n" в строке на символ новой строки.
func processInput(input string) string {
	return strings.ReplaceAll(input, "\\n", "\n")
}

// printAsciiArt преобразует входную строку в ASCII-арт, используя карту баннера.
func printAsciiArt(input string, banner bannerMap, alignFlag string) string {
	if input == "" {
		return ""
	}
	var result strings.Builder
	var resultToString string
	lines := strings.Split(input, "\n")
	linesRewritten := cutWords(lines, banner)

	termWidth := GetTermWidth()
	for i, line := range linesRewritten {
		if alignFlag == "justify" && i == len(linesRewritten)-1 {
			line = Justifying(line, banner, termWidth)
		}
		if line == "" {
			result.WriteString("\n")
			continue
		}
		// Для каждой из 8 строк ASCII-арта
		for i := 0; i < 8; i++ {
			for j, char := range line {
				art, exists := banner[char]
				if !exists || i >= len(art) {
					result.WriteString(strings.Repeat(" ", 6))
				} else {
					result.WriteString(art[i])
				}
				// Добавляем один пробел между символами, кроме последнего
				if j < len(line)-1 {
					result.WriteString(" ")
				}
			}
			result.WriteString("\n")
		}
		resultToString, _ = ApplyAlignment(result.String(), termWidth, alignFlag, banner)
	}

	if hardCode(result.String()) {
		return result.String()[:len(resultToString)-1]
	}
	return strings.TrimRight(resultToString, "\n") + "\n"
}

func recordedWidth(line string, banner bannerMap) int {
	totalWidth := 0
	for _, char := range line {
		art, exists := banner[char]
		if !exists || len(art) == 0 {
			totalWidth += 6 // fallback width for unknown chars
		} else {
			totalWidth += len(art[0])
		}
		// Add space between characters except after the last one
		totalWidth += 1
	}
	return totalWidth
}

func cutWords(input []string, banner bannerMap) []string {
	linesResult := make([]string, 0, len(input)*2) // Potentially double if split
	termWidth := GetTermWidth()

	for _, line := range input {
		// Keep processing the line while it exceeds terminal width
		for len(line) > 0 {
			if recordedWidth(line, banner) <= termWidth {
				linesResult = append(linesResult, line)
				break
			}

			// Find max prefix that fits
			cutIndex := len(line)
			for i := 1; i <= len(line); i++ {
				if recordedWidth(line[:i], banner) > termWidth {
					cutIndex = i - 1
					break
				}
			}
			if cutIndex <= 0 {
				// Can't cut safely; break one character to prevent infinite loop
				cutIndex = 1
			}
			linesResult = append(linesResult, line[:cutIndex])
			line = line[cutIndex:]
		}
	}
	return linesResult
}

func hardCode(s string) bool { //#\n\n\n\n case
	return strings.TrimRight(s, "\n") == ""
}

func WordCount(s string) []string {
	// Trim leading and trailing whitespace
	s = strings.Trim(s, " ")
	if s == "" {
		return nil
	}
	words := strings.Split(s, " ")

	return words
}
