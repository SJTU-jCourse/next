package course

type ImportRow struct {
	CourseCode  string
	CourseName  string
	Credit      float32
	Department  string
	Language    string
	Categories  []string
	TargetYears []string
	MainTeacher ImportTeacher
	AllTeachers []ImportTeacher
}

type ImportTeacher struct {
	Code       string
	Name       string
	Title      string
	Department string
}

type ImportResult struct {
	Rows    int `json:"rows"`
	Courses int `json:"courses"`
	Skipped int `json:"skipped_rows"`
}
