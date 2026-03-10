package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

var (
	ErrEmptyTitle   = errors.New("title cannot be empty")
	ErrTitleTooLong = errors.New("title cannot exceed 100 characters")
	ErrInvalidID    = errors.New("invalid ID")
)

func validateTodoTitle(title string) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return ErrEmptyTitle
	}

	if len(title) > 100 {
		return ErrTitleTooLong
	}

	return nil
}

func validateTodoID(t Todo) error {
	if t.ID == 0 {
		return ErrInvalidID
	}
	return validateTodoTitle(t.Title)
}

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
		respondError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}

	if err := validateTodoTitle(t.Title); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	created := addTodo(t.Title, &todoList)
	respondJSON(w, http.StatusCreated, created)
}

func handleTodoListGet(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(todoList)
}

func handleTodoPut(w http.ResponseWriter, r *http.Request) {
	var update Todo
	if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}

	if err := validateTodoID(update); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	todo, err := updateTodo(update)
	if err != nil {
		respondError(w, http.StatusNotFound, fmt.Sprintf("Could not update todo with ID: %d  ,does not exist", update.ID))
		return
	}
	respondJSON(w, http.StatusOK, todo)
}

func handleTodoDelete(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, _ := strconv.ParseUint(idStr, 10, 64)
	err := removeTodoByID(id)
	if err != nil {
		respondError(w, http.StatusNotFound, err.Error())
		return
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

func respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(payload); err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}

func main() {
	http.HandleFunc("/todos", todoHandler)

	fmt.Println("REST API runnin at http://localhost:8080/todos")

	http.ListenAndServe(":8080", nil)
}
