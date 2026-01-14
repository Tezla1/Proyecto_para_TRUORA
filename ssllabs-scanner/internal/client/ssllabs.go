package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"ssllabs-scanner/models"
)

/*
ObtenerInfoSSL
@w err: maneja los errores , se comprueban al final para evitar lso bloqueos
@s resp.Status
 es el estatus de la respuesta de un http que debe dar 200 OK
descripcion: obtiene el modelo de la api de SslLabs que me proporcionaron y lo llama desde server.go, obtiene la url y devuelve un status
despues son manejo de errores con resp.status y err
*/

// funcion para llamar desde server.go
func ObtenerInfoSSL() (*models.SslLabsInfo, error) {
	url := "https://api.ssllabs.com/api/v2/info"

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("error al realizar GET: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API retornó status no esperado: %s", resp.Status)
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error al leer cuerpo: %w", err)
	}

	var info models.SslLabsInfo
	err = json.Unmarshal(bodyBytes, &info)
	if err != nil {
		return nil, fmt.Errorf("error al mapear JSON: %w", err)
	}

	return &info, nil
}

/*
AnalizarDominio
@s baseURL contruye la base de la url con los query parametrs que se requiere, almacena la base de la url (linea 58) agrega ?host = y agrega el dominio
@s domain agrega el dominio teniendo los query parametrs
descripcion analiza el dominio, construye la url y le añade el parametro query, le agrega el cache en on y hace una peticion de GET a ssl labs
*/

func AnalizarDominio(domain string, fromCache bool) (*models.Host, error) {
	//Construir la URL base
	baseURL := "https://api.ssllabs.com/api/v2/analyze"

	// Construir la URL completa con query parameters
	url := fmt.Sprintf("%s?host=%s", baseURL, domain)

	// Agregar parámetros según lo que queremos
	if fromCache {
		// Obtener resultados del cache si existen
		url += "&fromCache=on"
	} else {
		// Iniciar un nuevo análisis
		url += "&startNew=on"
	}

	// Hacer la petición GET a SSL Labs
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("error al realizar GET: %w", err)
	}
	defer resp.Body.Close()

	// Verificar el status code
	if resp.StatusCode != http.StatusOK {
		// Leer el body para ver el error
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API retornó status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	// Leer el cuerpo de la respuesta
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error al leer cuerpo: %w", err)
	}

	// Convertir el JSON a struct Host
	var host models.Host
	err = json.Unmarshal(bodyBytes, &host)
	if err != nil {
		return nil, fmt.Errorf("error al mapear JSON: %w", err)
	}

	// Retornar el resultado
	return &host, nil
}
