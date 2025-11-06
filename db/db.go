package db

import (
	"database/sql"
	"fmt"
	"regexp"

	"github.com/KDA2000/projectx/generated/openapi"
	_ "modernc.org/sqlite"
)

type Storage struct {
	db *sql.DB
}

func NewStorage(dbPath string) (*Storage, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`
        CREATE TABLE IF NOT EXISTS users (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            name TEXT NOT NULL,
            phone TEXT NOT NULL
        )
    `)
	if err != nil {
		return nil, err
	}
	return &Storage{db: db}, nil
}

func (s *Storage) GetUsers() ([]openapi.User, error) {
	rows, err := s.db.Query("SELECT id, name, phone FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []openapi.User
	for rows.Next() {
		var u openapi.User
		if err := rows.Scan(&u.Id, &u.Name, &u.Phone); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

func (s *Storage) CreateUser(user openapi.UserCreate) (openapi.User, error) {
	if matched, _ := regexp.MatchString(`^\+?[0-9]{7,15}$`, user.Phone); !matched {
		return openapi.User{}, fmt.Errorf("invalid phone format")
	}

	res, err := s.db.Exec("INSERT INTO users (name, phone) VALUES (?, ?)", user.Name, user.Phone)
	if err != nil {
		return openapi.User{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return openapi.User{}, err
	}
	idInt := int(id)
	return openapi.User{Id: &idInt, Name: user.Name, Phone: user.Phone}, nil
}

func (s *Storage) UpdateUser(id int, user openapi.UserUpdate) (openapi.User, error) {
	res, err := s.db.Exec("UPDATE users SET name = COALESCE(?, name), phone = COALESCE(?, phone) WHERE id = ?", user.Name, user.Phone, id)

	if err != nil {
		return openapi.User{}, nil
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil || rowsAffected == 0 {
		return openapi.User{}, nil
	}
	var updated openapi.User
	err = s.db.QueryRow("SELECT id, name, phone FROM users WHERE id = ?", id).Scan(&updated.Id, &updated.Name, &updated.Phone)
	return updated, err
}
func (s *Storage) DeleteUser(id int) error {
	res, err := s.db.Exec("DELETE FROM users WHERE id = ?", id)
	if err != nil {
		return err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil || rowsAffected == 0 {
		return err
	}
	return nil
}

func (s *Storage) Close() error {
	return s.db.Close()
}
