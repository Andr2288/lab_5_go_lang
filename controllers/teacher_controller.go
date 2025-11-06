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

type TeacherController struct {
	service *services.TeacherService
}

func NewTeacherController(service *services.TeacherService) *TeacherController {
	return &TeacherController{service: service}
}

func (c *TeacherController) HandleTeachers(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		c.handleGetAll(w, r)
	case http.MethodPost:
		c.handleCreate(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (c *TeacherController) HandleTeacher(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/teachers/")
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

func (c *TeacherController) handleGetAll(w http.ResponseWriter, r *http.Request) {
	queryParams := r.URL.Query()

	// Якщо є query parameters, використовуємо фільтрацію
	if len(queryParams) > 0 {
		filter := repositories.ParseTeacherFilter(queryParams)
		teachers, err := c.service.GetAllWithFilter(filter)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(teachers)
		return
	}

	// Інакше повертаємо всіх вчителів
	teachers, err := c.service.GetAll()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(teachers)
}

func (c *TeacherController) handleGetByID(w http.ResponseWriter, r *http.Request, id int) {
	teacher, err := c.service.GetByID(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(teacher)
}

func (c *TeacherController) handleCreate(w http.ResponseWriter, r *http.Request) {
	var teacher models.Teacher
	err := json.NewDecoder(r.Body).Decode(&teacher)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	createdTeacher, err := c.service.Create(teacher)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createdTeacher)
}

func (c *TeacherController) handleUpdate(w http.ResponseWriter, r *http.Request, id int) {
	var teacher models.Teacher
	err := json.NewDecoder(r.Body).Decode(&teacher)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	updatedTeacher, err := c.service.Update(id, teacher)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updatedTeacher)
}

func (c *TeacherController) handleDelete(w http.ResponseWriter, r *http.Request, id int) {
	err := c.service.Delete(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}