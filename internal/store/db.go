package store

import (
	"github.com/google/uuid"
	"github.com/poulhenry/go-crud-memory/internal/models"
)

type DB struct {
	users map[uuid.UUID]models.User
}

func NewDB() *DB {
	return &DB{
		users: make(map[uuid.UUID]models.User),
	}
}

func FindAllUsers(db *DB) []models.User {
	users := make([]models.User, 0, len(db.users))

	for _, user := range db.users {
		users = append(users, user)
	}

	return users
}

func FindUserByID(db *DB, id uuid.UUID) (models.User, bool) {
	user, exists := db.users[id]

	return user, exists
}

func AddUser(db *DB, user models.User) {
	db.users[user.ID] = user
}

func UpdateUser(db *DB, user models.User) bool {
	_, exists := db.users[user.ID]

	if exists {
		db.users[user.ID] = user
	}

	return exists
}

func DeleteUser(db *DB, id uuid.UUID) bool {
	_, exists := db.users[id]

	if exists {
		delete(db.users, id)
	}

	return exists
}
