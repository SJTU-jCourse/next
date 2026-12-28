package audit

import (
	"context"
	"time"

	"jcourse/pkg/apperr"
)

const (
	ActionCourseImport              = "course.import"
	TargetTypeSemester              = "semester"
	ActionUserSuspend               = "user.suspend"
	ActionUserUnsuspend             = "user.unsuspend"
	ActionUserPasswordReset         = "user.password_reset"
	ActionAdminGrant                = "admin.grant"
	ActionAdminRevoke               = "admin.revoke"
	ActionSystemAPIKeyCreate        = "system_api_key.create" //nolint:gosec // audit action identifier, not a credential
	ActionSystemAPIKeyDelete        = "system_api_key.delete" //nolint:gosec // audit action identifier, not a credential
	ActionSystemSettingsUpdate      = "system_settings.update"
	ActionReviewUpdate              = "review.update"
	ActionReviewDelete              = "review.delete"
	ActionReviewModeratorRemarkEdit = "review.moderator_remark.update"
	ActionCourseHide                = "course.hide"
	ActionCourseUnhide              = "course.unhide"
	ActionTeacherHide               = "teacher.hide"
	ActionTeacherUnhide             = "teacher.unhide"

	TargetTypeUser           = "user"
	TargetTypeSystemAPIKey   = "system_api_key"
	TargetTypeSystemSettings = "system_settings"
	TargetTypeReview         = "review"
	TargetTypeCourse         = "course"
	TargetTypeTeacher        = "teacher"
)

var ErrInvalidTimeRange = apperr.ErrInvalidAuditTimeRange

type Details map[string]any

type Log struct {
	ID          int64
	OccurredAt  time.Time
	ActorUserID int
	Action      string
	TargetType  string
	TargetID    string
	Details     Details
	CreatedAt   time.Time
}

type LogFilter struct {
	StartTime   time.Time
	EndTime     time.Time
	Action      string
	ActorUserID int
	Page        int
	PageSize    int
}

type CommandRepository interface {
	Create(ctx context.Context, log *Log) error
}

type QueryRepository interface {
	Find(ctx context.Context, filter LogFilter) ([]Log, int64, error)
}
