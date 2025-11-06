package services

import (
	"rest-api/models"
	"rest-api/repositories"
)

type TeacherService struct {
	repo *repositories.TeacherRepository
}

func NewTeacherService(repo *repositories.TeacherRepository) *TeacherService {
	return &TeacherService{repo: repo}
}

func (s *TeacherService) GetAll() ([]models.Teacher, error) {
	return s.repo.GetAll()
}

func (s *TeacherService) GetAllWithFilter(filter repositories.TeacherFilter) ([]models.Teacher, error) {
	return s.repo.GetAllWithFilter(filter)
}

func (s *TeacherService) GetByID(id int) (*models.Teacher, error) {
	return s.repo.GetByID(id)
}

func (s *TeacherService) Create(teacher models.Teacher) (*models.Teacher, error) {
	return s.repo.Create(teacher)
}

func (s *TeacherService) Update(id int, teacher models.Teacher) (*models.Teacher, error) {
	return s.repo.Update(id, teacher)
}

func (s *TeacherService) Delete(id int) error {
	return s.repo.Delete(id)
}