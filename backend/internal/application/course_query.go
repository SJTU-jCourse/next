package application

import (
	"context"
	"strings"
	"time"

	"jcourse/internal/domain/auth"
	"jcourse/internal/domain/course"
	"jcourse/internal/domain/review"
	"jcourse/internal/domain/teacher"
)

type CourseListFilter struct {
	Q           string   `form:"q"`
	Department  string   `form:"department"`
	Language    string   `form:"language"`
	Categories  []string `form:"categories"`
	TargetYears []string `form:"target_years"`
	Credit      *float32 `form:"credit"`
	HasReview   *bool    `form:"has_review"`
	OrderBy     string   `form:"order_by"`
	Ascend      bool     `form:"ascend"`
	Page        int      `form:"page"`
	PageSize    int      `form:"page_size"`
}

type CourseQueryService struct {
	courseRepo        course.CourseRepository
	teacherQuery      teacher.TeacherQuery
	reviewQuery       review.ReviewQuery
	notificationRepo  course.CourseNotificationRepository
	enrollmentQuery   course.CourseEnrollmentQuery
	hotRepo           course.HotCourseRepository
	hotCourseLocation *time.Location
}

func NewCourseQueryService(courseRepo course.CourseRepository, teacherQuery teacher.TeacherQuery, reviewQuery review.ReviewQuery, notificationRepo course.CourseNotificationRepository, enrollmentQuery course.CourseEnrollmentQuery, hotRepo course.HotCourseRepository) *CourseQueryService {
	loc, err := course.DefaultHotCourseLocation()
	if err != nil {
		panic(err)
	}
	return &CourseQueryService{
		courseRepo:        courseRepo,
		teacherQuery:      teacherQuery,
		reviewQuery:       reviewQuery,
		notificationRepo:  notificationRepo,
		enrollmentQuery:   enrollmentQuery,
		hotRepo:           hotRepo,
		hotCourseLocation: loc,
	}
}

func (s *CourseQueryService) teacherGroupDTOs(ctx context.Context, teacherIDs []int) ([]TeacherDTO, error) {
	if len(teacherIDs) <= 1 || s.teacherQuery == nil {
		return []TeacherDTO{}, nil
	}
	teachers, _, err := s.teacherQuery.FindBy(ctx, teacher.TeacherFilter{TeacherIDs: teacherIDs, IncludeHidden: true})
	if err != nil {
		return nil, err
	}
	teacherMap := make(map[int]teacher.TeacherView, len(teachers))
	for i := range teachers {
		teacherMap[teachers[i].ID] = teachers[i]
	}
	group := make([]TeacherDTO, 0, len(teacherIDs))
	for _, id := range teacherIDs {
		if tv, ok := teacherMap[id]; ok {
			group = append(group, newTeacherDTO(&tv))
		}
	}
	return group, nil
}

func (s *CourseQueryService) GetCourseFilters(ctx context.Context) (*course.CourseFilters, error) {
	return s.courseRepo.GetFilters(ctx)
}

func (s *CourseQueryService) ListCourses(ctx context.Context, f CourseListFilter) (*PaginatedResult[CourseListItemDTO], error) {
	q := strings.TrimSpace(f.Q)
	filter := course.CourseFilter{
		Q:             q,
		Department:    f.Department,
		Language:      f.Language,
		Categories:    f.Categories,
		TargetYears:   f.TargetYears,
		Credit:        f.Credit,
		HasReview:     f.HasReview,
		OrderBy:       f.OrderBy,
		Ascend:        f.Ascend,
		Page:          f.Page,
		PageSize:      f.PageSize,
		ExcludeHidden: true,
	}

	courses, total, err := s.courseRepo.FindBy(ctx, filter)
	if err != nil {
		return nil, err
	}

	items := make([]CourseListItemDTO, len(courses))
	for i, c := range courses {
		items[i] = newCourseListItemDTO(&c)
	}

	return &PaginatedResult[CourseListItemDTO]{
		Items:    items,
		Total:    total,
		Page:     f.Page,
		PageSize: f.PageSize,
	}, nil
}

func (s *CourseQueryService) ListHotCourses(ctx context.Context, period string, limit int) (*HotCourseListDTO, error) {
	if period == "" {
		period = string(course.HotCoursePeriodWeek)
	}
	periodName := course.HotCoursePeriodName(period)
	if periodName != course.HotCoursePeriodWeek && periodName != course.HotCoursePeriodMonth {
		return nil, course.ErrInvalidHotCoursePeriod
	}
	hotPeriod, err := course.NewHotCoursePeriod(periodName, time.Now(), s.hotCourseLocation)
	if err != nil {
		return nil, err
	}
	result := &HotCourseListDTO{Period: string(hotPeriod.Period), PeriodKey: hotPeriod.PeriodKey, Items: []HotCourseItemDTO{}}
	if s.hotRepo == nil {
		return result, nil
	}

	ranks, err := s.hotRepo.Top(ctx, hotPeriod, int64(limit))
	if err != nil {
		return nil, err
	}
	if len(ranks) == 0 {
		return result, nil
	}

	ids := make([]int, 0, len(ranks))
	for _, rank := range ranks {
		ids = append(ids, rank.CourseID)
	}
	courses, _, err := s.courseRepo.FindBy(ctx, course.CourseFilter{CourseIDs: ids, ExcludeHidden: true})
	if err != nil {
		return nil, err
	}
	courseMap := make(map[int]course.CourseView, len(courses))
	for _, c := range courses {
		courseMap[c.ID] = c
	}

	items := make([]HotCourseItemDTO, 0, len(ranks))
	for _, rank := range ranks {
		c, ok := courseMap[rank.CourseID]
		if !ok {
			continue
		}
		items = append(items, HotCourseItemDTO{
			Course: newCourseListItemDTO(&c),
			Score:  rank.Score,
		})
	}

	result.Items = items
	return result, nil
}

func (s *CourseQueryService) GetCourseDetail(ctx context.Context, user *auth.User, courseID int) (*CourseDetailDTO, error) {
	detail, err := s.courseRepo.GetDetail(ctx, courseID)
	if err != nil {
		return nil, err
	}
	if detail == nil {
		return nil, ErrCourseNotFound
	}

	myEnrollments, err := s.applyCourseUserState(ctx, user, courseID, detail)
	if err != nil {
		return nil, err
	}
	dto := newCourseDetailDTO(detail, user, myEnrollments)
	if err := s.populateCourseDetail(ctx, dto, detail, user, courseID); err != nil {
		return nil, err
	}
	return dto, nil
}

func (s *CourseQueryService) applyCourseUserState(
	ctx context.Context,
	user *auth.User,
	courseID int,
	detail *course.CourseDetailView,
) ([]course.CourseEnrollmentView, error) {
	if user == nil {
		return nil, nil
	}
	level, err := s.notificationRepo.GetLevel(ctx, user.ID, courseID)
	if err != nil {
		return nil, err
	}
	detail.NotificationLevel = level
	if s.enrollmentQuery == nil {
		return nil, nil
	}
	return s.enrollmentQuery.FindUserCourseEnrollments(ctx, user.ID, courseID)
}

func newCourseDetailDTO(
	detail *course.CourseDetailView,
	user *auth.User,
	myEnrollments []course.CourseEnrollmentView,
) *CourseDetailDTO {
	dto := &CourseDetailDTO{
		ID:                detail.ID,
		Code:              detail.Code,
		Name:              detail.Name,
		Credit:            detail.Credit,
		Department:        detail.Department,
		LastSemester:      detail.LastSemester,
		ModeratorRemark:   detail.ModeratorRemark,
		Language:          detail.Language,
		TargetYears:       detail.TargetYears,
		Categories:        detail.Categories,
		Rating:            newRatingInfoDTO(detail.Rating),
		MainTeacher:       TeacherDTO{ID: detail.MainTeacherID},
		NotificationLevel: int(detail.NotificationLevel),
	}
	if detail.MainTeacher != nil {
		dto.MainTeacher = newTeacherDTO(detail.MainTeacher)
	}
	if user != nil && user.IsAdmin() {
		dto.HiddenAt = detail.HiddenAt
		dto.HiddenReason = detail.HiddenReason
		if detail.MainTeacher != nil {
			dto.TeacherHiddenAt = detail.MainTeacher.HiddenAt
			dto.TeacherHiddenReason = detail.MainTeacher.HiddenReason
		}
	}
	if len(myEnrollments) > 0 {
		dto.MyEnrollments = make([]CourseEnrollmentDTO, len(myEnrollments))
		for i := range myEnrollments {
			dto.MyEnrollments[i] = newCourseEnrollmentDTO(&myEnrollments[i])
		}
	}
	return dto
}

func (s *CourseQueryService) populateCourseDetail(
	ctx context.Context,
	dto *CourseDetailDTO,
	detail *course.CourseDetailView,
	user *auth.User,
	courseID int,
) error {
	teacherGroup, err := s.teacherGroupDTOs(ctx, detail.TeacherIDs)
	if err != nil {
		return err
	}
	dto.TeacherGroup = teacherGroup
	dto.OfferedCourses = make([]OfferedCourseDTO, 0, len(detail.OfferedCourses))
	for _, oc := range detail.OfferedCourses {
		dto.OfferedCourses = append(dto.OfferedCourses, OfferedCourseDTO{
			Semester:    oc.Semester,
			Language:    oc.Language,
			TargetYears: oc.TargetYears,
			Categories:  oc.Categories,
		})
	}
	if err := s.populateRelatedCourses(ctx, dto, detail, courseID); err != nil {
		return err
	}
	return s.populateMyReview(ctx, dto, user, courseID)
}

func (s *CourseQueryService) populateRelatedCourses(
	ctx context.Context,
	dto *CourseDetailDTO,
	detail *course.CourseDetailView,
	courseID int,
) error {
	sameCodeCourses, _, err := s.courseRepo.FindBy(ctx, course.CourseFilter{
		Code:          detail.Code,
		ExcludeID:     courseID,
		OrderBy:       "rating_score",
		ExcludeHidden: true,
	})
	if err != nil {
		return err
	}
	dto.SameCodeCourses = make([]CourseListItemDTO, len(sameCodeCourses))
	for i, c := range sameCodeCourses {
		dto.SameCodeCourses[i] = newCourseListItemDTO(&c)
	}

	sameTeacherCourses, _, err := s.courseRepo.FindBy(ctx, course.CourseFilter{
		TeacherID:     detail.MainTeacherID,
		ExcludeID:     courseID,
		OrderBy:       "rating_score",
		ExcludeHidden: true,
	})
	if err != nil {
		return err
	}
	dto.SameTeacherCourses = make([]CourseListItemDTO, len(sameTeacherCourses))
	for i, c := range sameTeacherCourses {
		dto.SameTeacherCourses[i] = newCourseListItemDTO(&c)
	}
	return nil
}

func (s *CourseQueryService) populateMyReview(
	ctx context.Context,
	dto *CourseDetailDTO,
	user *auth.User,
	courseID int,
) error {
	if user == nil {
		return nil
	}
	myReviews, _, err := s.reviewQuery.FindBy(ctx, review.ReviewFilter{
		CourseID: courseID,
		UserID:   user.ID,
		OrderBy:  "created_at",
		Page:     1,
		PageSize: 1,
	})
	if err != nil {
		return err
	}
	if len(myReviews) > 0 {
		dto.MyReview = new(newReviewDTO(&myReviews[0], true))
	}
	return nil
}

func (s *CourseQueryService) ListTeacherCourses(ctx context.Context, teacherID int, f CourseListFilter) (*PaginatedResult[CourseListItemDTO], error) {
	q := strings.TrimSpace(f.Q)
	filter := course.CourseFilter{
		TeacherID:   teacherID,
		Q:           q,
		Department:  f.Department,
		Language:    f.Language,
		Categories:  f.Categories,
		TargetYears: f.TargetYears,
		Credit:      f.Credit,
		HasReview:   f.HasReview,
		OrderBy:     f.OrderBy,
		Ascend:      f.Ascend,
		Page:        f.Page,
		PageSize:    f.PageSize,
	}

	courses, total, err := s.courseRepo.FindBy(ctx, filter)
	if err != nil {
		return nil, err
	}

	items := make([]CourseListItemDTO, len(courses))
	for i, c := range courses {
		items[i] = newCourseListItemDTO(&c)
	}

	return &PaginatedResult[CourseListItemDTO]{
		Items:    items,
		Total:    total,
		Page:     f.Page,
		PageSize: f.PageSize,
	}, nil
}

func (s *CourseQueryService) ListCoursesByNotificationLevel(ctx context.Context, userID int, level course.NotificationLevel, f CourseListFilter) (*PaginatedResult[CourseListItemDTO], error) {
	courseIDs, err := s.notificationRepo.GetCoursesByLevel(ctx, userID, level)
	if err != nil {
		return nil, err
	}
	if len(courseIDs) == 0 {
		return &PaginatedResult[CourseListItemDTO]{
			Items:    []CourseListItemDTO{},
			Total:    0,
			Page:     f.Page,
			PageSize: f.PageSize,
		}, nil
	}

	filter := course.CourseFilter{
		CourseIDs: courseIDs,
		OrderBy:   f.OrderBy,
		Ascend:    f.Ascend,
		Page:      f.Page,
		PageSize:  f.PageSize,
	}

	courses, total, err := s.courseRepo.FindBy(ctx, filter)
	if err != nil {
		return nil, err
	}

	items := make([]CourseListItemDTO, len(courses))
	for i, c := range courses {
		items[i] = newCourseListItemDTO(&c)
	}

	return &PaginatedResult[CourseListItemDTO]{
		Items:    items,
		Total:    total,
		Page:     f.Page,
		PageSize: f.PageSize,
	}, nil
}
