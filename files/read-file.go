package files

import (
	"bufio"
	"fmt"
	"os"
)

func ReadLines(fName string) error {
	file, err := os.Open(fName)
	if err != nil {
		return err
	}
	defer file.Close()
	sc := bufio.NewScanner(file)
	lineNum := 1
	for sc.Scan() {
		fmt.Printf("%02d: %s\n", lineNum, sc.Text())
		lineNum++
	}
	return sc.Err()
}

func main() {
	err := ReadLines("main.go")
	if err != nil {
		fmt.Println(err)
	}
}
