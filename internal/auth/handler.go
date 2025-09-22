package auth

import (
	"database/sql"
	"net/http"

	"github.com/labstack/echo/v4"
)

var DB *sql.DB

func Init(db *sql.DB) {
	DB = db
}

// Signup registers a new user
func Signup(c echo.Context) error {
	var req SignupRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	hashed, err := HashPassword(req.Password)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "could not hash password"})
	}

	_, err = DB.Exec(
		"INSERT INTO users (email, password_hash, display_name, role) VALUES ($1, $2, $3, $4)",
		req.Email, hashed, req.DisplayName, req.Role,
	)
	if err != nil {
		return c.JSON(http.StatusConflict, map[string]string{"error": "user already exists"})
	}

	return c.JSON(http.StatusCreated, map[string]string{"message": "user created"})
}

// Login authenticates a user
func Login(c echo.Context) error {
	var req LoginRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	var user User
	err := DB.QueryRow("SELECT id, password_hash, role FROM users WHERE email=$1", req.Email).
		Scan(&user.ID, &user.PasswordHash, &user.Role)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid credentials"})
	}

	if !CheckPassword(user.PasswordHash, req.Password) {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid credentials"})
	}

	token, err := GenerateJWT(user.ID, user.Role)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "could not generate token"})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"token": token,
		"role":  user.Role,
	})
}
