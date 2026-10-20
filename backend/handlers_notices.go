package main

import "net/http"

func handleListNotices(w http.ResponseWriter, r *http.Request) {
	rows, err := pool.Query(ctx, `SELECT id,title,body,to_char(created_at,'YYYY-MM-DD') FROM notices ORDER BY created_at DESC`)
	if err != nil {
		serverErr(w, err)
		return
	}
	defer rows.Close()
	out := []Notice{}
	for rows.Next() {
		var n Notice
		rows.Scan(&n.ID, &n.Title, &n.Body, &n.CreatedAt)
		out = append(out, n)
	}
	writeJSON(w, 200, out)
}

func handleCreateNotice(w http.ResponseWriter, r *http.Request) {
	var n Notice
	if readJSON(r, &n) != nil || n.Title == "" {
		httpErr(w, 400, "title required")
		return
	}
	execJSON(w, 201, `INSERT INTO notices(title,body) VALUES($1,$2)`, n.Title, n.Body)
}

func handleDeleteNotice(w http.ResponseWriter, r *http.Request) {
	execJSON(w, 200, `DELETE FROM notices WHERE id=$1`, pathID(r))
}
