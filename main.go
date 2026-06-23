package main

import (
	"fmt"
	"learnPurple/account"
	"learnPurple/encrypter"
	"learnPurple/files"
	"learnPurple/output"

	"github.com/fatih/color"
	"github.com/joho/godotenv"
)

func prompt(text string) string {
	var res string
	output.PrintInfo(text + ": ")
	fmt.Scanln(&res)
	return res
}

func addAcc() {
	acc, err := account.NewAcc(prompt("Enter your login"), prompt("Enter your password"), prompt("Enter your URL"))
	if err != nil {
		panic(err)
	}
	acc.Draw()
}

func findAcc() {
	vault := account.NewVault(files.NewJsonDB("file.json"), *encrypter.NewEnc())
	url := prompt("Add search URL")

	arr, err := vault.FindAcc(url)
	if err != nil {
		output.PrintError("No account found")
		return
	}
	for _, v := range arr {
		v.Draw()
	}
}

func delAcc() {
	vault := account.NewVault(files.NewJsonDB("file.json"), *encrypter.NewEnc())
	url := prompt("Add search URL")

	err := vault.DelAcc(url)
	if err != nil {
		output.PrintError("No account deleted")
	}
	output.PrintWarning("Account deleted")
}

func menuPrompt(text string, col [3]int) uint8 {
	var res uint8
	color.RGB(col[0], col[1], col[2]).Println(text)
	fmt.Scanln(&res)
	return res
}

func menu(v [4]string) {
	for idx, i := range v {
		color.RGB(100, 100, 200).Printf("%v. %v \n", idx+1, i)
	}
}

func main() {
	err := godotenv.Load()
	if err != nil {
		output.PrintError("Error loading .env file")
	}

	menuMap := map[uint8]func(){1: addAcc, 2: findAcc, 3: delAcc}
Cycle:
	for {
		menu([4]string{"Add account", "Find account", "Del account", "Exit"})
		choose := menuPrompt("Choose your variant: ", [3]int{100, 200, 100})
		menuFunc := menuMap[choose]
		if menuFunc == nil {
			break Cycle
		}
		menuFunc()
	}
}
