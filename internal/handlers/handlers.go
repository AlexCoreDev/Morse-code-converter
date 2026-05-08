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

	path := filepath.Join("..", "index.html")

	htmlPath, err := filepath.Abs(path)
	if err != nil {
		http.Error(w, "Неверный путь к html", http.StatusInternalServerError)
		return
	}

	file, err := os.ReadFile(htmlPath)
	if err != nil {
		http.Error(w, "Не удалось прочитать html файл", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write(file)

}

func UploadHTML(w http.ResponseWriter, r *http.Request) {
	// создание пути к файлу html.index
	path := filepath.Join("..", "index.html")
	htmlPath, err := filepath.Abs(path)
	if err != nil {
		http.Error(w, "Неверный путь к index.html", http.StatusInternalServerError)
		return
	}

	// открыnтие файла html.index
	file, err := os.Open(htmlPath)
	if err != nil {
		http.Error(w, "Не удалось открыть index.html", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// чтение файла html.index
	buf, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Ошибка чтения файла index.html", http.StatusInternalServerError)
		return
	}

	// конвертация содержимого html.index в азбуку морзе
	resultConvertHtml, err := service.CheckCode(string(buf))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// создание имени для результата конвертации
	nameTime := time.Now().UTC().String()
	ext := filepath.Ext("index.html")
	fileName := nameTime + ext

	// создание и запись файла с результатом конвертации
	err = os.WriteFile(fileName, []byte(resultConvertHtml), 0755)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(resultConvertHtml))
}
