package services

import (
	"rest-api/models"
	"rest-api/repositories"
)

type GroupService struct {
	repo *repositories.GroupRepository
}

func NewGroupService(repo *repositories.GroupRepository) *GroupService {
	return &GroupService{repo: repo}
}

// GetAll
func (s *GroupService) GetAll() ([]models.Group, error) {
	return s.repo.GetAll()
}

// GetAllWithFilter
func (s *GroupService) GetAllWithFilter(filter repositories.GroupFilter) ([]models.Group, error) {
	return s.repo.GetAllWithFilter(filter)
}

// GetByID
func (s *GroupService) GetByID(id int) (*models.Group, error) {
	return s.repo.GetByID(id)
}

// Create
func (s *GroupService) Create(group models.Group) (*models.Group, error) {
	return s.repo.Create(group)
}

// Update
func (s *GroupService) Update(id int, group models.Group) (*models.Group, error) {
	return s.repo.Update(id, group)
}

// Delete
func (s *GroupService) Delete(id int) error {
	return s.repo.Delete(id)
}