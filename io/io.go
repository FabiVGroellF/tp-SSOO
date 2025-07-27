package main

import (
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
	// Inicializacion...
	ioName := init_configuracion(os.Args)
	globals.IoName = &ioName
	puerto_io := strconv.Itoa(globals.IoConfig.Port_io)
	slog.Debug(fmt.Sprintf("IO %s configurado en puerto: %v", ioName, globals.IoConfig.Port_io))

	// Notificar a Kernel que el IO se ha iniciado
	utils.RegistrarIO(globals.IoConfig.Ip_ker, globals.IoConfig.Port_ker, ioName)

	// Hilo para manejar la desconexión del IO
    go signalHandler(ioName)
	
	// Canales
	mux := http.NewServeMux()
	mux.HandleFunc("POST /iniciar_io", utils.IniciarIOEndpoint)

	// Se activa el servidor HTTP para recibir mensajes de Kernel
	slog.Info("IO escuchando en el puerto: " + puerto_io)
	err := http.ListenAndServe(":" + puerto_io, mux)
	if err != nil {
		slog.Error(fmt.Sprintf("Error al iniciar el servidor: %v", err))
		os.Exit(1)
	}
}

// Funcion auxiliar para inicializar la configuracion del IO
func init_configuracion(args []string) string {
	if len(os.Args) < 2 {																						// Verificar que se haya pasado el nombre del IO
		log.Println("Uso: ./io [nombre]")
		os.Exit(1) //
	}
	ioName := args[1]																							// Guardar el primer argumento como nombre del IO

	configPath := "./utils/configIO1.json" 																		// Valor por defecto de la ruta del archivo de configuración
    if len(os.Args) > 2 {																						// Si se pasa la ruta al iniciar el modulo, actualizar el configPath
        configPath = os.Args[2]
    }

	globals.IoConfig = utils_globales.InitConfiguracion[globals.Config](configPath)								// Inicializar la configuración del IO
	utils_globales.ConfigurarLogger("io_" + ioName + ".log", globals.IoConfig.Log_level)						// Configurar el logger para el IO

	return ioName
}

// Funcion auxiliar para manejar desconexion del IO
func signalHandler(ioName string) {
	sigs := make(chan os.Signal, 1)																				// Canal para recibir señales
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)													    // Notificar señales de interrupción y terminación

	for {
		s := <-sigs																								// El bucle se activa al recibir una señal
		slog.Debug(fmt.Sprintf("Se recibió la señal %v, en el IO: %s", s, ioName))

		url := fmt.Sprintf("http://%s:%d/finalizar_io", globals.IoConfig.Ip_ker, globals.IoConfig.Port_ker)		// Se construye la URL para notificar al Kernel

		body := utils_globales.ConvertirAJson(globals_structs.DatosIO{											// Se crea el cuerpo de la solicitud con los datos del IO
			Nombre: ioName,
			Ip: globals.IoConfig.Ip_io,
			Puerto: globals.IoConfig.Port_io,
			Ocupado: false, 
		})
		slog.Debug(fmt.Sprintf("Notificando al Kernel que esta finalizando el IO %s", ioName))

		r := utils_globales.EnviarPostRequest(url, body)														// Se envia notificación al Kernel de que el IO se está desconectando
		r.Body.Close()
		os.Exit(0)
	}
}