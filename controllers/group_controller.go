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

type GroupController struct {
	service *services.GroupService
}

func NewGroupController(service *services.GroupService) *GroupController {
	return &GroupController{service: service}
}

func (c *GroupController) HandleGroups(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		c.handleGetAll(w, r)
	case http.MethodPost:
		c.handleCreate(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (c *GroupController) HandleGroup(w http.ResponseWriter, r *http.Request) {
	// Отримуємо ID з URL
	path := strings.TrimPrefix(r.URL.Path, "/groups/")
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

func (c *GroupController) handleGetAll(w http.ResponseWriter, r *http.Request) {
	queryParams := r.URL.Query()

	// Якщо є query parameters, використовуємо фільтрацію
	if len(queryParams) > 0 {
		filter := repositories.ParseGroupFilter(queryParams)
		groups, err := c.service.GetAllWithFilter(filter)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(groups)
		return
	}

	// Інакше повертаємо всі групи
	groups, err := c.service.GetAll()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(groups)
}

func (c *GroupController) handleGetByID(w http.ResponseWriter, r *http.Request, id int) {
	group, err := c.service.GetByID(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(group)
}

func (c *GroupController) handleCreate(w http.ResponseWriter, r *http.Request) {
	var group models.Group
	err := json.NewDecoder(r.Body).Decode(&group)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	createdGroup, err := c.service.Create(group)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createdGroup)
}

func (c *GroupController) handleUpdate(w http.ResponseWriter, r *http.Request, id int) {
	var group models.Group
	err := json.NewDecoder(r.Body).Decode(&group)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	updatedGroup, err := c.service.Update(id, group)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updatedGroup)
}

func (c *GroupController) handleDelete(w http.ResponseWriter, r *http.Request, id int) {
	err := c.service.Delete(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}