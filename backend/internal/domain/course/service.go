package course

import (
	"context"
	"strings"

	"jcourse/internal/domain/auth"
	"jcourse/pkg/apperr"
)

var (
	ErrUserCannotModerate = apperr.ErrUserCannotModerateReview
	ErrHideReasonRequired = apperr.ErrHideReasonRequired
	ErrUserCannotHide     = apperr.ErrUserCannotHide
)

type Service struct {
	courseRepo CourseRepository
}

func NewService(courseRepo CourseRepository) *Service {
	return &Service{courseRepo: courseRepo}
}

type UpdateModeratorRemark struct {
	CourseID        int
	ModeratorRemark string
}

func (s *Service) UpdateModeratorRemark(ctx context.Context, u *auth.User, cmd UpdateModeratorRemark) error {
	if u == nil || !u.IsAdmin() {
		return ErrUserCannotModerate
	}
	c, err := s.courseRepo.Get(ctx, cmd.CourseID)
	if err != nil {
		return err
	}
	if c == nil {
		return ErrCourseNotFound
	}
	return s.courseRepo.UpdateModeratorRemark(ctx, cmd.CourseID, cmd.ModeratorRemark)
}

type HideCourse struct {
	CourseID int
	Reason   string
}

func (s *Service) Hide(ctx context.Context, u *auth.User, cmd HideCourse) error {
	if u == nil || !u.IsAdmin() {
		return ErrUserCannotHide
	}
	reason := strings.TrimSpace(cmd.Reason)
	if reason == "" {
		return ErrHideReasonRequired
	}
	c, err := s.courseRepo.Get(ctx, cmd.CourseID)
	if err != nil {
		return err
	}
	if c == nil {
		return ErrCourseNotFound
	}
	return s.courseRepo.HideCourse(ctx, cmd.CourseID, reason)
}

func (s *Service) Unhide(ctx context.Context, u *auth.User, courseID int) error {
	if u == nil || !u.IsAdmin() {
		return ErrUserCannotHide
	}
	c, err := s.courseRepo.Get(ctx, courseID)
	if err != nil {
		return err
	}
	if c == nil {
		return ErrCourseNotFound
	}
	return s.courseRepo.UnhideCourse(ctx, courseID)
}
