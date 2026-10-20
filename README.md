# School Management System

Go (REST API) + PostgreSQL + plain HTML/CSS/JS frontend.
Features: JWT login/register, Students, Teachers, Classes (Class 6-10 pre-seeded), Attendance (manual + face recognition), Exams & results, Fees, Notices, Dashboard (Chart.js).

## Requirements
- Go 1.22+
- PostgreSQL 13+

## Setup
1. Database banan:
   ```bash
   createdb school        # ba psql: CREATE DATABASE school;
   ```
2. Backend chalan (schema.sql auto-run hoy, default admin auto-create hoy):
   ```bash
   cd backend
   go mod tidy            # dependencies download + go.sum generate
   go run .
   ```
3. Browser-e kholen: **http://localhost:8080** (backend nijei frontend serve kore).

Default admin: `admin@school.com` / `admin123` (login korar por password bodle nin)

## Environment variables (optional)
| Name | Default |
|------|---------|
| `DATABASE_URL` | `postgres://postgres:postgres@localhost:5432/school?sslmode=disable` |
| `JWT_SECRET` | `change-this-secret` (production-e obosshoi bodlan) |
| `PORT` | `8080` |
| `FRONTEND_DIR` | `../frontend` |

## Roles
- **admin**: shob kichu (classes, teachers, fees, delete).
- **teacher**: students, attendance, exams/results, notices.
- **student**: nijer attendance (face verify), exams/results, fees, notices.
  Student account nijer profile-e link korte registration-e *Student ID* (Students page-e `#id`) dite hobe.

## Face attendance
1. Students page -> **📷 Face** diye student-er face register korun.
2. Staff: Attendance page -> **Face Attendance** (kiosk — jei-i camera-r samne ashbe tar attendance hobe).
3. Student: Attendance page -> **Mark My Attendance** (nijer face match hole present).
Camera-r jonno `localhost` ba HTTPS lagbe. face-api.js model CDN theke load hoy (internet dorkar).

## API summary
`POST /api/register` `POST /api/login` `GET /api/me` · `GET /api/dashboard` ·
`/api/classes` `/api/students` `/api/teachers` `/api/exams` `/api/fees` `/api/notices` (CRUD) ·
`PUT /api/students/{id}/face` · `GET|POST /api/attendance` `GET /api/attendance/history` `POST /api/attendance/face` `POST /api/attendance/self` ·
`GET|POST /api/exams/{id}/results` · `POST /api/fees/{id}/pay`
Sob protected route-e `Authorization: Bearer <token>` header dite hobe.

## Structure
```
backend/   Go API (main.go, auth.go, db.go, models.go, seed.go, handlers_*.go, schema.sql)
frontend/  index/register/dashboard/students/teachers/classes/attendance/exams/fees/notices .html + css/ + js/
```
