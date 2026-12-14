package repository_test

import (
	"context"
	"testing"

	"jcourse/internal/domain/course"
	"jcourse/internal/domain/review"
	"jcourse/internal/domain/teacher"
	"jcourse/internal/infrastructure/repository"
)

func TestCourseRepository_ExcludeHidden(t *testing.T) {
	db := newTestDB(t)
	courseRepo := repository.NewCourseRepository(db)
	teacherRepo := repository.NewTeacherRepository(db)
	ctx := context.Background()

	cleanTables(t, db, "reviews", "offered_courses", "courses", "teachers")

	t1 := seedTeacherRaw(t, db, "T101", "张三", "计算机学院", "教授")
	t2 := seedTeacherRaw(t, db, "T102", "李四", "数学学院", "副教授")
	t3 := seedTeacherRaw(t, db, "T103", "王五", "物理学院", "讲师")

	c1 := seedCourseRaw(t, db, "CS101", "数据结构", 3, "计算机学院", t1.ID, "zh", []string{"核心课"}, []string{"2021"})
	c2 := seedCourseRaw(t, db, "CS102", "算法设计", 3, "计算机学院", t1.ID, "zh", []string{"核心课"}, []string{"2021"})
	c3 := seedCourseRaw(t, db, "MA101", "高等数学", 3, "数学学院", t2.ID, "zh", []string{"核心课"}, []string{"2021"})
	c4 := seedCourseRaw(t, db, "PH101", "大学物理", 3, "物理学院", t3.ID, "zh", []string{"核心课"}, []string{"2021"})

	if err := courseRepo.HideCourse(ctx, c2.ID, "应教师要求隐藏该课程"); err != nil {
		t.Fatalf("HideCourse: %v", err)
	}
	if err := teacherRepo.Hide(ctx, t3.ID, "应教师要求隐藏所有课程"); err != nil {
		t.Fatalf("Hide teacher: %v", err)
	}

	visible, total, err := courseRepo.FindBy(ctx, course.CourseFilter{ExcludeHidden: true})
	if err != nil {
		t.Fatalf("FindBy public: %v", err)
	}
	if total != 2 || len(visible) != 2 {
		t.Fatalf("public total=%d len=%d, want 2", total, len(visible))
	}
	visibleIDs := map[int]bool{}
	for _, c := range visible {
		visibleIDs[c.ID] = true
	}
	if !visibleIDs[c1.ID] || !visibleIDs[c3.ID] {
		t.Fatalf("public course IDs = %v, want %d and %d", visibleIDs, c1.ID, c3.ID)
	}

	_, allTotal, err := courseRepo.FindBy(ctx, course.CourseFilter{})
	if err != nil {
		t.Fatalf("FindBy all: %v", err)
	}
	if allTotal != 4 {
		t.Fatalf("all total=%d, want 4", allTotal)
	}

	detail, err := courseRepo.GetDetail(ctx, c2.ID)
	if err != nil {
		t.Fatalf("GetDetail hidden course: %v", err)
	}
	if detail == nil || detail.HiddenAt == nil || detail.HiddenReason != "应教师要求隐藏该课程" {
		t.Fatalf("hidden course detail = %+v", detail)
	}
	teacherHiddenDetail, err := courseRepo.GetDetail(ctx, c4.ID)
	if err != nil {
		t.Fatalf("GetDetail teacher-hidden course: %v", err)
	}
	if teacherHiddenDetail == nil || teacherHiddenDetail.MainTeacher == nil ||
		teacherHiddenDetail.MainTeacher.HiddenAt == nil ||
		teacherHiddenDetail.MainTeacher.HiddenReason != "应教师要求隐藏所有课程" {
		t.Fatalf("teacher-hidden course detail = %+v", teacherHiddenDetail)
	}

	filters, err := courseRepo.GetFilters(ctx)
	if err != nil {
		t.Fatalf("GetFilters: %v", err)
	}
	count := 0
	for _, item := range filters.Departments {
		count += item.Count
	}
	if count != 2 {
		t.Fatalf("filter department count = %d, want 2", count)
	}

	if err := courseRepo.UnhideCourse(ctx, c2.ID); err != nil {
		t.Fatalf("UnhideCourse: %v", err)
	}
	_, totalAfterCourseUnhide, err := courseRepo.FindBy(ctx, course.CourseFilter{ExcludeHidden: true})
	if err != nil {
		t.Fatalf("FindBy after course unhide: %v", err)
	}
	if totalAfterCourseUnhide != 3 {
		t.Fatalf("after course unhide total=%d, want 3", totalAfterCourseUnhide)
	}

	if err := teacherRepo.Unhide(ctx, t3.ID); err != nil {
		t.Fatalf("Unhide teacher: %v", err)
	}
	_, totalAfterTeacherUnhide, err := courseRepo.FindBy(ctx, course.CourseFilter{ExcludeHidden: true})
	if err != nil {
		t.Fatalf("FindBy after teacher unhide: %v", err)
	}
	if totalAfterTeacherUnhide != 4 {
		t.Fatalf("after teacher unhide total=%d, want 4", totalAfterTeacherUnhide)
	}
}

func TestTeacherRepository_ExcludeHidden(t *testing.T) {
	db := newTestDB(t)
	repo := repository.NewTeacherRepository(db)
	ctx := context.Background()

	cleanTables(t, db, "teachers")

	t1 := seedTeacherRaw(t, db, "T201", "张三", "计算机学院", "教授")
	t2 := seedTeacherRaw(t, db, "T202", "李四", "数学学院", "副教授")

	if err := repo.Hide(ctx, t2.ID, "应教师要求隐藏所有课程"); err != nil {
		t.Fatalf("Hide: %v", err)
	}

	visible, total, err := repo.FindBy(ctx, teacher.TeacherFilter{})
	if err != nil {
		t.Fatalf("FindBy public: %v", err)
	}
	if total != 1 || len(visible) != 1 || visible[0].ID != t1.ID {
		t.Fatalf("public teachers = %+v, total=%d", visible, total)
	}

	all, total, err := repo.FindBy(ctx, teacher.TeacherFilter{IncludeHidden: true})
	if err != nil {
		t.Fatalf("FindBy include hidden: %v", err)
	}
	if total != 2 || len(all) != 2 {
		t.Fatalf("all teachers count=%d total=%d, want 2", len(all), total)
	}

	hidden, err := repo.GetByID(ctx, t2.ID)
	if err != nil {
		t.Fatalf("GetByID hidden: %v", err)
	}
	if hidden == nil || hidden.HiddenAt == nil || hidden.HiddenReason != "应教师要求隐藏所有课程" {
		t.Fatalf("hidden teacher = %+v", hidden)
	}

	filters, err := repo.GetFilters(ctx)
	if err != nil {
		t.Fatalf("GetFilters: %v", err)
	}
	if len(filters.Departments) != 1 || filters.Departments[0].Name != "计算机学院" || filters.Departments[0].Count != 1 {
		t.Fatalf("departments = %+v", filters.Departments)
	}

	if err := repo.Unhide(ctx, t2.ID); err != nil {
		t.Fatalf("Unhide: %v", err)
	}
	_, total, err = repo.FindBy(ctx, teacher.TeacherFilter{})
	if err != nil {
		t.Fatalf("FindBy after unhide: %v", err)
	}
	if total != 2 {
		t.Fatalf("total after unhide=%d, want 2", total)
	}
}

func TestReviewRepository_ExcludeHidden(t *testing.T) {
	db := newTestDB(t)
	reviewRepo := repository.NewReviewRepository(db)
	courseRepo := repository.NewCourseRepository(db)
	teacherRepo := repository.NewTeacherRepository(db)
	ctx := context.Background()

	cleanTables(t, db, "reviews", "review_revisions", "courses", "teachers", "users")

	t1 := seedTeacherRaw(t, db, "T301", "张三", "计算机学院", "教授")
	t2 := seedTeacherRaw(t, db, "T302", "李四", "数学学院", "副教授")
	c1 := seedCourseRaw(t, db, "CS101", "数据结构", 3, "计算机学院", t1.ID, "zh", []string{"核心课"}, []string{"2021"})
	c2 := seedCourseRaw(t, db, "MA101", "高等数学", 3, "数学学院", t2.ID, "zh", []string{"核心课"}, []string{"2021"})
	u1 := seedUser(t, db)
	u2 := seedUserRaw(t, db, "reviewuser2", "reviewuser2@example.com")

	seedReview(t, db, c1.ID, u1.ID)
	seedReview(t, db, c2.ID, u2.ID)
	if err := courseRepo.HideCourse(ctx, c2.ID, "应教师要求隐藏该课程"); err != nil {
		t.Fatalf("HideCourse: %v", err)
	}

	public, total, err := reviewRepo.FindBy(ctx, review.ReviewFilter{ExcludeHidden: true, WithCourse: true})
	if err != nil {
		t.Fatalf("FindBy public: %v", err)
	}
	if total != 1 || len(public) != 1 || public[0].CourseID != c1.ID {
		t.Fatalf("public reviews = %+v, total=%d", public, total)
	}

	all, total, err := reviewRepo.FindBy(ctx, review.ReviewFilter{WithCourse: true})
	if err != nil {
		t.Fatalf("FindBy all: %v", err)
	}
	if total != 2 || len(all) != 2 {
		t.Fatalf("all reviews len=%d total=%d, want 2", len(all), total)
	}

	if err := courseRepo.UnhideCourse(ctx, c2.ID); err != nil {
		t.Fatalf("UnhideCourse: %v", err)
	}
	if err := teacherRepo.Hide(ctx, t2.ID, "应教师要求隐藏所有课程"); err != nil {
		t.Fatalf("Hide teacher: %v", err)
	}
	public, total, err = reviewRepo.FindBy(ctx, review.ReviewFilter{ExcludeHidden: true, WithCourse: true})
	if err != nil {
		t.Fatalf("FindBy public after teacher hide: %v", err)
	}
	if total != 1 || public[0].CourseID != c1.ID {
		t.Fatalf("public reviews after teacher hide = %+v, total=%d", public, total)
	}
}
