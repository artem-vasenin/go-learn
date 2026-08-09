package console

import "fmt"

const (
	ResetC = "\033[0m"
	RedC   = "\033[31m"
	BlueC  = "\033[34m"
)

func main() {
	var mapField = [3][3]string{
		{"1", "2", "3"},
		{"4", "5", "6"},
		{"7", "8", "9"},
	}
	fmt.Println(RedC, mapField, ResetC)
	fmt.Println(BlueC, mapField, ResetC)
	fmt.Println(mapField)
}
