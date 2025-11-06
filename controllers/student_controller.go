package controllers

import (
	"encoding/json"
	"net/http"
	"rest-api/models"
	"rest-api/repositories"
	"rest-api/services"
	"strconv"
	"strings"
)

type StudentController struct {
	service *services.StudentService
}

func NewStudentController(service *services.StudentService) *StudentController {
	return &StudentController{service: service}
}

func (c *StudentController) HandleStudents(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		c.handleGetAll(w, r)
	case http.MethodPost:
		c.handleCreate(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (c *StudentController) HandleStudent(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/students/")
	id, err := strconv.Atoi(path)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		c.handleGetByID(w, r, id)
	case http.MethodPut:
		c.handleUpdate(w, r, id)
	case http.MethodDelete:
		c.handleDelete(w, r, id)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (c *StudentController) handleGetAll(w http.ResponseWriter, r *http.Request) {
	queryParams := r.URL.Query()

	// Якщо є query parameters, використовуємо фільтрацію
	if len(queryParams) > 0 {
		filter := repositories.ParseStudentFilter(queryParams)
		students, err := c.service.GetAllWithFilter(filter)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(students)
		return
	}

	// Інакше повертаємо всіх студентів
	students, err := c.service.GetAll()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(students)
}

func (c *StudentController) handleGetByID(w http.ResponseWriter, r *http.Request, id int) {
	student, err := c.service.GetByID(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(student)
}

func (c *StudentController) handleCreate(w http.ResponseWriter, r *http.Request) {
	var student models.Student
	err := json.NewDecoder(r.Body).Decode(&student)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	createdStudent, err := c.service.Create(student)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createdStudent)
}

func (c *StudentController) handleUpdate(w http.ResponseWriter, r *http.Request, id int) {
	var student models.Student
	err := json.NewDecoder(r.Body).Decode(&student)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	updatedStudent, err := c.service.Update(id, student)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updatedStudent)
}

func (c *StudentController) handleDelete(w http.ResponseWriter, r *http.Request, id int) {
	err := c.service.Delete(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}