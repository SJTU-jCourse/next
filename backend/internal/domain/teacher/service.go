package teacher

import (
	"context"
	"strings"

	"jcourse/internal/domain/auth"
	"jcourse/pkg/apperr"
)

var (
	ErrTeacherNotFound    = apperr.ErrTeacherNotFound
	ErrHideReasonRequired = apperr.ErrHideReasonRequired
	ErrUserCannotHide     = apperr.ErrUserCannotHide
)

type CommandRepository interface {
	GetByID(ctx context.Context, teacherID int) (*TeacherView, error)
	Hide(ctx context.Context, teacherID int, reason string) error
	Unhide(ctx context.Context, teacherID int) error
}

type Service struct {
	repo CommandRepository
}

func NewService(repo CommandRepository) *Service {
	return &Service{repo: repo}
}

type HideTeacher struct {
	TeacherID int
	Reason    string
}

func (s *Service) Hide(ctx context.Context, u *auth.User, cmd HideTeacher) error {
	if u == nil || !u.IsAdmin() {
		return ErrUserCannotHide
	}
	reason := strings.TrimSpace(cmd.Reason)
	if reason == "" {
		return ErrHideReasonRequired
	}
	t, err := s.repo.GetByID(ctx, cmd.TeacherID)
	if err != nil {
		return err
	}
	if t == nil {
		return ErrTeacherNotFound
	}
	return s.repo.Hide(ctx, cmd.TeacherID, reason)
}

func (s *Service) Unhide(ctx context.Context, u *auth.User, teacherID int) error {
	if u == nil || !u.IsAdmin() {
		return ErrUserCannotHide
	}
	t, err := s.repo.GetByID(ctx, teacherID)
	if err != nil {
		return err
	}
	if t == nil {
		return ErrTeacherNotFound
	}
	return s.repo.Unhide(ctx, teacherID)
}
