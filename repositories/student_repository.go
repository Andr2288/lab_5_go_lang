package repositories

import (
	"database/sql"
	"fmt"
	"net/url"
	"rest-api/models"
	"strconv"
)

type StudentRepository struct {
	db *sql.DB
}

type StudentFilter struct {
	Name    string
	Age     int
	GroupID int
}

func NewStudentRepository(db *sql.DB) *StudentRepository {
	return &StudentRepository{db: db}
}

func (r *StudentRepository) GetAll() ([]models.Student, error) {
	query := "SELECT id, name, age, group_id FROM students"
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []models.Student
	for rows.Next() {
		var student models.Student
		err := rows.Scan(&student.ID, &student.Name, &student.Age, &student.GroupID)
		if err != nil {
			return nil, err
		}
		students = append(students, student)
	}

	return students, nil
}

func (r *StudentRepository) GetAllWithFilter(filter StudentFilter) ([]models.Student, error) {
	query := "SELECT id, name, age, group_id FROM students WHERE 1=1"
	args := []interface{}{}

	if filter.Name != "" {
		query += " AND name LIKE ?"
		args = append(args, "%"+filter.Name+"%")
	}

	if filter.Age > 0 {
		query += " AND age = ?"
		args = append(args, filter.Age)
	}

	if filter.GroupID > 0 {
		query += " AND group_id = ?"
		args = append(args, filter.GroupID)
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []models.Student
	for rows.Next() {
		var student models.Student
		err := rows.Scan(&student.ID, &student.Name, &student.Age, &student.GroupID)
		if err != nil {
			return nil, err
		}
		students = append(students, student)
	}

	return students, nil
}

func ParseStudentFilter(queryParams url.Values) StudentFilter {
	filter := StudentFilter{}

	if name := queryParams.Get("name"); name != "" {
		filter.Name = name
	}

	if age := queryParams.Get("age"); age != "" {
		if ageInt, err := strconv.Atoi(age); err == nil {
			filter.Age = ageInt
		}
	}

	if groupID := queryParams.Get("group_id"); groupID != "" {
		if groupIDInt, err := strconv.Atoi(groupID); err == nil {
			filter.GroupID = groupIDInt
		}
	}

	return filter
}

func (r *StudentRepository) GetByID(id int) (*models.Student, error) {
	query := "SELECT id, name, age, group_id FROM students WHERE id = ?"
	row := r.db.QueryRow(query, id)

	var student models.Student
	err := row.Scan(&student.ID, &student.Name, &student.Age, &student.GroupID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("student not found")
		}
		return nil, err
	}

	return &student, nil
}

func (r *StudentRepository) Create(student models.Student) (*models.Student, error) {
	query := "INSERT INTO students (name, age, group_id) VALUES (?, ?, ?)"
	result, err := r.db.Exec(query, student.Name, student.Age, student.GroupID)
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	student.ID = int(id)
	return &student, nil
}

func (r *StudentRepository) Update(id int, updatedStudent models.Student) (*models.Student, error) {
	query := "UPDATE students SET name = ?, age = ?, group_id = ? WHERE id = ?"
	result, err := r.db.Exec(query, updatedStudent.Name, updatedStudent.Age, updatedStudent.GroupID, id)
	if err != nil {
		return nil, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}

	if rowsAffected == 0 {
		return nil, fmt.Errorf("student not found")
	}

	updatedStudent.ID = id
	return &updatedStudent, nil
}

func (r *StudentRepository) Delete(id int) error {
	query := "DELETE FROM students WHERE id = ?"
	result, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("student not found")
	}

	return nil
}