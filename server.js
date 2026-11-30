import 'dotenv/config';
import express from 'express';
import bcrypt from 'bcryptjs';
import jwt from 'jsonwebtoken';
import path from 'path';
import { fileURLToPath } from 'url';

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);

const app = express();
const PORT = 3000;
const JWT_SECRET = process.env.JWT_SECRET || 'change-this-secret';

app.use(express.json({ limit: '10mb' }));
app.use((req, res, next) => {
  res.setHeader('Access-Control-Allow-Origin', '*');
  res.setHeader('Access-Control-Allow-Headers', 'Content-Type, Authorization');
  res.setHeader('Access-Control-Allow-Methods', 'GET, POST, PUT, DELETE, OPTIONS');
  if (req.method === 'OPTIONS') return res.sendStatus(204);
  next();
});

// ---------------- In-Memory Data Store (AI Studio Compatible) ----------------
const todayStr = (offsetDays = 0) => {
  const d = new Date();
  d.setDate(d.getDate() + offsetDays);
  return d.toISOString().slice(0, 10);
};

const dayNameNow = () =>
  ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday'][new Date().getDay()];

const store = {
  seq: {
    users: 1,
    classes: 1,
    teachers: 1,
    students: 1,
    attendances: 1,
    exams: 1,
    results: 1,
    fees: 1,
    notices: 1,
    classTeachers: 1,
    routines: 1,
    assignments: 1,
    submissions: 1,
    leaveRequests: 1,
  },
  users: [],
  classes: [],
  teachers: [],
  students: [],
  attendances: [],
  exams: [],
  results: [],
  fees: [],
  notices: [],
  classTeachers: [],
  routines: [],
  assignments: [],
  submissions: [],
  leaveRequests: [],
};

function nextId(key) {
  return store.seq[key]++;
}

function seedData() {
  const adminHash = bcrypt.hashSync('admin123', 8);
  const teacherHash = bcrypt.hashSync('teacher123', 8);
  const studentHash = bcrypt.hashSync('student123', 8);
  const parentHash = bcrypt.hashSync('parent123', 8);
  const librarianHash = bcrypt.hashSync('librarian123', 8);

  // Classes 6 - 10
  const classNames = ['Class 6', 'Class 7', 'Class 8', 'Class 9', 'Class 10'];
  for (const name of classNames) {
    store.classes.push({ id: nextId('classes'), name, section: 'A' });
  }

  // Users
  const adminUser = {
    id: nextId('users'),
    name: 'Administrator',
    email: 'admin@school.com',
    password_hash: adminHash,
    role: 'admin',
    photo: '',
  };
  const teacherUser = {
    id: nextId('users'),
    name: 'Dr. Mahmudul Hasan',
    email: 'teacher@school.com',
    password_hash: teacherHash,
    role: 'teacher',
    photo: '',
  };
  const studentUser = {
    id: nextId('users'),
    name: 'Shakib Hasan',
    email: 'student@school.com',
    password_hash: studentHash,
    role: 'student',
    photo: '',
  };
  const parentUser = {
    id: nextId('users'),
    name: 'Kamrul Hasan',
    email: 'parent@example.com',
    password_hash: parentHash,
    role: 'parent',
    photo: '',
  };
  const librarianUser = {
    id: nextId('users'),
    name: 'Farhana Akter',
    email: 'librarian@school.com',
    password_hash: librarianHash,
    role: 'librarian',
    photo: '',
  };
  store.users.push(adminUser, teacherUser, studentUser, parentUser, librarianUser);

  // Teachers
  const t1 = {
    id: nextId('teachers'),
    user_id: teacherUser.id,
    name: 'Dr. Mahmudul Hasan',
    email: 'teacher@school.com',
    subject: 'Mathematics',
    phone: '+8801711000001',
    photo: '',
  };
  const t2 = {
    id: nextId('teachers'),
    user_id: 0,
    name: 'Nusrat Jahan',
    email: 'nusrat@school.com',
    subject: 'Physics',
    phone: '+8801711000002',
    photo: '',
  };
  const t3 = {
    id: nextId('teachers'),
    user_id: 0,
    name: 'Tanvir Ahmed',
    email: 'tanvir@school.com',
    subject: 'English',
    phone: '+8801711000003',
    photo: '',
  };
  store.teachers.push(t1, t2, t3);

  // Students
  const seedStudents = [
    { user_id: studentUser.id, name: 'Shakib Hasan', roll: '101', class_id: 1, phone: '01710000011', guardian: 'Kamrul Hasan' },
    { user_id: 0, name: 'Ayesha Rahman', roll: '102', class_id: 1, phone: '01710000012', guardian: 'Mizanur Rahman' },
    { user_id: 0, name: 'Rafiul Islam', roll: '201', class_id: 2, phone: '01710000013', guardian: 'Shahidul Islam' },
    { user_id: 0, name: 'Tasnima Chowdhury', roll: '202', class_id: 2, phone: '01710000014', guardian: 'Anwar Chowdhury' },
    { user_id: 0, name: 'Nabil Hossain', roll: '301', class_id: 3, phone: '01710000015', guardian: 'Iqbal Hossain' },
    { user_id: 0, name: 'Mim Akter', roll: '401', class_id: 4, phone: '01710000016', guardian: 'Rafiqul Alam' },
    { user_id: 0, name: 'Sajid Karim', roll: '501', class_id: 5, phone: '01710000017', guardian: 'Abdul Karim' },
    { user_id: 0, name: 'Nadia Sultana', roll: '502', class_id: 5, phone: '01710000018', guardian: 'Harun Rashid' },
  ];
  for (const s of seedStudents) {
    store.students.push({
      id: nextId('students'),
      ...s,
      face_descriptor: null,
    });
  }

  // Class-Teacher assignments
  store.classTeachers.push(
    { id: nextId('classTeachers'), teacher_id: t1.id, class_id: 1, subject: 'Mathematics' },
    { id: nextId('classTeachers'), teacher_id: t1.id, class_id: 2, subject: 'Mathematics' },
    { id: nextId('classTeachers'), teacher_id: t2.id, class_id: 4, subject: 'Physics' },
    { id: nextId('classTeachers'), teacher_id: t3.id, class_id: 5, subject: 'English' },
  );

  // Class routines
  const todayDay = dayNameNow();
  store.routines.push(
    { id: nextId('routines'), class_id: 1, teacher_id: t1.id, subject: 'Mathematics', day_of_week: todayDay, start_time: '09:00 AM', end_time: '09:45 AM', room_no: 'Room 101' },
    { id: nextId('routines'), class_id: 2, teacher_id: t1.id, subject: 'Mathematics', day_of_week: todayDay, start_time: '10:00 AM', end_time: '10:45 AM', room_no: 'Room 102' },
  );

  // Attendance over last 7 days
  for (let offset = -6; offset <= 0; offset++) {
    const date = todayStr(offset);
    store.students.forEach((s, idx) => {
      const present = (idx + Math.abs(offset)) % 5 !== 0;
      store.attendances.push({
        id: nextId('attendances'),
        student_id: s.id,
        class_id: s.class_id,
        date,
        status: present ? 'present' : 'absent',
      });
    });
  }

  // Exams & Results
  const e1 = { id: nextId('exams'), name: 'Midterm Examination', class_id: 1, subject: 'Mathematics', date: todayStr(5), total_marks: 100 };
  const e2 = { id: nextId('exams'), name: 'Midterm Examination', class_id: 5, subject: 'English', date: todayStr(7), total_marks: 100 };
  store.exams.push(e1, e2);

  store.results.push(
    { id: nextId('results'), exam_id: e1.id, student_id: 1, marks: 88 },
    { id: nextId('results'), exam_id: e1.id, student_id: 2, marks: 92 },
    { id: nextId('results'), exam_id: e2.id, student_id: 7, marks: 81 },
  );

  // Fees
  store.fees.push(
    { id: nextId('fees'), student_id: 1, title: 'Tuition Fee - Current Term', amount: 2500, paid: 2500, due_date: todayStr(10) },
    { id: nextId('fees'), student_id: 2, title: 'Tuition Fee - Current Term', amount: 2500, paid: 1000, due_date: todayStr(10) },
    { id: nextId('fees'), student_id: 3, title: 'Tuition Fee - Current Term', amount: 2800, paid: 0, due_date: todayStr(12) },
    { id: nextId('fees'), student_id: 7, title: 'Board Exam Fee', amount: 3500, paid: 3500, due_date: todayStr(15) },
  );

  // Notices
  store.notices.push(
    {
      id: nextId('notices'),
      title: 'Midterm Examination Schedule Published',
      body: 'Midterm exams for Classes 6 through 10 will begin next week. Students are advised to collect their admit cards from the office.',
      audience: 'all',
      created_at: todayStr(-1),
    },
    {
      id: nextId('notices'),
      title: 'Science Fair Registration Open',
      body: 'Interested students may register their projects with the Science department by Friday.',
      audience: 'all',
      created_at: todayStr(0),
    },
  );
}

seedData();

// ---------------- Helpers & Auth Middleware ----------------
function getClassName(classId) {
  const c = store.classes.find(x => x.id === Number(classId));
  return c ? `${c.name} ${c.section}` : '';
}

function getStudentIdForUser(user) {
  if (!user) return 0;
  const s = store.students.find(x => x.user_id === user.id);
  if (s) return s.id;
  if (user.role === 'parent' && store.students.length > 0) return store.students[0].id;
  return 0;
}

function getTeacherIdForUser(userId) {
  const u = store.users.find(x => x.id === userId);
  if (!u) return null;
  const t = store.teachers.find(x => x.user_id === userId || x.email.toLowerCase() === u.email.toLowerCase());
  return t ? t.id : null;
}

function makeToken(user) {
  return jwt.sign(
    { uid: user.id, role: user.role, sid: user.student_id || 0 },
    JWT_SECRET,
    { expiresIn: '24h' }
  );
}

function auth(...roles) {
  return (req, res, next) => {
    const header = req.headers.authorization || '';
    if (!header.startsWith('Bearer ')) {
      return res.status(401).json({ error: 'missing token' });
    }
    try {
      const claims = jwt.verify(header.slice(7), JWT_SECRET);
      if (roles.length > 0 && !roles.includes(claims.role)) {
        return res.status(403).json({ error: 'forbidden' });
      }
      req.claims = claims;
      next();
    } catch {
      return res.status(401).json({ error: 'invalid or expired token' });
    }
  };
}

const admin = auth('admin');
const staff = auth('admin', 'teacher', 'librarian');
const teacherOnly = auth('teacher', 'admin');
const anyUser = auth();

function computeGrade(marks, total = 100) {
  if (marks < 0) return '';
  const pct = (marks / (total || 100)) * 100;
  if (pct >= 80) return 'A+';
  if (pct >= 70) return 'A';
  if (pct >= 60) return 'A-';
  if (pct >= 50) return 'B';
  if (pct >= 40) return 'C';
  if (pct >= 33) return 'D';
  return 'F';
}

// ---------------- Auth Endpoints ----------------
app.post('/api/register', (req, res) => {
  const { name, email, password, role = 'student', faculty_code, subject = '', phone = '', roll = '', class_id = 0, photo = '' } = req.body || {};
  if (!name || !email || !password || String(password).length < 6) {
    return res.status(400).json({ error: 'name, email, and password (min 6 chars) required' });
  }
  if (!['student', 'teacher', 'parent', 'librarian'].includes(role)) {
    return res.status(403).json({ error: 'invalid registration role' });
  }
  if (role === 'teacher' && faculty_code !== 'TEACHER2026') {
    return res.status(403).json({ error: 'invalid faculty passcode' });
  }
  const normalizedEmail = String(email).trim().toLowerCase();
  if (store.users.some(u => u.email.toLowerCase() === normalizedEmail)) {
    return res.status(400).json({ error: 'email already in use or registration failed' });
  }

  const user = {
    id: nextId('users'),
    name: String(name).trim(),
    email: normalizedEmail,
    password_hash: bcrypt.hashSync(password, 10),
    role,
    photo: photo || '',
  };
  store.users.push(user);

  if (role === 'teacher') {
    const teacher = {
      id: nextId('teachers'),
      user_id: user.id,
      name: user.name,
      email: user.email,
      subject,
      phone,
      photo: user.photo,
    };
    store.teachers.push(teacher);
    if (store.classes.length > 0) {
      store.classTeachers.push({
        id: nextId('classTeachers'),
        teacher_id: teacher.id,
        class_id: store.classes[0].id,
        subject: subject || 'General',
      });
    }
  } else if (role === 'student') {
    store.students.push({
      id: nextId('students'),
      user_id: user.id,
      name: user.name,
      roll: roll || String(100 + store.students.length + 1),
      class_id: Number(class_id) || (store.classes[0]?.id ?? 0),
      phone,
      guardian: '',
      face_descriptor: null,
    });
  }

  res.status(201).json({ message: 'account created successfully', user_id: user.id });
});

app.post('/api/login', (req, res) => {
  const { email, password, role } = req.body || {};
  if (!email || !password) {
    return res.status(400).json({ error: 'invalid input' });
  }
  const normalizedEmail = String(email).trim().toLowerCase();
  const u = store.users.find(x => x.email.toLowerCase() === normalizedEmail);
  if (!u || !bcrypt.compareSync(password, u.password_hash)) {
    return res.status(401).json({ error: 'invalid credentials' });
  }
  if (role && role !== u.role) {
    return res.status(403).json({ error: 'unauthorized role for this account' });
  }

  const studentId = getStudentIdForUser(u);
  const safeUser = {
    id: u.id,
    name: u.name,
    email: u.email,
    role: u.role,
    student_id: studentId || undefined,
    photo: u.photo || '',
  };
  const token = makeToken(safeUser);
  res.json({ token, user: safeUser });
});

app.post('/api/reset-password', (req, res) => {
  const { email, new_password } = req.body || {};
  if (!email || !new_password || String(new_password).length < 6) {
    return res.status(400).json({ error: 'email and password (min 6 characters) required' });
  }
  const u = store.users.find(x => x.email.toLowerCase() === String(email).trim().toLowerCase());
  if (!u) {
    return res.status(404).json({ error: 'no account associated with this email' });
  }
  u.password_hash = bcrypt.hashSync(new_password, 10);
  res.json({ message: 'password updated successfully' });
});

app.get('/api/me', anyUser, (req, res) => {
  const u = store.users.find(x => x.id === req.claims.uid);
  if (!u) return res.status(401).json({ error: 'unauthorized' });
  res.json({
    id: u.id,
    name: u.name,
    email: u.email,
    role: u.role,
    student_id: getStudentIdForUser(u) || undefined,
    photo: u.photo || '',
  });
});

// ---------------- Dashboard ----------------
app.get('/api/dashboard', staff, (req, res) => {
  const today = todayStr(0);
  const presentToday = store.attendances.filter(a => a.date === today && a.status === 'present').length;
  const absentToday = store.attendances.filter(a => a.date === today && a.status === 'absent').length;
  const feesTotal = store.fees.reduce((sum, f) => sum + Number(f.amount || 0), 0);
  const feesPaid = store.fees.reduce((sum, f) => sum + Number(f.paid || 0), 0);

  const studentsPerClass = store.classes.map(c => ({
    label: `${c.name} ${c.section}`,
    value: store.students.filter(s => s.class_id === c.id).length,
  }));

  const attendanceTrend = [];
  for (let offset = -6; offset <= 0; offset++) {
    const d = todayStr(offset);
    attendanceTrend.push({
      label: d.slice(5),
      value: store.attendances.filter(a => a.date === d && a.status === 'present').length,
    });
  }

  res.json({
    students: store.students.length,
    teachers: store.teachers.length,
    classes: store.classes.length,
    present_today: presentToday,
    absent_today: absentToday,
    fees_total: feesTotal,
    fees_paid: feesPaid,
    fees_due: feesTotal - feesPaid,
    students_per_class: studentsPerClass,
    attendance_trend: attendanceTrend,
  });
});

// ---------------- Teacher Portal ----------------
app.get('/api/teacher/dashboard', teacherOnly, (req, res) => {
  const tid = getTeacherIdForUser(req.claims.uid);
  if (!tid) return res.status(403).json({ error: 'teacher record not linked to user' });

  const assignedClassIds = [...new Set(store.classTeachers.filter(ct => ct.teacher_id === tid).map(ct => ct.class_id))];
  const assignedStudents = store.students.filter(s => assignedClassIds.includes(s.class_id)).length;
  const todayClasses = store.routines.filter(r => r.teacher_id === tid && r.day_of_week === dayNameNow()).length;
  const myAssignmentIds = new Set(store.assignments.filter(a => a.teacher_id === tid).map(a => a.id));
  const pendingReviews = store.submissions.filter(sub => myAssignmentIds.has(sub.assignment_id) && sub.marks == null).length;
  const today = todayStr(0);
  const upcomingExams = store.exams.filter(e =>
    e.date >= today && store.classTeachers.some(ct => ct.teacher_id === tid && ct.class_id === e.class_id && ct.subject === e.subject)
  ).length;

  res.json({
    assigned_classes: assignedClassIds.length,
    assigned_students: assignedStudents,
    today_classes: todayClasses,
    pending_reviews: pendingReviews,
    upcoming_exams: upcomingExams,
  });
});

app.get('/api/teacher/classes', teacherOnly, (req, res) => {
  const tid = getTeacherIdForUser(req.claims.uid);
  if (!tid) return res.status(403).json({ error: 'teacher profile required' });

  const out = store.classTeachers
    .filter(ct => ct.teacher_id === tid)
    .map(ct => {
      const c = store.classes.find(x => x.id === ct.class_id);
      if (!c) return null;
      return {
        id: c.id,
        name: c.name,
        section: c.section,
        subject: ct.subject,
        student_count: store.students.filter(s => s.class_id === c.id).length,
      };
    })
    .filter(Boolean);

  res.json(out);
});

app.get('/api/teacher/students', teacherOnly, (req, res) => {
  const tid = getTeacherIdForUser(req.claims.uid);
  if (!tid) return res.status(403).json({ error: 'teacher profile required' });

  const classIds = new Set(store.classTeachers.filter(ct => ct.teacher_id === tid).map(ct => ct.class_id));
  const out = store.students
    .filter(s => classIds.has(s.class_id))
    .map(s => ({
      id: s.id,
      user_id: s.user_id,
      name: s.name,
      roll: s.roll,
      class_id: s.class_id,
      class_name: getClassName(s.class_id),
      phone: s.phone,
      guardian: s.guardian,
    }));
  res.json(out);
});

app.get('/api/teacher/timetable', teacherOnly, (req, res) => {
  const tid = getTeacherIdForUser(req.claims.uid);
  if (!tid) return res.status(403).json({ error: 'teacher profile required' });

  const out = store.routines
    .filter(r => r.teacher_id === tid)
    .map(r => ({ ...r, class_name: getClassName(r.class_id) }));
  res.json(out);
});

app.post('/api/teacher/assignments', teacherOnly, (req, res) => {
  const tid = getTeacherIdForUser(req.claims.uid);
  if (!tid) return res.status(403).json({ error: 'teacher profile required' });

  const { class_id, subject = '', title, description = '', deadline } = req.body || {};
  if (!class_id || !title || !deadline) {
    return res.status(400).json({ error: 'class, title, and deadline required' });
  }
  store.assignments.push({
    id: nextId('assignments'),
    class_id: Number(class_id),
    teacher_id: tid,
    subject,
    title,
    description,
    deadline,
    created_at: new Date().toISOString(),
  });
  res.status(201).json({ message: 'ok' });
});

app.get('/api/teacher/submissions', teacherOnly, (req, res) => {
  const tid = getTeacherIdForUser(req.claims.uid);
  if (!tid) return res.status(403).json({ error: 'teacher profile required' });

  const assignmentIds = new Set(store.assignments.filter(a => a.teacher_id === tid).map(a => a.id));
  const out = store.submissions
    .filter(sub => assignmentIds.has(sub.assignment_id))
    .map(sub => {
      const s = store.students.find(x => x.id === sub.student_id) || {};
      return {
        ...sub,
        student_name: s.name || '',
        student_roll: s.roll || '',
      };
    });
  res.json(out);
});

app.post('/api/teacher/leave-requests', teacherOnly, (req, res) => {
  const { reason, start_date, end_date } = req.body || {};
  if (!reason || !start_date || !end_date) {
    return res.status(400).json({ error: 'reason, start date, and end date required' });
  }
  store.leaveRequests.push({
    id: nextId('leaveRequests'),
    user_id: req.claims.uid,
    role: 'teacher',
    reason,
    start_date,
    end_date,
    status: 'pending',
    created_at: new Date().toISOString(),
  });
  res.status(201).json({ message: 'ok' });
});

// ---------------- Classes ----------------
app.get('/api/classes', (req, res) => {
  const out = [...store.classes]
    .sort((a, b) => a.name.localeCompare(b.name) || a.section.localeCompare(b.section))
    .map(c => ({
      ...c,
      student_count: store.students.filter(s => s.class_id === c.id).length,
    }));
  res.json(out);
});

app.post('/api/classes', admin, (req, res) => {
  const { name, section = 'A' } = req.body || {};
  if (!name) return res.status(400).json({ error: 'name required' });
  store.classes.push({ id: nextId('classes'), name, section: section || 'A' });
  res.status(201).json({ message: 'ok' });
});

app.put('/api/classes/:id', admin, (req, res) => {
  const id = Number(req.params.id);
  const { name, section = 'A' } = req.body || {};
  if (!name) return res.status(400).json({ error: 'name required' });
  const c = store.classes.find(x => x.id === id);
  if (!c) return res.status(404).json({ error: 'class not found' });
  c.name = name;
  c.section = section || 'A';
  res.json({ message: 'ok' });
});

app.delete('/api/classes/:id', admin, (req, res) => {
  const id = Number(req.params.id);
  store.classes = store.classes.filter(x => x.id !== id);
  store.students.forEach(s => {
    if (s.class_id === id) s.class_id = 0;
  });
  res.json({ message: 'ok' });
});

// ---------------- Students ----------------
app.get('/api/students', staff, (req, res) => {
  const cid = Number(req.query.class_id || 0);
  const out = store.students
    .filter(s => cid === 0 || s.class_id === cid)
    .map(s => ({
      id: s.id,
      user_id: s.user_id,
      name: s.name,
      roll: s.roll,
      class_id: s.class_id,
      class_name: getClassName(s.class_id),
      phone: s.phone,
      guardian: s.guardian,
      has_face: Array.isArray(s.face_descriptor) && s.face_descriptor.length === 128,
    }));
  res.json(out);
});

app.post('/api/students', staff, (req, res) => {
  const { name, roll, class_id = 0, phone = '', guardian = '' } = req.body || {};
  if (!name || !roll) return res.status(400).json({ error: 'name and roll required' });
  store.students.push({
    id: nextId('students'),
    user_id: 0,
    name,
    roll: String(roll),
    class_id: Number(class_id) || 0,
    phone,
    guardian,
    face_descriptor: null,
  });
  res.status(201).json({ message: 'ok' });
});

app.put('/api/students/:id', staff, (req, res) => {
  const id = Number(req.params.id);
  const { name, roll, class_id = 0, phone = '', guardian = '' } = req.body || {};
  if (!name || !roll) return res.status(400).json({ error: 'name and roll required' });
  const s = store.students.find(x => x.id === id);
  if (!s) return res.status(404).json({ error: 'student not found' });
  s.name = name;
  s.roll = String(roll);
  s.class_id = Number(class_id) || 0;
  s.phone = phone;
  s.guardian = guardian;
  res.json({ message: 'ok' });
});

app.delete('/api/students/:id', admin, (req, res) => {
  const id = Number(req.params.id);
  store.students = store.students.filter(x => x.id !== id);
  res.json({ message: 'ok' });
});

app.put('/api/students/:id/face', staff, (req, res) => {
  const id = Number(req.params.id);
  const { descriptor } = req.body || {};
  if (!Array.isArray(descriptor) || descriptor.length !== 128) {
    return res.status(400).json({ error: 'descriptor must have 128 values' });
  }
  const s = store.students.find(x => x.id === id);
  if (!s) return res.status(404).json({ error: 'student not found' });
  s.face_descriptor = descriptor;
  res.json({ message: 'ok' });
});

// ---------------- Teachers ----------------
app.get('/api/teachers', staff, (req, res) => {
  const out = [...store.teachers].sort((a, b) => a.name.localeCompare(b.name));
  res.json(out);
});

app.post('/api/teachers', admin, (req, res) => {
  const { name, email, phone = '', subject = '', photo = '' } = req.body || {};
  if (!name || !email) return res.status(400).json({ error: 'name and email required' });
  store.teachers.push({
    id: nextId('teachers'),
    user_id: 0,
    name,
    email,
    phone,
    subject,
    photo,
  });
  res.status(201).json({ message: 'ok' });
});

app.put('/api/teachers/:id', admin, (req, res) => {
  const id = Number(req.params.id);
  const { name, email, phone = '', subject = '' } = req.body || {};
  if (!name || !email) return res.status(400).json({ error: 'name and email required' });
  const t = store.teachers.find(x => x.id === id);
  if (!t) return res.status(404).json({ error: 'teacher not found' });
  t.name = name;
  t.email = email;
  t.phone = phone;
  t.subject = subject;
  res.json({ message: 'ok' });
});

app.delete('/api/teachers/:id', admin, (req, res) => {
  const id = Number(req.params.id);
  store.teachers = store.teachers.filter(x => x.id !== id);
  res.json({ message: 'ok' });
});

// ---------------- Attendance ----------------
app.get('/api/attendance', staff, (req, res) => {
  const classId = req.query.class_id ? Number(req.query.class_id) : 0;
  const date = req.query.date || todayStr(0);
  const list = store.attendances.filter(a => (classId === 0 || a.class_id === classId) && a.date === date);
  res.json(list);
});

app.post('/api/attendance', staff, (req, res) => {
  const { class_id = 0, records = [], date = todayStr(0) } = req.body || {};
  for (const rec of records) {
    const existing = store.attendances.find(a => a.student_id === Number(rec.student_id) && a.date === date);
    if (existing) {
      existing.status = rec.status;
    } else {
      store.attendances.push({
        id: nextId('attendances'),
        student_id: Number(rec.student_id),
        class_id: Number(class_id),
        date,
        status: rec.status || 'present',
      });
    }
  }
  res.json({ message: 'attendance saved' });
});

app.post('/api/attendance/scan', (req, res) => {
  const { student_id, class_id = 1 } = req.body || {};
  if (!student_id) return res.status(400).json({ error: 'invalid scan payload' });
  const today = todayStr(0);
  const existing = store.attendances.find(a => a.student_id === Number(student_id) && a.date === today);
  if (existing) {
    return res.status(400).json({ error: 'Attendance already marked for today!' });
  }
  const rec = {
    id: nextId('attendances'),
    student_id: Number(student_id),
    class_id: Number(class_id),
    date: today,
    status: 'present',
  };
  store.attendances.push(rec);
  res.json({
    message: 'QR Attendance marked successfully!',
    id: rec.id,
    date: today,
    status: 'present',
  });
});

app.get('/api/attendance/history', (req, res) => {
  const studentId = Number(req.query.student_id || 0);
  if (!studentId) return res.status(400).json({ error: 'student_id is required' });
  const records = store.attendances
    .filter(a => a.student_id === studentId)
    .sort((a, b) => b.date.localeCompare(a.date))
    .slice(0, 30);
  res.json(records);
});

app.post('/api/attendance/face', staff, (req, res) => {
  const { student_id, class_id = 1 } = req.body || {};
  const today = todayStr(0);
  if (student_id) {
    const existing = store.attendances.find(a => a.student_id === Number(student_id) && a.date === today);
    if (!existing) {
      store.attendances.push({
        id: nextId('attendances'),
        student_id: Number(student_id),
        class_id: Number(class_id),
        date: today,
        status: 'present',
      });
    }
  }
  res.json({ message: 'face attendance marked' });
});

app.post('/api/attendance/self', auth('student'), (req, res) => {
  const studentId = Number(req.body?.student_id || req.claims.sid || req.claims.uid);
  const classId = Number(req.body?.class_id || 1);
  const today = todayStr(0);
  const existing = store.attendances.find(a => a.student_id === studentId && a.date === today);
  if (!existing) {
    store.attendances.push({
      id: nextId('attendances'),
      student_id: studentId,
      class_id: classId,
      date: today,
      status: 'present',
    });
  }
  res.json({ message: 'self attendance marked' });
});

// ---------------- Exams & Results ----------------
app.get('/api/exams', anyUser, (req, res) => {
  let classFilter = 0;
  if (req.claims.role === 'student') {
    const s = store.students.find(x => x.id === req.claims.sid);
    classFilter = s ? s.class_id : -1;
  }
  const out = store.exams
    .filter(e => classFilter === 0 || e.class_id === classFilter)
    .sort((a, b) => b.date.localeCompare(a.date))
    .map(e => ({ ...e, class_name: getClassName(e.class_id) }));
  res.json(out);
});

app.post('/api/exams', staff, (req, res) => {
  const { name, class_id, subject, date, total_marks = 100 } = req.body || {};
  if (!name || !class_id || !subject || !date) {
    return res.status(400).json({ error: 'name, class, subject and date required' });
  }
  store.exams.push({
    id: nextId('exams'),
    name,
    class_id: Number(class_id),
    subject,
    date,
    total_marks: Number(total_marks) || 100,
  });
  res.status(201).json({ message: 'ok' });
});

app.delete('/api/exams/:id', staff, (req, res) => {
  const id = Number(req.params.id);
  store.exams = store.exams.filter(e => e.id !== id);
  store.results = store.results.filter(r => r.exam_id !== id);
  res.json({ message: 'ok' });
});

app.get('/api/exams/:id/results', anyUser, (req, res) => {
  const examId = Number(req.params.id);
  const exam = store.exams.find(e => e.id === examId);
  if (!exam) return res.json([]);
  const onlyStudent = req.claims.role === 'student' ? req.claims.sid : 0;

  const out = store.students
    .filter(s => s.class_id === exam.class_id && (onlyStudent === 0 || s.id === onlyStudent))
    .sort((a, b) => a.roll.localeCompare(b.roll))
    .map(s => {
      const r = store.results.find(x => x.exam_id === examId && x.student_id === s.id);
      const marks = r ? r.marks : -1;
      return {
        exam_id: examId,
        student_id: s.id,
        name: s.name,
        roll: s.roll,
        marks,
        grade: computeGrade(marks, exam.total_marks),
      };
    });
  res.json(out);
});

app.post('/api/exams/:id/results', staff, (req, res) => {
  const examId = Number(req.params.id);
  const { results = [] } = req.body || {};
  for (const item of results) {
    const existing = store.results.find(r => r.exam_id === examId && r.student_id === Number(item.student_id));
    if (existing) {
      existing.marks = Number(item.marks);
    } else {
      store.results.push({
        id: nextId('results'),
        exam_id: examId,
        student_id: Number(item.student_id),
        marks: Number(item.marks),
      });
    }
  }
  res.json({ message: 'saved' });
});

// ---------------- Fees ----------------
app.get('/api/fees', anyUser, (req, res) => {
  let sid = Number(req.query.student_id || 0);
  if (req.claims.role === 'student') {
    sid = req.claims.sid || -1;
  }
  const out = store.fees
    .filter(f => sid === 0 || f.student_id === sid)
    .sort((a, b) => b.due_date.localeCompare(a.due_date))
    .map(f => {
      const s = store.students.find(x => x.id === f.student_id);
      return { ...f, student_name: s ? s.name : 'Unknown Student' };
    });
  res.json(out);
});

app.post('/api/fees', admin, (req, res) => {
  const { student_id, title, amount, due_date } = req.body || {};
  if (!student_id || !title || !amount || Number(amount) <= 0 || !due_date) {
    return res.status(400).json({ error: 'student, title, amount and due date required' });
  }
  store.fees.push({
    id: nextId('fees'),
    student_id: Number(student_id),
    title,
    amount: Number(amount),
    paid: 0,
    due_date,
  });
  res.status(201).json({ message: 'ok' });
});

app.post('/api/fees/:id/pay', admin, (req, res) => {
  const id = Number(req.params.id);
  const amount = Number(req.body?.amount || 0);
  if (amount <= 0) return res.status(400).json({ error: 'amount required' });
  const f = store.fees.find(x => x.id === id);
  if (!f) return res.status(404).json({ error: 'fee record not found' });
  f.paid = Math.min(f.amount, f.paid + amount);
  res.json({ message: 'ok' });
});

app.delete('/api/fees/:id', admin, (req, res) => {
  const id = Number(req.params.id);
  store.fees = store.fees.filter(x => x.id !== id);
  res.json({ message: 'ok' });
});

// ---------------- Notices ----------------
app.get('/api/notices', anyUser, (req, res) => {
  const out = [...store.notices].sort((a, b) => b.created_at.localeCompare(a.created_at));
  res.json(out);
});

app.post('/api/notices', staff, (req, res) => {
  const { title, body = '', audience = 'all' } = req.body || {};
  if (!title) return res.status(400).json({ error: 'title required' });
  store.notices.push({
    id: nextId('notices'),
    title,
    body,
    audience,
    created_at: todayStr(0),
  });
  res.status(201).json({ message: 'ok' });
});

app.delete('/api/notices/:id', staff, (req, res) => {
  const id = Number(req.params.id);
  store.notices = store.notices.filter(x => x.id !== id);
  res.json({ message: 'ok' });
});

// ---------------- Health & Static Frontend ----------------
app.get('/health', (req, res) => {
  res.json({ status: 'ok' });
});

const frontendDir = path.join(__dirname, 'frontend');
app.use(express.static(frontendDir));
app.get('/', (req, res) => {
  res.sendFile(path.join(frontendDir, 'index.html'));
});

app.use((err, req, res, next) => {
  console.error('Server error:', err);
  res.status(500).json({ error: 'internal server error' });
});

process.on('uncaughtException', err => {
  console.error('Uncaught exception:', err);
});

process.on('unhandledRejection', err => {
  console.error('Unhandled rejection:', err);
});

app.listen(PORT, '0.0.0.0', () => {
  console.log(`Server listening on http://localhost:${PORT} (0.0.0.0:${PORT})`);
});
