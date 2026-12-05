package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func httpErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func serverErr(w http.ResponseWriter, err error) {
	log.Println(err)
	httpErr(w, 500, "server error")
}

func readJSON(r *http.Request, v any) error {
	return json.NewDecoder(r.Body).Decode(v)
}

func pathID(r *http.Request) int {
	id, _ := strconv.Atoi(r.PathValue("id"))
	return id
}

func execJSON(w http.ResponseWriter, code int, sql string, args ...any) {
	if _, err := pool.Exec(ctx, sql, args...); err != nil {
		log.Println(err)
		httpErr(w, 400, "operation failed (duplicate or invalid data)")
		return
	}
	writeJSON(w, code, map[string]string{"message": "ok"})
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(204)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	_ = godotenv.Load()
	_ = godotenv.Load("../.env")
	initJWT()
	connectDB()
	defer pool.Close()
	seedAdmin()

	m := http.NewServeMux()
	admin := func(h http.HandlerFunc) http.HandlerFunc { return auth(h, "admin") }
	staff := func(h http.HandlerFunc) http.HandlerFunc { return auth(h, "admin", "teacher") }
	anyUser := func(h http.HandlerFunc) http.HandlerFunc { return auth(h) }
	teacherOnly := func(h http.HandlerFunc) http.HandlerFunc { return auth(h, "teacher", "admin") }
	librarianOrAdmin := func(h http.HandlerFunc) http.HandlerFunc { return auth(h, "admin", "librarian") }

	// Auth & Profile
	m.HandleFunc("POST /api/register", handleRegister)
	m.HandleFunc("POST /api/login", handleLogin)
	m.HandleFunc("POST /api/reset-password", admin(handleResetPassword))
	m.HandleFunc("GET /api/me", anyUser(handleMe))
	m.HandleFunc("PUT /api/me/password", anyUser(handleChangePassword))

	// Teacher Portal Specialized Endpoints
	m.HandleFunc("GET /api/teacher/dashboard", teacherOnly(handleTeacherDashboard))
	m.HandleFunc("GET /api/teacher/classes", teacherOnly(handleTeacherClasses))
	m.HandleFunc("GET /api/teacher/students", teacherOnly(handleTeacherStudents))
	m.HandleFunc("GET /api/teacher/timetable", teacherOnly(handleTeacherTimetable))
	m.HandleFunc("POST /api/teacher/assignments", teacherOnly(handleCreateAssignment))
	m.HandleFunc("GET /api/teacher/submissions", teacherOnly(handleGetSubmissions))
	m.HandleFunc("POST /api/teacher/leave-requests", teacherOnly(handleCreateLeaveRequest))

	// Dashboard
	m.HandleFunc("GET /api/dashboard", staff(handleDashboard))

	// Classes
	m.HandleFunc("GET /api/classes", handleListClasses)
	m.HandleFunc("POST /api/classes", admin(handleCreateClass))
	m.HandleFunc("PUT /api/classes/{id}", admin(handleUpdateClass))
	m.HandleFunc("DELETE /api/classes/{id}", admin(handleDeleteClass))

	// Students
	m.HandleFunc("GET /api/students", staff(handleListStudents))
	m.HandleFunc("POST /api/students", staff(handleCreateStudent))
	m.HandleFunc("PUT /api/students/{id}", staff(handleUpdateStudent))
	m.HandleFunc("DELETE /api/students/{id}", admin(handleDeleteStudent))
	m.HandleFunc("PUT /api/students/{id}/face", staff(handleSetFace))
	m.HandleFunc("GET /api/student/profile", anyUser(handleStudentProfile))

	// Teachers
	m.HandleFunc("GET /api/teachers", staff(handleListTeachers))
	m.HandleFunc("POST /api/teachers", admin(handleCreateTeacher))
	m.HandleFunc("PUT /api/teachers/{id}", admin(handleUpdateTeacher))
	m.HandleFunc("DELETE /api/teachers/{id}", admin(handleDeleteTeacher))

	// Attendance (QR & Face)
	m.HandleFunc("GET /api/attendance", staff(handleListAttendance))
	m.HandleFunc("POST /api/attendance", staff(handleSaveAttendance))
	m.HandleFunc("POST /api/attendance/scan", anyUser(handleMarkAttendance))
	m.HandleFunc("GET /api/attendance/history", anyUser(handleGetAttendanceHistory))
	m.HandleFunc("POST /api/attendance/face", staff(handleFaceAttendance))
	m.HandleFunc("POST /api/attendance/self", auth(handleSelfAttendance, "student"))

	// Exams & Results
	m.HandleFunc("GET /api/exams", anyUser(handleListExams))
	m.HandleFunc("POST /api/exams", staff(handleCreateExam))
	m.HandleFunc("DELETE /api/exams/{id}", staff(handleDeleteExam))
	m.HandleFunc("GET /api/exams/{id}/results", anyUser(handleGetResults))
	m.HandleFunc("POST /api/exams/{id}/results", staff(handleSaveResults))

	// Fees
	m.HandleFunc("GET /api/fees", anyUser(handleListFees))
	m.HandleFunc("POST /api/fees", admin(handleCreateFee))
	m.HandleFunc("POST /api/fees/{id}/pay", admin(handlePayFee))
	m.HandleFunc("DELETE /api/fees/{id}", admin(handleDeleteFee))

	// Notices
	m.HandleFunc("GET /api/notices", anyUser(handleListNotices))
	m.HandleFunc("POST /api/notices", staff(handleCreateNotice))
	m.HandleFunc("DELETE /api/notices/{id}", staff(handleDeleteNotice))

	// Module 1: Security & Governance
	m.HandleFunc("GET /api/security/audit-logs", admin(handleListAuditLogs))
	m.HandleFunc("PUT /api/security/2fa", anyUser(handleToggle2FA))
	m.HandleFunc("GET /api/security/admins", admin(handleListAdminUsers))
	m.HandleFunc("POST /api/security/admins", admin(handleCreateAdminUser))
	m.HandleFunc("PUT /api/security/admins/{id}", admin(handleUpdateAdminUser))
	m.HandleFunc("DELETE /api/security/admins/{id}", admin(handleDeleteAdminUser))

	// Module 3: HR, Employees & Payroll
	m.HandleFunc("GET /api/employees", admin(handleListEmployees))
	m.HandleFunc("POST /api/employees", admin(handleCreateEmployee))
	m.HandleFunc("GET /api/payroll", admin(handleListPayroll))
	m.HandleFunc("POST /api/payroll/pay", admin(handleMarkPayrollPaid))

	// Module 4: Accounts, Meetings & Documents
	m.HandleFunc("GET /api/accounts", admin(handleListAccounts))
	m.HandleFunc("POST /api/accounts", admin(handleCreateAccountTxn))
	m.HandleFunc("GET /api/meetings", anyUser(handleListMeetings))
	m.HandleFunc("POST /api/meetings", admin(handleCreateMeeting))
	m.HandleFunc("GET /api/documents", anyUser(handleListDocumentRequests))
	m.HandleFunc("POST /api/documents", auth(handleCreateDocumentRequest, "student"))
	m.HandleFunc("PUT /api/documents/{id}", admin(handleUpdateDocumentStatus))

	// Module 6: Library Inventory & Circulation
	m.HandleFunc("GET /api/library/books", anyUser(handleListBooks))
	m.HandleFunc("POST /api/library/books", librarianOrAdmin(handleCreateBook))
	m.HandleFunc("PUT /api/library/books/{id}", librarianOrAdmin(handleUpdateBook))
	m.HandleFunc("DELETE /api/library/books/{id}", librarianOrAdmin(handleDeleteBook))
	m.HandleFunc("GET /api/library/books/{id}/copies", anyUser(handleListBookCopies))
	m.HandleFunc("PUT /api/library/copies/{id}", librarianOrAdmin(handleUpdateCopyCondition)) // <-- যোগ করুন
	m.HandleFunc("GET /api/library/members", librarianOrAdmin(handleListLibraryMembers))
	m.HandleFunc("GET /api/library/issues", anyUser(handleListBookIssues))
	m.HandleFunc("POST /api/library/issue", librarianOrAdmin(handleIssueBook))
	m.HandleFunc("POST /api/library/return/{id}", librarianOrAdmin(handleReturnBook))
	m.HandleFunc("POST /api/library/renew/{id}", librarianOrAdmin(handleRenewBook))
	m.HandleFunc("POST /api/library/fine/{id}/pay", librarianOrAdmin(handleCollectBookFine))
	m.HandleFunc("GET /api/library/reservations", anyUser(handleListBookReservations))         // <-- যোগ করুন
	m.HandleFunc("POST /api/library/reservations", anyUser(handleCreateBookReservation))       // <-- যোগ করুন
	m.HandleFunc("PUT /api/library/reservations/{id}", anyUser(handleUpdateBookReservation))   // <-- যোগ করুন
	m.HandleFunc("GET /api/library/inventory-logs", librarianOrAdmin(handleListInventoryLogs)) // <-- যোগ করুন
	m.HandleFunc("GET /api/library/reports", librarianOrAdmin(handleLibraryReports))           // <-- যোগ করুন
	m.HandleFunc("GET /api/library/settings", anyUser(handleGetLibrarySettings))
	m.HandleFunc("PUT /api/library/settings", librarianOrAdmin(handleUpdateLibrarySettings))

	// Study Materials & Class Routines
	m.HandleFunc("GET /api/study-materials", anyUser(handleListStudyMaterials))
	m.HandleFunc("POST /api/study-materials", staff(handleCreateStudyMaterial))
	m.HandleFunc("GET /api/materials", anyUser(handleListStudyMaterials))
	m.HandleFunc("POST /api/materials", staff(handleCreateStudyMaterial))
	m.HandleFunc("GET /api/routines", anyUser(handleListRoutines))
	m.HandleFunc("POST /api/routines", staff(handleCreateRoutine))

	// Frontend Static Files (Must be last)
	m.Handle("/", http.FileServer(http.Dir(env("FRONTEND_DIR", "../frontend"))))

	addr := ":" + env("PORT", "8080")
	log.Println("School Management running on http://localhost" + addr)
	log.Fatal(http.ListenAndServe(addr, cors(m)))
}
