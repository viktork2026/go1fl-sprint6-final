package handlers

import (
	"bytes"
	"net/http"
	"os"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func GetRoot(w http.ResponseWriter, r *http.Request) {
	content, err := os.ReadFile("index.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	w.Write(content)
}

func PostUpload(w http.ResponseWriter, r *http.Request) {
	file, _, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	buff := &bytes.Buffer{}
	if _, err := buff.ReadFrom(file); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	uploadedText := buff.String()
	convertedText := service.ConvertBetweenMorseAndText(uploadedText)

	dirname := "uploads"
	var perm os.FileMode = 0o755

	if err := os.MkdirAll(dirname, perm); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	root, err := os.OpenRoot(dirname)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer root.Close()

	filename := time.Now().UTC().Format("2006.01.02 15.04.05.000.txt")

	f, err := root.Create(filename)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer f.Close()

	buff = bytes.NewBufferString(convertedText)

	if _, err := f.Write(buff.Bytes()); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Write(buff.Bytes())
}
