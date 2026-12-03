package main

import (
	"encoding/json"
	"log"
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
		"librarian": true,
	}
	if !allowedRoles[req.Role] {
		httpErr(w, 403, "invalid registration role")
		return
	}

	if req.Role == "teacher" && req.FacultyCode != "TEACHER2026" {
		httpErr(w, 403, "invalid teacher passcode (use TEACHER2026)")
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
		log.Println("user insert error:", err)
		httpErr(w, 400, "email already in use or registration failed")
		return
	}

	if req.Role == "teacher" {
		_, err = pool.Exec(ctx, `
			INSERT INTO teachers (user_id, name, email, subject, phone, photo)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (email) DO UPDATE SET user_id = $1`,
			userID, req.Name, req.Email, req.Subject, req.Phone, req.Photo)
		if err != nil {
			log.Println("teacher profile insert error:", err)
		}
	} else if req.Role == "student" {
		_, err = pool.Exec(ctx, `
			INSERT INTO students (user_id, name, roll, class_id, phone)
			VALUES ($1, $2, $3, NULLIF($4, 0), $5)`,
			userID, req.Name, req.Roll, req.ClassID, req.Phone)
		if err != nil {
			log.Println("student profile insert error:", err)
		}
	}

	_, _ = pool.Exec(ctx, `INSERT INTO audit_logs (actor_name, actor_role, action_taken) VALUES ($1, $2, $3)`,
		req.Name, req.Role, "Registered new "+req.Role+" account")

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
	var twoFA bool
	err := pool.QueryRow(ctx, `SELECT id, name, email, password_hash, role, photo, COALESCE(two_fa_enabled, false) FROM users WHERE email = $1`, req.Email).
		Scan(&u.ID, &u.Name, &u.Email, &hash, &u.Role, &photo, &twoFA)
	if err != nil {
		httpErr(w, 401, "invalid email or password")
		return
	}

	if photo != nil {
		u.Photo = *photo
	}

	if req.Role != "" && req.Role != u.Role {
		httpErr(w, 403, "this account is registered as "+u.Role+", please use the "+u.Role+" login portal")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)); err != nil {
		httpErr(w, 401, "invalid email or password")
		return
	}

	var teacherID int
	if u.Role == "student" {
		_ = pool.QueryRow(ctx, `SELECT id FROM students WHERE user_id = $1`, u.ID).Scan(&u.StudentID)
	} else if u.Role == "teacher" {
		_ = pool.QueryRow(ctx, `SELECT id FROM teachers WHERE user_id = $1 OR email = $2 LIMIT 1`, u.ID, u.Email).Scan(&teacherID)
	}

	token, err := makeToken(u)
	if err != nil {
		serverErr(w, err)
		return
	}

	writeJSON(w, 200, map[string]any{
		"token": token,
		"user": map[string]any{
			"id":             u.ID,
			"name":           u.Name,
			"email":          u.Email,
			"role":           u.Role,
			"photo":          u.Photo,
			"student_id":     u.StudentID,
			"teacher_id":     teacherID,
			"two_fa_enabled": twoFA,
		},
	})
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
	var twoFA bool
	err := pool.QueryRow(ctx, `SELECT id, name, email, role, photo, COALESCE(two_fa_enabled, false) FROM users WHERE id = $1`, c.UserID).
		Scan(&u.ID, &u.Name, &u.Email, &u.Role, &photo, &twoFA)
	if err != nil {
		httpErr(w, 401, "unauthorized")
		return
	}
	if photo != nil {
		u.Photo = *photo
	}
	u.StudentID = c.StudentID

	writeJSON(w, 200, map[string]any{
		"id":             u.ID,
		"name":           u.Name,
		"email":          u.Email,
		"role":           u.Role,
		"photo":          u.Photo,
		"student_id":     u.StudentID,
		"two_fa_enabled": twoFA,
	})
}

func handleChangePassword(w http.ResponseWriter, r *http.Request) {
	c := claims(r)
	var req struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if err := readJSON(r, &req); err != nil || len(req.NewPassword) < 6 {
		httpErr(w, 400, "new password must be at least 6 characters")
		return
	}

	var hash string
	if err := pool.QueryRow(ctx, `SELECT password_hash FROM users WHERE id = $1`, c.UserID).Scan(&hash); err != nil {
		httpErr(w, 404, "user not found")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.CurrentPassword)); err != nil {
		httpErr(w, 401, "current password is incorrect")
		return
	}

	newHash, _ := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	_, err := pool.Exec(ctx, `UPDATE users SET password_hash = $1 WHERE id = $2`, string(newHash), c.UserID)
	if err != nil {
		serverErr(w, err)
		return
	}

	writeJSON(w, 200, map[string]string{"message": "password changed successfully"})
}
