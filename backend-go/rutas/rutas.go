package rutas

import (
	"backend-go/mensajes"
	"net/http"
)

func ConfigurarRutas() {

	http.HandleFunc("/", Inicio)
	http.HandleFunc("/registro", Registro)
	http.HandleFunc("/login", Login)
	http.HandleFunc("/mensaje", EnviarMensaje)
	http.HandleFunc("/ws", mensajes.ManejarConexiones)
}

func Inicio(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "index.html")
}

func Registro(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Endpoint de registro"))
}

func Login(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Endpoint de login"))
}

func EnviarMensaje(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Endpoint para enviar mensajes"))
}
