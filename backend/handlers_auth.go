package main

import (
	"encoding/json"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type RegisterRequest struct {
	Name        string `json:"name"`
	Email       string `json:"email"`
	Password    string `json:"password"`
	Role        string `json:"role"`
	FacultyCode string `json:"faculty_code"`
	Subject     string `json:"subject"`
	Phone       string `json:"phone"`
	Roll        string `json:"roll"`
	ClassID     int    `json:"class_id"`
	Photo       string `json:"photo"`
}

type ResetPasswordRequest struct {
	Email       string `json:"email"`
	NewPassword string `json:"new_password"`
}

func handleRegister(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpErr(w, 400, "invalid input")
		return
	}

	allowedRoles := map[string]bool{
		"student":   true,
		"teacher":   true,
		"parent":    true,
		"librarian": true,
	}
	if !allowedRoles[req.Role] {
		httpErr(w, 403, "invalid registration role")
		return
	}

	if req.Role == "teacher" && req.FacultyCode != "TEACHER2026" {
		httpErr(w, 403, "invalid faculty passcode")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		serverErr(w, err)
		return
	}

	var userID int
	err = pool.QueryRow(ctx, `
		INSERT INTO users (name, email, password_hash, role, photo)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`,
		req.Name, req.Email, string(hash), req.Role, req.Photo).Scan(&userID)
	if err != nil {
		httpErr(w, 400, "email already in use or registration failed")
		return
	}

	if req.Role == "teacher" {
		_, _ = pool.Exec(ctx, `
			INSERT INTO teachers (user_id, name, email, subject, phone, photo)
			VALUES ($1, $2, $3, $4, $5, $6)`,
			userID, req.Name, req.Email, req.Subject, req.Phone, req.Photo)
	} else if req.Role == "student" {
		_, _ = pool.Exec(ctx, `
			INSERT INTO students (user_id, name, roll, class_id, phone)
			VALUES ($1, $2, $3, NULLIF($4, 0), $5)`,
			userID, req.Name, req.Roll, req.ClassID, req.Phone)
	}

	writeJSON(w, 201, map[string]any{"message": "account created successfully", "user_id": userID})
}

func handleLogin(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpErr(w, 400, "invalid input")
		return
	}

	var u User
	var hash string
	var photo *string
	err := pool.QueryRow(ctx, `SELECT id, name, email, password_hash, role, photo FROM users WHERE email = $1`, req.Email).
		Scan(&u.ID, &u.Name, &u.Email, &hash, &u.Role, &photo)
	if err != nil {
		httpErr(w, 401, "invalid credentials")
		return
	}

	if photo != nil {
		u.Photo = *photo
	}

	if req.Role != "" && req.Role != u.Role {
		httpErr(w, 403, "unauthorized role for this account")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)); err != nil {
		httpErr(w, 401, "invalid credentials")
		return
	}

	if u.Role == "student" {
		_ = pool.QueryRow(ctx, `SELECT id FROM students WHERE user_id = $1`, u.ID).Scan(&u.StudentID)
	}

	token, err := makeToken(u)
	if err != nil {
		serverErr(w, err)
		return
	}

	writeJSON(w, 200, map[string]any{"token": token, "user": u})
}

func handleResetPassword(w http.ResponseWriter, r *http.Request) {
	var req ResetPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpErr(w, 400, "invalid input")
		return
	}

	if req.Email == "" || len(req.NewPassword) < 6 {
		httpErr(w, 400, "email and password (min 6 characters) required")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		serverErr(w, err)
		return
	}

	res, err := pool.Exec(ctx, `UPDATE users SET password_hash = $1 WHERE email = $2`, string(hash), req.Email)
	if err != nil {
		serverErr(w, err)
		return
	}

	if res.RowsAffected() == 0 {
		httpErr(w, 404, "no account associated with this email")
		return
	}

	writeJSON(w, 200, map[string]any{"message": "password updated successfully"})
}

func handleMe(w http.ResponseWriter, r *http.Request) {
	c := claims(r)
	if c == nil {
		httpErr(w, 401, "unauthorized")
		return
	}

	var u User
	var photo *string
	err := pool.QueryRow(ctx, `SELECT id, name, email, role, photo FROM users WHERE id = $1`, c.UserID).
		Scan(&u.ID, &u.Name, &u.Email, &u.Role, &photo)
	if err != nil {
		httpErr(w, 401, "unauthorized")
		return
	}
	if photo != nil {
		u.Photo = *photo
	}
	u.StudentID = c.StudentID

	writeJSON(w, 200, u)
}
