package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"ssllabs-scanner/internal/client"
	"ssllabs-scanner/models"
)

/*
HandleAnalyzeWait
@w http.ResponseWriter: envia respuestas http al cliente
@r http.Request: envia datos manejando el GET en forma de solicitud
descripcion: obtiene los query parametrs almacenando el dominio, compara que todo este bien en su tamaño e inicia el analisis
luego se hace manejo de errores que son los mensajes que manda por si algo esta mal
*/

func HandleAnalyzeWait(w http.ResponseWriter, r *http.Request) {
	log.Printf("🔄 [POLLING] Petición recibida: %s desde %s", r.URL.Path, r.RemoteAddr)

	// OBTENER query parameter
	domain := r.URL.Query().Get("domain")

	if domain == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error":   "Falta parámetro 'domain'",
			"ejemplo": "/analyze/wait?domain=google.com",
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

	log.Printf("🔄 Iniciando análisis COMPLETO (con polling): %s", domain)

	result, err := client.AnalyzeWithPolling(domain)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"error": err.Error(),
		})
		log.Printf("Error en polling: %v", err)
		return
	}

	if !client.VerificarAnalisisCompleto(result) {
		log.Printf("Advertencia: incompleto para: %s", domain)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	err = json.NewEncoder(w).Encode(result)
	if err != nil {
		log.Println("Error en encode JSON:", err)
	}

	grades := getGradesFromResult(result)
	log.Printf("Análisis completo: %s - Grades: %s", domain, grades)
}

/*
getGradesFromResult
descripcion: en este obtiene los resultados en especifoco de los grade de los endpoint
*/

// obtiene los grades de todos los endpoints
func getGradesFromResult(result *models.Host) string {
	if len(result.Endpoints) == 0 {
		return "N/A"
	}

	grades := []string{}
	for _, ep := range result.Endpoints {
		if ep.Grade != "" {
			grades = append(grades, ep.Grade)
		}
	}

	if len(grades) == 0 {
		return "Pendiente"
	}

	return strings.Join(grades, ", ")
}
