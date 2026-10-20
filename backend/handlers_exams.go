package main

import "net/http"

func handleListExams(w http.ResponseWriter, r *http.Request) {
	c := claims(r)
	filter := 0
	if c.Role == "student" { // students only see their class exams
		filter = -1
		pool.QueryRow(ctx, `SELECT COALESCE(class_id,-1) FROM students WHERE id=$1`, c.StudentID).Scan(&filter)
	}
	rows, err := pool.Query(ctx, `SELECT e.id,e.name,COALESCE(e.class_id,0),COALESCE(c.name||' '||c.section,''),e.subject,e.exam_date::text,e.total_marks
		FROM exams e LEFT JOIN classes c ON c.id=e.class_id WHERE ($1=0 OR e.class_id=$1) ORDER BY e.exam_date DESC`, filter)
	if err != nil {
		serverErr(w, err)
		return
	}
	defer rows.Close()
	out := []Exam{}
	for rows.Next() {
		var e Exam
		rows.Scan(&e.ID, &e.Name, &e.ClassID, &e.ClassName, &e.Subject, &e.Date, &e.TotalMarks)
		out = append(out, e)
	}
	writeJSON(w, 200, out)
}

func handleCreateExam(w http.ResponseWriter, r *http.Request) {
	var e Exam
	if readJSON(r, &e) != nil || e.Name == "" || e.ClassID == 0 || e.Subject == "" || e.Date == "" {
		httpErr(w, 400, "name, class, subject and date required")
		return
	}
	if e.TotalMarks == 0 {
		e.TotalMarks = 100
	}
	execJSON(w, 201, `INSERT INTO exams(name,class_id,subject,exam_date,total_marks) VALUES($1,$2,$3,$4::date,$5)`,
		e.Name, e.ClassID, e.Subject, e.Date, e.TotalMarks)
}

func handleDeleteExam(w http.ResponseWriter, r *http.Request) {
	execJSON(w, 200, `DELETE FROM exams WHERE id=$1`, pathID(r))
}

// GET /api/exams/{id}/results  (marks = -1 means not entered)
func handleGetResults(w http.ResponseWriter, r *http.Request) {
	c := claims(r)
	only := 0
	if c.Role == "student" {
		only = c.StudentID
	}
	rows, err := pool.Query(ctx, `SELECT s.id,s.name,s.roll,COALESCE(r.marks,-1)::float8 FROM exams e
		JOIN students s ON s.class_id=e.class_id LEFT JOIN exam_results r ON r.exam_id=e.id AND r.student_id=s.id
		WHERE e.id=$1 AND ($2=0 OR s.id=$2) ORDER BY s.roll`, pathID(r), only)
	if err != nil {
		serverErr(w, err)
		return
	}
	defer rows.Close()
	out := []Result{}
	for rows.Next() {
		var x Result
		rows.Scan(&x.StudentID, &x.Name, &x.Roll, &x.Marks)
		out = append(out, x)
	}
	writeJSON(w, 200, out)
}

func handleSaveResults(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Results []struct {
			StudentID int     `json:"student_id"`
			Marks     float64 `json:"marks"`
		} `json:"results"`
	}
	if readJSON(r, &in) != nil {
		httpErr(w, 400, "invalid body")
		return
	}
	id := pathID(r)
	for _, x := range in.Results {
		if _, err := pool.Exec(ctx, `INSERT INTO exam_results(exam_id,student_id,marks) VALUES($1,$2,$3)
			ON CONFLICT(exam_id,student_id) DO UPDATE SET marks=EXCLUDED.marks`, id, x.StudentID, x.Marks); err != nil {
			httpErr(w, 400, "invalid result data")
			return
		}
	}
	writeJSON(w, 200, map[string]string{"message": "saved"})
}
