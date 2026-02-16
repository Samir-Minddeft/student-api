package sqlite

import (
	"database/sql"
	"fmt"
	"log/slog"

	"github.com/Samir-Minddeft/student-api/internal/config"
	"github.com/Samir-Minddeft/student-api/internal/types"
	_ "modernc.org/sqlite"
)

type Sqlite struct {
	Db *sql.DB
}

func New(cfg *config.Config) (*Sqlite, error) {
	dbInstance, err := sql.Open("sqlite", cfg.StoragePath)

	if err != nil {
		return nil, err
	}

	_, err = dbInstance.Exec(`CREATE TABLE IF NOT EXISTS students(
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT,
	email TEXT,
	age INTEGER
	)`)

	if err != nil {
		return nil, err
	}

	return &Sqlite{
		Db: dbInstance,
	}, nil
}

func (s *Sqlite) CreateStudent(name string, email string, age int) (int64, error) {
	stmt, err := s.Db.Prepare("INSERT INTO students (name, email, age) VALUES(?,?,?)")

	if err != nil {
		return 0, err
	}

	defer stmt.Close()

	result, err := stmt.Exec(name, email, age)
	if err != nil {
		return 0, err
	}

	lastId, err := result.LastInsertId()

	if err != nil {
		return 0, err
	}

	return lastId, nil
}

func (s *Sqlite) GetStudentById(id int64) (types.Student, error) {
	stmt, err := s.Db.Prepare(`SELECT id, name, email, age from students WHERE id=? LIMIT 1`)

	if err != nil {
		return types.Student{}, err
	}

	defer stmt.Close()

	var student types.Student

	err = stmt.QueryRow(id).Scan(&student.Id, &student.Name, &student.Email, &student.Age)
	if err != nil {
		if err == sql.ErrNoRows {
			return types.Student{}, fmt.Errorf("no student found with id %s", fmt.Sprint(id))
		}
		return types.Student{}, fmt.Errorf("Query error : %w", err)
	}

	return student, nil
}

func (s *Sqlite) GetStudentList() ([]types.Student, error) {
	stmt, err := s.Db.Prepare("SELECT id, name, email, age FROM students")

	if err != nil {
		return nil, err
	}

	defer stmt.Close()
	rows, err := stmt.Query()

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var students []types.Student

	for rows.Next() {
		var student types.Student
		err := rows.Scan(&student.Id, &student.Name, &student.Email, &student.Age)
		if err != nil {
			return nil, err
		}
		students = append(students, student)
	}
	return students, nil

}

func (s *Sqlite) UpdateStudent(id int64, name string, email string, age int) (types.Student, error) {
	query := "UPDATE students SET"
	var args []any

	if name != "" {
		query += " name = ?,"
		args = append(args, name)
	}

	if email != "" {
		query += " email = ?,"
		args = append(args, email)
	}

	if age != 0 {
		query += " age = ?,"
		args = append(args, age)
	}

	// If no fields to update, return early or handle appropriately
	if len(args) == 0 {
		return s.GetStudentById(id)
	}

	// Remove the trailing comma
	query = query[:len(query)-1]

	query += " WHERE id = ?"
	args = append(args, id)

	stmt, err := s.Db.Prepare(query)
	if err != nil {
		return types.Student{}, err
	}
	defer stmt.Close()

	_, err = stmt.Exec(args...)
	if err != nil {
		return types.Student{}, err
	}

	return s.GetStudentById(id)
}

func (s *Sqlite) DeleteStudent(id int64) (string, error) {
	stmt, err := s.Db.Prepare("DELETE FROM students WHERE id = ?")
	if err != nil {
		return "", err
	}
	defer stmt.Close()

	res, err := stmt.Exec(id)
	if err != nil {
		return "", err
	}

	rowsAffected, err := res.RowsAffected()

	if err != nil {
		return "", err
	}

	if rowsAffected == 0 {
		slog.Info("No student found to delete", "id", id)
		return "no student found to delete", nil
	} else {
		slog.Info("Student deleted", "id", id)
		return "student deleted successfully", nil
	}

}
