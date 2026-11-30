package main

import "log"

func seedAdmin() {
	h, _ := hashPassword("admin123")

	_, err := pool.Exec(ctx, `
		INSERT INTO users (name, email, password_hash, role) 
		VALUES ('Administrator', 'admin@school.com', $1, 'admin')
		ON CONFLICT (email) 
		DO UPDATE SET password_hash = $1, role = 'admin'`, h)

	if err != nil {
		log.Println("seed error:", err)
		return
	}
	log.Println("Default admin ready: admin@school.com / admin123")
}
