package store

import (
	"log"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/poulhenry/go-crud-memory/internal/models"
)

var schema = `
CREATE TABLE IF NOT EXISTS users (
    id TEXT PRIMARY KEY,
    first_name TEXT NOT NULL,
    last_name TEXT NOT NULL,
    biography TEXT NOT NULL
);
`

func NewDB() *sqlx.DB {
	db, err := sqlx.Connect("postgres", "host=localhost port=5432 user=postgres password=postgres dbname=gocrud sslmode=disable")
	if err != nil {
		log.Fatalln(err)
	}

	db.MustExec(schema)

	return db
}

func FindAllUsers(db *sqlx.DB) []models.User {
	users := []models.User{}

	db.Select(&users, "SELECT * FROM users ORDER BY id ASC")

	return users
}

func FindUserByID(db *sqlx.DB, id uuid.UUID) (models.User, bool) {
	user := models.User{}

	if err := db.Get(&user, "SELECT * FROM users WHERE id=$1", id); err != nil {
		return user, false
	}

	return user, true
}

func AddUser(db *sqlx.DB, user *models.User) error {
	query := `
		INSERT INTO users (id, first_name, last_name, biography) 
		VALUES (:id, :first_name, :last_name, :biography)
	`

	_, err := db.NamedExec(query, user)

	return err
}

func UpdateUser(db *sqlx.DB, user models.User) bool {
	query := `
			UPDATE users
			SET first_name = :first_name,
			    last_name  = :last_name,
			    biography  = :biography
			WHERE id = :id
		`
	if _, err := db.NamedExec(query, user); err != nil {
		return false
	}

	return true
}

func DeleteUser(db *sqlx.DB, id uuid.UUID) error {
	_, err := db.Exec(`DELETE FROM users WHERE id = $1`, id)

	return err
}
