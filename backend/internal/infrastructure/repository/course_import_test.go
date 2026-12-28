package repository

import (
	"slices"
	"testing"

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
