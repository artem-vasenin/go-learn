// Игра виселица. Угадываем слово за 6 попыток
package main

import (
	"bufio"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const mx int = 6

var wds = map[int8][10]string{
	4: [10]string{"пиво", "вода", "морс", "чача", "сидр", "вино", "квас", "кофе", "саке", "чага"},
	5: [10]string{"водка", "ликёр", "брага", "сироп", "смузи", "кумыс", "виски", "скотч", "спирт", "кефир"},
	6: [10]string{"бейлиз", "абсент", "компот", "коньяк", "текила", "просека", "молоко", "кисель", "сливки", "нектар"},
	7: [10]string{"сбитень", "самогон", "бальзам", "мартини", "амарето", "лимонад", "содовая", "горилка", "отвертка", "гробуля"},
	8: [10]string{"медовуха", "коктейль", "портвейн", "перцовка", "настойка", "арманьяк", "капучино", "прополис", "прополис", "прополис"},
}

// getWord Получить основное игровое слово.
func getWord() string {
	var lng int
	sc := bufio.NewScanner(os.Stdin)
	num := rand.Intn(10)
	fmt.Print("Укажите длину слова для игры (4, 5, 6, 7 или 8 букв): ")
	sc.Scan()
	lng, err := strconv.Atoi(sc.Text())
	if err != nil || (lng < 4 || lng > 8) {
		fmt.Println("Штош... не хотите указывать длину, значит укажем самое длинное слово - ловите 8 букв!")
		lng = 8
	}
	return wds[int8(lng)][num]
}

// runeInWord Поиск рун в слове.
func runeInWord(w string, r rune) bool {
	return strings.ContainsRune(w, r)
}

// rInRunes Поиск руны в списке рун.
func rInRunes(lst []rune, r rune) bool {
	var res bool
	for _, i := range lst {
		if i == r {
			res = true
			break
		}
	}
	return res
}

// drawWord Нарисовать искомое слово.
func drawWord(w string, tr []rune) {
	fmt.Println()
	for _, r := range w {
		if rInRunes(tr, r) {
			fmt.Print(strings.ToUpper(string(r)), " ")
		} else {
			fmt.Print("_", " ")
		}
	}
	fmt.Println()
	fmt.Println()
}

// getChar Запросить у пользователя букву.
func getChar() (rune, error) {
	var ch string
	sc := bufio.NewScanner(os.Stdin)
	fmt.Printf("%s", "Введите букву: ")
	sc.Scan()
	ch = sc.Text()
	if utf8.RuneCountInString(ch) != 1 {
		return 0, errors.New(("Так себе попытка. Надо вводить букву а не что попало... минус балл остряк!"))
	}
	return ([]rune(ch))[0], nil
}

// drawMan Нарисовать виселицу.
func drawMan(cnt int) {
	fmt.Println("___ \n|  |\n|  o")
	switch cnt {
	case 1:
		fmt.Println("|\n|")
	case 2:
		fmt.Println("|  |\n|")
	case 3:
		fmt.Println("| /|\n|")
	case 4:
		fmt.Println("| /|\\\n|")
	case 5:
		fmt.Println("| /|\\\n| /")
	case 6:
		fmt.Println("| /|\\\n| / \\")
	}
	fmt.Println("|")
}

// checkWin Проверка не победил ли уже пользователь.
func checkWin(w string, tr []rune) bool {
	var res bool = true
	for _, r := range w {
		if !rInRunes(tr, r) {
			res = false
			break
		}
	}
	return res
}

// game Главная игровая функция.
func game(w string, t []rune) {
	var cnt int
	for cnt < mx {
		if checkWin(w, t) {
			break
		}
		ch, err := getChar()
		if err != nil {
			fmt.Println("\n", err)
			cnt++
			drawMan(cnt)
			continue
		}
		if !strings.ContainsRune(w, ch) {
			cnt++
		}
		t = append(t, ch)
		drawWord(w, t)
		if cnt > 0 && cnt < 7 {
			drawMan(cnt)
		}
	}
	if checkWin(w, t) {
		fmt.Printf("Ура! Поздравляю с победой! Видимо пришло время выпить %v ;)", w)
	} else {
		fmt.Printf("Штош, не повело! Значит напитка %v не попить. Но ведь можно снова попытать счастья!", w)
	}
}

func main() {
	var tries []rune
	word := getWord()
	fmt.Println("Слово выбрано и у вас есть 6 попыток чтобы его угадать!")
	drawWord(word, tries)
	game(word, tries)
	time.Sleep(time.Second * 5)
}
