package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type Task struct {
	ID        int       `json:"id"`
	Desc      string    `json:"desc"`
	Completed bool      `json:"completed"`
	CreateAt  time.Time `json:"createAt"`
}

var (
	tasks = []Task{{ID: 1, Desc: "Написать бэкенд на Go", Completed: true, CreateAt: time.Now()}, {
		ID:        2,
		Desc:      "Соединить с фронтом",
		Completed: true,
		CreateAt:  time.Now(),
	}, {
		ID:        3,
		Desc:      "Задеплоить на сервере",
		Completed: false,
		CreateAt:  time.Now(),
	}}
	mu sync.Mutex
)

func cors(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "*")
		w.Header().Set("Access-Control-Allow-Headers", "*")
		h(w, r)
	}
}

func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {

	case http.MethodGet:
		w.Header().Set("Content-Type", "application/json")

		fmt.Println("Есть обращение!")
		json.NewEncoder(w).Encode(tasks)
	case http.MethodPost:
		var newTask Task

		if err := json.NewDecoder(r.Body).Decode(&newTask); err != nil {
			http.Error(w, "Ошибка в JSON", http.StatusBadRequest)
			fmt.Println("Error", err)
			return
		}
		mu.Lock()
		newTask.ID = len(tasks) + 1
		newTask.CreateAt = time.Now()
		newTask.Completed = false
		tasks = append(tasks, newTask)
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		err := json.NewEncoder(w).Encode(newTask)
		if err != nil {
			fmt.Println("Something is wrong")
		}
		fmt.Println("Create task is success")

	case http.MethodPatch:
		//TODO

		json.NewDecoder(r.Body).Decode(&tasks)

	}
}

func main() {
	http.HandleFunc("/tasks", cors(taskHandler))

	fmt.Println("Сервер запущен на http://localhost:8080/tasks")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		panic("Что-то пошло не так")
	}

}
