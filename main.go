package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

type Todo struct {
	ID    uint64
	Title string
	Done  bool
}

var nextID uint64

var todoList []Todo = initTodoList()

func initTodoList() []Todo {
	todos := []Todo{{ID: nextID, Title: "Learn golang!"}}
	nextID++
	return todos
}

func addTodo(title string, todos *[]Todo) Todo {
	newTodo := Todo{ID: nextID, Title: title, Done: false}
	todoList = append(todoList, newTodo)
	nextID++
	return newTodo
}

func removeTodoByID(id uint64) error {
	for i := range todoList {
		if todoList[i].ID == id {
			// Hittat! Klipp ihop listan utan detta element
			todoList = append(todoList[:i], todoList[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("Could not delete Todo with ID %d, not found", id)
}

func updateTodo(update Todo) (Todo, error) {
	for i := range todoList {
		if todoList[i].ID == update.ID {
			todoList[i].Done = update.Done
			todoList[i].Title = update.Title
			return todoList[i], nil
		}
	}
	return Todo{}, fmt.Errorf("todo with ID %d not found", update.ID)
}

func handleTodoPost(w http.ResponseWriter, r *http.Request) {
	var t Todo
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}

	t.ID = nextID
	nextID++
	todoList = append(todoList, t)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(t)
}

func handleTodoListGet(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(todoList)
}

func handleTodoPut(w http.ResponseWriter, r *http.Request) {
	var update Todo
	json.NewDecoder(r.Body).Decode(&update)
	todo, err := updateTodo(update)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
	}

	json.NewEncoder(w).Encode(todo)
}

func handleTodoDelete(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, _ := strconv.ParseUint(idStr, 10, 64)
	err := removeTodoByID(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
	}
	w.WriteHeader(http.StatusNoContent)
}

func todoHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		handleTodoListGet(w, r)
	case http.MethodPost:
		handleTodoPost(w, r)
	case http.MethodPut:
		handleTodoPut(w, r)
	case http.MethodDelete:
		handleTodoDelete(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)

	}
}

func main() {
	http.HandleFunc("/todos", todoHandler)

	fmt.Println("REST API runnin at http://localhost:8080/todos")

	http.ListenAndServe(":8080", nil)
}
