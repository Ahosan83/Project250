-- Core tables
CREATE TABLE IF NOT EXISTS users (
	id SERIAL PRIMARY KEY,
	name TEXT NOT NULL,
	email TEXT NOT NULL UNIQUE,
	password_hash TEXT NOT NULL,
	role TEXT NOT NULL DEFAULT 'student',
	photo TEXT NOT NULL DEFAULT '',
	admin_tier TEXT NOT NULL DEFAULT 'Office Admin',
	two_fa_enabled BOOLEAN NOT NULL DEFAULT FALSE,
	permissions JSONB NOT NULL DEFAULT '[]'::jsonb
);
ALTER TABLE users
ADD COLUMN IF NOT EXISTS admin_tier TEXT NOT NULL DEFAULT 'Office Admin';
ALTER TABLE users
ADD COLUMN IF NOT EXISTS two_fa_enabled BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE users
ADD COLUMN IF NOT EXISTS permissions JSONB NOT NULL DEFAULT '[]'::jsonb;
CREATE TABLE IF NOT EXISTS classes (
	id SERIAL PRIMARY KEY,
	name TEXT NOT NULL,
	section TEXT NOT NULL DEFAULT 'A',
	class_group TEXT NOT NULL DEFAULT 'General'
);
ALTER TABLE classes
ADD COLUMN IF NOT EXISTS class_group TEXT NOT NULL DEFAULT 'General';
CREATE TABLE IF NOT EXISTS teachers (
	id SERIAL PRIMARY KEY,
	user_id INT REFERENCES users(id) ON DELETE
	SET NULL,
		name TEXT NOT NULL,
		email TEXT NOT NULL UNIQUE,
		subject TEXT NOT NULL DEFAULT '',
		phone TEXT NOT NULL DEFAULT '',
		photo TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS students (
	id SERIAL PRIMARY KEY,
	user_id INT REFERENCES users(id) ON DELETE
	SET NULL,
		name TEXT NOT NULL,
		roll TEXT NOT NULL,
		class_id INT REFERENCES classes(id) ON DELETE
	SET NULL,
		phone TEXT NOT NULL DEFAULT '',
		guardian TEXT NOT NULL DEFAULT '',
		face_descriptor JSONB,
		dob DATE,
		father_name TEXT NOT NULL DEFAULT '',
		mother_name TEXT NOT NULL DEFAULT '',
		present_address TEXT NOT NULL DEFAULT '',
		permanent_address TEXT NOT NULL DEFAULT '',
		blood_group TEXT NOT NULL DEFAULT '',
		admission_session TEXT NOT NULL DEFAULT '2026'
);
ALTER TABLE students
ADD COLUMN IF NOT EXISTS dob DATE;
ALTER TABLE students
ADD COLUMN IF NOT EXISTS father_name TEXT NOT NULL DEFAULT '';
ALTER TABLE students
ADD COLUMN IF NOT EXISTS mother_name TEXT NOT NULL DEFAULT '';
ALTER TABLE students
ADD COLUMN IF NOT EXISTS present_address TEXT NOT NULL DEFAULT '';
ALTER TABLE students
ADD COLUMN IF NOT EXISTS permanent_address TEXT NOT NULL DEFAULT '';
ALTER TABLE students
ADD COLUMN IF NOT EXISTS blood_group TEXT NOT NULL DEFAULT '';
ALTER TABLE students
ADD COLUMN IF NOT EXISTS admission_session TEXT NOT NULL DEFAULT '2026';
CREATE TABLE IF NOT EXISTS attendances (
	id SERIAL PRIMARY KEY,
	student_id INT NOT NULL REFERENCES students(id) ON DELETE CASCADE,
	class_id INT REFERENCES classes(id) ON DELETE
	SET NULL,
		date DATE NOT NULL,
		status TEXT NOT NULL DEFAULT 'present',
		UNIQUE(student_id, date)
);
CREATE TABLE IF NOT EXISTS exams (
	id SERIAL PRIMARY KEY,
	name TEXT NOT NULL,
	class_id INT REFERENCES classes(id) ON DELETE CASCADE,
	subject TEXT NOT NULL,
	exam_date DATE NOT NULL,
	total_marks NUMERIC(6, 2) NOT NULL DEFAULT 100
);
CREATE TABLE IF NOT EXISTS exam_results (
	id SERIAL PRIMARY KEY,
	exam_id INT NOT NULL REFERENCES exams(id) ON DELETE CASCADE,
	student_id INT NOT NULL REFERENCES students(id) ON DELETE CASCADE,
	marks NUMERIC(6, 2) NOT NULL,
	UNIQUE(exam_id, student_id)
);
CREATE TABLE IF NOT EXISTS fees (
	id SERIAL PRIMARY KEY,
	student_id INT NOT NULL REFERENCES students(id) ON DELETE CASCADE,
	title TEXT NOT NULL,
	amount NUMERIC(10, 2) NOT NULL,
	paid NUMERIC(10, 2) NOT NULL DEFAULT 0,
	due_date DATE NOT NULL
);
CREATE TABLE IF NOT EXISTS notices (
	id SERIAL PRIMARY KEY,
	title TEXT NOT NULL,
	body TEXT NOT NULL DEFAULT '',
	audience TEXT NOT NULL DEFAULT 'all',
	created_at TIMESTAMPTZ DEFAULT now()
);
-- Academic Operations Tables
CREATE TABLE IF NOT EXISTS class_teachers (
	id SERIAL PRIMARY KEY,
	teacher_id INT NOT NULL REFERENCES teachers(id) ON DELETE CASCADE,
	class_id INT NOT NULL REFERENCES classes(id) ON DELETE CASCADE,
	subject TEXT NOT NULL,
	UNIQUE(teacher_id, class_id, subject)
);
CREATE TABLE IF NOT EXISTS class_routines (
	id SERIAL PRIMARY KEY,
	class_id INT NOT NULL REFERENCES classes(id) ON DELETE CASCADE,
	teacher_id INT NOT NULL REFERENCES teachers(id) ON DELETE CASCADE,
	subject TEXT NOT NULL,
	day_of_week TEXT NOT NULL CHECK (
		day_of_week IN (
			'Sunday',
			'Monday',
			'Tuesday',
			'Wednesday',
			'Thursday',
			'Friday',
			'Saturday'
		)
	),
	start_time TIME NOT NULL,
	end_time TIME NOT NULL,
	room_no TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS assignments (
	id SERIAL PRIMARY KEY,
	class_id INT NOT NULL REFERENCES classes(id) ON DELETE CASCADE,
	teacher_id INT NOT NULL REFERENCES teachers(id) ON DELETE CASCADE,
	subject TEXT NOT NULL,
	title TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	deadline TIMESTAMPTZ NOT NULL,
	created_at TIMESTAMPTZ DEFAULT now()
);
CREATE TABLE IF NOT EXISTS assignment_submissions (
	id SERIAL PRIMARY KEY,
	assignment_id INT NOT NULL REFERENCES assignments(id) ON DELETE CASCADE,
	student_id INT NOT NULL REFERENCES students(id) ON DELETE CASCADE,
	submission_text TEXT NOT NULL DEFAULT '',
	file_url TEXT NOT NULL DEFAULT '',
	marks NUMERIC(5, 2) DEFAULT NULL,
	feedback TEXT NOT NULL DEFAULT '',
	submitted_at TIMESTAMPTZ DEFAULT now(),
	UNIQUE(assignment_id, student_id)
);
CREATE TABLE IF NOT EXISTS lesson_plans (
	id SERIAL PRIMARY KEY,
	teacher_id INT NOT NULL REFERENCES teachers(id) ON DELETE CASCADE,
	class_id INT NOT NULL REFERENCES classes(id) ON DELETE CASCADE,
	subject TEXT NOT NULL,
	chapter_title TEXT NOT NULL,
	topic_details TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL DEFAULT 'planned' CHECK (
		status IN ('planned', 'in_progress', 'completed')
	),
	planned_date DATE NOT NULL
);
CREATE TABLE IF NOT EXISTS leave_requests (
	id SERIAL PRIMARY KEY,
	user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	role TEXT NOT NULL DEFAULT 'teacher',
	reason TEXT NOT NULL,
	start_date DATE NOT NULL,
	end_date DATE NOT NULL,
	status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected')),
	created_at TIMESTAMPTZ DEFAULT now()
);
-- Module 1: Security & Audit Logs
CREATE TABLE IF NOT EXISTS audit_logs (
	id SERIAL PRIMARY KEY,
	actor_name TEXT NOT NULL,
	actor_role TEXT NOT NULL DEFAULT 'system',
	action_taken TEXT NOT NULL,
	ip_device TEXT NOT NULL DEFAULT 'Web Console',
	status TEXT NOT NULL DEFAULT 'Success',
	created_at TIMESTAMPTZ DEFAULT now()
);
-- Module 3: Employees, Security & Payroll
CREATE TABLE IF NOT EXISTS employees (
	id SERIAL PRIMARY KEY,
	employee_code TEXT NOT NULL UNIQUE,
	name TEXT NOT NULL,
	designation TEXT NOT NULL DEFAULT 'Staff',
	category TEXT NOT NULL DEFAULT 'Officers',
	duty_post TEXT NOT NULL DEFAULT '',
	shift_timing TEXT NOT NULL DEFAULT 'General',
	phone TEXT NOT NULL DEFAULT '',
	joining_date DATE NOT NULL DEFAULT CURRENT_DATE,
	basic_salary NUMERIC(10, 2) NOT NULL DEFAULT 0,
	status TEXT NOT NULL DEFAULT 'Active'
);
CREATE TABLE IF NOT EXISTS payroll_records (
	id SERIAL PRIMARY KEY,
	employee_id INT NOT NULL REFERENCES employees(id) ON DELETE CASCADE,
	month_year TEXT NOT NULL,
	basic_salary NUMERIC(10, 2) NOT NULL DEFAULT 0,
	allowances NUMERIC(10, 2) NOT NULL DEFAULT 0,
	deductions NUMERIC(10, 2) NOT NULL DEFAULT 0,
	net_payable NUMERIC(10, 2) NOT NULL DEFAULT 0,
	status TEXT NOT NULL DEFAULT 'Pending',
	paid_at TIMESTAMPTZ,
	UNIQUE(employee_id, month_year)
);
-- Module 4: Accounts, Meetings & Document Requests
CREATE TABLE IF NOT EXISTS accounts_ledger (
	id SERIAL PRIMARY KEY,
	txn_date DATE NOT NULL DEFAULT CURRENT_DATE,
	voucher_no TEXT NOT NULL,
	ledger_tab TEXT NOT NULL DEFAULT 'General Accounts',
	category TEXT NOT NULL DEFAULT 'General',
	description TEXT NOT NULL DEFAULT '',
	txn_type TEXT NOT NULL DEFAULT 'Income',
	amount NUMERIC(12, 2) NOT NULL DEFAULT 0,
	approved_by TEXT NOT NULL DEFAULT 'Principal',
	status TEXT NOT NULL DEFAULT 'Cleared'
);
CREATE TABLE IF NOT EXISTS meetings (
	id SERIAL PRIMARY KEY,
	title TEXT NOT NULL,
	category TEXT NOT NULL DEFAULT 'Admin & Staff',
	meeting_date DATE NOT NULL,
	meeting_time TEXT NOT NULL DEFAULT '10:00',
	venue TEXT NOT NULL DEFAULT '',
	agenda TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS document_requests (
	id SERIAL PRIMARY KEY,
	student_id INT REFERENCES students(id) ON DELETE CASCADE,
	doc_type TEXT NOT NULL,
	reason TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL DEFAULT 'Pending',
	requested_at TIMESTAMPTZ DEFAULT now()
);
-- Module 6: Library Inventory & Circulation
CREATE TABLE IF NOT EXISTS library_books (
	id SERIAL PRIMARY KEY,
	isbn_code TEXT NOT NULL,
	title TEXT NOT NULL,
	author TEXT NOT NULL DEFAULT '',
	category TEXT NOT NULL DEFAULT 'General',
	total_copies INT NOT NULL DEFAULT 1,
	available_copies INT NOT NULL DEFAULT 1
);
CREATE TABLE IF NOT EXISTS book_issues (
	id SERIAL PRIMARY KEY,
	book_id INT NOT NULL REFERENCES library_books(id) ON DELETE CASCADE,
	borrower_code TEXT NOT NULL,
	borrower_name TEXT NOT NULL,
	issue_date DATE NOT NULL DEFAULT CURRENT_DATE,
	due_date DATE NOT NULL,
	return_date DATE,
	fine_amount NUMERIC(10, 2) NOT NULL DEFAULT 0,
	status TEXT NOT NULL DEFAULT 'Issued'
);
-- Study Materials
CREATE TABLE IF NOT EXISTS study_materials (
	id SERIAL PRIMARY KEY,
	teacher_id INT REFERENCES teachers(id) ON DELETE
	SET NULL,
		class_id INT REFERENCES classes(id) ON DELETE CASCADE,
		subject TEXT NOT NULL DEFAULT '',
		title TEXT NOT NULL,
		material_type TEXT NOT NULL DEFAULT 'Class Note',
		file_url TEXT NOT NULL DEFAULT '',
		created_at TIMESTAMPTZ DEFAULT now()
);
-- ==================== UPGRADED LIBRARY SYSTEM SCHEMA (PHASE 1 - 3) ====================
ALTER TABLE library_books
ADD COLUMN IF NOT EXISTS publisher TEXT NOT NULL DEFAULT '';
ALTER TABLE library_books
ADD COLUMN IF NOT EXISTS edition TEXT NOT NULL DEFAULT '';
ALTER TABLE library_books
ADD COLUMN IF NOT EXISTS subject TEXT NOT NULL DEFAULT '';
ALTER TABLE library_books
ADD COLUMN IF NOT EXISTS target_class TEXT NOT NULL DEFAULT 'All Classes';
ALTER TABLE library_books
ADD COLUMN IF NOT EXISTS shelf_location TEXT NOT NULL DEFAULT '';
ALTER TABLE library_books
ADD COLUMN IF NOT EXISTS rack_no TEXT NOT NULL DEFAULT '';
ALTER TABLE library_books
ADD COLUMN IF NOT EXISTS cover_image TEXT NOT NULL DEFAULT '';
ALTER TABLE library_books
ADD COLUMN IF NOT EXISTS damaged_copies INT NOT NULL DEFAULT 0;
ALTER TABLE library_books
ADD COLUMN IF NOT EXISTS lost_copies INT NOT NULL DEFAULT 0;
CREATE TABLE IF NOT EXISTS book_copies (
	id SERIAL PRIMARY KEY,
	book_id INT NOT NULL REFERENCES library_books(id) ON DELETE CASCADE,
	accession_no TEXT NOT NULL UNIQUE,
	barcode TEXT NOT NULL UNIQUE,
	condition_status TEXT NOT NULL DEFAULT 'Good' CHECK (condition_status IN ('Good', 'Damaged', 'Lost')),
	status TEXT NOT NULL DEFAULT 'Available' CHECK (
		status IN ('Available', 'Issued', 'Reserved', 'Damaged', 'Lost')
	),
	created_at TIMESTAMPTZ DEFAULT now()
);
ALTER TABLE book_issues
ADD COLUMN IF NOT EXISTS copy_id INT REFERENCES book_copies(id) ON DELETE
SET NULL;
ALTER TABLE book_issues
ADD COLUMN IF NOT EXISTS accession_no TEXT NOT NULL DEFAULT '';
ALTER TABLE book_issues
ADD COLUMN IF NOT EXISTS borrower_role TEXT NOT NULL DEFAULT 'student';
ALTER TABLE book_issues
ADD COLUMN IF NOT EXISTS renew_count INT NOT NULL DEFAULT 0;
ALTER TABLE book_issues
ADD COLUMN IF NOT EXISTS fine_paid BOOLEAN NOT NULL DEFAULT FALSE;
CREATE TABLE IF NOT EXISTS book_reservations (
	id SERIAL PRIMARY KEY,
	book_id INT NOT NULL REFERENCES library_books(id) ON DELETE CASCADE,
	user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	member_code TEXT NOT NULL DEFAULT '',
	member_name TEXT NOT NULL DEFAULT '',
	member_role TEXT NOT NULL DEFAULT 'student',
	status TEXT NOT NULL DEFAULT 'Pending' CHECK (
		status IN (
			'Pending',
			'Approved',
			'Rejected',
			'Issued',
			'Cancelled'
		)
	),
	notes TEXT NOT NULL DEFAULT '',
	requested_at TIMESTAMPTZ DEFAULT now(),
	updated_at TIMESTAMPTZ DEFAULT now()
);
CREATE TABLE IF NOT EXISTS inventory_logs (
	id SERIAL PRIMARY KEY,
	book_id INT NOT NULL REFERENCES library_books(id) ON DELETE CASCADE,
	copy_id INT REFERENCES book_copies(id) ON DELETE
	SET NULL,
		action_type TEXT NOT NULL,
		quantity_change INT NOT NULL DEFAULT 0,
		notes TEXT NOT NULL DEFAULT '',
		actor_name TEXT NOT NULL DEFAULT 'Librarian',
		created_at TIMESTAMPTZ DEFAULT now()
);
CREATE TABLE IF NOT EXISTS library_settings (
	id INT PRIMARY KEY DEFAULT 1,
	student_borrow_limit INT NOT NULL DEFAULT 3,
	teacher_borrow_limit INT NOT NULL DEFAULT 6,
	student_loan_days INT NOT NULL DEFAULT 14,
	teacher_loan_days INT NOT NULL DEFAULT 30,
	fine_per_day NUMERIC(10, 2) NOT NULL DEFAULT 5,
	max_renewals INT NOT NULL DEFAULT 1,
	librarian_can_edit_books BOOLEAN NOT NULL DEFAULT TRUE,
	librarian_can_delete_books BOOLEAN NOT NULL DEFAULT TRUE,
	librarian_can_waive_fine BOOLEAN NOT NULL DEFAULT FALSE,
	updated_at TIMESTAMPTZ DEFAULT now()
);
INSERT INTO library_settings (id)
VALUES (1) ON CONFLICT (id) DO NOTHING;