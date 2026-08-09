package files

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"
)

type LogStruct struct {
	Time string `json:"time"`
	Ip   string `json:"ip"`
	Url  string `json:"url"`
}

func main() {
	f, err := os.Open("log.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	logsCnt := make(map[string]int)
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		txt := sc.Text()
		var logItem LogStruct
		err := json.Unmarshal([]byte(txt), &logItem)
		if err != nil {
			log.Fatal(err)
		}
		logsCnt[logItem.Ip]++
	}
	for k, v := range logsCnt {
		fmt.Println(k, v)
	}

}
