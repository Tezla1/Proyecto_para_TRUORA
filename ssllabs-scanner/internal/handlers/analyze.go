package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"ssllabs-scanner/internal/client"
)

/*
HandleAnalyze
@w http.ResponseWriter: envia respuestas http al cliente
@r http.Request: envia datos manejando el GET en forma de solicitud
descripcion: obtiene los query parametrs almacenando el dominio, compara que todo este bien en su tamaño e inicia el analisis
luego se hace manejo de errores que son los mensajes que manda por si algo esta mal
*/

func HandleAnalyze(w http.ResponseWriter, r *http.Request) {
	log.Printf("Petición recibida: %s desde %s", r.URL.Path, r.RemoteAddr)

	// query parameters
	domain := r.URL.Query().Get("domain")
	cacheStr := r.URL.Query().Get("cache")

	//VALIDAR domain
	if domain == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error":   "Falta parámetro 'domain'",
			"ejemplo": "/analyze?domain=google.com",
		})
		log.Println("Error: falta parámetro domain")
		return
	}

	if len(domain) < 3 || len(domain) > 253 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Dominio inválido: longitud incorrecta",
		})
		return
	}

	cache := cacheStr == "true" || cacheStr == "1"
	log.Printf("Analizando dominio: %s (cache=%v)", domain, cache)

	// LLAMAR a AnalizarDominio
	result, err := client.AnalizarDominio(domain, cache)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"error": err.Error(),
		})
		log.Println("Error al analizar:", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(result)
	if err != nil {
		log.Println("Error en encode JSON:", err)
	}

	log.Printf("Análisis completado: %s - Status: %s", domain, result.Status)
}
