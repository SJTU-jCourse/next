package application

import (
	"context"
	"strings"

	"jcourse/internal/domain/teacher"
	"jcourse/pkg/apperr"
)

var ErrTeacherNotFound = apperr.ErrTeacherNotFound

type TeacherQueryService struct {
	teacherQuery teacher.TeacherQuery
}

func NewTeacherQueryService(teacherQuery teacher.TeacherQuery) *TeacherQueryService {
	return &TeacherQueryService{teacherQuery: teacherQuery}
}

func (s *TeacherQueryService) GetTeacherFilters(ctx context.Context) (*teacher.TeacherFilters, error) {
	return s.teacherQuery.GetFilters(ctx)
}

func (s *TeacherQueryService) GetTeacher(ctx context.Context, teacherID int) (*TeacherDTO, error) {
	return s.getTeacher(ctx, teacherID, false)
}

func (s *TeacherQueryService) GetTeacherForAdmin(ctx context.Context, teacherID int) (*TeacherDTO, error) {
	return s.getTeacher(ctx, teacherID, true)
}

func (s *TeacherQueryService) getTeacher(ctx context.Context, teacherID int, includeHiddenMetadata bool) (*TeacherDTO, error) {
	teachers, _, err := s.teacherQuery.FindBy(ctx, teacher.TeacherFilter{
		TeacherIDs:    []int{teacherID},
		IncludeHidden: true,
	})
	if err != nil {
		return nil, err
	}
	if len(teachers) == 0 {
		return nil, ErrTeacherNotFound
	}
	if includeHiddenMetadata {
		return new(newTeacherAdminDTO(&teachers[0])), nil
	}
	return new(newTeacherDTO(&teachers[0])), nil
}

func (s *TeacherQueryService) ListTeachers(ctx context.Context, f TeacherListFilter) (*PaginatedResult[TeacherDTO], error) {
	q := strings.TrimSpace(f.Q)
	filter := teacher.TeacherFilter{
		Department: f.Department,
		Title:      f.Title,
		Q:          q,
		Page:       f.Page,
		PageSize:   f.PageSize,
	}

	teachers, total, err := s.teacherQuery.FindBy(ctx, filter)
	if err != nil {
		return nil, err
	}

	views := make([]TeacherDTO, len(teachers))
	for i, t := range teachers {
		views[i] = newTeacherDTO(&t)
	}

	return &PaginatedResult[TeacherDTO]{
		Items:    views,
		Total:    total,
		Page:     f.Page,
		PageSize: f.PageSize,
	}, nil
}
