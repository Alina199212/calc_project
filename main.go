package main

import (
	"fmt"
	"io/ioutil"
	"os"
	"regexp"
	"strconv"
	"strings"
)

func main() {
	// Проверяем аргументы командной строки
	if len(os.Args) != 3 {
		fmt.Println("Использование: go run main.go <входной_файл> <выходной_файл>")
		os.Exit(1)
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	// Читаем входной файл
	content, err := ioutil.ReadFile(inputFile)
	if err != nil {
		fmt.Printf("Ошибка чтения файла: %v\n", err)
		os.Exit(1)
	}

	// Разбиваем содержимое на строки
	lines := strings.Split(string(content), "\n")

	// Регулярное выражение для поиска выражений (например, 5+4=?)
	// Ищет: число, оператор (+ или -), число, знак =
	re := regexp.MustCompile(`^(\d+)([+\-])(\d+)=\?$`)

	// Создаём буфер для результатов
	var results []string

	// Обрабатываем каждую строку
	for _, line := range lines {
		line = strings.TrimSpace(line) // Удаляем пробелы по краям

		// Если строка пустая, пропускаем
		if line == "" {
			continue
		}

		// Проверяем, соответствует ли строка шаблону
		if re.MatchString(line) {
			// Извлекаем числа и оператор
			matches := re.FindStringSubmatch(line)

			// matches[0] - вся строка
			// matches[1] - первое число
			// matches[2] - оператор
			// matches[3] - второе число

			num1, _ := strconv.Atoi(matches[1])
			operator := matches[2]
			num2, _ := strconv.Atoi(matches[3])

			var result int

			// Вычисляем результат
			if operator == "+" {
				result = num1 + num2
			} else if operator == "-" {
				result = num1 - num2
			}

			// Формируем строку результата
			resultLine := fmt.Sprintf("%d%s%d=%d", num1, operator, num2, result)
			results = append(results, resultLine)
		}
	}

	// Объединяем результаты в одну строку
	outputContent := strings.Join(results, "\n")

	// Записываем в выходной файл (перезаписываем, если существует)
	err = ioutil.WriteFile(outputFile, []byte(outputContent), 0644)
	if err != nil {
		fmt.Printf("Ошибка записи файла: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Готово! Результаты записаны в файл: %s\n", outputFile)
	fmt.Printf("Обработано выражений: %d\n", len(results))
}
