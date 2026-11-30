package main

import (
	"log"

	"golang.org/x/crypto/bcrypt"
)

func seedAdmin() {
	// ১. সরাসরি bcrypt দিয়ে admin123 এর ফ্রেশ হ্যাশ তৈরি
	hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		log.Println("seed bcrypt error:", err)
		return
	}

	// ২. পুরনো কনফ্লিক্ট বা ভুল হ্যাশ এড়াতে আগের অ্যাকাউন্ট মুছে ফেলা
	_, _ = pool.Exec(ctx, `DELETE FROM users WHERE email = 'admin@school.com'`)

	// ৩. ফ্রেশ অ্যাডমিন ইনসার্ট করা
	_, err = pool.Exec(ctx, `
		INSERT INTO users (name, email, password_hash, role) 
		VALUES ('Administrator', 'admin@school.com', $1, 'admin')`, string(hash))

	if err != nil {
		log.Println("seed admin error:", err)
		return
	}

	log.Println("Default admin ready: admin@school.com / admin123")
}