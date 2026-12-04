package main

import (
	"net/http"
	"time"
)

var _ = time.Now // keeps time import valid for upcoming payroll chunk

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
	_, _ = pool.Exec(ctx, `INSERT INTO audit_logs (actor_name, actor_role, action_taken) VALUES ($1, $2, $3)`,
		c.Email, c.Role, "Updated 2FA security setting")
	writeJSON(w, 200, map[string]any{"message": "2FA updated", "two_fa_enabled": req.Enabled})
}

func handleListAdminUsers(w http.ResponseWriter, r *http.Request) {
	rows, err := pool.Query(ctx, `
		SELECT id, name, email, COALESCE(admin_tier, 'office_admin'), COALESCE(two_fa_enabled, false)
		FROM users WHERE role = 'admin' ORDER BY id ASC`)
	if err != nil {
		serverErr(w, err)
		return
	}
	defer rows.Close()

	var list []map[string]any
	for rows.Next() {
		var id int
		var name, email, tier string
		var twoFA bool
		if err := rows.Scan(&id, &name, &email, &tier, &twoFA); err == nil {
			list = append(list, map[string]any{
				"id": id, "name": name, "email": email, "admin_tier": tier, "two_fa_enabled": twoFA,
			})
		}
	}
	if list == nil {
		list = []map[string]any{}
	}
	writeJSON(w, 200, list)
}
