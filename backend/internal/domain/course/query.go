package course

import (
	"time"

	"jcourse/internal/domain/teacher"
)

type RatingInfo struct {
	Count        int
	Avg          float64
	Score        float64
	Distribution [5]int
}

type CourseFilter struct {
	CourseIDs       []int
	TeacherID       int
	ExcludeID       int
	Q               string
	Code            string
	Name            string
	MainTeacherName string
	Department      string
	Categories      []string
	Language        string
	TargetYears     []string
	Credit          *float32
	HasReview       *bool
	OrderBy         string // "rating_score" | "rating_count"
	Ascend          bool
	Page            int
	PageSize        int
	ExcludeHidden   bool
}

// Read model: course list/search result
type CourseView struct {
	ID              int
	Code            string
	Name            string
	Credit          float32
	Department      string
	MainTeacherID   int
	MainTeacher     *teacher.TeacherView
	Categories      []string
	Language        string
	TargetYears     []string
	LastSemester    string
	ModeratorRemark string
	CreatedAt       time.Time
	Rating          RatingInfo
}

// Read model: course detail with offered courses and rating distribution
type CourseDetailView struct {
	ID                int
	Code              string
	Name              string
	Credit            float32
	Department        string
	MainTeacherID     int
	MainTeacher       *teacher.TeacherView
	LastSemester      string
	ModeratorRemark   string
	HiddenAt          *time.Time
	HiddenReason      string
	TeacherIDs        []int
	Categories        []string
	Language          string
	TargetYears       []string
	Rating            RatingInfo
	OfferedCourses    []OfferedCourseView
	NotificationLevel NotificationLevel
}

type FilterItem = teacher.FilterItem

type CourseFilters struct {
	Credits     []FilterItem `json:"credits"`
	Departments []FilterItem `json:"departments"`
	Categories  []FilterItem `json:"categories"`
	TargetYears []FilterItem `json:"target_years"`
	Languages   []FilterItem `json:"languages"`
	Semesters   []FilterItem `json:"semesters"`
}
