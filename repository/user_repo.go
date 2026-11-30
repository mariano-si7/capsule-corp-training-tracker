package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"capsule-corp-training/models"
)

// UserRepository administra la persistencia de cuentas de guerreros en Firebird y SQLite.
type UserRepository struct {
	db *sql.DB
}

// NewUserRepository crea un nuevo repositorio de usuarios.
func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

// GetUserByUsername busca un usuario por username (case-insensitive).
func (r *UserRepository) GetUserByUsername(username string) (*models.User, error) {
	clean := strings.ToLower(strings.TrimSpace(username))
	if clean == "" {
		return nil, nil
	}

	query := "SELECT id, username, display_name, password_hash, created_at FROM users WHERE LOWER(username) = ?"
	row := r.db.QueryRow(query, clean)

	var u models.User
	if err := row.Scan(&u.ID, &u.Username, &u.DisplayName, &u.PasswordHash, &u.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("error al consultar usuario '%s': %w", clean, err)
	}
	return &u, nil
}

// GetUserByID busca un usuario por su identificador primario.
func (r *UserRepository) GetUserByID(id int) (*models.User, error) {
	if id <= 0 {
		return nil, nil
	}
	query := "SELECT id, username, display_name, password_hash, created_at FROM users WHERE id = ?"
	row := r.db.QueryRow(query, id)

	var u models.User
	if err := row.Scan(&u.ID, &u.Username, &u.DisplayName, &u.PasswordHash, &u.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("error al consultar usuario id %d: %w", id, err)
	}
	return &u, nil
}

// CreateUser inserta un nuevo guerrero en la base de datos y retorna el usuario creado.
func (r *UserRepository) CreateUser(username, displayName, passwordHash string) (*models.User, error) {
	cleanUsername := strings.ToLower(strings.TrimSpace(username))
	cleanDisplay := strings.TrimSpace(displayName)
	if cleanDisplay == "" {
		cleanDisplay = strings.TrimSpace(username)
	}

	query := "INSERT INTO users (username, display_name, password_hash) VALUES (?, ?, ?) RETURNING id"
	var newID int
	scanErr := r.db.QueryRow(query, cleanUsername, cleanDisplay, passwordHash).Scan(&newID)
	if scanErr != nil {
		res, execErr := r.db.Exec("INSERT INTO users (username, display_name, password_hash) VALUES (?, ?, ?)", cleanUsername, cleanDisplay, passwordHash)
		if execErr != nil {
			return nil, fmt.Errorf("error al crear usuario en la base de datos: %w", execErr)
		}
		lastID, idErr := res.LastInsertId()
		if idErr != nil {
			return nil, fmt.Errorf("error al obtener id del usuario creado: %w", idErr)
		}
		newID = int(lastID)
	}

	created, err := r.GetUserByID(newID)
	if err == nil && created != nil {
		return created, nil
	}

	return &models.User{
		ID:          newID,
		Username:    cleanUsername,
		DisplayName: cleanDisplay,
		CreatedAt:   time.Now(),
	}, nil
}
