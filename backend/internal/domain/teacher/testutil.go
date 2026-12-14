//go:build test

package teacher

import (
	"context"
	"time"
)

type MockCommandRepository struct {
	Teachers map[int]*TeacherView

	OnGetByID func(context.Context, int) (*TeacherView, error)
	OnHide    func(context.Context, int, string) error
	OnUnhide  func(context.Context, int) error
}

func NewMockCommandRepository() *MockCommandRepository {
	return &MockCommandRepository{Teachers: map[int]*TeacherView{}}
}

func (r *MockCommandRepository) GetByID(ctx context.Context, teacherID int) (*TeacherView, error) {
	if r.OnGetByID != nil {
		return r.OnGetByID(ctx, teacherID)
	}
	t, ok := r.Teachers[teacherID]
	if !ok {
		return nil, nil
	}
	copy := *t
	return &copy, nil
}

func (r *MockCommandRepository) Hide(ctx context.Context, teacherID int, reason string) error {
	if r.OnHide != nil {
		return r.OnHide(ctx, teacherID, reason)
	}
	if t, ok := r.Teachers[teacherID]; ok {
		now := time.Now()
		t.HiddenAt = &now
		t.HiddenReason = reason
	}
	return nil
}

func (r *MockCommandRepository) Unhide(ctx context.Context, teacherID int) error {
	if r.OnUnhide != nil {
		return r.OnUnhide(ctx, teacherID)
	}
	if t, ok := r.Teachers[teacherID]; ok {
		t.HiddenAt = nil
		t.HiddenReason = ""
	}
	return nil
}
