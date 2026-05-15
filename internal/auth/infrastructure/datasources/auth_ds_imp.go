package datasources

import (
	"database/sql"
	"log"

	"github.com/doble97/auth_go/internal/auth/domain/entities"
	"github.com/doble97/auth_go/internal/auth/domain/interfaces"
	sharedentities "github.com/doble97/auth_go/internal/shared/domain/entities"
	"github.com/doble97/auth_go/internal/shared/platform/database"
)

type AuthDSImp struct {
	*database.Connection
}

// GetUserByEmail implements [interfaces.AuthDS].
func (a *AuthDSImp) GetUserByEmail(email string) (*entities.User, error) {
	query := "SELECT id, name, last_name, email, password FROM users WHERE email = $1"

	user := &entities.User{}

	// Usamos QueryRow porque esperamos un único resultado
	err := a.QueryRow(query, email).Scan(
		&user.ID,
		&user.Name,
		&user.LastName,
		&user.Email,
		&user.Password,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			// Es mejor devolver nil, nil o un error controlado que un panic
			return nil, sharedentities.ErrInvalidCredentials
		}
		return nil, err
	}

	return user, nil
}

// InsertUser implements [interfaces.AuthDS].
func (a *AuthDSImp) InsertUser(data *entities.User) (*entities.User, error) {
	// _, err := a.GetUserByEmail(data.Email)
	// if err == nil {
	// 	return nil, sharedentities.ErrCreateUser
	// }
	query := "INSERT INTO users (name, last_name, email, password) VALUES ($1, $2, $3, $4)"
	var lastID int
	// result, err := a.Exec(query, data.Name, data.LastName, data.Password)
	err := a.QueryRow(query, data.Name, data.LastName, data.Email, data.Password).Scan(&lastID)
	if err != nil {
		log.Fatal("Error al insertar:", err)
		return nil, sharedentities.ErrInternalServer
	}
	*data.ID = lastID
	return data, nil
}

func NewAuthDS(conn *database.Connection) interfaces.AuthDS {
	conn.SetConnMaxLifetime(0)
	conn.SetMaxIdleConns(5)
	conn.SetMaxOpenConns(5)
	return &AuthDSImp{conn}
}
