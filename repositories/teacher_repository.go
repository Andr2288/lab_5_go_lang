package repositories

import (
	"database/sql"
	"fmt"
	"net/url"
	"rest-api/models"
)

type TeacherRepository struct {
	db *sql.DB
}

type TeacherFilter struct {
	Name    string
	Subject string
}

func NewTeacherRepository(db *sql.DB) *TeacherRepository {
	return &TeacherRepository{db: db}
}

func (r *TeacherRepository) GetAll() ([]models.Teacher, error) {
	query := "SELECT id, name, subject FROM teachers"
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var teachers []models.Teacher
	for rows.Next() {
		var teacher models.Teacher
		err := rows.Scan(&teacher.ID, &teacher.Name, &teacher.Subject)
		if err != nil {
			return nil, err
		}
		teachers = append(teachers, teacher)
	}

	return teachers, nil
}

func (r *TeacherRepository) GetAllWithFilter(filter TeacherFilter) ([]models.Teacher, error) {
	query := "SELECT id, name, subject FROM teachers WHERE 1=1"
	args := []interface{}{}

	if filter.Name != "" {
		query += " AND name LIKE ?"
		args = append(args, "%"+filter.Name+"%")
	}

	if filter.Subject != "" {
		query += " AND subject LIKE ?"
		args = append(args, "%"+filter.Subject+"%")
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var teachers []models.Teacher
	for rows.Next() {
		var teacher models.Teacher
		err := rows.Scan(&teacher.ID, &teacher.Name, &teacher.Subject)
		if err != nil {
			return nil, err
		}
		teachers = append(teachers, teacher)
	}

	return teachers, nil
}

func ParseTeacherFilter(queryParams url.Values) TeacherFilter {
	filter := TeacherFilter{}

	if name := queryParams.Get("name"); name != "" {
		filter.Name = name
	}

	if subject := queryParams.Get("subject"); subject != "" {
		filter.Subject = subject
	}

	return filter
}

func (r *TeacherRepository) GetByID(id int) (*models.Teacher, error) {
	query := "SELECT id, name, subject FROM teachers WHERE id = ?"
	row := r.db.QueryRow(query, id)

	var teacher models.Teacher
	err := row.Scan(&teacher.ID, &teacher.Name, &teacher.Subject)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("teacher not found")
		}
		return nil, err
	}

	return &teacher, nil
}

func (r *TeacherRepository) Create(teacher models.Teacher) (*models.Teacher, error) {
	query := "INSERT INTO teachers (name, subject) VALUES (?, ?)"
	result, err := r.db.Exec(query, teacher.Name, teacher.Subject)
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	teacher.ID = int(id)
	return &teacher, nil
}

func (r *TeacherRepository) Update(id int, updatedTeacher models.Teacher) (*models.Teacher, error) {
	query := "UPDATE teachers SET name = ?, subject = ? WHERE id = ?"
	result, err := r.db.Exec(query, updatedTeacher.Name, updatedTeacher.Subject, id)
	if err != nil {
		return nil, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}

	if rowsAffected == 0 {
		return nil, fmt.Errorf("teacher not found")
	}

	updatedTeacher.ID = id
	return &updatedTeacher, nil
}

func (r *TeacherRepository) Delete(id int) error {
	query := "DELETE FROM teachers WHERE id = ?"
	result, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("teacher not found")
	}

	return nil
}