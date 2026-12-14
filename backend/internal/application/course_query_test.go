package application_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"jcourse/internal/application"
	"jcourse/internal/domain/auth"
	"jcourse/internal/domain/course"
	"jcourse/internal/domain/review"
	"jcourse/internal/domain/teacher"
)

type fakeEnrollmentQuery struct {
	rows []course.CourseEnrollmentView
}

type fakeTeacherQuery struct {
	views map[int]teacher.TeacherView
}

func newFakeTeacherQuery() *fakeTeacherQuery {
	return &fakeTeacherQuery{views: make(map[int]teacher.TeacherView)}
}

func (q *fakeEnrollmentQuery) FindUserEnrollments(ctx context.Context, userID int) ([]course.CourseEnrollmentView, error) {
	return q.rows, nil
}

func (q *fakeEnrollmentQuery) FindUserCourseEnrollments(ctx context.Context, userID, courseID int) ([]course.CourseEnrollmentView, error) {
	var results []course.CourseEnrollmentView
	for _, row := range q.rows {
		if row.UserID == userID && row.Course.ID == courseID {
			results = append(results, row)
		}
	}
	return results, nil
}

func (q *fakeTeacherQuery) FindBy(ctx context.Context, filter teacher.TeacherFilter) ([]teacher.TeacherView, int64, error) {
	var results []teacher.TeacherView
	for id, v := range q.views {
		if len(filter.TeacherIDs) > 0 && !slices.Contains(filter.TeacherIDs, id) {
			continue
		}
		results = append(results, v)
	}
	return results, int64(len(results)), nil
}

func (q *fakeTeacherQuery) GetByID(ctx context.Context, teacherID int) (*teacher.TeacherView, error) {
	v, ok := q.views[teacherID]
	if !ok {
		return nil, nil
	}
	return &v, nil
}

func (q *fakeTeacherQuery) GetFilters(ctx context.Context) (*teacher.TeacherFilters, error) {
	return &teacher.TeacherFilters{}, nil
}

func TestCourseQueryService_GetCourseDetail_WithUser(t *testing.T) {
	repo := course.NewMockCourseRepository()
	repo.OnGetDetail = func(context.Context, int) (*course.CourseDetailView, error) {
		return &course.CourseDetailView{
			ID:          1,
			Code:        "CS101",
			Name:        "数据结构",
			MainTeacher: &teacher.TeacherView{ID: 1, Name: "张三"},
		}, nil
	}
	notifRepo := newFakeNotificationRepo()
	mustSetNotificationLevel(t, notifRepo, context.Background(), 1, course.NotificationLevelFollow)
	svc := application.NewCourseQueryService(repo, nil, newFakeReviewQuery(), notifRepo, nil, nil)
	ctx := context.Background()

	user := &auth.User{ID: 100}
	dto, err := svc.GetCourseDetail(ctx, user, 1)
	if err != nil {
		t.Fatalf("GetCourseDetail: %v", err)
	}
	if dto.NotificationLevel != int(course.NotificationLevelFollow) {
		t.Errorf("NotificationLevel: got %d, want %d", dto.NotificationLevel, course.NotificationLevelFollow)
	}
}

func TestCourseQueryService_GetCourseDetail_WithMyReview(t *testing.T) {
	repo := course.NewMockCourseRepository()
	repo.OnGetDetail = func(context.Context, int) (*course.CourseDetailView, error) {
		return &course.CourseDetailView{
			ID:          1,
			Code:        "CS101",
			Name:        "数据结构",
			MainTeacher: &teacher.TeacherView{ID: 1, Name: "张三"},
		}, nil
	}
	reviewQuery := newFakeReviewQuery()
	reviewQuery.reviews = []review.ReviewView{
		{ID: 10, CourseID: 1, UserID: 100, Rating: 5, Content: "很好"},
		{ID: 11, CourseID: 1, UserID: 101, Rating: 3, Content: "一般"},
		{ID: 12, CourseID: 2, UserID: 100, Rating: 4, Content: "还行"},
	}
	svc := application.NewCourseQueryService(repo, nil, reviewQuery, newFakeNotificationRepo(), nil, nil)

	dto, err := svc.GetCourseDetail(context.Background(), &auth.User{ID: 100}, 1)
	if err != nil {
		t.Fatalf("GetCourseDetail: %v", err)
	}
	if dto.MyReview == nil {
		t.Fatal("MyReview should be set")
	}
	if dto.MyReview.ID != 10 {
		t.Errorf("MyReview.ID: got %d, want 10", dto.MyReview.ID)
	}
	if dto.MyReview.UserID != 100 {
		t.Errorf("MyReview.UserID: got %d, want 100", dto.MyReview.UserID)
	}
}

func TestCourseQueryService_GetCourseDetail_WithMyEnrollments(t *testing.T) {
	repo := course.NewMockCourseRepository()
	repo.OnGetDetail = func(context.Context, int) (*course.CourseDetailView, error) {
		return &course.CourseDetailView{
			ID:          1,
			Code:        "CS101",
			Name:        "数据结构",
			MainTeacher: &teacher.TeacherView{ID: 1, Name: "张三"},
		}, nil
	}
	enrollmentQuery := &fakeEnrollmentQuery{rows: []course.CourseEnrollmentView{
		{
			ID:       10,
			UserID:   100,
			Course:   course.CourseView{ID: 1, Code: "CS101", Name: "数据结构"},
			Semester: "2024-2025-1",
		},
		{
			ID:       11,
			UserID:   100,
			Course:   course.CourseView{ID: 1, Code: "CS101", Name: "数据结构"},
			Semester: "2024-2025-2",
		},
		{
			ID:       12,
			UserID:   100,
			Course:   course.CourseView{ID: 2, Code: "CS102", Name: "算法"},
			Semester: "2024-2025-1",
		},
	}}
	svc := application.NewCourseQueryService(repo, nil, newFakeReviewQuery(), newFakeNotificationRepo(), enrollmentQuery, nil)

	dto, err := svc.GetCourseDetail(context.Background(), &auth.User{ID: 100}, 1)
	if err != nil {
		t.Fatalf("GetCourseDetail: %v", err)
	}
	if len(dto.MyEnrollments) != 2 {
		t.Fatalf("MyEnrollments count: got %d, want 2", len(dto.MyEnrollments))
	}
	if dto.MyEnrollments[0].Semester != "2024-2025-1" || dto.MyEnrollments[1].Semester != "2024-2025-2" {
		t.Fatalf("MyEnrollments semesters: got %+v", dto.MyEnrollments)
	}
}

func TestCourseQueryService_GetCourseDetail_WithoutUser(t *testing.T) {
	repo := course.NewMockCourseRepository()
	repo.OnGetDetail = func(context.Context, int) (*course.CourseDetailView, error) {
		return &course.CourseDetailView{
			ID:          1,
			Code:        "CS101",
			Name:        "数据结构",
			MainTeacher: &teacher.TeacherView{ID: 1, Name: "张三"},
		}, nil
	}
	notifRepo := newFakeNotificationRepo()
	svc := application.NewCourseQueryService(repo, nil, newFakeReviewQuery(), notifRepo, nil, nil)
	ctx := context.Background()

	dto, err := svc.GetCourseDetail(ctx, nil, 1)
	if err != nil {
		t.Fatalf("GetCourseDetail: %v", err)
	}
	if dto.NotificationLevel != int(course.NotificationLevelNormal) {
		t.Errorf("NotificationLevel: got %d, want %d", dto.NotificationLevel, course.NotificationLevelNormal)
	}
}

func TestCourseQueryService_GetCourseDetail_WithTeacherGroup(t *testing.T) {
	repo := course.NewMockCourseRepository()
	repo.OnGetDetail = func(context.Context, int) (*course.CourseDetailView, error) {
		return &course.CourseDetailView{
			ID:           1,
			Code:         "CS101",
			Name:         "数据结构",
			LastSemester: "2025-2026-1",
			TeacherIDs:   []int{2, 1},
			MainTeacher:  &teacher.TeacherView{ID: 1, Name: "张三"},
		}, nil
	}
	teacherQuery := newFakeTeacherQuery()
	teacherQuery.views[1] = teacher.TeacherView{ID: 1, Name: "张三"}
	teacherQuery.views[2] = teacher.TeacherView{ID: 2, Name: "李四"}
	svc := application.NewCourseQueryService(repo, teacherQuery, newFakeReviewQuery(), newFakeNotificationRepo(), nil, nil)

	dto, err := svc.GetCourseDetail(context.Background(), nil, 1)
	if err != nil {
		t.Fatalf("GetCourseDetail: %v", err)
	}
	if dto.LastSemester != "2025-2026-1" {
		t.Errorf("LastSemester: got %q, want 2025-2026-1", dto.LastSemester)
	}
	if len(dto.TeacherGroup) != 2 {
		t.Fatalf("TeacherGroup count: got %d, want 2", len(dto.TeacherGroup))
	}
	if dto.TeacherGroup[0].ID != 2 || dto.TeacherGroup[1].ID != 1 {
		t.Errorf("TeacherGroup order: got [%d %d], want [2 1]", dto.TeacherGroup[0].ID, dto.TeacherGroup[1].ID)
	}
}

func TestCourseQueryService_ListCoursesByNotificationLevel(t *testing.T) {
	repo := course.NewMockCourseRepository()
	repo.Courses[1] = &course.CourseView{ID: 1, Code: "CS101", Name: "数据结构"}
	repo.Courses[2] = &course.CourseView{ID: 2, Code: "CS102", Name: "算法"}
	repo.Courses[3] = &course.CourseView{ID: 3, Code: "CS103", Name: "操作系统"}

	notifRepo := newFakeNotificationRepo()
	ctx := context.Background()
	mustSetNotificationLevel(t, notifRepo, ctx, 1, course.NotificationLevelFollow)
	mustSetNotificationLevel(t, notifRepo, ctx, 2, course.NotificationLevelIgnored)
	mustSetNotificationLevel(t, notifRepo, ctx, 3, course.NotificationLevelFollow)

	svc := application.NewCourseQueryService(repo, nil, newFakeReviewQuery(), notifRepo, nil, nil)

	t.Run("list followed", func(t *testing.T) {
		result, err := svc.ListCoursesByNotificationLevel(ctx, 100, course.NotificationLevelFollow, application.CourseListFilter{})
		if err != nil {
			t.Fatalf("ListCoursesByNotificationLevel: %v", err)
		}
		if result.Total != 2 {
			t.Errorf("total: got %d, want 2", result.Total)
		}
	})

	t.Run("list ignored", func(t *testing.T) {
		result, err := svc.ListCoursesByNotificationLevel(ctx, 100, course.NotificationLevelIgnored, application.CourseListFilter{})
		if err != nil {
			t.Fatalf("ListCoursesByNotificationLevel: %v", err)
		}
		if result.Total != 1 {
			t.Errorf("total: got %d, want 1", result.Total)
		}
	})

	t.Run("returns empty when no levels set", func(t *testing.T) {
		result, err := svc.ListCoursesByNotificationLevel(ctx, 999, course.NotificationLevelFollow, application.CourseListFilter{})
		if err != nil {
			t.Fatalf("ListCoursesByNotificationLevel: %v", err)
		}
		if result.Total != 0 {
			t.Errorf("total: got %d, want 0", result.Total)
		}
		if result.Items == nil {
			t.Error("Items should not be nil")
		}
	})
}

func TestCourseQueryService_ListHotCourses(t *testing.T) {
	repo := course.NewMockCourseRepository()
	repo.Courses[1] = &course.CourseView{ID: 1, Code: "CS101", Name: "数据结构"}
	repo.Courses[2] = &course.CourseView{ID: 2, Code: "CS102", Name: "算法"}

	hotRepo := &course.MockHotCourseRepository{Ranks: []course.HotCourseRank{
		{CourseID: 2, Score: 10},
		{CourseID: 1, Score: 8},
	}}
	svc := application.NewCourseQueryService(repo, nil, newFakeReviewQuery(), newFakeNotificationRepo(), nil, hotRepo)

	result, err := svc.ListHotCourses(context.Background(), "week", 5)
	if err != nil {
		t.Fatalf("ListHotCourses: %v", err)
	}
	if result.Period != "week" {
		t.Fatalf("Period: got %s, want week", result.Period)
	}
	if result.PeriodKey == "" {
		t.Fatal("PeriodKey should not be empty")
	}
	if len(result.Items) != 2 {
		t.Fatalf("items length: got %d, want 2", len(result.Items))
	}
	if result.Items[0].Course.ID != 2 || result.Items[0].Score != 10 {
		t.Fatalf("first item: got course=%d score=%d, want course=2 score=10", result.Items[0].Course.ID, result.Items[0].Score)
	}
	if result.Items[1].Course.ID != 1 || result.Items[1].Score != 8 {
		t.Fatalf("second item: got course=%d score=%d, want course=1 score=8", result.Items[1].Course.ID, result.Items[1].Score)
	}
}

func TestCourseQueryService_ListHotCourses_WithLimit(t *testing.T) {
	repo := course.NewMockCourseRepository()
	repo.Courses[1] = &course.CourseView{ID: 1, Code: "CS101", Name: "数据结构"}
	repo.Courses[2] = &course.CourseView{ID: 2, Code: "CS102", Name: "算法"}

	hotRepo := &course.MockHotCourseRepository{Ranks: []course.HotCourseRank{
		{CourseID: 2, Score: 10},
		{CourseID: 1, Score: 8},
	}}
	svc := application.NewCourseQueryService(repo, nil, newFakeReviewQuery(), newFakeNotificationRepo(), nil, hotRepo)

	t.Run("limit 1 returns only top course", func(t *testing.T) {
		result, err := svc.ListHotCourses(context.Background(), "week", 1)
		if err != nil {
			t.Fatalf("ListHotCourses: %v", err)
		}
		if len(result.Items) != 1 {
			t.Fatalf("items length: got %d, want 1", len(result.Items))
		}
		if result.Items[0].Course.ID != 2 {
			t.Fatalf("first item: got course=%d, want course=2", result.Items[0].Course.ID)
		}
	})
}

func TestCourseQueryService_ListHotCourses_InvalidPeriod(t *testing.T) {
	svc := application.NewCourseQueryService(course.NewMockCourseRepository(), nil, newFakeReviewQuery(), newFakeNotificationRepo(), nil, &course.MockHotCourseRepository{})
	_, err := svc.ListHotCourses(context.Background(), "daily", 5)
	if !errors.Is(err, course.ErrInvalidHotCoursePeriod) {
		t.Fatalf("err: got %v, want %v", err, course.ErrInvalidHotCoursePeriod)
	}
}
