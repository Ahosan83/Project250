package main

import "net/http"

type point struct {
	Label string `json:"label"`
	Value int    `json:"value"`
}

func points(sql string) []point {
	out := []point{}
	rows, err := pool.Query(ctx, sql)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var p point
		rows.Scan(&p.Label, &p.Value)
		out = append(out, p)
	}
	return out
}

func handleDashboard(w http.ResponseWriter, r *http.Request) {
	var st, tc, cc, pr, ab int
	var fa, fp float64
	err := pool.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM students),(SELECT count(*) FROM teachers),(SELECT count(*) FROM classes),
		(SELECT count(*) FROM attendances WHERE date=CURRENT_DATE AND status='present'),
		(SELECT count(*) FROM attendances WHERE date=CURRENT_DATE AND status='absent'),
		(SELECT COALESCE(sum(amount),0)::float8 FROM fees),(SELECT COALESCE(sum(paid),0)::float8 FROM fees)`).
		Scan(&st, &tc, &cc, &pr, &ab, &fa, &fp)
	if err != nil {
		serverErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{
		"students": st, "teachers": tc, "classes": cc,
		"present_today": pr, "absent_today": ab,
		"fees_total": fa, "fees_paid": fp, "fees_due": fa - fp,
		"students_per_class": points(`SELECT c.name||' '||c.section, count(s.id)::int FROM classes c LEFT JOIN students s ON s.class_id=c.id GROUP BY c.id ORDER BY c.name,c.section`),
		"attendance_trend": points(`SELECT to_char(d,'MM-DD'), COALESCE(count(a.id) FILTER (WHERE a.status='present'),0)::int
			FROM generate_series(CURRENT_DATE-6, CURRENT_DATE, '1 day') d LEFT JOIN attendances a ON a.date=d::date GROUP BY d ORDER BY d`),
	})
}
