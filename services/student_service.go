package services

import (
	"rest-api/models"
	"rest-api/repositories"
)

type StudentService struct {
	repo *repositories.StudentRepository
}

func NewStudentService(repo *repositories.StudentRepository) *StudentService {
	return &StudentService{repo: repo}
}

func (s *StudentService) GetAll() ([]models.Student, error) {
	return s.repo.GetAll()
}

func (s *StudentService) GetAllWithFilter(filter repositories.StudentFilter) ([]models.Student, error) {
	return s.repo.GetAllWithFilter(filter)
}

func (s *StudentService) GetByID(id int) (*models.Student, error) {
	return s.repo.GetByID(id)
}

func (s *StudentService) Create(student models.Student) (*models.Student, error) {
	return s.repo.Create(student)
}

func (s *StudentService) Update(id int, student models.Student) (*models.Student, error) {
	return s.repo.Update(id, student)
}

func (s *StudentService) Delete(id int) error {
	return s.repo.Delete(id)
}