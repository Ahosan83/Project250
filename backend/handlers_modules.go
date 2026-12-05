package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// ==================== MODULE 1: SECURITY, 2FA & AUDIT LOGS ====================

func handleListAuditLogs(w http.ResponseWriter, r *http.Request) {
	rows, err := pool.Query(ctx, `
		SELECT id, actor_name, actor_role, action_taken, ip_device, status, to_char(created_at, 'YYYY-MM-DD HH24:MI')
		FROM audit_logs ORDER BY id DESC LIMIT 50`)
	if err != nil {
		serverErr(w, err)
		return
	}
	defer rows.Close()

	var list []map[string]any
	for rows.Next() {
		var id int
		var actor, role, action, ip, status, ts string
		if err := rows.Scan(&id, &actor, &role, &action, &ip, &status, &ts); err == nil {
			list = append(list, map[string]any{
				"id": id, "actor_name": actor, "actor_role": role,
				"action_taken": action, "ip_device": ip, "status": status, "created_at": ts,
			})
		}
	}
	if list == nil {
		list = []map[string]any{}
	}
	writeJSON(w, 200, list)
}

func handleToggle2FA(w http.ResponseWriter, r *http.Request) {
	c := claims(r)
	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := readJSON(r, &req); err != nil {
		httpErr(w, 400, "invalid request")
		return
	}
	_, err := pool.Exec(ctx, `UPDATE users SET two_fa_enabled = $1 WHERE id = $2`, req.Enabled, c.UserID)
	if err != nil {
		serverErr(w, err)
		return
	}
	actor := fmt.Sprintf("User #%d", c.UserID)
	_, _ = pool.Exec(ctx, `INSERT INTO audit_logs (actor_name, actor_role, action_taken) VALUES ($1, $2, $3)`,
		actor, c.Role, "Updated 2FA security setting")
	writeJSON(w, 200, map[string]any{"message": "2FA updated", "two_fa_enabled": req.Enabled})
}

func handleListAdminUsers(w http.ResponseWriter, r *http.Request) {
	rows, err := pool.Query(ctx, `
		SELECT id, name, email, COALESCE(admin_tier, 'Office Admin'), COALESCE(two_fa_enabled, false), COALESCE(permissions, '[]'::jsonb)::text
		FROM users WHERE role = 'admin' ORDER BY id ASC`)
	if err != nil {
		serverErr(w, err)
		return
	}
	defer rows.Close()

	var list []map[string]any
	for rows.Next() {
		var id int
		var name, email, tier, permsRaw string
		var twoFA bool
		if err := rows.Scan(&id, &name, &email, &tier, &twoFA, &permsRaw); err == nil {
			var perms []string
			_ = json.Unmarshal([]byte(permsRaw), &perms)
			if perms == nil {
				perms = []string{}
			}
			list = append(list, map[string]any{
				"id": id, "name": name, "email": email, "admin_tier": tier,
				"two_fa_enabled": twoFA, "permissions": perms,
			})
		}
	}
	if list == nil {
		list = []map[string]any{}
	}
	writeJSON(w, 200, list)
}

func handleCreateAdminUser(w http.ResponseWriter, r *http.Request) {
	c := claims(r)
	var req struct {
		Name         string `json:"name"`
		Email        string `json:"email"`
		Password     string `json:"password"`
		AdminTier    string `json:"admin_tier"`
		TwoFAEnabled bool   `json:"two_fa_enabled"`
	}
	if err := readJSON(r, &req); err != nil || req.Name == "" || req.Email == "" || len(req.Password) < 6 {
		httpErr(w, 400, "name, valid email, and password (min 6 chars) required")
		return
	}
	if req.AdminTier == "" {
		req.AdminTier = "Office Admin"
	}
	hash, err := hashPassword(req.Password)
	if err != nil {
		serverErr(w, err)
		return
	}
	_, err = pool.Exec(ctx, `
		INSERT INTO users (name, email, password_hash, role, admin_tier, two_fa_enabled)
		VALUES ($1, $2, $3, 'admin', $4, $5)`,
		req.Name, req.Email, hash, req.AdminTier, req.TwoFAEnabled)
	if err != nil {
		httpErr(w, 400, "email already exists or invalid data")
		return
	}
	_, _ = pool.Exec(ctx, `INSERT INTO audit_logs (actor_name, actor_role, action_taken) VALUES ($1, $2, $3)`,
		fmt.Sprintf("Admin #%d", c.UserID), c.Role, "Granted "+req.AdminTier+" access to "+req.Email)
	writeJSON(w, 201, map[string]string{"message": "admin user created"})
}

func handleUpdateAdminUser(w http.ResponseWriter, r *http.Request) {
	c := claims(r)
	id := pathID(r)
	var req struct {
		Name         string   `json:"name"`
		AdminTier    string   `json:"admin_tier"`
		TwoFAEnabled bool     `json:"two_fa_enabled"`
		Permissions  []string `json:"permissions"`
	}
	if err := readJSON(r, &req); err != nil || req.Name == "" {
		httpErr(w, 400, "invalid admin update payload")
		return
	}
	permsBytes, _ := json.Marshal(req.Permissions)
	_, err := pool.Exec(ctx, `
		UPDATE users SET name = $1, admin_tier = $2, two_fa_enabled = $3, permissions = $4::jsonb
		WHERE id = $5 AND role = 'admin'`,
		req.Name, req.AdminTier, req.TwoFAEnabled, string(permsBytes), id)
	if err != nil {
		serverErr(w, err)
		return
	}
	_, _ = pool.Exec(ctx, `INSERT INTO audit_logs (actor_name, actor_role, action_taken) VALUES ($1, $2, $3)`,
		fmt.Sprintf("Admin #%d", c.UserID), c.Role, fmt.Sprintf("Updated permissions for admin #%d (%s)", id, req.AdminTier))
	writeJSON(w, 200, map[string]string{"message": "admin permissions updated"})
}

func handleDeleteAdminUser(w http.ResponseWriter, r *http.Request) {
	c := claims(r)
	id := pathID(r)
	if id == c.UserID {
		httpErr(w, 400, "you cannot revoke your own active admin account")
		return
	}
	_, err := pool.Exec(ctx, `DELETE FROM users WHERE id = $1 AND role = 'admin'`, id)
	if err != nil {
		serverErr(w, err)
		return
	}
	_, _ = pool.Exec(ctx, `INSERT INTO audit_logs (actor_name, actor_role, action_taken) VALUES ($1, $2, $3)`,
		fmt.Sprintf("Admin #%d", c.UserID), c.Role, fmt.Sprintf("Revoked admin access for user #%d", id))
	writeJSON(w, 200, map[string]string{"message": "admin access revoked"})
}

// ==================== MODULE 3: EMPLOYEES, SECURITY & PAYROLL ====================

func handleListEmployees(w http.ResponseWriter, r *http.Request) {
	rows, err := pool.Query(ctx, `
		SELECT id, employee_code, name, designation, category, duty_post, shift_timing, phone,
		       to_char(joining_date, 'YYYY-MM-DD'), basic_salary, status
		FROM employees ORDER BY id DESC`)
	if err != nil {
		serverErr(w, err)
		return
	}
	defer rows.Close()

	var list []map[string]any
	for rows.Next() {
		var id int
		var code, name, desig, cat, post, shift, phone, jdate, status string
		var sal float64
		if err := rows.Scan(&id, &code, &name, &desig, &cat, &post, &shift, &phone, &jdate, &sal, &status); err == nil {
			list = append(list, map[string]any{
				"id": id, "employee_code": code, "name": name, "designation": desig,
				"category": cat, "duty_post": post, "shift_timing": shift,
				"phone": phone, "joining_date": jdate, "basic_salary": sal, "status": status,
			})
		}
	}
	if list == nil {
		list = []map[string]any{}
	}
	writeJSON(w, 200, list)
}

func handleCreateEmployee(w http.ResponseWriter, r *http.Request) {
	var req struct {
		EmployeeCode string  `json:"employee_code"`
		Name         string  `json:"name"`
		Designation  string  `json:"designation"`
		Category     string  `json:"category"`
		DutyPost     string  `json:"duty_post"`
		ShiftTiming  string  `json:"shift_timing"`
		Phone        string  `json:"phone"`
		BasicSalary  float64 `json:"basic_salary"`
	}
	if err := readJSON(r, &req); err != nil || req.Name == "" {
		httpErr(w, 400, "invalid employee data")
		return
	}
	execJSON(w, 201, `
		INSERT INTO employees (employee_code, name, designation, category, duty_post, shift_timing, phone, basic_salary)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		req.EmployeeCode, req.Name, req.Designation, req.Category, req.DutyPost, req.ShiftTiming, req.Phone, req.BasicSalary)
}

func handleListPayroll(w http.ResponseWriter, r *http.Request) {
	monthYear := r.URL.Query().Get("month")
	if monthYear == "" {
		monthYear = time.Now().Format("January 2006")
	}
	rows, err := pool.Query(ctx, `
		SELECT e.id, e.employee_code, e.name, e.category, e.basic_salary,
		       COALESCE(p.id, 0), COALESCE(p.allowances, 0), COALESCE(p.deductions, 0),
		       COALESCE(p.net_payable, e.basic_salary), COALESCE(p.status, 'Pending')
		FROM employees e
		LEFT JOIN payroll_records p ON p.employee_id = e.id AND p.month_year = $1
		ORDER BY e.id ASC`, monthYear)
	if err != nil {
		serverErr(w, err)
		return
	}
	defer rows.Close()

	var list []map[string]any
	for rows.Next() {
		var empID, payID int
		var code, name, cat, status string
		var basic, allow, ded, net float64
		if err := rows.Scan(&empID, &code, &name, &cat, &basic, &payID, &allow, &ded, &net, &status); err == nil {
			list = append(list, map[string]any{
				"employee_id": empID, "employee_code": code, "name": name, "category": cat,
				"basic_salary": basic, "payroll_id": payID, "allowances": allow,
				"deductions": ded, "net_payable": net, "status": status, "month_year": monthYear,
			})
		}
	}
	if list == nil {
		list = []map[string]any{}
	}
	writeJSON(w, 200, list)
}

func handleMarkPayrollPaid(w http.ResponseWriter, r *http.Request) {
	var req struct {
		EmployeeID  int     `json:"employee_id"`
		MonthYear   string  `json:"month_year"`
		BasicSalary float64 `json:"basic_salary"`
		Allowances  float64 `json:"allowances"`
		Deductions  float64 `json:"deductions"`
	}
	if err := readJSON(r, &req); err != nil {
		httpErr(w, 400, "invalid payload")
		return
	}
	net := req.BasicSalary + req.Allowances - req.Deductions
	execJSON(w, 200, `
		INSERT INTO payroll_records (employee_id, month_year, basic_salary, allowances, deductions, net_payable, status, paid_at)
		VALUES ($1, $2, $3, $4, $5, $6, 'Paid', now())
		ON CONFLICT (employee_id, month_year)
		DO UPDATE SET allowances=$4, deductions=$5, net_payable=$6, status='Paid', paid_at=now()`,
		req.EmployeeID, req.MonthYear, req.BasicSalary, req.Allowances, req.Deductions, net)
}

// ==================== MODULE 4: ACCOUNTS, DOCUMENTS & MEETINGS ====================

func handleListAccounts(w http.ResponseWriter, r *http.Request) {
	rows, err := pool.Query(ctx, `
		SELECT id, to_char(txn_date, 'YYYY-MM-DD'), voucher_no, ledger_tab, category, description, txn_type, amount, approved_by, status
		FROM accounts_ledger ORDER BY id DESC`)
	if err != nil {
		serverErr(w, err)
		return
	}
	defer rows.Close()

	var list []map[string]any
	for rows.Next() {
		var id int
		var dt, vno, tab, cat, desc, ttype, appBy, status string
		var amt float64
		if err := rows.Scan(&id, &dt, &vno, &tab, &cat, &desc, &ttype, &amt, &appBy, &status); err == nil {
			list = append(list, map[string]any{
				"id": id, "txn_date": dt, "voucher_no": vno, "ledger_tab": tab,
				"category": cat, "description": desc, "txn_type": ttype,
				"amount": amt, "approved_by": appBy, "status": status,
			})
		}
	}
	if list == nil {
		list = []map[string]any{}
	}
	writeJSON(w, 200, list)
}

func handleCreateAccountTxn(w http.ResponseWriter, r *http.Request) {
	var req struct {
		VoucherNo   string  `json:"voucher_no"`
		LedgerTab   string  `json:"ledger_tab"`
		Category    string  `json:"category"`
		Description string  `json:"description"`
		TxnType     string  `json:"txn_type"`
		Amount      float64 `json:"amount"`
		ApprovedBy  string  `json:"approved_by"`
	}
	if err := readJSON(r, &req); err != nil || req.Amount <= 0 {
		httpErr(w, 400, "invalid transaction")
		return
	}
	execJSON(w, 201, `
		INSERT INTO accounts_ledger (voucher_no, ledger_tab, category, description, txn_type, amount, approved_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		req.VoucherNo, req.LedgerTab, req.Category, req.Description, req.TxnType, req.Amount, req.ApprovedBy)
}

func handleListMeetings(w http.ResponseWriter, r *http.Request) {
	rows, err := pool.Query(ctx, `
		SELECT id, title, category, to_char(meeting_date, 'YYYY-MM-DD'), meeting_time, venue, agenda
		FROM meetings ORDER BY meeting_date DESC`)
	if err != nil {
		serverErr(w, err)
		return
	}
	defer rows.Close()

	var list []map[string]any
	for rows.Next() {
		var id int
		var title, cat, dt, tm, venue, agenda string
		if err := rows.Scan(&id, &title, &cat, &dt, &tm, &venue, &agenda); err == nil {
			list = append(list, map[string]any{
				"id": id, "title": title, "category": cat, "meeting_date": dt,
				"meeting_time": tm, "venue": venue, "agenda": agenda,
			})
		}
	}
	if list == nil {
		list = []map[string]any{}
	}
	writeJSON(w, 200, list)
}

func handleCreateMeeting(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title       string `json:"title"`
		Category    string `json:"category"`
		MeetingDate string `json:"meeting_date"`
		MeetingTime string `json:"meeting_time"`
		Venue       string `json:"venue"`
		Agenda      string `json:"agenda"`
	}
	if err := readJSON(r, &req); err != nil || req.Title == "" {
		httpErr(w, 400, "invalid meeting data")
		return
	}
	execJSON(w, 201, `
		INSERT INTO meetings (title, category, meeting_date, meeting_time, venue, agenda)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		req.Title, req.Category, req.MeetingDate, req.MeetingTime, req.Venue, req.Agenda)
}

func handleListDocumentRequests(w http.ResponseWriter, r *http.Request) {
	rows, err := pool.Query(ctx, `
		SELECT d.id, COALESCE(d.student_id, 0), COALESCE(s.name, 'Student'), COALESCE(s.roll, ''), d.doc_type, d.reason, d.status,
		       to_char(d.requested_at, 'YYYY-MM-DD')
		FROM document_requests d
		LEFT JOIN students s ON s.id = d.student_id
		ORDER BY d.id DESC`)
	if err != nil {
		serverErr(w, err)
		return
	}
	defer rows.Close()

	var list []map[string]any
	for rows.Next() {
		var id, sid int
		var sname, roll, dtype, reason, status, dt string
		if err := rows.Scan(&id, &sid, &sname, &roll, &dtype, &reason, &status, &dt); err == nil {
			list = append(list, map[string]any{
				"id": id, "student_id": sid, "student_name": sname, "roll": roll,
				"doc_type": dtype, "reason": reason, "status": status, "created_at": dt, "requested_at": dt,
			})
		}
	}
	if list == nil {
		list = []map[string]any{}
	}
	writeJSON(w, 200, list)
}

func handleCreateDocumentRequest(w http.ResponseWriter, r *http.Request) {
	c := claims(r)
	var req struct {
		DocType string `json:"doc_type"`
		Reason  string `json:"reason"`
	}
	if err := readJSON(r, &req); err != nil || req.DocType == "" {
		httpErr(w, 400, "document type required")
		return
	}
	execJSON(w, 201, `INSERT INTO document_requests (student_id, doc_type, reason) VALUES (NULLIF($1, 0), $2, $3)`,
		c.StudentID, req.DocType, req.Reason)
}

func handleUpdateDocumentStatus(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	var req struct {
		Status string `json:"status"`
	}
	if err := readJSON(r, &req); err != nil {
		httpErr(w, 400, "invalid status")
		return
	}
	execJSON(w, 200, `UPDATE document_requests SET status = $1 WHERE id = $2`, req.Status, id)
}

// ==================== MODULE 6: LIBRARY INVENTORY & ISSUE/RETURN ====================

func handleListBooks(w http.ResponseWriter, r *http.Request) {
	rows, err := pool.Query(ctx, `
		SELECT id, isbn_code, title, author, category, total_copies, available_copies,
		       COALESCE(publisher, ''), COALESCE(edition, ''), COALESCE(subject, ''),
		       COALESCE(target_class, 'All Classes'), COALESCE(shelf_location, ''),
		       COALESCE(rack_no, ''), COALESCE(cover_image, ''),
		       COALESCE(damaged_copies, 0), COALESCE(lost_copies, 0)
		FROM library_books ORDER BY id DESC`)
	if err != nil {
		serverErr(w, err)
		return
	}
	defer rows.Close()

	var list []map[string]any
	for rows.Next() {
		var id, total, avail, damaged, lost int
		var isbn, title, author, cat, pub, ed, subj, tcls, shelf, rack, cover string
		if err := rows.Scan(&id, &isbn, &title, &author, &cat, &total, &avail,
			&pub, &ed, &subj, &tcls, &shelf, &rack, &cover, &damaged, &lost); err == nil {
			list = append(list, map[string]any{
				"id": id, "isbn_code": isbn, "title": title, "author": author,
				"category": cat, "total_copies": total, "available_copies": avail,
				"publisher": pub, "edition": ed, "subject": subj,
				"target_class": tcls, "shelf_location": shelf, "rack_no": rack,
				"cover_image": cover, "damaged_copies": damaged, "lost_copies": lost,
			})
		}
	}
	if list == nil {
		list = []map[string]any{}
	}
	writeJSON(w, 200, list)
}

func generateBookCopies(bookID int, startIdx int, count int) {
	for i := 0; i < count; i++ {
		seq := startIdx + i
		accNo := fmt.Sprintf("ACC-%04d-%02d", bookID, seq)
		barcode := fmt.Sprintf("LIB250-%04d-%02d", bookID, seq)
		_, _ = pool.Exec(ctx, `
			INSERT INTO book_copies (book_id, accession_no, barcode, condition_status, status)
			VALUES ($1, $2, $3, 'Good', 'Available')
			ON CONFLICT DO NOTHING`, bookID, accNo, barcode)
	}
}

func handleCreateBook(w http.ResponseWriter, r *http.Request) {
	c := claims(r)
	var req struct {
		IsbnCode      string `json:"isbn_code"`
		Title         string `json:"title"`
		Author        string `json:"author"`
		Publisher     string `json:"publisher"`
		Edition       string `json:"edition"`
		Category      string `json:"category"`
		Subject       string `json:"subject"`
		TargetClass   string `json:"target_class"`
		ShelfLocation string `json:"shelf_location"`
		RackNo        string `json:"rack_no"`
		CoverImage    string `json:"cover_image"`
		TotalCopies   int    `json:"total_copies"`
	}
	if err := readJSON(r, &req); err != nil || req.Title == "" {
		httpErr(w, 400, "invalid book details")
		return
	}
	if req.TotalCopies < 1 {
		req.TotalCopies = 1
	}
	if req.TargetClass == "" {
		req.TargetClass = "All Classes"
	}

	var bookID int
	err := pool.QueryRow(ctx, `
		INSERT INTO library_books (
			isbn_code, title, author, publisher, edition, category, subject,
			target_class, shelf_location, rack_no, cover_image, total_copies, available_copies
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $12)
		RETURNING id`,
		req.IsbnCode, req.Title, req.Author, req.Publisher, req.Edition, req.Category, req.Subject,
		req.TargetClass, req.ShelfLocation, req.RackNo, req.CoverImage, req.TotalCopies).Scan(&bookID)
	if err != nil {
		serverErr(w, err)
		return
	}

	generateBookCopies(bookID, 1, req.TotalCopies)

	_, _ = pool.Exec(ctx, `
		INSERT INTO inventory_logs (book_id, action_type, quantity_change, notes, actor_name)
		VALUES ($1, 'Acquisition', $2, $3, $4)`,
		bookID, req.TotalCopies, "Added new book: "+req.Title, fmt.Sprintf("%s #%d", c.Role, c.UserID))

	writeJSON(w, 201, map[string]any{"message": "book created", "id": bookID})
}

func handleUpdateBook(w http.ResponseWriter, r *http.Request) {
	c := claims(r)
	if c.Role != "admin" {
		var canEdit bool
		_ = pool.QueryRow(ctx, `SELECT librarian_can_edit_books FROM library_settings WHERE id = 1`).Scan(&canEdit)
		if !canEdit {
			httpErr(w, 403, "admin has disabled book editing for librarians")
			return
		}
	}

	id := pathID(r)
	var req struct {
		IsbnCode      string `json:"isbn_code"`
		Title         string `json:"title"`
		Author        string `json:"author"`
		Publisher     string `json:"publisher"`
		Edition       string `json:"edition"`
		Category      string `json:"category"`
		Subject       string `json:"subject"`
		TargetClass   string `json:"target_class"`
		ShelfLocation string `json:"shelf_location"`
		RackNo        string `json:"rack_no"`
		CoverImage    string `json:"cover_image"`
		TotalCopies   int    `json:"total_copies"`
	}
	if err := readJSON(r, &req); err != nil || req.Title == "" || req.TotalCopies < 1 {
		httpErr(w, 400, "valid title and total copies required")
		return
	}

	var oldTotal int
	_ = pool.QueryRow(ctx, `SELECT total_copies FROM library_books WHERE id = $1`, id).Scan(&oldTotal)

	_, err := pool.Exec(ctx, `
		UPDATE library_books
		SET isbn_code = $1,
		    title = $2,
		    author = $3,
		    publisher = $4,
		    edition = $5,
		    category = $6,
		    subject = $7,
		    target_class = $8,
		    shelf_location = $9,
		    rack_no = $10,
		    cover_image = CASE WHEN $11 <> '' THEN $11 ELSE cover_image END,
		    available_copies = GREATEST(0, available_copies + ($12 - total_copies)),
		    total_copies = $12
		WHERE id = $13`,
		req.IsbnCode, req.Title, req.Author, req.Publisher, req.Edition, req.Category, req.Subject,
		req.TargetClass, req.ShelfLocation, req.RackNo, req.CoverImage, req.TotalCopies, id)
	if err != nil {
		serverErr(w, err)
		return
	}

	if req.TotalCopies > oldTotal {
		diff := req.TotalCopies - oldTotal
		generateBookCopies(id, oldTotal+1, diff)
		_, _ = pool.Exec(ctx, `
			INSERT INTO inventory_logs (book_id, action_type, quantity_change, notes, actor_name)
			VALUES ($1, 'Stock Added', $2, 'Added extra physical copies', $3)`,
			id, diff, fmt.Sprintf("%s #%d", c.Role, c.UserID))
	}

	writeJSON(w, 200, map[string]string{"message": "book updated"})
}

func handleDeleteBook(w http.ResponseWriter, r *http.Request) {
	c := claims(r)
	if c.Role != "admin" {
		var canDelete bool
		_ = pool.QueryRow(ctx, `SELECT librarian_can_delete_books FROM library_settings WHERE id = 1`).Scan(&canDelete)
		if !canDelete {
			httpErr(w, 403, "admin has disabled book deletion for librarians")
			return
		}
	}
	id := pathID(r)
	_, _ = pool.Exec(ctx, `INSERT INTO audit_logs (actor_name, actor_role, action_taken) VALUES ($1, $2, $3)`,
		fmt.Sprintf("%s #%d", c.Role, c.UserID), c.Role, fmt.Sprintf("Deleted library book #%d", id))
	execJSON(w, 200, `DELETE FROM library_books WHERE id = $1`, id)
}

func handleListBookCopies(w http.ResponseWriter, r *http.Request) {
	bookID := pathID(r)
	var total int
	_ = pool.QueryRow(ctx, `SELECT total_copies FROM library_books WHERE id = $1`, bookID).Scan(&total)

	var existingCount int
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM book_copies WHERE book_id = $1`, bookID).Scan(&existingCount)
	if existingCount == 0 && total > 0 {
		generateBookCopies(bookID, 1, total)
	}

	rows, err := pool.Query(ctx, `
		SELECT id, book_id, accession_no, barcode, condition_status, status
		FROM book_copies WHERE book_id = $1 ORDER BY id ASC`, bookID)
	if err != nil {
		serverErr(w, err)
		return
	}
	defer rows.Close()

	var list []map[string]any
	for rows.Next() {
		var id, bid int
		var acc, bar, cond, st string
		if err := rows.Scan(&id, &bid, &acc, &bar, &cond, &st); err == nil {
			list = append(list, map[string]any{
				"id": id, "book_id": bid, "accession_no": acc,
				"barcode": bar, "condition_status": cond, "status": st,
			})
		}
	}
	if list == nil {
		list = []map[string]any{}
	}
	writeJSON(w, 200, list)
}

func handleListLibraryMembers(w http.ResponseWriter, r *http.Request) {
	var stuLimit, tchLimit int
	_ = pool.QueryRow(ctx, `SELECT student_borrow_limit, teacher_borrow_limit FROM library_settings WHERE id = 1`).Scan(&stuLimit, &tchLimit)
	if stuLimit < 1 {
		stuLimit = 3
	}
	if tchLimit < 1 {
		tchLimit = 6
	}

	type Member struct {
		MemberCode     string `json:"member_code"`
		Role           string `json:"role"`
		Name           string `json:"name"`
		ClassOrSubject string `json:"class_or_subject"`
		Phone          string `json:"phone"`
		BorrowLimit    int    `json:"borrow_limit"`
		ActiveLoans    int    `json:"active_loans"`
		TotalBorrowed  int    `json:"total_borrowed"`
		Status         string `json:"status"`
	}

	list := []Member{}

	// Students
	sRows, err := pool.Query(ctx, `
		SELECT s.id, COALESCE(s.roll, ''), s.name, COALESCE(c.name || ' (' || c.section || ')', 'Unassigned'), COALESCE(s.phone, ''),
		       (SELECT COUNT(*) FROM book_issues bi WHERE bi.status = 'Issued' AND (bi.borrower_code = 'STU-' || s.id::text OR bi.borrower_code = s.roll)),
		       (SELECT COUNT(*) FROM book_issues bi WHERE bi.borrower_code = 'STU-' || s.id::text OR bi.borrower_code = s.roll)
		FROM students s
		LEFT JOIN classes c ON c.id = s.class_id
		ORDER BY s.id ASC`)
	if err == nil {
		defer sRows.Close()
		for sRows.Next() {
			var id, active, total int
			var roll, name, cls, phone string
			if err := sRows.Scan(&id, &roll, &name, &cls, &phone, &active, &total); err == nil {
				code := fmt.Sprintf("STU-%d", id)
				list = append(list, Member{
					MemberCode: code, Role: "Student", Name: name,
					ClassOrSubject: cls + " · Roll " + roll, Phone: phone,
					BorrowLimit: stuLimit, ActiveLoans: active, TotalBorrowed: total,
					Status: "Active",
				})
			}
		}
	}

	// Teachers
	tRows, err := pool.Query(ctx, `
		SELECT t.id, t.name, COALESCE(t.subject, 'General'), COALESCE(t.phone, ''),
		       (SELECT COUNT(*) FROM book_issues bi WHERE bi.status = 'Issued' AND bi.borrower_code = 'TCH-' || t.id::text),
		       (SELECT COUNT(*) FROM book_issues bi WHERE bi.borrower_code = 'TCH-' || t.id::text)
		FROM teachers t
		ORDER BY t.id ASC`)
	if err == nil {
		defer tRows.Close()
		for tRows.Next() {
			var id, active, total int
			var name, subj, phone string
			if err := tRows.Scan(&id, &name, &subj, &phone, &active, &total); err == nil {
				code := fmt.Sprintf("TCH-%d", id)
				list = append(list, Member{
					MemberCode: code, Role: "Teacher", Name: name,
					ClassOrSubject: subj, Phone: phone,
					BorrowLimit: tchLimit, ActiveLoans: active, TotalBorrowed: total,
					Status: "Active",
				})
			}
		}
	}

	writeJSON(w, 200, list)
}

func handleListBookIssues(w http.ResponseWriter, r *http.Request) {
	var fineRate float64
	_ = pool.QueryRow(ctx, `SELECT fine_per_day::float8 FROM library_settings WHERE id = 1`).Scan(&fineRate)
	if fineRate <= 0 {
		fineRate = 5
	}

	rows, err := pool.Query(ctx, `
		SELECT i.id, i.book_id, b.isbn_code, b.title, b.author,
		       COALESCE(i.accession_no, ''), COALESCE(i.borrower_role, 'student'),
		       i.borrower_code, i.borrower_name,
		       to_char(i.issue_date, 'YYYY-MM-DD'), to_char(i.due_date, 'YYYY-MM-DD'),
		       COALESCE(to_char(i.return_date, 'YYYY-MM-DD'), ''),
		       COALESCE(i.renew_count, 0),
		       CASE WHEN i.status = 'Returned' THEN i.fine_amount ELSE GREATEST(0, (CURRENT_DATE - i.due_date) * $1) END,
		       COALESCE(i.fine_paid, false),
		       i.status
		FROM book_issues i
		JOIN library_books b ON b.id = i.book_id
		ORDER BY i.id DESC`, fineRate)
	if err != nil {
		serverErr(w, err)
		return
	}
	defer rows.Close()

	var list []map[string]any
	for rows.Next() {
		var id, bookID, renewCount int
		var isbn, title, author, accNo, brole, bcode, bname, idate, ddate, rdate, status string
		var fine float64
		var finePaid bool
		if err := rows.Scan(&id, &bookID, &isbn, &title, &author, &accNo, &brole, &bcode, &bname, &idate, &ddate, &rdate, &renewCount, &fine, &finePaid, &status); err == nil {
			list = append(list, map[string]any{
				"id": id, "book_id": bookID, "isbn_code": isbn, "book_title": title, "author": author,
				"accession_no": accNo, "borrower_role": brole,
				"borrower_code": bcode, "borrower_name": bname, "issue_date": idate, "due_date": ddate,
				"returned_date": rdate, "renew_count": renewCount, "fine_amount": fine,
				"fine_paid": finePaid, "status": status,
			})
		}
	}
	if list == nil {
		list = []map[string]any{}
	}
	writeJSON(w, 200, list)
}

func handleIssueBook(w http.ResponseWriter, r *http.Request) {
	c := claims(r)
	var req struct {
		BookID       int    `json:"book_id"`
		CopyID       int    `json:"copy_id"`
		BorrowerRole string `json:"borrower_role"`
		BorrowerCode string `json:"borrower_code"`
		BorrowerName string `json:"borrower_name"`
		DueDate      string `json:"due_date"`
	}
	if err := readJSON(r, &req); err != nil || req.BookID == 0 || req.BorrowerCode == "" {
		httpErr(w, 400, "book and member ID required")
		return
	}

	var stuLimit, tchLimit, stuDays, tchDays int
	_ = pool.QueryRow(ctx, `
		SELECT student_borrow_limit, teacher_borrow_limit, student_loan_days, teacher_loan_days
		FROM library_settings WHERE id = 1`).Scan(&stuLimit, &tchLimit, &stuDays, &tchDays)
	if stuLimit < 1 {
		stuLimit = 3
	}
	if tchLimit < 1 {
		tchLimit = 6
	}
	if stuDays < 1 {
		stuDays = 14
	}
	if tchDays < 1 {
		tchDays = 30
	}

	isTeacher := req.BorrowerRole == "Teacher" || req.BorrowerRole == "teacher" || (len(req.BorrowerCode) >= 4 && req.BorrowerCode[:4] == "TCH-")
	roleLabel := "student"
	limit := stuLimit
	loanDays := stuDays
	if isTeacher {
		roleLabel = "teacher"
		limit = tchLimit
		loanDays = tchDays
	}

	var activeCount int
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM book_issues WHERE borrower_code = $1 AND status = 'Issued'`, req.BorrowerCode).Scan(&activeCount)
	if activeCount >= limit {
		httpErr(w, 400, fmt.Sprintf("borrowing limit reached (%d/%d active books)", activeCount, limit))
		return
	}

	if req.DueDate == "" {
		req.DueDate = time.Now().AddDate(0, 0, loanDays).Format("2006-01-02")
	}

	var copyID int
	var accNo string
	if req.CopyID > 0 {
		_ = pool.QueryRow(ctx, `SELECT id, accession_no FROM book_copies WHERE id = $1 AND book_id = $2 AND status = 'Available'`, req.CopyID, req.BookID).Scan(&copyID, &accNo)
	}
	if copyID == 0 {
		_ = pool.QueryRow(ctx, `SELECT id, accession_no FROM book_copies WHERE book_id = $1 AND status = 'Available' ORDER BY id ASC LIMIT 1`, req.BookID).Scan(&copyID, &accNo)
	}

	res, err := pool.Exec(ctx, `UPDATE library_books SET available_copies = available_copies - 1 WHERE id = $1 AND available_copies > 0`, req.BookID)
	if err != nil || res.RowsAffected() == 0 {
		httpErr(w, 400, "book not available")
		return
	}

	if copyID > 0 {
		_, _ = pool.Exec(ctx, `UPDATE book_copies SET status = 'Issued' WHERE id = $1`, copyID)
	}

	_, err = pool.Exec(ctx, `
		INSERT INTO book_issues (book_id, copy_id, accession_no, borrower_role, borrower_code, borrower_name, due_date)
		VALUES ($1, NULLIF($2, 0), $3, $4, $5, $6, $7::date)`,
		req.BookID, copyID, accNo, roleLabel, req.BorrowerCode, req.BorrowerName, req.DueDate)
	if err != nil {
		serverErr(w, err)
		return
	}

	_, _ = pool.Exec(ctx, `
		INSERT INTO inventory_logs (book_id, copy_id, action_type, quantity_change, notes, actor_name)
		VALUES ($1, NULLIF($2, 0), 'Issued', -1, $3, $4)`,
		req.BookID, copyID, fmt.Sprintf("Issued %s to %s (%s)", accNo, req.BorrowerName, req.BorrowerCode), fmt.Sprintf("%s #%d", c.Role, c.UserID))

	writeJSON(w, 201, map[string]any{"message": "book issued", "accession_no": accNo, "due_date": req.DueDate})
}

func handleReturnBook(w http.ResponseWriter, r *http.Request) {
	c := claims(r)
	id := pathID(r)

	var fineRate float64
	_ = pool.QueryRow(ctx, `SELECT fine_per_day::float8 FROM library_settings WHERE id = 1`).Scan(&fineRate)
	if fineRate <= 0 {
		fineRate = 5
	}

	var bookID int
	var copyID *int
	err := pool.QueryRow(ctx, `
		UPDATE book_issues
		SET status = 'Returned',
		    return_date = CURRENT_DATE,
		    fine_amount = GREATEST(0, (CURRENT_DATE - due_date) * $2)
		WHERE id = $1 AND status = 'Issued'
		RETURNING book_id, copy_id`, id, fineRate).Scan(&bookID, &copyID)
	if err != nil {
		httpErr(w, 400, "issue record not found or already returned")
		return
	}

	_, _ = pool.Exec(ctx, `UPDATE library_books SET available_copies = available_copies + 1 WHERE id = $1`, bookID)
	if copyID != nil && *copyID > 0 {
		_, _ = pool.Exec(ctx, `UPDATE book_copies SET status = 'Available' WHERE id = $1`, *copyID)
	}

	_, _ = pool.Exec(ctx, `
		INSERT INTO inventory_logs (book_id, copy_id, action_type, quantity_change, notes, actor_name)
		VALUES ($1, $2, 'Returned', 1, $3, $4)`,
		bookID, copyID, fmt.Sprintf("Returned issue #%d", id), fmt.Sprintf("%s #%d", c.Role, c.UserID))

	writeJSON(w, 200, map[string]string{"message": "book returned"})
}

func handleRenewBook(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	var maxRenewals, stuDays, tchDays int
	_ = pool.QueryRow(ctx, `SELECT max_renewals, student_loan_days, teacher_loan_days FROM library_settings WHERE id = 1`).Scan(&maxRenewals, &stuDays, &tchDays)
	if maxRenewals < 1 {
		maxRenewals = 1
	}

	var renewCount int
	var brole, status string
	err := pool.QueryRow(ctx, `SELECT COALESCE(renew_count, 0), COALESCE(borrower_role, 'student'), status FROM book_issues WHERE id = $1`, id).
		Scan(&renewCount, &brole, &status)
	if err != nil || status != "Issued" {
		httpErr(w, 400, "only active issued books can be renewed")
		return
	}
	if renewCount >= maxRenewals {
		httpErr(w, 400, fmt.Sprintf("maximum renewal limit (%d) reached", maxRenewals))
		return
	}

	extendDays := stuDays
	if brole == "teacher" {
		extendDays = tchDays
	}

	execJSON(w, 200, `
		UPDATE book_issues
		SET due_date = GREATEST(due_date, CURRENT_DATE) + ($2 || ' days')::interval,
		    renew_count = COALESCE(renew_count, 0) + 1
		WHERE id = $1`, id, extendDays)
}

func handleCollectBookFine(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	execJSON(w, 200, `
		UPDATE book_issues
		SET fine_paid = TRUE,
		    fine_amount = CASE WHEN fine_amount > 0 THEN fine_amount ELSE GREATEST(0, (CURRENT_DATE - due_date) * 5) END
		WHERE id = $1`, id)
}

// ==================== STUDY MATERIALS, ROUTINES & STUDENT PROFILE ====================

func handleListStudyMaterials(w http.ResponseWriter, r *http.Request) {
	rows, err := pool.Query(ctx, `
		SELECT m.id, COALESCE(c.name, 'All Classes'), COALESCE(m.subject, ''), COALESCE(m.title, ''),
		       COALESCE(m.material_type, 'Class Note'), COALESCE(m.file_url, ''),
		       to_char(m.created_at, 'YYYY-MM-DD')
		FROM study_materials m
		LEFT JOIN classes c ON c.id = m.class_id
		ORDER BY m.id DESC`)
	if err != nil {
		serverErr(w, err)
		return
	}
	defer rows.Close()

	var list []map[string]any
	for rows.Next() {
		var id int
		var cls, subj, title, mtype, furl, dt string
		if err := rows.Scan(&id, &cls, &subj, &title, &mtype, &furl, &dt); err == nil {
			list = append(list, map[string]any{
				"id": id, "class_name": cls, "subject": subj, "title": title,
				"material_type": mtype, "file_url": furl, "created_at": dt,
			})
		}
	}
	if list == nil {
		list = []map[string]any{}
	}
	writeJSON(w, 200, list)
}

func handleCreateStudyMaterial(w http.ResponseWriter, r *http.Request) {
	c := claims(r)
	var req struct {
		ClassID      int    `json:"class_id"`
		Subject      string `json:"subject"`
		Title        string `json:"title"`
		MaterialType string `json:"material_type"`
		FileURL      string `json:"file_url"`
	}
	if err := readJSON(r, &req); err != nil || req.Title == "" {
		httpErr(w, 400, "title and subject required")
		return
	}
	if req.MaterialType == "" {
		req.MaterialType = "Class Note"
	}
	var teacherID *int
	var tid int
	if err := pool.QueryRow(ctx, `SELECT id FROM teachers WHERE user_id = $1 LIMIT 1`, c.UserID).Scan(&tid); err == nil {
		teacherID = &tid
	}
	execJSON(w, 201, `
		INSERT INTO study_materials (teacher_id, class_id, subject, title, material_type, file_url)
		VALUES ($1, NULLIF($2, 0), $3, $4, $5, $6)`,
		teacherID, req.ClassID, req.Subject, req.Title, req.MaterialType, req.FileURL)
}

func handleListRoutines(w http.ResponseWriter, r *http.Request) {
	rows, err := pool.Query(ctx, `
		SELECT r.id, r.class_id, COALESCE(c.name, ''), COALESCE(c.section, ''), COALESCE(t.name, ''),
		       COALESCE(r.subject, ''), COALESCE(r.day_of_week, ''),
		       to_char(r.start_time, 'HH12:MI AM'), to_char(r.end_time, 'HH12:MI AM'), COALESCE(r.room_no, '')
		FROM class_routines r
		LEFT JOIN classes c ON c.id = r.class_id
		LEFT JOIN teachers t ON t.id = r.teacher_id
		ORDER BY r.id ASC`)
	if err != nil {
		serverErr(w, err)
		return
	}
	defer rows.Close()

	var list []map[string]any
	for rows.Next() {
		var id, cid int
		var cname, sec, tname, subj, day, st, et, room string
		if err := rows.Scan(&id, &cid, &cname, &sec, &tname, &subj, &day, &st, &et, &room); err == nil {
			list = append(list, map[string]any{
				"id": id, "class_id": cid, "class_name": cname, "section": sec,
				"teacher_name": tname, "subject": subj, "day_of_week": day,
				"start_time": st, "end_time": et, "room_no": room,
			})
		}
	}
	if list == nil {
		list = []map[string]any{}
	}
	writeJSON(w, 200, list)
}

func handleCreateRoutine(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ClassID   int    `json:"class_id"`
		TeacherID int    `json:"teacher_id"`
		Subject   string `json:"subject"`
		DayOfWeek string `json:"day_of_week"`
		StartTime string `json:"start_time"`
		EndTime   string `json:"end_time"`
		RoomNo    string `json:"room_no"`
	}
	if err := readJSON(r, &req); err != nil || req.ClassID == 0 || req.Subject == "" {
		httpErr(w, 400, "class, subject, day and time required")
		return
	}
	execJSON(w, 201, `
		INSERT INTO class_routines (class_id, teacher_id, subject, day_of_week, start_time, end_time, room_no)
		VALUES ($1, $2, $3, $4, $5::time, $6::time, $7)`,
		req.ClassID, req.TeacherID, req.Subject, req.DayOfWeek, req.StartTime, req.EndTime, req.RoomNo)
}

func handleStudentProfile(w http.ResponseWriter, r *http.Request) {
	c := claims(r)
	var name, roll, phone, father, mother, presentAddr, permAddr, blood, session, cname, sec, grp string
	var dob *string
	err := pool.QueryRow(ctx, `
		SELECT COALESCE(s.name, ''), COALESCE(s.roll, ''), COALESCE(s.phone, ''),
		       to_char(s.dob, 'YYYY-MM-DD'),
		       COALESCE(s.father_name, ''), COALESCE(s.mother_name, ''),
		       COALESCE(s.present_address, ''), COALESCE(s.permanent_address, ''),
		       COALESCE(s.blood_group, ''), COALESCE(s.admission_session, '2026'),
		       COALESCE(c.name, 'Unassigned'), COALESCE(c.section, 'A'), COALESCE(c.class_group, 'General')
		FROM students s
		LEFT JOIN classes c ON c.id = s.class_id
		WHERE s.user_id = $1 LIMIT 1`, c.UserID).
		Scan(&name, &roll, &phone, &dob, &father, &mother, &presentAddr, &permAddr, &blood, &session, &cname, &sec, &grp)
	if err != nil {
		httpErr(w, 404, "student profile not found")
		return
	}
	dobVal := ""
	if dob != nil {
		dobVal = *dob
	}
	writeJSON(w, 200, map[string]any{
		"name": name, "roll": roll, "phone": phone, "dob": dobVal,
		"father_name": father, "mother_name": mother,
		"present_address": presentAddr, "permanent_address": permAddr,
		"blood_group": blood, "admission_session": session,
		"class_name": cname, "section": sec, "class_group": grp,
	})
}

// ==================== LIBRARY SETTINGS & ROLE PERMISSIONS ====================

func handleGetLibrarySettings(w http.ResponseWriter, r *http.Request) {
	var s struct {
		StudentBorrowLimit      int     `json:"student_borrow_limit"`
		TeacherBorrowLimit      int     `json:"teacher_borrow_limit"`
		StudentLoanDays         int     `json:"student_loan_days"`
		TeacherLoanDays         int     `json:"teacher_loan_days"`
		FinePerDay              float64 `json:"fine_per_day"`
		MaxRenewals             int     `json:"max_renewals"`
		LibrarianCanEditBooks   bool    `json:"librarian_can_edit_books"`
		LibrarianCanDeleteBooks bool    `json:"librarian_can_delete_books"`
		LibrarianCanWaiveFine   bool    `json:"librarian_can_waive_fine"`
	}
	err := pool.QueryRow(ctx, `
		SELECT student_borrow_limit, teacher_borrow_limit, student_loan_days, teacher_loan_days,
		       fine_per_day::float8, max_renewals, librarian_can_edit_books, librarian_can_delete_books, librarian_can_waive_fine
		FROM library_settings WHERE id = 1`).
		Scan(&s.StudentBorrowLimit, &s.TeacherBorrowLimit, &s.StudentLoanDays, &s.TeacherLoanDays,
			&s.FinePerDay, &s.MaxRenewals, &s.LibrarianCanEditBooks, &s.LibrarianCanDeleteBooks, &s.LibrarianCanWaiveFine)
	if err != nil {
		serverErr(w, err)
		return
	}
	writeJSON(w, 200, s)
}

func handleUpdateLibrarySettings(w http.ResponseWriter, r *http.Request) {
	c := claims(r)
	var req struct {
		StudentBorrowLimit      int     `json:"student_borrow_limit"`
		TeacherBorrowLimit      int     `json:"teacher_borrow_limit"`
		StudentLoanDays         int     `json:"student_loan_days"`
		TeacherLoanDays         int     `json:"teacher_loan_days"`
		FinePerDay              float64 `json:"fine_per_day"`
		MaxRenewals             int     `json:"max_renewals"`
		LibrarianCanEditBooks   bool    `json:"librarian_can_edit_books"`
		LibrarianCanDeleteBooks bool    `json:"librarian_can_delete_books"`
		LibrarianCanWaiveFine   bool    `json:"librarian_can_waive_fine"`
	}
	if err := readJSON(r, &req); err != nil {
		httpErr(w, 400, "invalid settings payload")
		return
	}
	if req.StudentBorrowLimit < 1 {
		req.StudentBorrowLimit = 3
	}
	if req.TeacherBorrowLimit < 1 {
		req.TeacherBorrowLimit = 6
	}
	if req.StudentLoanDays < 1 {
		req.StudentLoanDays = 14
	}
	if req.TeacherLoanDays < 1 {
		req.TeacherLoanDays = 30
	}
	if req.FinePerDay < 0 {
		req.FinePerDay = 5
	}

	if c.Role != "admin" {
		_, err := pool.Exec(ctx, `
			UPDATE library_settings
			SET student_loan_days = $1, teacher_loan_days = $2, updated_at = now()
			WHERE id = 1`,
			req.StudentLoanDays, req.TeacherLoanDays)
		if err != nil {
			serverErr(w, err)
			return
		}
		writeJSON(w, 200, map[string]string{"message": "loan duration settings updated"})
		return
	}

	_, err := pool.Exec(ctx, `
		UPDATE library_settings
		SET student_borrow_limit = $1, teacher_borrow_limit = $2,
		    student_loan_days = $3, teacher_loan_days = $4,
		    fine_per_day = $5, max_renewals = $6,
		    librarian_can_edit_books = $7, librarian_can_delete_books = $8,
		    librarian_can_waive_fine = $9, updated_at = now()
		WHERE id = 1`,
		req.StudentBorrowLimit, req.TeacherBorrowLimit, req.StudentLoanDays, req.TeacherLoanDays,
		req.FinePerDay, req.MaxRenewals, req.LibrarianCanEditBooks, req.LibrarianCanDeleteBooks, req.LibrarianCanWaiveFine)
	if err != nil {
		serverErr(w, err)
		return
	}

	_, _ = pool.Exec(ctx, `INSERT INTO audit_logs (actor_name, actor_role, action_taken) VALUES ($1, $2, $3)`,
		fmt.Sprintf("Admin #%d", c.UserID), c.Role, "Updated library borrowing rules & librarian permissions")

	writeJSON(w, 200, map[string]string{"message": "library settings updated"})
}

// ==================== PHASE 2: RESERVATIONS, INVENTORY LOGS & REPORTS ====================

func handleListBookReservations(w http.ResponseWriter, r *http.Request) {
	c := claims(r)
	query := `
		SELECT r.id, r.book_id, b.isbn_code, b.title, b.author, b.available_copies,
		       r.user_id, r.member_code, r.member_name, r.member_role,
		       r.status, COALESCE(r.notes, ''), to_char(r.requested_at, 'YYYY-MM-DD HH24:MI')
		FROM book_reservations r
		JOIN library_books b ON b.id = r.book_id
	`
	var args []any
	if c.Role == "student" {
		query += ` WHERE r.user_id = $1`
		args = append(args, c.UserID)
	}
	query += ` ORDER BY r.id DESC`

	rows, err := pool.Query(ctx, query, args...)
	if err != nil {
		serverErr(w, err)
		return
	}
	defer rows.Close()

	var list []map[string]any
	for rows.Next() {
		var id, bookID, avail, uid int
		var isbn, title, author, mcode, mname, mrole, status, notes, reqAt string
		if err := rows.Scan(&id, &bookID, &isbn, &title, &author, &avail, &uid, &mcode, &mname, &mrole, &status, &notes, &reqAt); err == nil {
			list = append(list, map[string]any{
				"id": id, "book_id": bookID, "isbn_code": isbn, "book_title": title,
				"author": author, "available_copies": avail, "user_id": uid,
				"member_code": mcode, "member_name": mname, "member_role": mrole,
				"status": status, "notes": notes, "requested_at": reqAt,
			})
		}
	}
	if list == nil {
		list = []map[string]any{}
	}
	writeJSON(w, 200, list)
}

func handleCreateBookReservation(w http.ResponseWriter, r *http.Request) {
	c := claims(r)
	var req struct {
		BookID int    `json:"book_id"`
		Notes  string `json:"notes"`
	}
	if err := readJSON(r, &req); err != nil || req.BookID == 0 {
		httpErr(w, 400, "book_id is required")
		return
	}

	// Prevent duplicate active reservation by same user for same book
	var dup int
	_ = pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM book_reservations
		WHERE book_id = $1 AND user_id = $2 AND status IN ('Pending', 'Approved')`,
		req.BookID, c.UserID).Scan(&dup)
	if dup > 0 {
		httpErr(w, 400, "you already have an active reservation for this book")
		return
	}

	var memberName, memberCode string
	_ = pool.QueryRow(ctx, `SELECT name FROM users WHERE id = $1`, c.UserID).Scan(&memberName)
	if c.StudentID > 0 {
		memberCode = fmt.Sprintf("STU-%d", c.StudentID)
	} else if c.TeacherID > 0 {
		memberCode = fmt.Sprintf("TCH-%d", c.TeacherID)
	} else {
		memberCode = fmt.Sprintf("USR-%d", c.UserID)
	}

	execJSON(w, 201, `
		INSERT INTO book_reservations (book_id, user_id, member_code, member_name, member_role, notes)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		req.BookID, c.UserID, memberCode, memberName, c.Role, req.Notes)
}

func handleUpdateBookReservation(w http.ResponseWriter, r *http.Request) {
	c := claims(r)
	id := pathID(r)
	var req struct {
		Status string `json:"status"`
		Notes  string `json:"notes"`
	}
	if err := readJSON(r, &req); err != nil || req.Status == "" {
		httpErr(w, 400, "status is required")
		return
	}

	if c.Role == "student" && req.Status != "Cancelled" {
		httpErr(w, 403, "students can only cancel their own reservation")
		return
	}

	// If librarian clicks "Convert to Issue" (status = Issued), automatically issue the book
	if req.Status == "Issued" && (c.Role == "librarian" || c.Role == "admin") {
		var bookID int
		var mCode, mName, mRole string
		err := pool.QueryRow(ctx, `
			SELECT book_id, member_code, member_name, member_role
			FROM book_reservations WHERE id = $1 AND status IN ('Pending', 'Approved')`, id).
			Scan(&bookID, &mCode, &mName, &mRole)
		if err != nil {
			httpErr(w, 400, "reservation not found or already processed")
			return
		}

		var stuDays, tchDays int
		_ = pool.QueryRow(ctx, `SELECT student_loan_days, teacher_loan_days FROM library_settings WHERE id = 1`).Scan(&stuDays, &tchDays)
		if stuDays < 1 {
			stuDays = 14
		}
		if tchDays < 1 {
			tchDays = 30
		}
		loanDays := stuDays
		if mRole == "teacher" {
			loanDays = tchDays
		}
		dueDate := time.Now().AddDate(0, 0, loanDays).Format("2006-01-02")

		var copyID int
		var accNo string
		_ = pool.QueryRow(ctx, `SELECT id, accession_no FROM book_copies WHERE book_id = $1 AND status = 'Available' ORDER BY id ASC LIMIT 1`, bookID).Scan(&copyID, &accNo)

		res, err := pool.Exec(ctx, `UPDATE library_books SET available_copies = available_copies - 1 WHERE id = $1 AND available_copies > 0`, bookID)
		if err != nil || res.RowsAffected() == 0 {
			httpErr(w, 400, "no available copies to issue")
			return
		}
		if copyID > 0 {
			_, _ = pool.Exec(ctx, `UPDATE book_copies SET status = 'Issued' WHERE id = $1`, copyID)
		}
		_, _ = pool.Exec(ctx, `
			INSERT INTO book_issues (book_id, copy_id, accession_no, borrower_role, borrower_code, borrower_name, due_date)
			VALUES ($1, NULLIF($2, 0), $3, $4, $5, $6, $7::date)`,
			bookID, copyID, accNo, mRole, mCode, mName, dueDate)
		_, _ = pool.Exec(ctx, `
			INSERT INTO inventory_logs (book_id, copy_id, action_type, quantity_change, notes, actor_name)
			VALUES ($1, NULLIF($2, 0), 'Issued (Reserved)', -1, $3, $4)`,
			bookID, copyID, fmt.Sprintf("Issued reservation #%d to %s", id, mName), fmt.Sprintf("%s #%d", c.Role, c.UserID))
	}

	execJSON(w, 200, `
		UPDATE book_reservations
		SET status = $1, notes = CASE WHEN $2 <> '' THEN $2 ELSE notes END, updated_at = now()
		WHERE id = $3`, req.Status, req.Notes, id)
}

func handleUpdateCopyCondition(w http.ResponseWriter, r *http.Request) {
	c := claims(r)
	copyID := pathID(r)
	var req struct {
		ConditionStatus string `json:"condition_status"` // Good, Damaged, Lost
		Notes           string `json:"notes"`
	}
	if err := readJSON(r, &req); err != nil || (req.ConditionStatus != "Good" && req.ConditionStatus != "Damaged" && req.ConditionStatus != "Lost") {
		httpErr(w, 400, "condition_status must be Good, Damaged, or Lost")
		return
	}

	var bookID int
	var oldCond, oldStatus, accNo string
	err := pool.QueryRow(ctx, `SELECT book_id, condition_status, status, accession_no FROM book_copies WHERE id = $1`, copyID).
		Scan(&bookID, &oldCond, &oldStatus, &accNo)
	if err != nil {
		httpErr(w, 404, "book copy not found")
		return
	}

	newStatus := "Available"
	if req.ConditionStatus == "Damaged" {
		newStatus = "Damaged"
	} else if req.ConditionStatus == "Lost" {
		newStatus = "Lost"
	}

	_, err = pool.Exec(ctx, `UPDATE book_copies SET condition_status = $1, status = $2 WHERE id = $3`, req.ConditionStatus, newStatus, copyID)
	if err != nil {
		serverErr(w, err)
		return
	}

	// Recalculate book copy counters accurately from book_copies
	_, _ = pool.Exec(ctx, `
		UPDATE library_books
		SET available_copies = (SELECT COUNT(*) FROM book_copies WHERE book_id = $1 AND status = 'Available'),
		    damaged_copies = (SELECT COUNT(*) FROM book_copies WHERE book_id = $1 AND condition_status = 'Damaged'),
		    lost_copies = (SELECT COUNT(*) FROM book_copies WHERE book_id = $1 AND condition_status = 'Lost')
		WHERE id = $1`, bookID)

	note := req.Notes
	if note == "" {
		note = fmt.Sprintf("Copy %s marked as %s (was %s)", accNo, req.ConditionStatus, oldCond)
	}
	_, _ = pool.Exec(ctx, `
		INSERT INTO inventory_logs (book_id, copy_id, action_type, quantity_change, notes, actor_name)
		VALUES ($1, $2, $3, 0, $4, $5)`,
		bookID, copyID, "Condition: "+req.ConditionStatus, note, fmt.Sprintf("%s #%d", c.Role, c.UserID))

	writeJSON(w, 200, map[string]string{"message": "copy condition updated"})
}

func handleListInventoryLogs(w http.ResponseWriter, r *http.Request) {
	rows, err := pool.Query(ctx, `
		SELECT l.id, l.book_id, b.isbn_code, b.title, COALESCE(c.accession_no, ''),
		       l.action_type, l.quantity_change, COALESCE(l.notes, ''), l.actor_name,
		       to_char(l.created_at, 'YYYY-MM-DD HH24:MI')
		FROM inventory_logs l
		JOIN library_books b ON b.id = l.book_id
		LEFT JOIN book_copies c ON c.id = l.copy_id
		ORDER BY l.id DESC LIMIT 100`)
	if err != nil {
		serverErr(w, err)
		return
	}
	defer rows.Close()

	var list []map[string]any
	for rows.Next() {
		var id, bookID, qty int
		var isbn, title, accNo, act, notes, actor, ts string
		if err := rows.Scan(&id, &bookID, &isbn, &title, &accNo, &act, &qty, &notes, &actor, &ts); err == nil {
			list = append(list, map[string]any{
				"id": id, "book_id": bookID, "isbn_code": isbn, "book_title": title,
				"accession_no": accNo, "action_type": act, "quantity_change": qty,
				"notes": notes, "actor_name": actor, "created_at": ts,
			})
		}
	}
	if list == nil {
		list = []map[string]any{}
	}
	writeJSON(w, 200, list)
}

func handleLibraryReports(w http.ResponseWriter, r *http.Request) {
	var todayIssued, todayReturned int
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM book_issues WHERE issue_date = CURRENT_DATE`).Scan(&todayIssued)
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM book_issues WHERE return_date = CURRENT_DATE`).Scan(&todayReturned)

	// Most Borrowed Books
	mostBorrowed := []map[string]any{}
	mbRows, err := pool.Query(ctx, `
		SELECT b.id, b.isbn_code, b.title, b.author, b.category, COUNT(i.id) AS borrow_count
		FROM library_books b
		LEFT JOIN book_issues i ON i.book_id = b.id
		GROUP BY b.id
		ORDER BY borrow_count DESC, b.id DESC LIMIT 10`)
	if err == nil {
		defer mbRows.Close()
		for mbRows.Next() {
			var id, cnt int
			var isbn, title, author, cat string
			if err := mbRows.Scan(&id, &isbn, &title, &author, &cat, &cnt); err == nil {
				mostBorrowed = append(mostBorrowed, map[string]any{
					"id": id, "isbn_code": isbn, "title": title, "author": author,
					"category": cat, "borrow_count": cnt,
				})
			}
		}
	}

	// Class-wise Borrowing Report
	classWise := []map[string]any{}
	cwRows, err := pool.Query(ctx, `
		SELECT COALESCE(c.name, 'Teachers / Other') AS class_name,
		       COUNT(i.id) AS total_issues,
		       COUNT(CASE WHEN i.status = 'Issued' THEN 1 END) AS active_issues
		FROM book_issues i
		LEFT JOIN students s ON ('STU-' || s.id::text = i.borrower_code OR s.roll = i.borrower_code)
		LEFT JOIN classes c ON c.id = s.class_id
		GROUP BY COALESCE(c.name, 'Teachers / Other')
		ORDER BY total_issues DESC`)
	if err == nil {
		defer cwRows.Close()
		for cwRows.Next() {
			var cname string
			var tot, act int
			if err := cwRows.Scan(&cname, &tot, &act); err == nil {
				classWise = append(classWise, map[string]any{
					"class_name": cname, "total_issues": tot, "active_issues": act,
				})
			}
		}
	}

	// Monthly Issue & Return Summary (Last 6 months)
	monthly := []map[string]any{}
	mRows, err := pool.Query(ctx, `
		SELECT to_char(issue_date, 'YYYY-MM') AS ym,
		       COUNT(*) AS issued_count,
		       COUNT(CASE WHEN status = 'Returned' THEN 1 END) AS returned_count,
		       COALESCE(SUM(fine_amount), 0)::float8 AS total_fines
		FROM book_issues
		GROUP BY ym ORDER BY ym DESC LIMIT 6`)
	if err == nil {
		defer mRows.Close()
		for mRows.Next() {
			var ym string
			var ic, rc int
			var tf float64
			if err := mRows.Scan(&ym, &ic, &rc, &tf); err == nil {
				monthly = append(monthly, map[string]any{
					"month": ym, "issued_count": ic, "returned_count": rc, "total_fines": tf,
				})
			}
		}
	}

	writeJSON(w, 200, map[string]any{
		"today_issued":   todayIssued,
		"today_returned": todayReturned,
		"most_borrowed":  mostBorrowed,
		"class_wise":     classWise,
		"monthly":        monthly,
	})
}
