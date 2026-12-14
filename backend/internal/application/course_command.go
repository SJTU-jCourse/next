package application

import (
	"context"
	"strconv"
	"strings"
	"time"

	"jcourse/internal/domain/audit"
	"jcourse/internal/domain/auth"
	"jcourse/internal/domain/course"
)

var ErrCourseNotFound = course.ErrCourseNotFound

type CourseCommandService struct {
	courseService        *course.Service
	notificationService  *course.NotificationService
	enrollmentService    *course.EnrollmentService
	hotService           *course.CourseHotService
	ratingCommandService *course.CourseRatingCommandService
	settings             SiteSettingsProvider
}

func NewCourseCommandService(
	courseService *course.Service,
	notificationService *course.NotificationService,
	enrollmentService *course.EnrollmentService,
	hotService *course.CourseHotService,
	ratingCommandService *course.CourseRatingCommandService,
	settings SiteSettingsProvider,
) *CourseCommandService {
	if settings == nil {
		defaults := NewDefaultSiteSettingsProvider()
		settings = defaults
	}
	return &CourseCommandService{
		courseService:        courseService,
		notificationService:  notificationService,
		enrollmentService:    enrollmentService,
		hotService:           hotService,
		ratingCommandService: ratingCommandService,
		settings:             settings,
	}
}

type UpdateCourseModeratorRemarkCommand struct {
	ModeratorRemark string `json:"moderator_remark,omitempty"`
}

func (s *CourseCommandService) UpdateModeratorRemark(ctx context.Context, u *auth.User, courseID int, cmd *UpdateCourseModeratorRemarkCommand) error {
	return s.courseService.UpdateModeratorRemark(ctx, u, course.UpdateModeratorRemark{
		CourseID:        courseID,
		ModeratorRemark: cmd.ModeratorRemark,
	})
}

func (s *CourseCommandService) HideCourse(ctx context.Context, u *auth.User, courseID int, reason string) error {
	if err := s.courseService.Hide(ctx, u, course.HideCourse{
		CourseID: courseID,
		Reason:   reason,
	}); err != nil {
		return err
	}
	audit.EnqueueLog(ctx, audit.Log{
		OccurredAt:  time.Now(),
		ActorUserID: u.ID,
		Action:      audit.ActionCourseHide,
		TargetType:  audit.TargetTypeCourse,
		TargetID:    strconv.Itoa(courseID),
		Details: audit.Details{
			"reason": strings.TrimSpace(reason),
		},
	})
	return nil
}

func (s *CourseCommandService) UnhideCourse(ctx context.Context, u *auth.User, courseID int) error {
	if err := s.courseService.Unhide(ctx, u, courseID); err != nil {
		return err
	}
	audit.EnqueueLog(ctx, audit.Log{
		OccurredAt:  time.Now(),
		ActorUserID: u.ID,
		Action:      audit.ActionCourseUnhide,
		TargetType:  audit.TargetTypeCourse,
		TargetID:    strconv.Itoa(courseID),
	})
	return nil
}

func (s *CourseCommandService) SetNotificationLevel(ctx context.Context, userID, courseID int, level course.NotificationLevel) error {
	return s.notificationService.SetLevel(ctx, userID, courseID, level)
}

func (s *CourseCommandService) DeleteEnrollment(ctx context.Context, userID, enrollmentID int) error {
	return s.enrollmentService.Delete(ctx, userID, enrollmentID)
}

func (s *CourseCommandService) RecordActivity(ctx context.Context, payload course.RecordHotCourseActivityPayload) error {
	scores, err := s.settings.HotScoreConfig(ctx)
	if err != nil {
		return err
	}
	return s.hotService.RecordActivityWithScores(ctx, payload, scores)
}

func (s *CourseCommandService) StartEnrollmentSync(ctx context.Context, semester, state string) (string, string, error) {
	return s.enrollmentService.StartSync(ctx, semester, state)
}

func (s *CourseCommandService) SyncEnrollmentFromCode(ctx context.Context, userID int, semester, code string) (*course.CourseEnrollmentSyncResult, error) {
	return s.enrollmentService.SyncFromCode(ctx, userID, semester, code)
}

func (s *CourseCommandService) RefreshRatingScores(ctx context.Context) error {
	return s.ratingCommandService.RefreshRatingScores(ctx)
}
