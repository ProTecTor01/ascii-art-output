package ascii

import (
	"bufio"
	"fmt"
	"os"
)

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
