package mensajes

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var actualizador = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

var clientesConectados = make(map[*websocket.Conn]bool)
var usuariosConectados = make(map[string]*websocket.Conn)

var canalDifusion = make(chan Mensaje)

func ManejarConexiones(w http.ResponseWriter, r *http.Request) {

	nickname := r.URL.Query().Get("nickname")

	if nickname == "" {
		http.Error(
			w,
			"Nickname requerido",
			http.StatusBadRequest,
		)
		return
	}

	if _, existe := usuariosConectados[nickname]; existe {
		http.Error(
			w,
			"Usuario ya conectado",
			http.StatusForbidden,
		)
		return
	}

	conexion, err := actualizador.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Error en la conexion:", err)
		return
	}

	defer conexion.Close()

	clientesConectados[conexion] = true
	usuariosConectados[nickname] = conexion

	log.Printf("%s se conectó\n", nickname)

	canalDifusion <- Mensaje{
		ID:       0,
		Emisor:   "SISTEMA",
		Receptor: "Todos",
		Contenido: fmt.Sprintf(
			"%s se ha conectado. Usuarios conectados: %d",
			nickname,
			len(usuariosConectados),
		),
		Fecha: "",
	}

	for {

		var nuevoMensaje Mensaje

		err := conexion.ReadJSON(&nuevoMensaje)

		if err != nil {

			delete(clientesConectados, conexion)
			delete(usuariosConectados, nickname)

			log.Printf("%s se desconectó\n", nickname)

			canalDifusion <- Mensaje{
				ID:       0,
				Emisor:   "SISTEMA",
				Receptor: "Todos",
				Contenido: fmt.Sprintf(
					"%s se ha desconectado. Usuarios conectados: %d",
					nickname,
					len(usuariosConectados),
				),
				Fecha: "",
			}

			break
		}

		canalDifusion <- nuevoMensaje
	}
}

func RepartirMensajes() {

	for {

		mensaje := <-canalDifusion

		for cliente := range clientesConectados {

			err := cliente.WriteJSON(mensaje)

			if err != nil {

				cliente.Close()
				delete(clientesConectados, cliente)

			}
		}
	}
}
