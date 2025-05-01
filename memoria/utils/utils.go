package utils

import (
	"encoding/json"
	"log"
	"net/http"
	"github.com/sisoputnfrba/tp-golang/utils/globals_structs"
)



func RecibirMessage(w http.ResponseWriter, request *http.Request) {
	decoder := json.NewDecoder(request.Body)
	log.Println("Recibiendo mensaje")
	var mensaje globals_structs.Mensaje
	err := decoder.Decode(&mensaje)
	if err != nil {
		log.Printf("Error al decodificar el mensaje: %v", err.Error())
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Error al decodificar el mensaje"))
		return
	}

	log.Printf("Mensaje recibido: %s", mensaje)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Mensaje recibido"))
}