package main

import (
	"fmt"
	"strings"
)

func JoinPrh(w []string) string {
	if len(w) == 0 {
		return ""
	}
	if len(w) == 1 {
		return w[0]
	}
	res := strings.Join(w[:len(w)-1], ", ")
	res = res + " and " + w[len(w)-1]
	return res
}

func main() {
	phrases := []string{"my parents", "a rodeo clown", "bull", "monster tracks"}
	fmt.Println("I have photo", JoinPrh(phrases))
}
