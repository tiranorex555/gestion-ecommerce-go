package main

import (
	"log"
	"net/http"
	"time"
)

func main() {
	api, err := nuevaAPI("datos")
	if err != nil {
		log.Fatal(err)
	}
	servidor := &http.Server{
		Addr: "127.0.0.1:8080", Handler: api.rutas(),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second,
	}
	log.Println("API E-commerce disponible en http://127.0.0.1:8080/productos")
	log.Fatal(servidor.ListenAndServe())
}
