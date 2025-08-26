package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
	"unicode"
)

var layoutTranslateKeys = map[string]string{
	"q": "й", "w": "ц", "e": "у", "r": "к", "t": "е", "y": "н", "u": "г",
	"i": "ш", "o": "щ", "p": "з", "[": "х", "]": "ъ",
	"a": "ф", "s": "ы", "d": "в", "f": "а", "g": "п", "h": "р", "j": "о", "k": "л", "l": "д", ";": "ж", "'": "э", "z": "я",
	"x": "ч", "c": "с", "v": "м", "b": "и", "n": "т", "m": "ь", ",": "б", ".": "ю", "/": ".",
}

func main() {
	var (
		beforeTranslationString, afterTranslationString string
	)

	reader := bufio.NewReader(os.Stdin)
	beforeTranslationString, err := reader.ReadString('\n')
	beforeTranslationString = strings.TrimSpace(beforeTranslationString)

	if err != nil {
		log.Fatal("Произошла ошибка при чтении ввода")
	}

	for _, i := range beforeTranslationString {
		if _, ok := layoutTranslateKeys[string(i)]; ok {
			afterTranslationString += layoutTranslateKeys[string(i)]
		} else {
			afterTranslationString += isCapitalized(i)
		}
	}
	fmt.Print(afterTranslationString)

	writeFile(afterTranslationString)
}

func writeFile(s string) {

	file, err := os.OpenFile("results.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatal("Произошла ошибка при создании файла")
	}

	_, err = file.WriteString(s + "\n")

	if err != nil {
		log.Fatal("Произошла ошибка при записи результата в файл")
	}

	defer file.Close()
}

func isCapitalized(char rune) string {
	if char == unicode.ToUpper(char) && unicode.IsLetter(char) {
		fmt.Println("У")
		char = unicode.ToLower(char)
		if _, ok := layoutTranslateKeys[string(char)]; ok {
			return strings.ToUpper(layoutTranslateKeys[string(char)])
		} else {
			return string(char)
		}
	} else {
		return string(char)
	}
}

