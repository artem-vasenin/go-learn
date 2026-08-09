package main

import "fmt"

const (
	Reset = "\033[0m"
	Red   = "\033[31m"
	Blue  = "\033[34m"
)

func main() {
	player := false
	var win string
	var cnt int

	var mapField = [3][3]string{
		{"1", "2", "3"},
		{"4", "5", "6"},
		{"7", "8", "9"},
	}

	for cnt <= 9 {
		if cnt == 9 {
			whoWin(win)
			break
		}
		fmt.Print("\033[H\033[2J")
		whichStep(player)
		printMap(mapField)
		fmt.Println("Введите цифру вашего хода:")
		step := getPlayerCellNumber(mapField)
		mapField = makeMove(mapField, step, player)
		if hasWinner(mapField) {
			fmt.Print("\033[H\033[2J")
			if player {
				win = "O"
			} else {
				win = "X"
			}

			printMap(mapField)
			whoWin(win)
			again := newGame()
			if again {
				cnt = 0
				player = false
				win = ""
				mapField = [3][3]string{
					{"1", "2", "3"},
					{"4", "5", "6"},
					{"7", "8", "9"},
				}
				continue
			} else {
				break
			}
		}
		player = !player
		cnt++
	}
}

func whoWin(win string) {
	if win == "X" {
		fmt.Println("Крестики победили!")
	} else if win == "O" {
		fmt.Println("Нолики победили!")
	} else {
		fmt.Println("Ничья!")
	}
}

func newGame() bool {
	fmt.Println("Начать новую игру? (y/n)")
	var input string
	fmt.Scanln(&input)
	if input == "y" {
		return true
	}
	return false
}

func whichStep(p bool) {
	if !p {
		fmt.Println("Ходят крестики")
	} else {
		fmt.Println("Ходят нолики")
	}
}

func getPlayerCellNumber(mapField [3][3]string) string {
	for {
		var num string
		fmt.Scan(&num)
		if len(num) != 1 || num[0] < '1' || num[0] > '9' {
			fmt.Println("Неверный ввод. Пожалуйста, введите цифру от 1 до 9.")
			continue
		}
		if !isMoveCorrect(mapField, num) {
			fmt.Println("Неверный ввод. Пожалуйста, введите цифру пустой ячейки.")
			continue
		}
		return num
	}
}

func makeMove(mapField [3][3]string, cellNumber string, isZeroNow bool) [3][3]string {
	for k, v := range mapField {
		for kk, vv := range v {
			if vv == cellNumber {
				if isZeroNow {
					mapField[k][kk] = "O"
				} else {
					mapField[k][kk] = "X"
				}
			}
		}
	}
	return mapField
}

func isMoveCorrect(mapField [3][3]string, cellNumber string) bool {
	var res bool
	for _, v := range mapField {
		for _, vv := range v {
			if vv == cellNumber {
				res = true
			}
		}
	}
	return res
}

func printMap(mapField [3][3]string) {
	for i := range 3 {
		for j := range 3 {
			ch := mapField[i][j]
			if ch == "O" {
				fmt.Print(Red, ch, Reset, " ")
				continue
			}
			if ch == "X" {
				fmt.Print(Blue, ch, Reset, " ")
				continue
			}
			fmt.Print(mapField[i][j], " ")
		}
		fmt.Println()
	}
}

func hasWinner(mapField [3][3]string) bool {
	if (mapField[0][0] == "O" && mapField[0][1] == "O" && mapField[0][2] == "O") || (mapField[0][0] == "X" && mapField[0][1] == "X" && mapField[0][2] == "X") {
		return true
	}
	if (mapField[1][0] == "O" && mapField[1][1] == "O" && mapField[1][2] == "O") || (mapField[1][0] == "X" && mapField[1][1] == "X" && mapField[1][2] == "X") {
		return true
	}
	if (mapField[2][0] == "O" && mapField[2][1] == "O" && mapField[2][2] == "O") || (mapField[2][0] == "X" && mapField[2][1] == "X" && mapField[2][2] == "X") {
		return true
	}
	if (mapField[0][0] == "O" && mapField[1][1] == "O" && mapField[2][2] == "O") || (mapField[0][0] == "X" && mapField[1][1] == "X" && mapField[2][2] == "X") {
		return true
	}
	if (mapField[2][0] == "O" && mapField[1][1] == "O" && mapField[0][2] == "O") || (mapField[2][0] == "X" && mapField[1][1] == "X" && mapField[0][2] == "X") {
		return true
	}
	if (mapField[0][0] == "O" && mapField[1][0] == "O" && mapField[2][0] == "O") || (mapField[0][0] == "X" && mapField[1][0] == "X" && mapField[2][0] == "X") {
		return true
	}
	if (mapField[0][1] == "O" && mapField[1][1] == "O" && mapField[2][1] == "O") || (mapField[0][1] == "X" && mapField[1][1] == "X" && mapField[2][1] == "X") {
		return true
	}
	if (mapField[0][2] == "O" && mapField[1][2] == "O" && mapField[2][2] == "O") || (mapField[0][2] == "X" && mapField[1][2] == "X" && mapField[2][2] == "X") {
		return true
	}
	return false
}
