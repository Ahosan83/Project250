package main

import (
	"net/http"
	"strconv"
)

func handleListFees(w http.ResponseWriter, r *http.Request) {
	c := claims(r)
	sid, _ := strconv.Atoi(r.URL.Query().Get("student_id"))
	if c.Role == "student" {
		sid = c.StudentID
		if sid == 0 {
			sid = -1
		}
	}
	rows, err := pool.Query(ctx, `SELECT f.id,f.student_id,s.name,f.title,f.amount::float8,f.paid::float8,f.due_date::text
		FROM fees f JOIN students s ON s.id=f.student_id WHERE ($1=0 OR f.student_id=$1) ORDER BY f.due_date DESC`, sid)
	if err != nil {
		serverErr(w, err)
		return
	}
	defer rows.Close()
	out := []Fee{}
	for rows.Next() {
		var f Fee
		rows.Scan(&f.ID, &f.StudentID, &f.StudentName, &f.Title, &f.Amount, &f.Paid, &f.DueDate)
		out = append(out, f)
	}
	writeJSON(w, 200, out)
}

func handleCreateFee(w http.ResponseWriter, r *http.Request) {
	var f Fee
	if readJSON(r, &f) != nil || f.StudentID == 0 || f.Title == "" || f.Amount <= 0 || f.DueDate == "" {
		httpErr(w, 400, "student, title, amount and due date required")
		return
	}
	execJSON(w, 201, `INSERT INTO fees(student_id,title,amount,due_date) VALUES($1,$2,$3,$4::date)`, f.StudentID, f.Title, f.Amount, f.DueDate)
}

func handlePayFee(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Amount float64 `json:"amount"`
	}
	if readJSON(r, &in) != nil || in.Amount <= 0 {
		httpErr(w, 400, "amount required")
		return
	}
	execJSON(w, 200, `UPDATE fees SET paid=LEAST(amount,paid+$2) WHERE id=$1`, pathID(r), in.Amount)
}

func handleDeleteFee(w http.ResponseWriter, r *http.Request) {
	execJSON(w, 200, `DELETE FROM fees WHERE id=$1`, pathID(r))
}
