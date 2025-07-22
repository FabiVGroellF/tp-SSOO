package main

import (
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/io/globals"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/io/utils"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/globals_structs"
	"github.com/sisoputnfrba/tp-2025-1c-RAMFM/shared/utils_globales"
)

func main() {
	ioName := init_configuracion(os.Args)
	globals.IoName = &ioName
	slog.Debug(fmt.Sprintf("IO %s configurado en puerto: %v", ioName, globals.IoConfig.Port_io))

	// Manda al kernel los datos del IO
	utils.RegistrarIO(globals.IoConfig.Ip_ker, globals.IoConfig.Port_ker, ioName)

	// Manejar las señales SIGINT y SIGTERM utilizando Signal Notify
    go signalHandler(ioName)

	// Configurar el servidor HTTP para recibit las peticiones del kernel
	puerto_io := strconv.Itoa(globals.IoConfig.Port_io)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /iniciar_io", utils.IniciarIOEndpoint)
	err := http.ListenAndServe(":" + puerto_io, mux)
	if err != nil {
		slog.Error(fmt.Sprintf("Error al iniciar el servidor: %v", err))
		os.Exit(1)
	}
}

func init_configuracion(args []string) string {
	// Revisa que se haya agregado el nombre del dispositivo de IO al iniciar el modulo
	if len(os.Args) < 2 {
		log.Println("Uso: ./io [nombre]")
		os.Exit(1) //
	}
	ioName := args[1]

	globals.IoConfig = utils_globales.InitConfiguracion[globals.Config]("./utils/config.json")
	utils_globales.ConfigurarLogger("io_" + ioName + ".log", globals.IoConfig.Log_level)

	return ioName
}

func signalHandler(ioName string) { // Maneja las señales de interrupción y finalización de IO
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	for {
		s := <-sigs
		slog.Debug(fmt.Sprintf("Se recibió la señal %v, en el IO: %s", s, ioName))

		// Se envia notificación al kernel de que el IO se está desconectando
		url := fmt.Sprintf("http://%s:%d/finalizar_io", globals.IoConfig.Ip_ker, globals.IoConfig.Port_ker)
		body, err := json.Marshal(globals_structs.DatosIO{
			Nombre: ioName,
			Ip: globals.IoConfig.Ip_io,
			Puerto: globals.IoConfig.Port_io,
			Ocupado: false, 
		})
		if err != nil {
			slog.Error(fmt.Sprintf("Error al codificar la desconexión del IO: %v", err))
			os.Exit(1)
		}
		slog.Debug(fmt.Sprintf("Notificando al Kernel que esta finalizando el IO %s", ioName))
		r := utils_globales.EnviarPostRequest(url, body)
		r.Body.Close()

		os.Exit(0)
	}
}
