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

// maxLineLength определяет максимальную длину строки в символах (для предотвращения переноса в терминале).
const maxRenderedWidth = 800

// Generate создаёт ASCII-арт для входной строки, используя указанный баннер.
func Generate(input, bannerName string) (string, error) {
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

	return printAsciiArt(processedInput, banner), nil
}

// processInput заменяет "\n" в строке на символ новой строки.
func processInput(input string) string {
	return strings.ReplaceAll(input, "\\n", "\n")
}

// printAsciiArt преобразует входную строку в ASCII-арт, используя карту баннера.
func printAsciiArt(input string, banner bannerMap) string {
	if input == "" {
		return ""
	}
	var result strings.Builder
	lines := strings.Split(input, "\n")
	linesRewritten := compareLength(lines, banner)

	for _, line := range linesRewritten {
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
	}

	if hardCode(result.String()) {
		return result.String()[:len(result.String())-1]
	}
	return strings.TrimRight(result.String(), "\n") + "\n"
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
		//if i < len(line)-1 {
		totalWidth += 1
		//}
	}
	return totalWidth
}

// CompareLength of every line and cuts it if it is longer than terminal
func compareLength(input []string, banner bannerMap) []string {
	linesResult := make([]string, 0, 10)
	startOver := false
	for _, line := range input {
		indexOfCut := len(line) - 1
		for recordedWidth(line[:indexOfCut], banner) > GetTermWidth() {
			indexOfCut--
		}
		if recordedWidth(line[(indexOfCut-1):], banner) > GetTermWidth() {
			startOver = true
		}
		if indexOfCut < len(line)-1 {
			linesResult = append(linesResult, line[:indexOfCut], line[(indexOfCut-1):])
		} else if indexOfCut == len(line)-1 {
			linesResult = append(linesResult, line)
		}
	}
	if startOver {
		linesResult = compareLength(linesResult, banner)
	}
	return linesResult
}

func hardCode(s string) bool { //#\n\n\n\n case
	return strings.TrimRight(s, "\n") == ""
}
