package main

import "net/http"

func handleListClasses(w http.ResponseWriter, r *http.Request) {
	rows, err := pool.Query(ctx, `SELECT c.id,c.name,c.section,(SELECT count(*) FROM students WHERE class_id=c.id) FROM classes c ORDER BY c.name,c.section`)
	if err != nil {
		serverErr(w, err)
		return
	}
	defer rows.Close()
	out := []Class{}
	for rows.Next() {
		var c Class
		rows.Scan(&c.ID, &c.Name, &c.Section, &c.StudentCount)
		out = append(out, c)
	}
	writeJSON(w, 200, out)
}

func handleCreateClass(w http.ResponseWriter, r *http.Request) {
	var c Class
	if readJSON(r, &c) != nil || c.Name == "" {
		httpErr(w, 400, "name required")
		return
	}
	if c.Section == "" {
		c.Section = "A"
	}
	execJSON(w, 201, `INSERT INTO classes(name,section) VALUES($1,$2)`, c.Name, c.Section)
}

func handleUpdateClass(w http.ResponseWriter, r *http.Request) {
	var c Class
	if readJSON(r, &c) != nil || c.Name == "" {
		httpErr(w, 400, "name required")
		return
	}
	execJSON(w, 200, `UPDATE classes SET name=$1,section=$2 WHERE id=$3`, c.Name, c.Section, pathID(r))
}

func handleDeleteClass(w http.ResponseWriter, r *http.Request) {
	execJSON(w, 200, `DELETE FROM classes WHERE id=$1`, pathID(r))
}
