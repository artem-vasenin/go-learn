package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

func uploadHandker(w http.ResponseWriter, r *http.Request) {
	r.ParseMultipartForm(10 << 20) // 10 MB

	file, handler, err := r.FormFile("uploadfile")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer file.Close()
	root, err := os.OpenRoot("download")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer root.Close()

	dst, err := root.Create(handler.Filename)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer dst.Close()
	_, err = io.Copy(dst, file)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func downloadHandler(res http.ResponseWriter, req *http.Request) {
	fName := req.URL.Path[len("/files/"):]
	if fName == "" {
		http.Error(res, "Не указано имя файла", http.StatusNotFound)
		return
	}
	root, err := os.OpenRoot("download")
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}
	defer root.Close()

	fPath := filepath.Base(fName)
	file, err := root.Open(fPath)
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}
	defer file.Close()
	res.Header().Set("Content-Disposition", "attachment; filename="+fPath)
	res.Header().Set("Content-Type", "application/octet-stream")
	info, err := file.Stat()
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}
	res.Header().Set("Content-Length", fmt.Sprint(info.Size()))
	_, err = io.Copy(res, file)
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}
}

func main() {
	http.HandleFunc(`GET /files/`, downloadHandler)
	http.HandleFunc(`POST /files/`, uploadHandker)
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("ошибка запуска сервера: %s\n", err.Error())
		return
	}
}
