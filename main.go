package main

import (
	"fmt"
	"strings"
)

// romanToInt конвертирует римское число в арабское (int)
func romanToInt(roman string) (int, error) {
	// Словарь соответствия римских цифр
	romanMap := map[rune]int{
		'I': 1,
		'V': 5,
		'X': 10,
		'L': 50,
		'C': 100,
		'D': 500,
		'M': 1000,
	}

	total := 0
	prevValue := 0

	// Проходим по строке справа налево
	for i := len(roman) - 1; i >= 0; i-- {
		currValue, exists := romanMap[rune(roman[i])]
		if !exists {
			return 0, fmt.Errorf("недопустимый символ: '%c'", roman[i])
		}

		// Если текущее значение меньше предыдущего - вычитаем
		if currValue < prevValue {
			total -= currValue
		} else {
			total += currValue
		}
		prevValue = currValue
	}

	return total, nil
}

func main() {
	// Примеры использования
	testCases := []string{
		"III",      // 3
		"IV",       // 4
		"IX",       // 9
		"LVIII",    // 58
		"MCMXCIV",  // 1994
		"MMXXIV",   // 2024
	}

	for _, roman := range testCases {
		result, err := romanToInt(roman)
		if err != nil {
			fmt.Printf("Ошибка: %v\n", err)
			continue
		}
		fmt.Printf("%s -> %d\n", roman, result)
	}
}
