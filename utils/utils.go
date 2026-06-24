package utils

import "fmt"

func Raise(err error) {
	if err != nil {
		panic(err.Error())
	}
}

func GetErr(err error, msg string) {
	var errMsg string
	if msg == "" {
		errMsg = err.Error()
	} else {
		errMsg = msg
	}

	if err != nil {
		fmt.Println(errMsg, err.Error())
	}
}
