package config

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

type Config struct {
	DB *sql.DB
}

func NewConfig() *Config {

	dsn := "root:@tcp(localhost:3306)/?charset=utf8mb4&parseTime=True&loc=Local"

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("Помилка підключення до бази даних:", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal("Не можу зв'язатися з базою даних:", err)
	}

	fmt.Println("Підключення до MySQL успішне!")

	return &Config{
		DB: db,
	}
}

func (c *Config) Close() {
	if c.DB != nil {
		c.DB.Close()
	}
}

func (c *Config) CreateTables() error {

	_, err := c.DB.Exec("CREATE DATABASE IF NOT EXISTS university_db")
	if err != nil {
		return err
	}

	_, err = c.DB.Exec("USE university_db")
	if err != nil {
		return err
	}

	createTeachersTable := `
	CREATE TABLE IF NOT EXISTS teachers (
		id INT AUTO_INCREMENT PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		subject VARCHAR(255) NOT NULL
	)`

	_, err = c.DB.Exec(createTeachersTable)
	if err != nil {
		return fmt.Errorf("помилка створення таблиці teachers: %v", err)
	}

	createGroupsTable := `
	CREATE TABLE IF NOT EXISTS groups (
		id INT AUTO_INCREMENT PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		teacher_id INT,
		course_year INT NOT NULL,
		FOREIGN KEY (teacher_id) REFERENCES teachers(id) ON DELETE SET NULL
	)`

	_, err = c.DB.Exec(createGroupsTable)
	if err != nil {
		return fmt.Errorf("помилка створення таблиці groups: %v", err)
	}

	createStudentsTable := `
	CREATE TABLE IF NOT EXISTS students (
		id INT AUTO_INCREMENT PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		age INT NOT NULL,
		group_id INT,
		FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE SET NULL
	)`

	_, err = c.DB.Exec(createStudentsTable)
	if err != nil {
		return fmt.Errorf("помилка створення таблиці students: %v", err)
	}

	fmt.Println("Таблиці створені успішно!")
	return nil
}

func (c *Config) SeedData() error {

	insertTeacher := `INSERT IGNORE INTO teachers (id, name, subject) VALUES (?, ?, ?)`

	teachers := [][]interface{}{
		{1, "Dr. Olena Sydorenko", "Mathematics"},
		{2, "Prof. Andriy Melnyk", "Programming"},
		{3, "Dr. Natalia Kravchenko", "Physics"},
	}

	for _, teacher := range teachers {
		_, err := c.DB.Exec(insertTeacher, teacher...)
		if err != nil {
			return fmt.Errorf("помилка вставки teacher: %v", err)
		}
	}

	insertGroup := `INSERT IGNORE INTO groups (id, name, teacher_id, course_year) VALUES (?, ?, ?, ?)`

	groups := [][]interface{}{
		{1, "CS-21-1", 2, 3},
		{2, "CS-22-1", 2, 2},
		{3, "MATH-21-1", 1, 3},
	}

	for _, group := range groups {
		_, err := c.DB.Exec(insertGroup, group...)
		if err != nil {
			return fmt.Errorf("помилка вставки group: %v", err)
		}
	}

	insertStudent := `INSERT IGNORE INTO students (id, name, age, group_id) VALUES (?, ?, ?, ?)`

	students := [][]interface{}{
		{1, "Ivan Kovalenko", 19, 1},
		{2, "Maria Shevchenko", 20, 1},
		{3, "Petro Bondarenko", 18, 2},
	}

	for _, student := range students {
		_, err := c.DB.Exec(insertStudent, student...)
		if err != nil {
			return fmt.Errorf("помилка вставки student: %v", err)
		}
	}

	fmt.Println("Початкові дані додані!")
	return nil
}