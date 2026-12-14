package application_test

import (
	"context"
	"testing"
	"time"

	"jcourse/internal/application"
	"jcourse/internal/domain/auth"
	"jcourse/internal/domain/course"
	"jcourse/internal/domain/teacher"
)

func TestCourseQueryService_PublicListsExcludeHidden(t *testing.T) {
	ctx := context.Background()
	repo := course.NewMockCourseRepository()
	var filters []course.CourseFilter
	repo.OnFindBy = func(_ context.Context, filter course.CourseFilter) ([]course.CourseView, int64, error) {
		filters = append(filters, filter)
		return nil, 0, nil
	}
	now := time.Now()
	repo.OnGetDetail = func(context.Context, int) (*course.CourseDetailView, error) {
		return &course.CourseDetailView{
			ID:            1,
			Code:          "CS101",
			Name:          "数据结构",
			MainTeacherID: 1,
			MainTeacher: &teacher.TeacherView{
				ID:           1,
				Name:         "张三",
				HiddenAt:     &now,
				HiddenReason: "教师隐藏原因",
			},
			HiddenAt:     &now,
			HiddenReason: "课程隐藏原因",
		}, nil
	}
	hotRepo := &course.MockHotCourseRepository{
		Ranks: []course.HotCourseRank{{CourseID: 1, Score: 10}},
	}
	svc := application.NewCourseQueryService(
		repo,
		nil,
		newFakeReviewQuery(),
		newFakeNotificationRepo(),
		nil,
		hotRepo,
	)

	if _, err := svc.ListCourses(ctx, application.CourseListFilter{}); err != nil {
		t.Fatalf("ListCourses: %v", err)
	}
	if len(filters) != 1 || !filters[0].ExcludeHidden {
		t.Fatalf("ListCourses filters = %+v, want ExcludeHidden", filters)
	}

	filters = nil
	if _, err := svc.ListHotCourses(ctx, "week", 5); err != nil {
		t.Fatalf("ListHotCourses: %v", err)
	}
	if len(filters) != 1 || !filters[0].ExcludeHidden {
		t.Fatalf("ListHotCourses filters = %+v, want ExcludeHidden", filters)
	}

	filters = nil
	publicDTO, err := svc.GetCourseDetail(ctx, nil, 1)
	if err != nil {
		t.Fatalf("GetCourseDetail public: %v", err)
	}
	if len(filters) != 2 || !filters[0].ExcludeHidden || !filters[1].ExcludeHidden {
		t.Fatalf("related course filters = %+v, want ExcludeHidden", filters)
	}
	if publicDTO.HiddenAt != nil || publicDTO.HiddenReason != "" || publicDTO.TeacherHiddenAt != nil {
		t.Fatalf("public detail leaked hidden metadata: %+v", publicDTO)
	}

	filters = nil
	adminDTO, err := svc.GetCourseDetail(ctx, &auth.User{ID: 99, Role: auth.RoleAdmin}, 1)
	if err != nil {
		t.Fatalf("GetCourseDetail admin: %v", err)
	}
	if adminDTO.HiddenAt == nil || adminDTO.HiddenReason != "课程隐藏原因" ||
		adminDTO.TeacherHiddenAt == nil || adminDTO.TeacherHiddenReason != "教师隐藏原因" {
		t.Fatalf("admin detail hidden metadata = %+v", adminDTO)
	}
}
