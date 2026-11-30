package main

import (
	"encoding/json"
	"net/http"
	"time"
)

type AttendanceScanRequest struct {
	StudentID int    `json:"student_id"`
	ClassID   int    `json:"class_id"`
	QRCode    string `json:"qr_code"`
}

type SaveAttendanceRequest struct {
	ClassID int `json:"class_id"`
	Records []struct {
		StudentID int    `json:"student_id"`
		Status    string `json:"status"`
	} `json:"records"`
	Date string `json:"date"`
}

// 1. QR Attendance: Scan & Mark
func handleMarkAttendance(w http.ResponseWriter, r *http.Request) {
	var req AttendanceScanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpErr(w, 400, "invalid scan payload")
		return
	}

	today := time.Now().Format("2006-01-02")

	var existingID int
	err := pool.QueryRow(ctx, `
		SELECT id FROM attendances 
		WHERE student_id = $1 AND date = $2`,
		req.StudentID, today).Scan(&existingID)

	if err == nil && existingID > 0 {
		httpErr(w, 400, "Attendance already marked for today!")
		return
	}

	var newID int
	err = pool.QueryRow(ctx, `
		INSERT INTO attendances (student_id, class_id, date, status)
		VALUES ($1, $2, $3, 'present')
		RETURNING id`,
		req.StudentID, req.ClassID, today).Scan(&newID)

	if err != nil {
		serverErr(w, err)
		return
	}

	writeJSON(w, 200, map[string]any{
		"message": "QR Attendance marked successfully!",
		"id":      newID,
		"date":    today,
		"status":  "present",
	})
}

// 2. Attendance History
func handleGetAttendanceHistory(w http.ResponseWriter, r *http.Request) {
	studentIDStr := r.URL.Query().Get("student_id")
	if studentIDStr == "" {
		httpErr(w, 400, "student_id is required")
		return
	}

	rows, err := pool.Query(ctx, `
		SELECT a.id, a.student_id, a.class_id, TO_CHAR(a.date, 'YYYY-MM-DD'), a.status
		FROM attendances a
		WHERE a.student_id = $1
		ORDER BY a.date DESC LIMIT 30`, studentIDStr)
	if err != nil {
		serverErr(w, err)
		return
	}
	defer rows.Close()

	records := []Attendance{}
	for rows.Next() {
		var a Attendance
		if err := rows.Scan(&a.ID, &a.StudentID, &a.ClassID, &a.Date, &a.Status); err == nil {
			records = append(records, a)
		}
	}

	writeJSON(w, 200, records)
}

// 3. List Attendance (for Teachers & Admins)
func handleListAttendance(w http.ResponseWriter, r *http.Request) {
	classID := r.URL.Query().Get("class_id")
	date := r.URL.Query().Get("date")
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}

	rows, err := pool.Query(ctx, `
		SELECT a.id, a.student_id, a.class_id, TO_CHAR(a.date, 'YYYY-MM-DD'), a.status
		FROM attendances a
		WHERE ($1 = '' OR a.class_id::text = $1)
		  AND a.date = $2::date`, classID, date)
	if err != nil {
		serverErr(w, err)
		return
	}
	defer rows.Close()

	list := []Attendance{}
	for rows.Next() {
		var a Attendance
		if err := rows.Scan(&a.ID, &a.StudentID, &a.ClassID, &a.Date, &a.Status); err == nil {
			list = append(list, a)
		}
	}

	writeJSON(w, 200, list)
}

// 4. Save Batch Attendance (Teacher portal manually marking)
func handleSaveAttendance(w http.ResponseWriter, r *http.Request) {
	var req SaveAttendanceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpErr(w, 400, "invalid input")
		return
	}

	if req.Date == "" {
		req.Date = time.Now().Format("2006-01-02")
	}

	for _, rec := range req.Records {
		_, _ = pool.Exec(ctx, `
			INSERT INTO attendances (student_id, class_id, date, status)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (student_id, date) DO UPDATE SET status = EXCLUDED.status`,
			rec.StudentID, req.ClassID, req.Date, rec.Status)
	}

	writeJSON(w, 200, map[string]string{"message": "attendance saved"})
}

// 5. Face Attendance
func handleFaceAttendance(w http.ResponseWriter, r *http.Request) {
	var req struct {
		StudentID int `json:"student_id"`
		ClassID   int `json:"class_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpErr(w, 400, "invalid input")
		return
	}

	today := time.Now().Format("2006-01-02")
	_, err := pool.Exec(ctx, `
		INSERT INTO attendances (student_id, class_id, date, status)
		VALUES ($1, $2, $3, 'present')
		ON CONFLICT (student_id, date) DO NOTHING`,
		req.StudentID, req.ClassID, today)

	if err != nil {
		serverErr(w, err)
		return
	}

	writeJSON(w, 200, map[string]string{"message": "face attendance marked"})
}

// 6. Self Attendance (Student Portal)
func handleSelfAttendance(w http.ResponseWriter, r *http.Request) {
	var req struct {
		StudentID int `json:"student_id"`
		ClassID   int `json:"class_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpErr(w, 400, "invalid input")
		return
	}

	today := time.Now().Format("2006-01-02")
	_, err := pool.Exec(ctx, `
		INSERT INTO attendances (student_id, class_id, date, status)
		VALUES ($1, $2, $3, 'present')
		ON CONFLICT (student_id, date) DO NOTHING`,
		req.StudentID, req.ClassID, today)

	if err != nil {
		serverErr(w, err)
		return
	}

	writeJSON(w, 200, map[string]string{"message": "self attendance marked"})
}
