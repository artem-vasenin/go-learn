package main

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

func main() {
	client := &http.Client{
		Timeout: 1 * time.Second,
	}
	req, err := client.Get("http://localhost:8080/?header=Accept-Language")
	if err != nil {
		fmt.Println(err)
	}
	data, err := io.ReadAll(req.Body)
	if err != nil {
		fmt.Println(err)
	}
	defer req.Body.Close()
	h := req.Header.Get("Accept-Language")
	fmt.Printf("%s\n%s", data, h)
	//fmt.Printf("%#v", req)
}
