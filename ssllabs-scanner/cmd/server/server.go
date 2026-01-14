package main

import (
	"fmt"
	"net/http"

	"ssllabs-scanner/internal/handlers"
)

/*
main
descripcion: la func main procesa la solicitud de la app, este caso define la url de la app para usar con el GET
tambien genera el servidor con el fmt en localhost con el puerto 8080
*/

func main() {
	http.HandleFunc("/", handlers.Handlerinfo)
	http.HandleFunc("/info", handlers.Handlerinfo)
	http.HandleFunc("/analyze", handlers.HandleAnalyze)
	http.HandleFunc("/analyze/wait", handlers.HandleAnalyzeWait)

	fmt.Println("Servidor escuchando en http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Error al iniciar el servidor:", err)
	}
}
