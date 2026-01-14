package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"ssllabs-scanner/internal/client"
)

/*
Handlerinfo
@w http.ResponseWriter: envia respuestas http al cliente
@r http.Request: envia datos manejando el GET en forma de solicitud
descripcion:Obtiene la informacion de la api de ssl labs y empieza un manejo de errores
*/

func Handlerinfo(w http.ResponseWriter, r *http.Request) {

	info, err := client.ObtenerInfoSSL()
	if err != nil {
		http.Error(w, "Error interno al obtener datos: "+err.Error(), http.StatusInternalServerError)

		log.Println("Error en handlerinfo:", err)

	}
	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(info)
	if err != nil {
		log.Println("Error en marshall")

	}
}
