package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"sync"
)

type Task struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

type TaskInput struct {
	Title string `json:"title"`
}

var (
	mu     sync.Mutex
	tasks  = []Task{{ID: 1, Title: "Belajar Go backend", Completed: false}, {ID: 2, Title: "Belajar TypeScript frontend", Completed: true}}
	nextID = 3
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/tasks", tasksHandler)
	mux.HandleFunc("/api/tasks/", taskHandler)

	log.Println("API berjalan di http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", cors(mux)))
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		mu.Lock()
		defer mu.Unlock()
		json.NewEncoder(w).Encode(tasks)
	case http.MethodPost:
		var input TaskInput
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil || input.Title == "" {
			http.Error(w, "Title wajib diisi", http.StatusBadRequest)
			return
		}
		mu.Lock()
		task := Task{ID: nextID, Title: input.Title, Completed: false}
		nextID++
		tasks = append(tasks, task)
		mu.Unlock()
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(task)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func taskHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.URL.Path[len("/api/tasks/"):])
	if err != nil {
		http.Error(w, "ID tidak valid", http.StatusBadRequest)
		return
	}
	mu.Lock()
	defer mu.Unlock()

	for i := range tasks {
		if tasks[i].ID != id {
			continue
		}
		switch r.Method {
		case http.MethodPatch:
			tasks[i].Completed = !tasks[i].Completed
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(tasks[i])
		case http.MethodDelete:
			tasks = append(tasks[:i], tasks[i+1:]...)
			w.WriteHeader(http.StatusNoContent)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}
	http.Error(w, "Task tidak ditemukan", http.StatusNotFound)
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
