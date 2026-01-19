package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
)

func main() {
	// Фиксированные текстовых файлов
	inputFile := "input.txt"
	outputFile := "output.txt"

	fmt.Printf("Входной файл: %s\n", inputFile)
	fmt.Printf("Выходной файл: %s\n", outputFile)
	

	// Проверяем наличие входного файла
	if _, err := os.Stat(inputFile); os.IsNotExist(err) {
		fmt.Printf("ОШИБКА: Файл '%s' не найден!\n", inputFile)
		fmt.Println("\nСоздайте файл input.txt в этой папке с содержимым:")
		fmt.Println("5+4=?")
		fmt.Println("9+3=?")
		fmt.Println("13+7=?")
		fmt.Println("4-2=?")
		waitExit()
		return
	}

	// Обработка файла
	processFiles(inputFile, outputFile)

	waitExit()
}

func processFiles(inputFile, outputFile string) {
	// Открываем входной файл
	input, err := os.Open(inputFile)
	if err != nil {
		fmt.Printf("ОШИБКА: %v\n", err)
		return
	}
	defer input.Close()

	// Создаем выходной файл
	output, err := os.Create(outputFile)
	if err != nil {
		fmt.Printf("ОШИБКА создания файла: %v\n", err)
		return
	}
	defer output.Close()

	// Буферизованная запись
	writer := bufio.NewWriter(output)
	defer writer.Flush()

	// Регулярное выражение
	re := regexp.MustCompile(`(\d+)\s*([+-])\s*(\d+)=\?`)
	scanner := bufio.NewScanner(input)
	count := 0

	for scanner.Scan() {
		line := scanner.Text()
		matches := re.FindStringSubmatch(line)

		if matches != nil {
			num1, _ := strconv.Atoi(matches[1])
			operator := matches[2]
			num2, _ := strconv.Atoi(matches[3])

			var result int
			if operator == "+" {
				result = num1 + num2
			} else {
				result = num1 - num2
			}

			resultLine := fmt.Sprintf("%d%s%d=%d\n", num1, operator, num2, result)
			writer.WriteString(resultLine)
			count++
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("ОШИБКА чтения: %v\n", err)
	} else {
		fmt.Printf("✓ Успешно обработано: %d выражений\n", count)
		fmt.Printf("✓ Результат сохранен в: %s\n", outputFile)
	}
}

func waitExit() {
	fmt.Print("\nНажмите Enter для выхода... ")
	bufio.NewReader(os.Stdin).ReadLine()
}
