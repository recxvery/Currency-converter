package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func printCurrencties(currencies []string) {
	for i, k := range currencies {
		fmt.Printf("%v. %s\n", i+1, k)
	}
}

func main() {
	// Курс валют относительно 1 USD
	var rates = map[string]float64{
		"USD": 1.0,   // Доллар США
		"EUR": 0.92,  // Евро
		"RUB": 90.0,  // Российский рубль
		"JPY": 157.0, // Японская иена
		"CNY": 7.25,  // Китайский юань
		"GBP": 0.78,  // Британский фунт
		"KZT": 460.0, // Казахстанский тенге
		"TRY": 32.5,  // Турецкая лира
		"INR": 83.0,  // Индийская рупия
		"BRL": 5.12,  // Бразильский реал
		"AUD": 1.50,  // Австралийский доллар
		"CAD": 1.36,  // Канадский доллар
		"CHF": 0.89,  // Швейцарский франк
		"SEK": 10.8,  // Шведская крона
		"NOK": 10.5,  // Норвежская крона
	}

	fmt.Println("Добро пожаловать в конвертер валют!\nДоступные валюты для конвертации:")

	sliceCurrency := []string{}
	for k := range rates {
		sliceCurrency = append(sliceCurrency, k)
	}

	reader := bufio.NewReader(os.Stdin)


	printCurrencties(sliceCurrency)

	inCycle := true
	for inCycle {
		var convertedSum float64
		

		fmt.Print("\nВведите сумму в USD(если хотите прекратить конвертацию введите -1): ")
		inputSum, _ := reader.ReadString('\n')
		inputSum = strings.TrimSpace(inputSum)
		userSum, err := strconv.ParseFloat(inputSum, 64)

		if err != nil {
			fmt.Println("Ввведите корректное число")
			continue
		}

		if userSum < 0 {
			fmt.Println("Работа программы окончена")
			break
		}

		fmt.Println("Выберите номер валюты для конвертации из списка выше: ")

		inputCurrency, _ := reader.ReadString('\n')
		inputCurrency = strings.TrimSpace(inputCurrency)
		userCurrency, err := strconv.ParseInt(inputCurrency, 10, 64)



		if int(userCurrency) > len(sliceCurrency) || int(userCurrency) < 1 || err != nil {
			fmt.Println("Неправильный выбор валюты\n")
			continue
		} else {
			convertedSum = userSum * rates[sliceCurrency[int(userCurrency)-1]]
			fmt.Printf("%.2f USD = %.2f %s\n", userSum, convertedSum, sliceCurrency[int(userCurrency)-1])
		}
	}
}
