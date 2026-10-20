package main

import (
	"encoding/json"
	"net/http"
	"strconv"
)

func handleListStudents(w http.ResponseWriter, r *http.Request) {
	cid, _ := strconv.Atoi(r.URL.Query().Get("class_id"))
	rows, err := pool.Query(ctx, `SELECT s.id,s.name,s.roll,COALESCE(s.class_id,0),COALESCE(c.name||' '||c.section,''),s.phone,s.guardian,s.face_descriptor IS NOT NULL
		FROM students s LEFT JOIN classes c ON c.id=s.class_id WHERE ($1=0 OR s.class_id=$1) ORDER BY c.name,s.roll`, cid)
	if err != nil {
		serverErr(w, err)
		return
	}
	defer rows.Close()
	out := []Student{}
	for rows.Next() {
		var s Student
		rows.Scan(&s.ID, &s.Name, &s.Roll, &s.ClassID, &s.ClassName, &s.Phone, &s.Guardian, &s.HasFace)
		out = append(out, s)
	}
	writeJSON(w, 200, out)
}

func handleCreateStudent(w http.ResponseWriter, r *http.Request) {
	var s Student
	if readJSON(r, &s) != nil || s.Name == "" || s.Roll == "" {
		httpErr(w, 400, "name and roll required")
		return
	}
	execJSON(w, 201, `INSERT INTO students(name,roll,class_id,phone,guardian) VALUES($1,$2,NULLIF($3,0),$4,$5)`,
		s.Name, s.Roll, s.ClassID, s.Phone, s.Guardian)
}

func handleUpdateStudent(w http.ResponseWriter, r *http.Request) {
	var s Student
	if readJSON(r, &s) != nil || s.Name == "" || s.Roll == "" {
		httpErr(w, 400, "name and roll required")
		return
	}
	execJSON(w, 200, `UPDATE students SET name=$1,roll=$2,class_id=NULLIF($3,0),phone=$4,guardian=$5 WHERE id=$6`,
		s.Name, s.Roll, s.ClassID, s.Phone, s.Guardian, pathID(r))
}

func handleDeleteStudent(w http.ResponseWriter, r *http.Request) {
	execJSON(w, 200, `DELETE FROM students WHERE id=$1`, pathID(r))
}

// handleSetFace stores the 128-d face-api.js descriptor for a student.
func handleSetFace(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Descriptor []float64 `json:"descriptor"`
	}
	if readJSON(r, &in) != nil || len(in.Descriptor) != 128 {
		httpErr(w, 400, "descriptor must have 128 values")
		return
	}
	b, _ := json.Marshal(in.Descriptor)
	execJSON(w, 200, `UPDATE students SET face_descriptor=$1::jsonb WHERE id=$2`, string(b), pathID(r))
}
