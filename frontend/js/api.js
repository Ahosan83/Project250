const API_BASE = '/api';
const $ = id => document.getElementById(id);
const esc = s => String(s ?? '').replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));

const Auth = {
  token: () => localStorage.getItem('token') || localStorage.getItem('auth_token'),
  user: () => JSON.parse(localStorage.getItem('user') || localStorage.getItem('auth_user') || 'null'),
  set(t, u) {
    localStorage.setItem('token', t);
    localStorage.setItem('user', JSON.stringify(u));
    localStorage.setItem('auth_token', t);
    localStorage.setItem('auth_user', JSON.stringify(u));
  },
  clear() { localStorage.clear(); },
  logout() { localStorage.clear(); location.href = 'index.html'; },
  isAdmin() { const u = this.user(); return !!u && u.role === 'admin'; },
  isStaff() { const u = this.user(); return !!u && ['admin', 'teacher', 'librarian'].includes(u.role); },
};

async function api(path, method = 'GET', body) {
  const r = await fetch(API_BASE + path, {
    method,
    headers: { 'Content-Type': 'application/json', ...(Auth.token() ? { Authorization: 'Bearer ' + Auth.token() } : {}) },
    body: body ? JSON.stringify(body) : undefined,
  });
  let d = {};
  try { d = await r.json(); } catch (e) {}
  if (r.status === 401 && !path.startsWith('/login')) Auth.logout();
  if (!r.ok) throw new Error(d.error || 'Request failed');
  return d;
}

function requireAuth() { if (!Auth.token()) location.href = 'index.html'; }

const ADMIN_MODULES = [
  ['dashboard', 'dashboard.html', 'Academic Operations'],
  ['admin_hr', 'admin_hr.html', 'Employees & Payroll'],
  ['admin_accounts', 'admin_accounts.html', 'Accounts & Meetings'],
  ['admin_security', 'admin_security.html', 'Security & Governance'],
];

const MENU = [
  ['dashboard', 'dashboard.html', '📊 Dashboard', ['admin', 'teacher', 'librarian']],
  ['students', 'students.html', '🎓 Students', ['admin', 'teacher']],
  ['teachers', 'teachers.html', '👩‍🏫 Teachers', ['admin', 'teacher']],
  ['classes', 'classes.html', '🏫 Classes', ['admin', 'teacher']],
  ['attendance', 'attendance.html', '✅ Attendance', ['admin', 'teacher', 'student']],
  ['exams', 'exams.html', '📝 Exams', ['admin', 'teacher', 'student']],
  ['fees', 'fees.html', '💰 Fees', ['admin', 'teacher', 'student']],
  ['notices', 'notices.html', '📢 Notices', ['admin', 'teacher', 'student', 'librarian']],
  ['admin_security', 'admin_security.html', '🛡️ Security & Governance', ['admin']],
];

function renderSidebar(active) {
  const u = Auth.user() || {};
  const sb = $('sidebar');
  if (u.role === 'admin') {
    sb.classList.add('admin-sidebar');
    const primaryLinks = ADMIN_MODULES.map(m =>
      `<a href="${m[1]}" class="${m[0] === active ? 'active' : ''}">${m[2]}</a>`
    ).join('');
    const quickLinks = MENU
      .filter(m => m[3].includes('admin') && !['dashboard', 'admin_security'].includes(m[0]))
      .map(m => `<a href="${m[1]}" class="admin-sub-link ${m[0] === active ? 'active' : ''}">${m[2].replace(/^[^\s]+\s/, '')}</a>`)
      .join('');
    sb.innerHTML =
      `<div class="admin-brand"><h2>Project250</h2><small>School &amp; College Admin</small></div>` +
      `<div class="admin-nav-group-label">Admin Modules</div>` +
      primaryLinks +
      `<div class="admin-nav-group-label">School Records</div>` +
      quickLinks +
      `<div class="user admin-sidebar-user"><strong>${esc(u.name || 'Administrator')}</strong><span>Administrator</span><a href="#" onclick="Auth.logout();return false;" class="admin-logout-link">Sign Out</a></div>`;
    return;
  }
  sb.classList.remove('admin-sidebar');
  sb.innerHTML = '<h2>🏫 School MS</h2>' +
    MENU.filter(m => m[3].includes(u.role)).map(m => `<a href="${m[1]}" class="${m[0] === active ? 'active' : ''}">${m[2]}</a>`).join('') +
    `<div class="user">${esc(u.name)} (${esc(u.role)})<br><a href="#" onclick="Auth.logout();return false;" style="padding:6px 0">Logout</a></div>`;
}

function openModal(title, html, onSave, saveText = 'Save') {
  closeModal();
  const m = document.createElement('div');
  m.className = 'modal'; m.id = 'modal';
  m.innerHTML = `<div class="modal-box"><h3>${title}</h3><form>${html}<div class="actions"><button type="button" class="btn light" onclick="closeModal()">${onSave ? 'Cancel' : 'Close'}</button>${onSave ? `<button class="btn">${saveText}</button>` : ''}</div></form></div>`;
  document.body.appendChild(m);
  m.querySelector('form').onsubmit = async e => {
    e.preventDefault();
    if (!onSave) return;
    try { await onSave(Object.fromEntries(new FormData(e.target))); closeModal(); }
    catch (err) { alert(err.message); }
  };
}
function closeModal() {
  const v = document.querySelector('#modal video'); if (v) stopCam(v);
  const m = $('modal'); if (m) m.remove();
}

/* ---------- Face recognition helpers (face-api.js, loaded on demand) ---------- */
let faceReady = null;
function loadFace() {
  if (faceReady) return faceReady;
  faceReady = new Promise((res, rej) => {
    const s = document.createElement('script');
    s.src = 'https://cdn.jsdelivr.net/npm/@vladmandic/face-api/dist/face-api.js';
    s.onload = async () => {
      try {
        const u = 'https://cdn.jsdelivr.net/npm/@vladmandic/face-api/model/';
        await faceapi.nets.ssdMobilenetv1.loadFromUri(u);
        await faceapi.nets.faceLandmark68Net.loadFromUri(u);
        await faceapi.nets.faceRecognitionNet.loadFromUri(u);
        res();
      } catch (e) { faceReady = null; rej(e); }
    };
    s.onerror = () => { faceReady = null; rej(new Error('Could not load face-api.js (check internet)')); };
    document.head.appendChild(s);
  });
  return faceReady;
}
async function startCam(v) { v._s = await navigator.mediaDevices.getUserMedia({ video: true }); v.srcObject = v._s; await v.play(); }
function stopCam(v) { if (v._s) v._s.getTracks().forEach(t => t.stop()); }
async function faceDescriptor(v) {
  const d = await faceapi.detectSingleFace(v).withFaceLandmarks().withFaceDescriptor();
  if (!d) throw new Error('No face detected, please try again');
  return Array.from(d.descriptor);
}
// Opens camera modal; on "Capture" computes descriptor and calls handler(descriptor)
function captureFace(title, handler) {
  openModal(title, '<video id="cam" autoplay muted playsinline></video><p id="camMsg">Starting camera…</p>', async () => {
    $('camMsg').textContent = 'Loading face models…';
    await loadFace();
    const d = await faceDescriptor($('cam'));
    await handler(d);
  }, '📸 Capture');
  startCam($('cam')).then(() => $('camMsg').textContent = 'Look at the camera and press Capture.')
    .catch(e => $('camMsg').textContent = 'Camera error: ' + e.message);
}
