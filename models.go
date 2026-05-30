package main

import (
	"database/sql"
	"errors"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var validAgeGroups = map[string]bool{
	"儿童": true,
	"少年": true,
	"成人": true,
	"老年": true,
}

var validTrainingTypes = map[string]bool{
	"基础":   true,
	"对抗":   true,
	"型演练": true,
}

var validAwardLevels = map[string]bool{
	"金":   true,
	"银":   true,
	"铜":   true,
	"优秀": true,
}

var beltOrder = []string{
	"白带", "黄带", "绿带", "蓝带", "红带",
	"黑带一段", "黑带二段", "黑带三段", "黑带四段", "黑带五段",
	"黑带六段", "黑带七段", "黑带八段", "黑带九段",
}

func beltIndex(belt string) (int, bool) {
	for i, b := range beltOrder {
		if b == belt {
			return i, true
		}
	}
	return -1, false
}

type Student struct {
	ID          int64  `json:"id"`
	Nickname    string `json:"nickname"`
	AgeGroup    string `json:"age_group"`
	CurrentBelt string `json:"current_belt"`
}

type Attendance struct {
	ID        int64  `json:"id"`
	StudentID int64  `json:"student_id"`
	Date      string `json:"date"`
	Type      string `json:"type"`
	Nickname  string `json:"nickname,omitempty"`
}

type Promotion struct {
	ID          int64  `json:"id"`
	StudentID   int64  `json:"student_id"`
	NewBelt     string `json:"new_belt"`
	ExamDate    string `json:"exam_date"`
	Coach       string `json:"coach"`
	Nickname    string `json:"nickname,omitempty"`
}

type Competition struct {
	ID          int64  `json:"id"`
	StudentID   int64  `json:"student_id"`
	EventName   string `json:"event_name"`
	Date        string `json:"date"`
	Category    string `json:"category"`
	AwardLevel  string `json:"award_level"`
	Nickname    string `json:"nickname,omitempty"`
}

type AttendanceStats struct {
	StudentID    int64   `json:"student_id"`
	Nickname     string  `json:"nickname"`
	TotalDays    int     `json:"total_days"`
	AttendedDays int     `json:"attended_days"`
	Rate         float64 `json:"rate"`
}

var db *sql.DB

var ErrNoTrainingRecords = errors.New("本月暂无训练记录")

func initDB() error {
	var err error
	db, err = sql.Open("sqlite3", "./taekwondo.db")
	if err != nil {
		return err
	}

	createTableSQL := `
	CREATE TABLE IF NOT EXISTS students (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		nickname TEXT NOT NULL,
		age_group TEXT NOT NULL,
		current_belt TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS attendances (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		student_id INTEGER NOT NULL,
		date TEXT NOT NULL,
		type TEXT NOT NULL,
		FOREIGN KEY (student_id) REFERENCES students(id)
	);

	CREATE TABLE IF NOT EXISTS promotions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		student_id INTEGER NOT NULL,
		new_belt TEXT NOT NULL,
		exam_date TEXT NOT NULL,
		coach TEXT NOT NULL,
		FOREIGN KEY (student_id) REFERENCES students(id)
	);

	CREATE TABLE IF NOT EXISTS competitions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		student_id INTEGER NOT NULL,
		event_name TEXT NOT NULL,
		date TEXT NOT NULL,
		category TEXT NOT NULL,
		award_level TEXT NOT NULL,
		FOREIGN KEY (student_id) REFERENCES students(id)
	);
	`

	_, err = db.Exec(createTableSQL)
	return err
}

func validateStudent(s *Student) error {
	if s.Nickname == "" {
		return errors.New("昵称不能为空")
	}
	if !validAgeGroups[s.AgeGroup] {
		return errors.New("无效的年龄组，必须是：儿童/少年/成人/老年")
	}
	if _, ok := beltIndex(s.CurrentBelt); !ok {
		return errors.New("无效的腰带等级")
	}
	return nil
}

func createStudent(s *Student) error {
	if err := validateStudent(s); err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	result, err := tx.Exec("INSERT INTO students (nickname, age_group, current_belt) VALUES (?, ?, ?)",
		s.Nickname, s.AgeGroup, s.CurrentBelt)
	if err != nil {
		tx.Rollback()
		return err
	}
	s.ID, err = result.LastInsertId()
	if err != nil {
		tx.Rollback()
		return err
	}
	_, err = tx.Exec("INSERT INTO promotions (student_id, new_belt, exam_date, coach) VALUES (?, ?, ?, ?)",
		s.ID, s.CurrentBelt, time.Now().Format("2006-01-02"), "初始")
	if err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

func getStudents() ([]Student, error) {
	rows, err := db.Query("SELECT id, nickname, age_group, current_belt FROM students ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []Student
	for rows.Next() {
		var s Student
		err := rows.Scan(&s.ID, &s.Nickname, &s.AgeGroup, &s.CurrentBelt)
		if err != nil {
			return nil, err
		}
		students = append(students, s)
	}
	return students, nil
}

func getStudent(id int64) (*Student, error) {
	var s Student
	err := db.QueryRow("SELECT id, nickname, age_group, current_belt FROM students WHERE id = ?", id).
		Scan(&s.ID, &s.Nickname, &s.AgeGroup, &s.CurrentBelt)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func updateStudent(s *Student) error {
	if err := validateStudent(s); err != nil {
		return err
	}
	_, err := db.Exec("UPDATE students SET nickname = ?, age_group = ?, current_belt = ? WHERE id = ?",
		s.Nickname, s.AgeGroup, s.CurrentBelt, s.ID)
	return err
}

func deleteStudent(id int64) error {
	_, err := db.Exec("DELETE FROM attendances WHERE student_id = ?", id)
	if err != nil {
		return err
	}
	_, err = db.Exec("DELETE FROM promotions WHERE student_id = ?", id)
	if err != nil {
		return err
	}
	_, err = db.Exec("DELETE FROM competitions WHERE student_id = ?", id)
	if err != nil {
		return err
	}
	_, err = db.Exec("DELETE FROM students WHERE id = ?", id)
	return err
}

func validateAttendance(a *Attendance) error {
	if a.StudentID <= 0 {
		return errors.New("无效的学员ID")
	}
	if a.Date == "" {
		return errors.New("日期不能为空")
	}
	if !validTrainingTypes[a.Type] {
		return errors.New("无效的训练类型，必须是：基础/对抗/型演练")
	}
	return nil
}

func createAttendance(a *Attendance) error {
	if err := validateAttendance(a); err != nil {
		return err
	}
	result, err := db.Exec("INSERT INTO attendances (student_id, date, type) VALUES (?, ?, ?)",
		a.StudentID, a.Date, a.Type)
	if err != nil {
		return err
	}
	a.ID, err = result.LastInsertId()
	return err
}

func getAttendances() ([]Attendance, error) {
	rows, err := db.Query(`
		SELECT a.id, a.student_id, a.date, a.type, s.nickname 
		FROM attendances a 
		LEFT JOIN students s ON a.student_id = s.id 
		ORDER BY a.date DESC, a.id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var attendances []Attendance
	for rows.Next() {
		var a Attendance
		err := rows.Scan(&a.ID, &a.StudentID, &a.Date, &a.Type, &a.Nickname)
		if err != nil {
			return nil, err
		}
		attendances = append(attendances, a)
	}
	return attendances, nil
}

func deleteAttendance(id int64) error {
	_, err := db.Exec("DELETE FROM attendances WHERE id = ?", id)
	return err
}

func validatePromotion(p *Promotion) error {
	if p.StudentID <= 0 {
		return errors.New("无效的学员ID")
	}
	if p.ExamDate == "" {
		return errors.New("考试日期不能为空")
	}
	if p.Coach == "" {
		return errors.New("审核教练不能为空")
	}
	newBeltIdx, ok := beltIndex(p.NewBelt)
	if !ok {
		return errors.New("无效的腰带等级")
	}
	student, err := getStudent(p.StudentID)
	if err != nil {
		return errors.New("学员不存在")
	}
	currentBeltIdx, _ := beltIndex(student.CurrentBelt)
	if newBeltIdx <= currentBeltIdx {
		return errors.New("新腰带等级必须高于当前腰带等级")
	}
	return nil
}

func createPromotion(p *Promotion) error {
	if err := validatePromotion(p); err != nil {
		return err
	}
	result, err := db.Exec("INSERT INTO promotions (student_id, new_belt, exam_date, coach) VALUES (?, ?, ?, ?)",
		p.StudentID, p.NewBelt, p.ExamDate, p.Coach)
	if err != nil {
		return err
	}
	p.ID, err = result.LastInsertId()
	if err != nil {
		return err
	}
	_, err = db.Exec("UPDATE students SET current_belt = ? WHERE id = ?", p.NewBelt, p.StudentID)
	return err
}

func getPromotions() ([]Promotion, error) {
	rows, err := db.Query(`
		SELECT p.id, p.student_id, p.new_belt, p.exam_date, p.coach, s.nickname 
		FROM promotions p 
		LEFT JOIN students s ON p.student_id = s.id 
		ORDER BY p.exam_date DESC, p.id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var promotions []Promotion
	for rows.Next() {
		var p Promotion
		err := rows.Scan(&p.ID, &p.StudentID, &p.NewBelt, &p.ExamDate, &p.Coach, &p.Nickname)
		if err != nil {
			return nil, err
		}
		promotions = append(promotions, p)
	}
	return promotions, nil
}

func getPreviousBelt(studentID int64, currentPromotionID int64) (string, error) {
	var belt string
	err := db.QueryRow(`
		SELECT new_belt FROM promotions 
		WHERE student_id = ? AND id < ? 
		ORDER BY id DESC LIMIT 1
	`, studentID, currentPromotionID).Scan(&belt)
	if err == sql.ErrNoRows {
		return "白带", nil
	}
	return belt, err
}

func deletePromotion(id int64) error {
	var studentID int64
	var coach string
	err := db.QueryRow("SELECT student_id, coach FROM promotions WHERE id = ?", id).Scan(&studentID, &coach)
	if err != nil {
		return err
	}
	if coach == "初始" {
		return errors.New("不能删除初始晋级记录")
	}
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM promotions WHERE student_id = ?", studentID).Scan(&count)
	if err != nil {
		return err
	}
	if count <= 1 {
		return errors.New("至少需要保留一条晋级记录")
	}
	prevBelt, err := getPreviousBelt(studentID, id)
	if err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	_, err = tx.Exec("DELETE FROM promotions WHERE id = ?", id)
	if err != nil {
		tx.Rollback()
		return err
	}
	_, err = tx.Exec("UPDATE students SET current_belt = ? WHERE id = ?", prevBelt, studentID)
	if err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

func validateCompetition(c *Competition) error {
	if c.StudentID <= 0 {
		return errors.New("无效的学员ID")
	}
	if c.EventName == "" {
		return errors.New("赛事名不能为空")
	}
	if c.Date == "" {
		return errors.New("日期不能为空")
	}
	if c.Category == "" {
		return errors.New("项目不能为空")
	}
	if !validAwardLevels[c.AwardLevel] {
		return errors.New("无效的获奖等级，必须是：金/银/铜/优秀")
	}
	return nil
}

func createCompetition(c *Competition) error {
	if err := validateCompetition(c); err != nil {
		return err
	}
	result, err := db.Exec("INSERT INTO competitions (student_id, event_name, date, category, award_level) VALUES (?, ?, ?, ?, ?)",
		c.StudentID, c.EventName, c.Date, c.Category, c.AwardLevel)
	if err != nil {
		return err
	}
	c.ID, err = result.LastInsertId()
	return err
}

func getCompetitions() ([]Competition, error) {
	rows, err := db.Query(`
		SELECT c.id, c.student_id, c.event_name, c.date, c.category, c.award_level, s.nickname 
		FROM competitions c 
		LEFT JOIN students s ON c.student_id = s.id 
		ORDER BY c.date DESC, c.id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var competitions []Competition
	for rows.Next() {
		var c Competition
		err := rows.Scan(&c.ID, &c.StudentID, &c.EventName, &c.Date, &c.Category, &c.AwardLevel, &c.Nickname)
		if err != nil {
			return nil, err
		}
		competitions = append(competitions, c)
	}
	return competitions, nil
}

func deleteCompetition(id int64) error {
	_, err := db.Exec("DELETE FROM competitions WHERE id = ?", id)
	return err
}

func hasMonthlyTrainingRecords() (bool, error) {
	now := time.Now()
	year, month, _ := now.Date()
	firstDay := time.Date(year, month, 1, 0, 0, 0, 0, time.Local)
	lastDay := firstDay.AddDate(0, 1, -1)

	var count int
	err := db.QueryRow(`
		SELECT COUNT(*) FROM attendances 
		WHERE date >= ? AND date <= ?
	`, firstDay.Format("2006-01-02"), lastDay.Format("2006-01-02")).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func getMonthlyAttendanceStats() ([]AttendanceStats, error) {
	hasRecords, err := hasMonthlyTrainingRecords()
	if err != nil {
		return nil, err
	}
	if !hasRecords {
		return nil, ErrNoTrainingRecords
	}

	now := time.Now()
	year, month, _ := now.Date()
	firstDay := time.Date(year, month, 1, 0, 0, 0, 0, time.Local)
	lastDay := firstDay.AddDate(0, 1, -1)
	totalDays := lastDay.Day()

	rows, err := db.Query(`
		SELECT s.id, s.nickname, COUNT(DISTINCT a.date) as attended
		FROM students s
		LEFT JOIN attendances a ON s.id = a.student_id 
			AND a.date >= ? AND a.date <= ?
		GROUP BY s.id, s.nickname
		ORDER BY s.id
	`, firstDay.Format("2006-01-02"), lastDay.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []AttendanceStats
	for rows.Next() {
		var s AttendanceStats
		var attended int
		err := rows.Scan(&s.StudentID, &s.Nickname, &attended)
		if err != nil {
			return nil, err
		}
		s.TotalDays = totalDays
		s.AttendedDays = attended
		if totalDays > 0 {
			s.Rate = float64(attended) / float64(totalDays) * 100
		} else {
			s.Rate = 0
		}
		stats = append(stats, s)
	}
	return stats, nil
}
