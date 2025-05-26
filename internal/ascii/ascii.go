package ascii

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

var ErrInvalidInput = errors.New("ввод должен содержать только печатные ASCII-символы (32-126) или \\n")                     // Недопустимый ввод.
var ErrInvalidBanner = errors.New("файл баннера имеет неверный формат")                                                      // Проблема с файлом баннера.
var ErrUnsupportedBanner = errors.New("неподдерживаемый баннер")                                                             // Указанный баннер не поддерживается.
var ErrTooWide = errors.New("входная строка слишком длинная, попробуйте разбить её на части или увеличить ширину терминала") // Строка слишком длинная для корректного отображения.

// bannerMap хранит отображение символов на их ASCII-представления.
type bannerMap map[rune][]string

// supportedBanners содержит список доступных баннеров.
var supportedBanners = map[string]bool{
	"standard":   true,
	"shadow":     true,
	"thinkertoy": true,
}

// maxLineLength определяет максимальную длину строки в символах (для предотвращения переноса в терминале).
const maxLineLength = 26

// Generate создаёт ASCII-арт для входной строки, используя указанный баннер.
func Generate(input, bannerName string) (string, error) {
	if !supportedBanners[bannerName] {
		return "", fmt.Errorf("generate: %w: %s", ErrUnsupportedBanner, bannerName)
	}

	processedInput := processInput(input)
	if !validateInput(processedInput) {
		return "", fmt.Errorf("generate: %w", ErrInvalidInput)
	}

	// Проверяем длину каждой строки ввода
	lines := strings.Split(processedInput, "\n")
	for _, line := range lines {
		if utf8.RuneCountInString(line) > maxLineLength { // Примерно 10 символов на rune в баннере
			return "", fmt.Errorf("generate: %w", ErrTooWide)
		}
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

// validateInput проверяет, что строка содержит только допустимые символы.
func validateInput(input string) bool {
	for _, r := range input {
		if r != '\n' && (r < 32 || r > 126) {
			return false
		}
	}
	return true
}

// loadBanner загружает файл баннера и возвращает отображение символов на их ASCII-представления.
func loadBanner(filename string) (bannerMap, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("load banner: %w", err)
	}
	defer file.Close()

	banner := make(bannerMap)
	scanner := bufio.NewScanner(file)
	currentChar := rune(32) // Начинаем с пробела
	var currentLines []string

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			if len(currentLines) > 0 {
				if len(currentLines) != 8 {
					return nil, fmt.Errorf("load banner: %w: символ %c имеет %d строк вместо 8", ErrInvalidBanner, currentChar, len(currentLines))
				}
				banner[currentChar] = currentLines
				currentChar++
				currentLines = nil
			}
			continue
		}
		currentLines = append(currentLines, line)
	}

	// Добавляем последний символ
	if len(currentLines) > 0 {
		if len(currentLines) != 8 {
			return nil, fmt.Errorf("load banner: %w: символ %c имеет %d строк вместо 8", ErrInvalidBanner, currentChar, len(currentLines))
		}
		banner[currentChar] = currentLines
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("load banner: %w", err)
	}

	if len(banner) == 0 {
		return nil, fmt.Errorf("load banner: %w: файл пуст", ErrInvalidBanner)
	}

	return banner, nil
}

// printAsciiArt преобразует входную строку в ASCII-арт, используя карту баннера.
func printAsciiArt(input string, banner bannerMap) string {
	var result strings.Builder
	lines := strings.Split(input, "\n")

	for _, line := range lines {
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

	return strings.TrimRight(result.String(), "\n") + "\n"
}
