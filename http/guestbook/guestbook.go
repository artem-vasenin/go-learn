package main

import (
	"bufio"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
)

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func getSigs(fn string) []string {
	var lines []string
	file, err := os.Open(fn)
	if os.IsNotExist(err) {
		return nil
	}
	check(err)
	defer file.Close()
	sc := bufio.NewScanner(file)
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	check(sc.Err())
	return lines
}

func hdlHome(w http.ResponseWriter, r *http.Request) {
	sigs := getSigs("db.txt")
	html, err := template.ParseFiles("home.html")
	check(err)
	err = html.Execute(w, sigs)
	check(err)
}

func hdlAddPage(w http.ResponseWriter, r *http.Request) {
	html, err := template.ParseFiles("new.html")
	check(err)
	err = html.Execute(w, nil)
	check(err)
}

func hdlAddForm(w http.ResponseWriter, r *http.Request) {
	data := r.FormValue("text")
	file, err := os.OpenFile("db.txt", os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0744)
	check(err)
	_, err = fmt.Fprintln(file, data)
	check(err)
	err = file.Close()
	check(err)
	http.Redirect(w, r, "/", http.StatusFound)
}

func main() {
	http.HandleFunc("/", hdlHome)
	http.HandleFunc("/new", hdlAddPage)
	http.HandleFunc("POST /new", hdlAddForm)
	err := http.ListenAndServe(":8080", nil)
	log.Fatal(err)
}
