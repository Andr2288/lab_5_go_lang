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

func (s *GroupService) GetAll() ([]models.Group, error) {
	return s.repo.GetAll()
}

func (s *GroupService) GetAllWithFilter(filter repositories.GroupFilter) ([]models.Group, error) {
	return s.repo.GetAllWithFilter(filter)
}

func (s *GroupService) GetByID(id int) (*models.Group, error) {
	return s.repo.GetByID(id)
}

func (s *GroupService) Create(group models.Group) (*models.Group, error) {
	return s.repo.Create(group)
}

func (s *GroupService) Update(id int, group models.Group) (*models.Group, error) {
	return s.repo.Update(id, group)
}

func (s *GroupService) Delete(id int) error {
	return s.repo.Delete(id)
}