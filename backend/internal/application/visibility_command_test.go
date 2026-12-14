//go:build test

package application

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"jcourse/internal/domain/audit"
	"jcourse/internal/domain/auth"
	"jcourse/internal/domain/course"
	"jcourse/internal/domain/task"
	"jcourse/internal/domain/teacher"
)

func TestCourseCommandService_HideCourse(t *testing.T) {
	ctx := context.Background()
	repo := course.NewMockCourseRepository()
	repo.Courses[1] = &course.CourseView{ID: 1, Code: "CS101", Name: "数据结构"}
	svc := NewCourseCommandService(course.NewService(repo), course.NewNotificationService(repo, course.NewMockCourseNotificationRepository()), nil, nil, nil, nil)

	enqueuer := &captureEnqueuer{}
	prev := task.SetEnqueuerForTest(enqueuer)
	defer task.SetEnqueuerForTest(prev)

	if err := svc.HideCourse(ctx, &auth.User{ID: 10, Role: auth.RoleUser}, 1, "原因"); !errors.Is(err, course.ErrUserCannotHide) {
		t.Fatalf("non-admin HideCourse error = %v, want %v", err, course.ErrUserCannotHide)
	}
	if err := svc.HideCourse(ctx, &auth.User{ID: 99, Role: auth.RoleAdmin}, 1, "  "); !errors.Is(err, course.ErrHideReasonRequired) {
		t.Fatalf("empty reason HideCourse error = %v, want %v", err, course.ErrHideReasonRequired)
	}
	if err := svc.HideCourse(ctx, &auth.User{ID: 99, Role: auth.RoleAdmin}, 1, " 应教师要求隐藏该课程 "); err != nil {
		t.Fatalf("HideCourse: %v", err)
	}
	if got := repo.HiddenCourses[1]; got != "应教师要求隐藏该课程" {
		t.Fatalf("HiddenCourses[1] = %q, want reason", got)
	}
	assertAuditTask(t, enqueuer, audit.ActionCourseHide, audit.TargetTypeCourse, "1", "reason", "应教师要求隐藏该课程")

	if err := svc.UnhideCourse(ctx, &auth.User{ID: 99, Role: auth.RoleAdmin}, 1); err != nil {
		t.Fatalf("UnhideCourse: %v", err)
	}
	if _, ok := repo.HiddenCourses[1]; ok {
		t.Fatal("course should be unhidden")
	}
	assertAuditTask(t, enqueuer, audit.ActionCourseUnhide, audit.TargetTypeCourse, "1", "", "")
}

func TestTeacherCommandService_HideTeacher(t *testing.T) {
	ctx := context.Background()
	repo := teacher.NewMockCommandRepository()
	repo.Teachers[2] = &teacher.TeacherView{ID: 2, Code: "T001", Name: "张三"}
	svc := NewTeacherCommandService(repo)

	enqueuer := &captureEnqueuer{}
	prev := task.SetEnqueuerForTest(enqueuer)
	defer task.SetEnqueuerForTest(prev)

	if err := svc.HideTeacher(ctx, &auth.User{ID: 10, Role: auth.RoleUser}, 2, "原因"); !errors.Is(err, teacher.ErrUserCannotHide) {
		t.Fatalf("non-admin HideTeacher error = %v, want %v", err, teacher.ErrUserCannotHide)
	}
	if err := svc.HideTeacher(ctx, &auth.User{ID: 99, Role: auth.RoleAdmin}, 2, "  "); !errors.Is(err, teacher.ErrHideReasonRequired) {
		t.Fatalf("empty reason HideTeacher error = %v, want %v", err, teacher.ErrHideReasonRequired)
	}
	if err := svc.HideTeacher(ctx, &auth.User{ID: 99, Role: auth.RoleAdmin}, 2, " 应教师要求隐藏所有课程 "); err != nil {
		t.Fatalf("HideTeacher: %v", err)
	}
	if got := repo.Teachers[2].HiddenReason; got != "应教师要求隐藏所有课程" {
		t.Fatalf("HiddenReason = %q, want reason", got)
	}
	assertAuditTask(t, enqueuer, audit.ActionTeacherHide, audit.TargetTypeTeacher, "2", "reason", "应教师要求隐藏所有课程")

	if err := svc.UnhideTeacher(ctx, &auth.User{ID: 99, Role: auth.RoleAdmin}, 2); err != nil {
		t.Fatalf("UnhideTeacher: %v", err)
	}
	if repo.Teachers[2].HiddenAt != nil || repo.Teachers[2].HiddenReason != "" {
		t.Fatalf("teacher should be unhidden: %+v", repo.Teachers[2])
	}
	assertAuditTask(t, enqueuer, audit.ActionTeacherUnhide, audit.TargetTypeTeacher, "2", "", "")
}

func assertAuditTask(t *testing.T, e *captureEnqueuer, action, targetType, targetID, detailKey, detailValue string) {
	t.Helper()
	if e.taskType != audit.TaskTypeRecordLog {
		t.Fatalf("task type = %q, want %q", e.taskType, audit.TaskTypeRecordLog)
	}
	var payload audit.RecordLogPayload
	if err := json.Unmarshal(e.payload, &payload); err != nil {
		t.Fatalf("unmarshal audit payload: %v", err)
	}
	if payload.Action != action || payload.TargetType != targetType || payload.TargetID != targetID {
		t.Fatalf("audit payload = %+v", payload)
	}
	if detailKey != "" {
		if payload.Details[detailKey] != detailValue {
			t.Fatalf("audit details = %+v", payload.Details)
		}
	}
	*e = captureEnqueuer{}
}
