package client

import (
	"fmt"
	"log"
	"time"

	"ssllabs-scanner/models"
)

// Configuración
const (
	PollingInterval = 10 * time.Second
	MaxRetries      = 15
	InitialDelay    = 5 * time.Second
)

/*
AnalyzeWithPolling
@s: domain: esta inicializa un dominio como string y lo almacena, le va haciendo los procesos sin cache de analisis y verifica que
este completo el resultado, luego lo vuelve a hacer hasta que alcance el maximo de resulr¿tados posibles, segun la documentacion son 15 intentos
y un intervalo de 5 segundos entre cada intento, cada analisis con este metodo dura normalmente mas de 5 segundos o hatsa 30 dependiendo del dominio
*/

// análisis completo con polling automático
func AnalyzeWithPolling(domain string) (*models.Host, error) {
	log.Printf("Iniciando análisis completo de: %s", domain)

	//Iniciar análisis nuevo (cache=false)
	log.Printf("Iniciando análisis nuevo (cache=false)")
	result, err := AnalizarDominio(domain, false)
	if err != nil {
		return nil, fmt.Errorf("error al iniciar análisis: %w", err)
	}

	// Verificar si ya está completo (poco común pero posible)
	if result.Status == "READY" {
		log.Printf("completo")
		return result, nil
	}

	// Verificar si hubo error
	if result.Status == "ERROR" {
		return nil, fmt.Errorf("error en análisis: %s", result.StatusMessage)
	}

	log.Printf("iniciando: %s - Esperando %v antes de polling", result.Status, InitialDelay)
	time.Sleep(InitialDelay)

	// Polling hasta que termine o alcance el límite de intentos
	intentos := 0
	for intentos < MaxRetries {
		intentos++

		// Hacer petición con cache=true
		log.Printf("Peticion %d: Consultando progreso (cache=true)", intentos+1)
		result, err = AnalizarDominio(domain, true)
		if err != nil {
			log.Printf("Error en intento %d: %v", intentos, err)

			time.Sleep(PollingInterval)
			continue
		}

		// Mostrar progreso
		logProgress(result, intentos)

		// Verificar si terminó
		if result.Status == "READY" {
			log.Printf("Análisis completo después de %d intentos", intentos+1)
			return result, nil
		}

		if result.Status == "ERROR" {
			return nil, fmt.Errorf("análisis falló: %s", result.StatusMessage)
		}

		log.Printf("Esperando %v antes del siguiente intento...", PollingInterval)
		time.Sleep(PollingInterval)
	}

	return nil, fmt.Errorf("timeout: análisis no completó después de %d intentos (~%v)",
		MaxRetries,
		time.Duration(MaxRetries)*PollingInterval)
}

/*
logProgress
@s host.Status
@d intento
@d MaxRetries
descripcion: muestra el progreso de los analisis de losdiferentes logs, esto es el que da el proeso de lso grades con la estructura d elos endpoints
*/

// muestra el progreso del análisis en los logs
func logProgress(host *models.Host, intento int) {
	log.Printf("Estado: %s | Intento: %d/%d", host.Status, intento+1, MaxRetries+1)

	if len(host.Endpoints) == 0 {
		log.Printf("Sin endpoints aún")
		return
	}

	for i, endpoint := range host.Endpoints {
		grade := endpoint.Grade
		if grade == "" {
			grade = ""
		}

		log.Printf("   Endpoint %d: %s - Progreso: %d%% - Grade: %s",
			i+1,
			endpoint.IPAddress,
			endpoint.Progress,
			grade)
	}
}

/*
CalcularTiempoEstimado
descripcion: calcula el tiempo de duracion de los analisis
*/

// calcula el tiempo estimado restante
func CalcularTiempoEstimado(host *models.Host) time.Duration {
	if len(host.Endpoints) == 0 {
		return 0
	}

	// Calcular progreso promedio
	totalProgress := 0
	for _, ep := range host.Endpoints {
		totalProgress += ep.Progress
	}
	progresoPromedio := totalProgress / len(host.Endpoints)

	if progresoPromedio == 0 {
		return 0
	}

	tiempoEstimado := (100 - progresoPromedio) * 60 / 100
	return time.Duration(tiempoEstimado) * time.Second
}

/*
DebeReintentar
descripcion: define status como string y pone un codigo de status dependiendo el analisis, dependiendo de eso reintenta el analisis
*/

// determina si se debe reintentar basado en el estado
func DebeReintentar(status string) bool {
	switch status {
	case "DNS", "IN_PROGRESS":
		return true
	case "READY", "ERROR":
		return false
	default:
		// Estado desconocido, reintentar
		return true
	}
}

/*
VerificarAnalisisCompleto
descripcion: verifica el analisis completo, que tenga los endpoints completos y esten al 100
*/

// verifica si el análisis está realmente completo
func VerificarAnalisisCompleto(host *models.Host) bool {
	// Verificar status
	if host.Status != "READY" {
		return false
	}

	// Verificar que tenga endpoints
	if len(host.Endpoints) == 0 {
		return false
	}

	// Verificar que todos los endpoints estén completos
	for _, ep := range host.Endpoints {
		if ep.Progress != 100 {
			return false
		}
		if ep.Grade == "" {
			return false
		}
	}

	return true
}
