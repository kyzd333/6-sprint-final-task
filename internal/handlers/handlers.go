package handlers

import (
	"app/internal/service"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

var (
	ErrIncorrectMethod = errors.New("incorrect request method")
)

func HandleMain(res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		http.Error(res, fmt.Sprintf("Неверный метод запроса: %s", req.Method),
			http.StatusMethodNotAllowed)
		return
	}

	wd, _ := os.Getwd()
	html, err := os.ReadFile(filepath.Join(wd, "index.html"))
	if err != nil {
		http.Error(res, "Ошибка при чтении файла index.html: "+err.Error(),
			http.StatusInternalServerError)
		return
	}

	_, err = res.Write(html)
	if err != nil {
		res.WriteHeader(http.StatusInternalServerError)
		return
	}

	res.Header().Set("Content-Type", "text/html; charset=utf-8")
}

func HandleUpload(res http.ResponseWriter, req *http.Request) {
	fmt.Println(req.Header.Get("Content-Type"))
	err := req.ParseMultipartForm(0)
	if err != nil {
		res.WriteHeader(http.StatusInternalServerError)
		return
	}

	file, _, err := req.FormFile("myFile")
	if err != nil {
		http.Error(res, "ошибка при получении файла: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(res, "ошибка при чтении данных из файла: "+err.Error(), http.StatusInternalServerError)
		return
	}

	var converted string
	converted, err = service.Convert(string(data))
	fmt.Println(string(converted))
	if err != nil {
		http.Error(res, "ошибка при конвертации данных: "+err.Error(), http.StatusInternalServerError)
		return
	}

	err = os.WriteFile(time.Now().UTC().String(), []byte(converted), 0755)
	if err != nil {
		http.Error(res, "ошибка при записи в локальный файл: "+err.Error(), http.StatusInternalServerError)
		return
	}

	_, err = res.Write([]byte(converted))
	if err != nil {
		res.WriteHeader(http.StatusInternalServerError)
		return
	}

	res.Header().Set("Content-Type", "text/plain; charset=utf-8")
}
