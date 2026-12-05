package main

import (
	"encoding/json"
	"fmt"
	"net/http"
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
