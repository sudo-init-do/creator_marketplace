package auth

import (
    "database/sql"
    "net/http"
    "os"
    "time"

    "github.com/golang-jwt/jwt/v5"
    "github.com/labstack/echo/v4"
    "golang.org/x/crypto/bcrypt"
)

var DB *sql.DB
var jwtSecret = []byte(os.Getenv("JWT_SECRET"))

func Init(db *sql.DB) {
    DB = db
}

func Signup(c echo.Context) error {
    var req SignupRequest
    if err := c.Bind(&req); err != nil {
        return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
    }

    hashed, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)

    _, err := DB.Exec(
        "INSERT INTO users (email, password_hash, display_name, role) VALUES ($1, $2, $3, $4)",
        req.Email, string(hashed), req.DisplayName, req.Role,
    )
    if err != nil {
        return c.JSON(http.StatusConflict, map[string]string{"error": "user already exists"})
    }

    return c.JSON(http.StatusCreated, map[string]string{"message": "user created"})
}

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

    if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)) != nil {
        return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid credentials"})
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
        "id":   user.ID,
        "role": user.Role,
        "exp":  time.Now().Add(72 * time.Hour).Unix(),
    })
    tokenString, _ := token.SignedString(jwtSecret)

    return c.JSON(http.StatusOK, map[string]string{
        "token": tokenString,
        "role":  user.Role,
    })
}
