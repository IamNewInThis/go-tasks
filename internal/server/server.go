package server

import (
	"fmt"
	tasks "hola-go/internal/task"
	"log"
	"net/http"
)

type Server struct {
	mux *http.ServeMux
}

func New(taskHandler *tasks.Handler) *Server {
	mux := http.NewServeMux()

	// Ruta de prueba
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "OK")
	})

	// Rutas de tareas
	mux.HandleFunc("/tasks", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			taskHandler.GetTasks(w, r)
		case http.MethodPost:
			taskHandler.CreateTask(w, r)
		default:
			http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		}
	})

	return &Server{
		mux: mux,
	}
}

func (s *Server) Start(port string) error {
	log.Printf("Servidor iniciado en http://localhost:%s\n", port)
	return http.ListenAndServe(":"+port, s.mux)
}
