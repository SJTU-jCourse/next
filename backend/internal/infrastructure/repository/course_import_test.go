package repository

import (
	"slices"
	"strings"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"jcourse/internal/domain/course"
)

func TestAggregateCourses(t *testing.T) {
	a := course.ImportTeacher{Code: "A"}
	b := course.ImportTeacher{Code: "B"}
	rows := []course.ImportRow{
		{CourseCode: "CS1", MainTeacher: a, AllTeachers: []course.ImportTeacher{a}, TargetYears: []string{"2024"}},
		{CourseCode: "CS1", MainTeacher: a, AllTeachers: []course.ImportTeacher{a, b}, TargetYears: []string{"2024", "2025"}, Language: "中文"},
		{CourseCode: "CS1", MainTeacher: b},
		{CourseCode: "CS2"},
	}
	courses, skipped := aggregateCourses("2025-2026-1", rows, map[string]int{"A": 1, "B": 2})
	if skipped != 1 || len(courses) != 2 || courses[0].Language != "中文" || !slices.Equal(courses[0].TeacherIDs, []int64{1, 2}) || !slices.Equal(courses[0].TargetYears, []string{"2024", "2025"}) {
		t.Fatalf("skipped=%d courses=%+v", skipped, courses)
	}
}

func TestTeacherImportSQL(t *testing.T) {
	db, err := gorm.Open(postgres.Open("host=localhost dbname=jcourse_test"), &gorm.Config{
		DryRun: true, DisableAutomaticPing: true, SkipDefaultTransaction: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	var query string
	err = db.Callback().Create().After("gorm:create").Register("test:capture_insert", func(tx *gorm.DB) {
		query = tx.Statement.SQL.String()
	})
	if err != nil {
		t.Fatal(err)
	}
	repo := CourseRepository{searchConfig: "simple"}
	rows := []course.ImportRow{{AllTeachers: []course.ImportTeacher{{Code: "T1", Name: "张老师"}, {Code: "T2", Name: "李老师"}}}}
	if _, err = repo.importTeachers(t.Context(), db, "2025-2026-1", rows); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(query, `INSERT INTO "teachers"`) || strings.Count(query, "to_tsvector(") != 4 || !strings.Contains(query, "teachers.last_semester <= excluded.last_semester") {
		t.Fatalf("unexpected teacher insert: %s", query)
	}
}
