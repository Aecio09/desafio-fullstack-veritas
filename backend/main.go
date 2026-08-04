package main

import (
	"flag"
	"log"
	"net/http"
	"strings"
)

func main() {
	port := flag.String("port", "8080", "porta do servidor")
	file := flag.String("file", "tasks.json", "arquivo de persistência das tarefas")
	flag.Parse()

	store := NewStore(*file)
	h := &Handlers{store: store}

	mux := http.NewServeMux()
	mux.HandleFunc("/tasks", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.list(w, r)
		case http.MethodPost:
			h.create(w, r)
		default:
			http.Error(w, "método não permitido", http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/tasks/", func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/tasks/")
		if id == "" {
			http.Error(w, "id da tarefa é obrigatório", http.StatusBadRequest)
			return
		}
		switch r.Method {
		case http.MethodPut:
			h.update(w, r, id)
		case http.MethodDelete:
			h.delete(w, r, id)
		default:
			http.Error(w, "método não permitido", http.StatusMethodNotAllowed)
		}
	})

	log.Printf("servidor rodando na porta %s", *port)
	log.Fatal(http.ListenAndServe(":"+*port, withCORS(mux)))
}

// withCORS libera o acesso do frontend em outra porta
func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
