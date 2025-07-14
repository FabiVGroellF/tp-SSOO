package utils_globales

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"os"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/globals_structs"
)

func InitConfiguracion[Config any](filepath string) *Config {
	// Inicializa la configuración del sistema
	var Configuracion *Config

	configFile, err := os.Open(filepath)
	if err != nil {
		slog.Error(fmt.Sprintf("Error al abrir el archivo de configuración: %v", err))
	}

	defer configFile.Close()
	decoder := json.NewDecoder(configFile)
	decoder.Decode(&Configuracion)

	return Configuracion
}

func EnviarMensaje(ip string, puerto int, mensajeTXT string) {
	// Crear el mensaje a enviar
	mensaje := globals_structs.Mensaje{Mensaje: mensajeTXT}
	body, err := json.Marshal(mensaje)
	if err != nil {
		slog.Error(fmt.Sprintf("Error al codificar el mensaje: %v", err))
	}

	// Enviar el mensaje a la dirección IP y puerto especificados
	url := fmt.Sprintf("http://%s:%v/recibir_mensaje", ip, puerto)
	response, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		slog.Error(fmt.Sprintf("Error al enviar el mensaje: %v", err))
	}
	defer response.Body.Close()

	// Leer la respuesta del servidor
	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		slog.Error(fmt.Sprintf("Error al leer la respuesta: %v", err))
	}

	// Log de la respuesta
	slog.Debug(fmt.Sprintf("Mensaje enviado a %s:%v, respuesta: %s status: %s", ip, puerto, responseBody, response.Status))
}

func RecibirMessage(w http.ResponseWriter, request *http.Request) {
	decoder := json.NewDecoder(request.Body)
	slog.Debug("Recibiendo mensaje")
	var mensaje globals_structs.Mensaje
	err := decoder.Decode(&mensaje)
	if err != nil {
		log.Printf("Error al decodificar el mensaje: %v", err.Error())
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Error al decodificar el mensaje"))
		return
	}

	slog.Debug(fmt.Sprintf("Mensaje recibido: %s", mensaje))

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Mensaje recibido"))
}

func ConfigurarLogger(filepath string, nivel string) {
	logFile, err := os.OpenFile(filepath, os.O_CREATE|os.O_APPEND|os.O_RDWR, 0666)
	if err != nil {
		panic(err)
	}
	mw := io.MultiWriter(os.Stdout, logFile)
	var level slog.Level
	switch nivel {
	case "DEBUG":
		level = slog.LevelDebug
	case "INFO":
		level = slog.LevelInfo
	case "WARN":
		level = slog.LevelWarn
	case "ERROR":
		level = slog.LevelError
	default:
		level = slog.LevelInfo
	}
	// Configure handler options with the selected level
	opts := &slog.HandlerOptions{
		Level: level,
	}
	handlers := slog.NewTextHandler(mw, opts)
	slog.SetDefault(slog.New(handlers))
	log.SetOutput(mw)
}

func EnviarPostRequest(url string, body []byte) *http.Response {
	response, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		slog.Error(fmt.Sprintf("Error al enviar la solicitud POST: %v", err))
	}
	return response
}

func EnviarGetRequest(url string) *http.Response {
	response, err := http.Get(url)
	if err != nil {
		slog.Error(fmt.Sprintf("Error al enviar la solicitud POST: %v", err))
	}
	return response
}

func ConvertirAJson(data interface{}) []byte {
	jsonData, err := json.Marshal(data)
	if err != nil {
		slog.Error(fmt.Sprintf("Error al convertir a JSON: %v", err))
	}
	return jsonData
}
