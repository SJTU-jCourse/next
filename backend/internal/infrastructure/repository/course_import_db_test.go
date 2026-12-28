package repository_test

import (
	"testing"

	"gorm.io/gorm"

	"jcourse/internal/domain/course"
	"jcourse/internal/infrastructure/repository"
)

func TestImportCourseOfferings(t *testing.T) {
	db := newTestDB(t)
	repo := repository.NewCourseRepository(db)
	teacher := course.ImportTeacher{Code: "T1", Name: "王老师"}
	row := course.ImportRow{CourseCode: "CS1", CourseName: "算法", MainTeacher: teacher, AllTeachers: []course.ImportTeacher{teacher}}
	const latest = "2025-2026-1"
	const older = "2024-2025-1"
	for _, entry := range []struct{ semester, language string }{{latest, "中文"}, {latest, "英文"}, {older, "中文"}} {
		row.Language = entry.language
		if _, err := repo.ImportCourses(t.Context(), entry.semester, []course.ImportRow{row}); err != nil {
			t.Fatal(err)
		}
	}
	stored, err := gorm.G[repository.CourseEntity](db).Where("code = ?", "CS1").First(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stored.Language != "英文" || stored.LastSemester != latest {
		t.Fatalf("latest course changed: %+v", stored)
	}
	offerings, err := gorm.G[repository.OfferedCourseEntity](db).Where("course_id = ?", stored.ID).Order("semester").Find(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(offerings) != 2 || offerings[0].Language != "中文" || offerings[1].Language != "英文" {
		t.Fatalf("offerings: %+v", offerings)
	}

	row.AllTeachers = []course.ImportTeacher{{Code: "T2", Name: "李老师"}}
	row.MainTeacher = course.ImportTeacher{Code: "unknown"}
	if _, err := repo.ImportCourses(t.Context(), latest, []course.ImportRow{row}); err == nil {
		t.Fatal("expected invalid teacher error")
	}
	count, err := gorm.G[repository.TeacherEntity](db).Where("code = ?", "T2").Count(t.Context(), "*")
	if err != nil || count != 0 {
		t.Fatalf("rollback failed, count=%d err=%v", count, err)
	}
}
