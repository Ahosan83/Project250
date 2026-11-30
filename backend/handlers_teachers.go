package main

import (
	"net/http"
	"time"
)

func handleListTeachers(w http.ResponseWriter, r *http.Request) {
	rows, err := pool.Query(ctx, `SELECT id, name, email, phone, subject FROM teachers ORDER BY name`)
	if err != nil {
		serverErr(w, err)
		return
	}
	defer rows.Close()

	list := []Teacher{}
	for rows.Next() {
		var t Teacher
		if err := rows.Scan(&t.ID, &t.Name, &t.Email, &t.Phone, &t.Subject); err != nil {
			serverErr(w, err)
			return
		}
		list = append(list, t)
	}
	writeJSON(w, 200, list)
}

func handleCreateTeacher(w http.ResponseWriter, r *http.Request) {
	var in Teacher
	if readJSON(r, &in) != nil || in.Name == "" || in.Email == "" {
		httpErr(w, 400, "name and email required")
		return
	}
	execJSON(w, 201, `INSERT INTO teachers(name, email, phone, subject) VALUES($1, $2, $3, $4)`,
		in.Name, in.Email, in.Phone, in.Subject)
}

func handleUpdateTeacher(w http.ResponseWriter, r *http.Request) {
	var in Teacher
	if readJSON(r, &in) != nil || in.Name == "" || in.Email == "" {
		httpErr(w, 400, "name and email required")
		return
	}
	execJSON(w, 200, `UPDATE teachers SET name=$1, email=$2, phone=$3, subject=$4 WHERE id=$5`,
		in.Name, in.Email, in.Phone, in.Subject, pathID(r))
}

func handleDeleteTeacher(w http.ResponseWriter, r *http.Request) {
	execJSON(w, 200, `DELETE FROM teachers WHERE id=$1`, pathID(r))
}

func getTeacherID(userID int) (int, error) {
	var tid int
	var email string
	err := pool.QueryRow(ctx, `SELECT email FROM users WHERE id=$1`, userID).Scan(&email)
	if err != nil {
		return 0, err
	}
	err = pool.QueryRow(ctx, `SELECT id FROM teachers WHERE email=$1`, email).Scan(&tid)
	return tid, err
}

func handleTeacherDashboard(w http.ResponseWriter, r *http.Request) {
	c := claims(r)
	tid, err := getTeacherID(c.UserID)
	if err != nil {
		httpErr(w, 403, "teacher record not linked to user")
		return
	}

	var d TeacherDashboardSummary

	pool.QueryRow(ctx, `SELECT COUNT(DISTINCT class_id) FROM class_teachers WHERE teacher_id=$1`, tid).Scan(&d.AssignedClasses)
	pool.QueryRow(ctx, `SELECT COUNT(DISTINCT s.id) FROM students s JOIN class_teachers ct ON ct.class_id = s.class_id WHERE ct.teacher_id=$1`, tid).Scan(&d.AssignedStudents)

	dayName := time.Now().Weekday().String()
	pool.QueryRow(ctx, `SELECT COUNT(*) FROM class_routines WHERE teacher_id=$1 AND day_of_week=$2`, tid, dayName).Scan(&d.TodayClasses)

	pool.QueryRow(ctx, `SELECT COUNT(*) FROM assignment_submissions sub JOIN assignments a ON a.id = sub.assignment_id WHERE a.teacher_id=$1 AND sub.marks IS NULL`, tid).Scan(&d.PendingReviews)
	pool.QueryRow(ctx, `SELECT COUNT(*) FROM exams e JOIN class_teachers ct ON ct.class_id=e.class_id AND ct.subject=e.subject WHERE ct.teacher_id=$1 AND e.exam_date >= CURRENT_DATE`, tid).Scan(&d.UpcomingExams)

	writeJSON(w, 200, d)
}

func handleTeacherClasses(w http.ResponseWriter, r *http.Request) {
	c := claims(r)
	tid, err := getTeacherID(c.UserID)
	if err != nil {
		httpErr(w, 403, "teacher profile required")
		return
	}

	rows, err := pool.Query(ctx, `
		SELECT c.id, c.name, c.section, ct.subject, COUNT(s.id)
		FROM class_teachers ct
		JOIN classes c ON c.id = ct.class_id
		LEFT JOIN students s ON s.class_id = c.id
		WHERE ct.teacher_id = $1
		GROUP BY c.id, c.name, c.section, ct.subject
		ORDER BY c.name, c.section`, tid)
	if err != nil {
		serverErr(w, err)
		return
	}
	defer rows.Close()

	type ClassItem struct {
		ID           int    `json:"id"`
		Name         string `json:"name"`
		Section      string `json:"section"`
		Subject      string `json:"subject"`
		StudentCount int    `json:"student_count"`
	}

	out := []ClassItem{}
	for rows.Next() {
		var it ClassItem
		rows.Scan(&it.ID, &it.Name, &it.Section, &it.Subject, &it.StudentCount)
		out = append(out, it)
	}
	writeJSON(w, 200, out)
}

func handleTeacherStudents(w http.ResponseWriter, r *http.Request) {
	c := claims(r)
	tid, err := getTeacherID(c.UserID)
	if err != nil {
		httpErr(w, 403, "teacher profile required")
		return
	}

	rows, err := pool.Query(ctx, `
		SELECT DISTINCT s.id, s.name, s.roll, s.class_id, (c.name || ' ' || c.section), s.phone, s.guardian
		FROM students s
		JOIN classes c ON c.id = s.class_id
		JOIN class_teachers ct ON ct.class_id = s.class_id
		WHERE ct.teacher_id = $1
		ORDER BY c.name, s.roll`, tid)
	if err != nil {
		serverErr(w, err)
		return
	}
	defer rows.Close()

	out := []Student{}
	for rows.Next() {
		var s Student
		rows.Scan(&s.ID, &s.Name, &s.Roll, &s.ClassID, &s.ClassName, &s.Phone, &s.Guardian)
		out = append(out, s)
	}
	writeJSON(w, 200, out)
}

func handleTeacherTimetable(w http.ResponseWriter, r *http.Request) {
	c := claims(r)
	tid, err := getTeacherID(c.UserID)
	if err != nil {
		httpErr(w, 403, "teacher profile required")
		return
	}

	rows, err := pool.Query(ctx, `
		SELECT r.id, r.class_id, (c.name || ' ' || c.section), r.subject, r.day_of_week, 
		       to_char(r.start_time, 'HH12:MI AM'), to_char(r.end_time, 'HH12:MI AM'), r.room_no
		FROM class_routines r
		JOIN classes c ON c.id = r.class_id
		WHERE r.teacher_id = $1
		ORDER BY r.start_time`, tid)
	if err != nil {
		serverErr(w, err)
		return
	}
	defer rows.Close()

	out := []ClassRoutine{}
	for rows.Next() {
		var cr ClassRoutine
		rows.Scan(&cr.ID, &cr.ClassID, &cr.ClassName, &cr.Subject, &cr.DayOfWeek, &cr.StartTime, &cr.EndTime, &cr.RoomNo)
		out = append(out, cr)
	}
	writeJSON(w, 200, out)
}

func handleCreateAssignment(w http.ResponseWriter, r *http.Request) {
	c := claims(r)
	tid, err := getTeacherID(c.UserID)
	if err != nil {
		httpErr(w, 403, "teacher profile required")
		return
	}

	var in struct {
		ClassID     int    `json:"class_id"`
		Subject     string `json:"subject"`
		Title       string `json:"title"`
		Description string `json:"description"`
		Deadline    string `json:"deadline"`
	}
	if readJSON(r, &in) != nil || in.ClassID == 0 || in.Title == "" || in.Deadline == "" {
		httpErr(w, 400, "class, title, and deadline required")
		return
	}

	execJSON(w, 201, `INSERT INTO assignments(class_id, teacher_id, subject, title, description, deadline)
		VALUES($1, $2, $3, $4, $5, $6::timestamptz)`, in.ClassID, tid, in.Subject, in.Title, in.Description, in.Deadline)
}

func handleGetSubmissions(w http.ResponseWriter, r *http.Request) {
	c := claims(r)
	tid, err := getTeacherID(c.UserID)
	if err != nil {
		httpErr(w, 403, "teacher profile required")
		return
	}

	rows, err := pool.Query(ctx, `
		SELECT sub.id, sub.assignment_id, s.id, s.name, s.roll, sub.submission_text, sub.marks, sub.feedback, sub.submitted_at::text
		FROM assignment_submissions sub
		JOIN assignments a ON a.id = sub.assignment_id
		JOIN students s ON s.id = sub.student_id
		WHERE a.teacher_id = $1
		ORDER BY sub.submitted_at DESC`, tid)
	if err != nil {
		serverErr(w, err)
		return
	}
	defer rows.Close()

	out := []AssignmentSubmission{}
	for rows.Next() {
		var sub AssignmentSubmission
		rows.Scan(&sub.ID, &sub.AssignmentID, &sub.StudentID, &sub.StudentName, &sub.StudentRoll, &sub.SubmissionText, &sub.Marks, &sub.Feedback, &sub.SubmittedAt)
		out = append(out, sub)
	}
	writeJSON(w, 200, out)
}

func handleCreateLeaveRequest(w http.ResponseWriter, r *http.Request) {
	c := claims(r)
	var in struct {
		Reason    string `json:"reason"`
		StartDate string `json:"start_date"`
		EndDate   string `json:"end_date"`
	}
	if readJSON(r, &in) != nil || in.Reason == "" || in.StartDate == "" || in.EndDate == "" {
		httpErr(w, 400, "reason, start date, and end date required")
		return
	}

	execJSON(w, 201, `INSERT INTO leave_requests(user_id, role, reason, start_date, end_date)
		VALUES($1, 'teacher', $2, $3::date, $4::date)`, c.UserID, in.Reason, in.StartDate, in.EndDate)
}
