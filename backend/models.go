package main

type User struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Email        string `json:"email"`
	PasswordHash string `json:"-"`
	Role         string `json:"role"`
	StudentID    int    `json:"student_id,omitempty"`
	Photo        string `json:"photo"`
}

type Class struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Section      string `json:"section"`
	StudentCount int    `json:"student_count,omitempty"`
}

type Student struct {
	ID        int    `json:"id"`
	UserID    int    `json:"user_id"`
	Name      string `json:"name"`
	Roll      string `json:"roll"`
	ClassID   int    `json:"class_id"`
	ClassName string `json:"class_name,omitempty"`
	Phone     string `json:"phone"`
	Guardian  string `json:"guardian"`
	HasFace   bool   `json:"has_face,omitempty"`
}

type Teacher struct {
	ID      int    `json:"id"`
	UserID  int    `json:"user_id"`
	Name    string `json:"name"`
	Email   string `json:"email"`
	Subject string `json:"subject"`
	Phone   string `json:"phone"`
	Photo   string `json:"photo"`
}

type Attendance struct {
	ID        int    `json:"id"`
	StudentID int    `json:"student_id"`
	ClassID   int    `json:"class_id"`
	Date      string `json:"date"`
	Status    string `json:"status"`
}

type Exam struct {
	ID         int     `json:"id"`
	Name       string  `json:"name"`
	ClassID    int     `json:"class_id"`
	ClassName  string  `json:"class_name,omitempty"`
	Subject    string  `json:"subject,omitempty"`
	TotalMarks float64 `json:"total_marks,omitempty"`
	Date       string  `json:"date"`
}

type Result struct {
	ID        int     `json:"id"`
	ExamID    int     `json:"exam_id"`
	StudentID int     `json:"student_id"`
	Marks     float64 `json:"marks"`
	Grade     string  `json:"grade"`
	Name      string  `json:"name,omitempty"`
	Roll      string  `json:"roll,omitempty"`
}

type Fee struct {
	ID          int     `json:"id"`
	StudentID   int     `json:"student_id"`
	StudentName string  `json:"student_name,omitempty"`
	Title       string  `json:"title"`
	Amount      float64 `json:"amount"`
	Paid        float64 `json:"paid"`
	DueDate     string  `json:"due_date"`
}

type Notice struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Content   string `json:"content,omitempty"`
	Body      string `json:"body,omitempty"`
	Audience  string `json:"audience"`
	CreatedAt string `json:"created_at"`
}

type TeacherDashboardSummary struct {
	AssignedClasses  int `json:"assigned_classes"`
	AssignedStudents int `json:"assigned_students"`
	TodayClasses     int `json:"today_classes"`
	PendingReviews   int `json:"pending_reviews"`
	UpcomingExams    int `json:"upcoming_exams"`
}

type ClassRoutine struct {
	ID        int    `json:"id"`
	ClassID   int    `json:"class_id"`
	ClassName string `json:"class_name,omitempty"`
	TeacherID int    `json:"teacher_id"`
	Subject   string `json:"subject"`
	DayOfWeek string `json:"day_of_week"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
	RoomNo    string `json:"room_no"`
}

type AssignmentSubmission struct {
	ID             int     `json:"id"`
	AssignmentID   int     `json:"assignment_id"`
	StudentID      int     `json:"student_id"`
	StudentName    string  `json:"student_name,omitempty"`
	StudentRoll    string  `json:"student_roll,omitempty"`
	Roll           string  `json:"roll,omitempty"`
	SubmissionText string  `json:"submission_text,omitempty"`
	FileUrl        string  `json:"file_url"`
	SubmittedAt    string  `json:"submitted_at"`
	Marks          float64 `json:"marks,omitempty"`
	Feedback       string  `json:"feedback,omitempty"`
}
