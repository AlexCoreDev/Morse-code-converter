package main

import (
	"log"
	"net/http"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {

	logger := log.New(os.Stdout, "SERVER: ", log.LstdFlags)
	serv := server.NewServer(logger)

	if err := http.ListenAndServe(":8080", serv.HTTP.Handler); err != nil {
		log.Fatal(err)
	}

}
