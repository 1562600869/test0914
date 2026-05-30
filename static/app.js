const AGE_GROUPS = ['儿童', '少年', '成人', '老年'];
const BELTS = ['白带', '黄带', '绿带', '蓝带', '红带', '黑带一段', '黑带二段', '黑带三段', '黑带四段', '黑带五段', '黑带六段', '黑带七段', '黑带八段', '黑带九段'];
const TRAINING_TYPES = ['基础', '对抗', '型演练'];
const AWARD_LEVELS = ['金', '银', '铜', '优秀'];

let students = [];
let editingStudentId = null;

function todayStr() {
    const d = new Date();
    return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
}

async function api(url, options = {}) {
    const resp = await fetch(url, {
        headers: { 'Content-Type': 'application/json' },
        ...options
    });
    if (!resp.ok) throw new Error(`HTTP ${resp.status}`);
    if (resp.status === 204) return null;
    return resp.json();
}

async function loadStudents() {
    students = await api('/api/students');
    renderStudents();
}

async function loadAttendances() {
    const data = await api('/api/attendances');
    renderAttendances(data);
}

async function loadPromotions() {
    const data = await api('/api/promotions');
    renderPromotions(data);
}

async function loadCompetitions() {
    const data = await api('/api/competitions');
    renderCompetitions(data);
}

async function loadStats() {
    const result = await api('/api/stats/attendance');
    renderStats(result);
}

function beltColor(belt) {
    const colors = {
        '白带': 'background: #fff; border: 1px solid #ccc;',
        '黄带': 'background: #ffd700;',
        '绿带': 'background: #228b22; color: #fff;',
        '蓝带': 'background: #0000cd; color: #fff;',
        '红带': 'background: #dc143c; color: #fff;',
    };
    for (let i = 1; i <= 9; i++) {
        colors[`黑带${['一', '二', '三', '四', '五', '六', '七', '八', '九'][i - 1]}段`] = 'background: #111; color: #fff;';
    }
    return colors[belt] || '';
}

function renderStudents() {
    const tbody = document.getElementById('students-table');
    tbody.innerHTML = students.map(s => `
        <tr>
            <td>${s.id}</td>
            <td>${s.nickname}</td>
            <td>${s.age_group}</td>
            <td><span class="belt-tag" style="${beltColor(s.current_belt)}">${s.current_belt}</span></td>
            <td>
                <button class="btn btn-sm" onclick="showStudentModal(${s.id})">编辑</button>
                <button class="btn btn-sm btn-danger" onclick="deleteStudent(${s.id})">删除</button>
            </td>
        </tr>
    `).join('');
}

function renderAttendances(data) {
    const tbody = document.getElementById('attendance-table');
    tbody.innerHTML = data.map(a => `
        <tr>
            <td>${a.id}</td>
            <td>${a.nickname || '未知'}</td>
            <td>${a.date}</td>
            <td>${a.type}</td>
            <td>
                <button class="btn btn-sm btn-danger" onclick="deleteAttendance(${a.id})">删除</button>
            </td>
        </tr>
    `).join('');
}

function renderPromotions(data) {
    const tbody = document.getElementById('promotion-table');
    tbody.innerHTML = data.map(p => `
        <tr>
            <td>${p.id}</td>
            <td>${p.nickname || '未知'}</td>
            <td><span class="belt-tag" style="${beltColor(p.new_belt)}">${p.new_belt}</span></td>
            <td>${p.exam_date}</td>
            <td>${p.coach}</td>
            <td>
                <button class="btn btn-sm btn-danger" onclick="deletePromotion(${p.id})">删除</button>
            </td>
        </tr>
    `).join('');
}

function renderCompetitions(data) {
    const tbody = document.getElementById('competition-table');
    tbody.innerHTML = data.map(c => `
        <tr>
            <td>${c.id}</td>
            <td>${c.nickname || '未知'}</td>
            <td>${c.event_name}</td>
            <td>${c.date}</td>
            <td>${c.category}</td>
            <td>${awardBadge(c.award_level)}</td>
            <td>
                <button class="btn btn-sm btn-danger" onclick="deleteCompetition(${c.id})">删除</button>
            </td>
        </tr>
    `).join('');
}

function awardBadge(level) {
    const colors = {
        '金': 'background: #ffd700; color: #333;',
        '银': 'background: #c0c0c0; color: #333;',
        '铜': 'background: #cd7f32; color: #fff;',
        '优秀': 'background: #87ceeb; color: #333;'
    };
    return `<span class="award-badge" style="${colors[level] || ''}">${level}</span>`;
}

function renderStats(result) {
    const tbody = document.getElementById('stats-table');
    if (result.message) {
        tbody.innerHTML = `
            <tr>
                <td colspan="5" style="text-align: center; padding: 40px; color: #999;">
                    📭 ${result.message}
                </td>
            </tr>
        `;
        return;
    }
    const data = result.data || [];
    tbody.innerHTML = data.map(s => `
        <tr>
            <td>${s.nickname}</td>
            <td>${s.total_days}</td>
            <td>${s.attended_days}</td>
            <td><strong>${s.rate.toFixed(1)}%</strong></td>
            <td>
                <div class="progress-bar">
                    <div class="progress-fill" style="width: ${Math.min(s.rate, 100)}%"></div>
                </div>
            </td>
        </tr>
    `).join('');
}

function studentOptions(selectedId) {
    return students.map(s => `<option value="${s.id}" ${s.id === selectedId ? 'selected' : ''}>${s.nickname}</option>`).join('');
}

function showModal(html) {
    document.getElementById('modal-body').innerHTML = html;
    document.getElementById('modal').style.display = 'block';
}

function closeModal() {
    document.getElementById('modal').style.display = 'none';
    editingStudentId = null;
}

function showStudentModal(id = null) {
    editingStudentId = id;
    let s = { nickname: '', age_group: '儿童', current_belt: '白带' };
    if (id) {
        s = students.find(x => x.id === id) || s;
    }
    const html = `
        <h3>${id ? '编辑' : '添加'}学员</h3>
        <form onsubmit="submitStudent(event)">
            <div class="form-group">
                <label>昵称</label>
                <input type="text" id="nickname" value="${s.nickname}" required>
            </div>
            <div class="form-group">
                <label>年龄组</label>
                <select id="age_group">
                    ${AGE_GROUPS.map(g => `<option value="${g}" ${g === s.age_group ? 'selected' : ''}>${g}</option>`).join('')}
                </select>
            </div>
            <div class="form-group">
                <label>当前腰带</label>
                <select id="current_belt">
                    ${BELTS.map(b => `<option value="${b}" ${b === s.current_belt ? 'selected' : ''}>${b}</option>`).join('')}
                </select>
            </div>
            <button type="submit" class="btn btn-primary">${id ? '更新' : '添加'}</button>
            <button type="button" class="btn" onclick="closeModal()">取消</button>
        </form>
    `;
    showModal(html);
}

async function submitStudent(e) {
    e.preventDefault();
    const data = {
        nickname: document.getElementById('nickname').value,
        age_group: document.getElementById('age_group').value,
        current_belt: document.getElementById('current_belt').value
    };
    if (editingStudentId) {
        await api(`/api/students/${editingStudentId}`, {
            method: 'PUT',
            body: JSON.stringify(data)
        });
    } else {
        await api('/api/students', {
            method: 'POST',
            body: JSON.stringify(data)
        });
    }
    closeModal();
    loadStudents();
}

async function deleteStudent(id) {
    if (!confirm('确定删除该学员及其所有记录吗？')) return;
    await api(`/api/students/${id}`, { method: 'DELETE' });
    loadStudents();
    loadAttendances();
    loadPromotions();
    loadCompetitions();
    loadStats();
}

function showAttendanceModal() {
    if (students.length === 0) {
        alert('请先添加学员');
        return;
    }
    const html = `
        <h3>添加训练签到</h3>
        <form onsubmit="submitAttendance(event)">
            <div class="form-group">
                <label>学员</label>
                <select id="student_id">
                    ${studentOptions(students[0].id)}
                </select>
            </div>
            <div class="form-group">
                <label>日期</label>
                <input type="date" id="date" value="${todayStr()}" required>
            </div>
            <div class="form-group">
                <label>训练类型</label>
                <select id="type">
                    ${TRAINING_TYPES.map(t => `<option value="${t}">${t}</option>`).join('')}
                </select>
            </div>
            <button type="submit" class="btn btn-primary">添加</button>
            <button type="button" class="btn" onclick="closeModal()">取消</button>
        </form>
    `;
    showModal(html);
}

async function submitAttendance(e) {
    e.preventDefault();
    const data = {
        student_id: parseInt(document.getElementById('student_id').value),
        date: document.getElementById('date').value,
        type: document.getElementById('type').value
    };
    await api('/api/attendances', {
        method: 'POST',
        body: JSON.stringify(data)
    });
    closeModal();
    loadAttendances();
    loadStats();
}

async function deleteAttendance(id) {
    if (!confirm('确定删除该签到记录吗？')) return;
    await api(`/api/attendances/${id}`, { method: 'DELETE' });
    loadAttendances();
    loadStats();
}

function showPromotionModal() {
    if (students.length === 0) {
        alert('请先添加学员');
        return;
    }
    const html = `
        <h3>添加腰带晋级记录</h3>
        <form onsubmit="submitPromotion(event)">
            <div class="form-group">
                <label>学员</label>
                <select id="student_id">
                    ${studentOptions(students[0].id)}
                </select>
            </div>
            <div class="form-group">
                <label>晋升腰带</label>
                <select id="new_belt">
                    ${BELTS.map(b => `<option value="${b}">${b}</option>`).join('')}
                </select>
            </div>
            <div class="form-group">
                <label>考试日期</label>
                <input type="date" id="exam_date" value="${todayStr()}" required>
            </div>
            <div class="form-group">
                <label>审核教练</label>
                <input type="text" id="coach" required>
            </div>
            <button type="submit" class="btn btn-primary">添加</button>
            <button type="button" class="btn" onclick="closeModal()">取消</button>
        </form>
    `;
    showModal(html);
}

async function submitPromotion(e) {
    e.preventDefault();
    const data = {
        student_id: parseInt(document.getElementById('student_id').value),
        new_belt: document.getElementById('new_belt').value,
        exam_date: document.getElementById('exam_date').value,
        coach: document.getElementById('coach').value
    };
    await api('/api/promotions', {
        method: 'POST',
        body: JSON.stringify(data)
    });
    closeModal();
    loadPromotions();
    loadStudents();
}

async function deletePromotion(id) {
    if (!confirm('确定删除该晋级记录吗？学员腰带将回退至上一等级。')) return;
    await api(`/api/promotions/${id}`, { method: 'DELETE' });
    loadPromotions();
    loadStudents();
}

function showCompetitionModal() {
    if (students.length === 0) {
        alert('请先添加学员');
        return;
    }
    const html = `
        <h3>添加比赛获奖记录</h3>
        <form onsubmit="submitCompetition(event)">
            <div class="form-group">
                <label>学员</label>
                <select id="student_id">
                    ${studentOptions(students[0].id)}
                </select>
            </div>
            <div class="form-group">
                <label>赛事名</label>
                <input type="text" id="event_name" required>
            </div>
            <div class="form-group">
                <label>日期</label>
                <input type="date" id="date" value="${todayStr()}" required>
            </div>
            <div class="form-group">
                <label>项目</label>
                <input type="text" id="category" required>
            </div>
            <div class="form-group">
                <label>获奖等级</label>
                <select id="award_level">
                    ${AWARD_LEVELS.map(l => `<option value="${l}">${l}</option>`).join('')}
                </select>
            </div>
            <button type="submit" class="btn btn-primary">添加</button>
            <button type="button" class="btn" onclick="closeModal()">取消</button>
        </form>
    `;
    showModal(html);
}

async function submitCompetition(e) {
    e.preventDefault();
    const data = {
        student_id: parseInt(document.getElementById('student_id').value),
        event_name: document.getElementById('event_name').value,
        date: document.getElementById('date').value,
        category: document.getElementById('category').value,
        award_level: document.getElementById('award_level').value
    };
    await api('/api/competitions', {
        method: 'POST',
        body: JSON.stringify(data)
    });
    closeModal();
    loadCompetitions();
}

async function deleteCompetition(id) {
    if (!confirm('确定删除该比赛记录吗？')) return;
    await api(`/api/competitions/${id}`, { method: 'DELETE' });
    loadCompetitions();
}

document.querySelectorAll('.tab-btn').forEach(btn => {
    btn.addEventListener('click', () => {
        document.querySelectorAll('.tab-btn').forEach(b => b.classList.remove('active'));
        document.querySelectorAll('.tab-content').forEach(c => c.classList.remove('active'));
        btn.classList.add('active');
        document.getElementById(btn.dataset.tab).classList.add('active');

        if (btn.dataset.tab === 'attendance') loadAttendances();
        if (btn.dataset.tab === 'promotion') loadPromotions();
        if (btn.dataset.tab === 'competition') loadCompetitions();
        if (btn.dataset.tab === 'stats') loadStats();
    });
});

window.onclick = (e) => {
    const modal = document.getElementById('modal');
    if (e.target === modal) closeModal();
};

loadStudents();
