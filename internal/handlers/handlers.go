package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func RootHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "index.html")
}

func UploadHandler(w http.ResponseWriter, r *http.Request) {
	r.ParseMultipartForm(1024)
	file, header, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "Error retrieving the file", http.StatusBadRequest)
		return
	}
	defer file.Close()
	fmt.Printf("Uploaded File: %+v\n", header.Filename)
	fmt.Printf("File Size: %+v\n", header.Size)

	content, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Error reading the file", http.StatusInternalServerError)
	}

	fmt.Println(content)

	converted, err := service.ConvertString(string(content))
	if err != nil {
		http.Error(w, "Error converting string", http.StatusInternalServerError)
	}
	fmt.Println(converted)

	// Create a local file and write converted string
	err = os.WriteFile(time.Now().UTC().String(), []byte(converted), 0644)
	if err != nil {
		panic(err)
	}
	w.Write([]byte(converted))
}
