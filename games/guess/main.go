// Игра угадай число от 0 до 100
package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"time"
)

func logGame(txt, t string) {
	exePath, err := os.Executable()

	if err != nil {
		fmt.Println(err)
		return
	}
	exeDir := filepath.Dir(exePath)
	logDir := filepath.Join(exeDir, "log")
	err = os.MkdirAll(logDir, os.ModePerm)

	if err != nil {
		fmt.Println(err)
		return
	}
	text := txt + ": " + t + "\n"
	fName := filepath.Join(logDir, "game.log")
	f, err := os.OpenFile(fName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer f.Close()
	_, err = f.WriteString(text)
	if err != nil {
		fmt.Println(err)
	}
}

func greeting() string {
	sc := bufio.NewScanner(os.Stdin)
	fmt.Print("Напишите свое имя: ")
	sc.Scan()
	return sc.Text()
}

func main() {
	player := greeting()
	logGame("Started by "+player, time.Now().Format("2006-01-02 15:04:05"))
	const maxnum int = 100
	var cnt int
	num := rand.Intn(maxnum + 1)
	var isWin bool
	result := "Loose..."
	fmt.Printf("Введи число от 0 до %d. У тебя 10 попыток\n", maxnum)
	for cnt < 10 {
		var answ int
		fmt.Scan(&answ)
		if num == answ {
			fmt.Printf("Крутанян! %d угаданое число!", answ)
			isWin = true
			break
		} else if answ < num {
			fmt.Printf("Не-не-не! %d чето мало, пробуй еще. (попытка %d из 10)\n", answ, cnt+1)
		} else {
			fmt.Printf("Не-не-не! %d слишком дофига, пробуй еще. (попытка %d из 10)\n", answ, cnt+1)
		}
		cnt++
	}
	if cnt >= 9 && !isWin {
		fmt.Printf("\nЧисло было %d, лошара!\n", num)
	}
	if isWin {
		result = "Win!"
	}
	logGame("Ended ("+player+" is "+result+")", time.Now().Format("2006-01-02 15:04:05"))
	time.Sleep(time.Second * 3)
}
