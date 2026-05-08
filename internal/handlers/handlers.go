package handlers

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func GetHTML(w http.ResponseWriter, r *http.Request) {

	// path := filepath.Join("..", "index.html")

	// htmlPath, err := filepath.Abs(path)
	// if err != nil {
	// 	http.Error(w, "Неверный путь к html", http.StatusInternalServerError)
	// 	return
	// }

	file, err := os.ReadFile("index.html")
	if err != nil {
		http.Error(w, "Не удалось прочитать html файл", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write(file)

}

func UploadHTML(w http.ResponseWriter, r *http.Request) {

	file, header, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer file.Close()

	buf, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Ошибка чтения файла index.html", http.StatusInternalServerError)
		return
	}

	resultConvertHtml, err := service.CheckCode(string(buf))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// создание имени для результата конвертации
	nameTime := time.Now().UTC().String()
	ext := filepath.Ext(header.Filename)
	fileName := nameTime + ext

	// создание и запись файла с результатом конвертации
	err = os.WriteFile(fileName, []byte(resultConvertHtml), 0755)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(resultConvertHtml))
}
