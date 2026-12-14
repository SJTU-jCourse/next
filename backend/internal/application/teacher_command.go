package application

import (
	"context"
	"strconv"
	"strings"
	"time"

	"jcourse/internal/domain/audit"
	"jcourse/internal/domain/auth"
	"jcourse/internal/domain/teacher"
)

type TeacherCommandService struct {
	service *teacher.Service
}

func NewTeacherCommandService(repo teacher.CommandRepository) *TeacherCommandService {
	return &TeacherCommandService{
		service: teacher.NewService(repo),
	}
}

func (s *TeacherCommandService) HideTeacher(ctx context.Context, u *auth.User, teacherID int, reason string) error {
	if err := s.service.Hide(ctx, u, teacher.HideTeacher{
		TeacherID: teacherID,
		Reason:    reason,
	}); err != nil {
		return err
	}
	audit.EnqueueLog(ctx, audit.Log{
		OccurredAt:  time.Now(),
		ActorUserID: u.ID,
		Action:      audit.ActionTeacherHide,
		TargetType:  audit.TargetTypeTeacher,
		TargetID:    strconv.Itoa(teacherID),
		Details: audit.Details{
			"reason": strings.TrimSpace(reason),
		},
	})
	return nil
}

func (s *TeacherCommandService) UnhideTeacher(ctx context.Context, u *auth.User, teacherID int) error {
	if err := s.service.Unhide(ctx, u, teacherID); err != nil {
		return err
	}
	audit.EnqueueLog(ctx, audit.Log{
		OccurredAt:  time.Now(),
		ActorUserID: u.ID,
		Action:      audit.ActionTeacherUnhide,
		TargetType:  audit.TargetTypeTeacher,
		TargetID:    strconv.Itoa(teacherID),
	})
	return nil
}
