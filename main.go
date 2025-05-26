package main

import (
	"fmt"
	"os"

	"ASCII-ART/internal/ascii"
)

func main() {
	if len(os.Args) < 2 || len(os.Args) > 3 {
		fmt.Fprintln(os.Stderr, "Использование: go run . <строка> [баннер]")
		fmt.Fprintln(os.Stderr, "Пример: go run . \"Hello\" standard")
		fmt.Fprintln(os.Stderr, "Доступные баннеры: standard, shadow, thinkertoy")
		os.Exit(1)
	}

	input := os.Args[1]
	bannerName := "standard"
	if len(os.Args) == 3 {
		bannerName = os.Args[2]
	}

	art, err := ascii.Generate(input, bannerName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка: %v\n", err)
		os.Exit(1)
	}

	fmt.Print(art)
}
