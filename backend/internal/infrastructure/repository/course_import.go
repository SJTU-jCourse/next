package repository

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"jcourse/internal/domain/course"
	"jcourse/internal/domain/teacher"
	"jcourse/pkg/apperr"
)

const importBatchSize = 100

func (r *CourseRepository) ImportCourses(ctx context.Context, semester string, rows []course.ImportRow) (course.ImportResult, error) {
	result := course.ImportResult{Rows: len(rows)}
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		ids, err := r.importTeachers(ctx, tx, semester, rows)
		if err != nil {
			return err
		}
		courses, skipped := aggregateCourses(semester, rows, ids)
		if len(courses) == 0 {
			return apperr.BadRequest("没有可导入的课程，请检查任课教师和合上教师格式")
		}
		result.Courses = len(courses)
		result.Skipped = skipped
		if err := importOfferings(ctx, tx, semester, courses); err != nil {
			return err
		}
		return refreshCourseSearchVectors(ctx, tx, r.searchConfig, semester)
	})
	if err != nil {
		return course.ImportResult{}, err
	}
	cacheDeletePattern(ctx, r.cache, cacheKey("course", "*"))
	cacheDeletePattern(ctx, r.cache, cacheKey("teacher", "*"))
	return result, nil
}

// The import writes a PostgreSQL expression into the vector read as text by TeacherEntity.
type teacherImportRecord struct {
	Code         string
	Name         string
	Department   string
	Title        string
	SearchVector clause.Expr `gorm:"type:tsvector"`
	LastSemester string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (teacherImportRecord) TableName() string { return TeacherEntity{}.TableName() }

func (r *CourseRepository) importTeachers(ctx context.Context, tx *gorm.DB, semester string, rows []course.ImportRow) (map[string]int, error) {
	teachers := map[string]course.ImportTeacher{}
	for _, row := range rows {
		for _, t := range row.AllTeachers {
			if t.Code != "" {
				teachers[t.Code] = t
			}
		}
	}
	batch := make([]teacherImportRecord, 0, len(teachers))
	for _, code := range slices.Sorted(maps.Keys(teachers)) {
		t := teachers[code]
		batch = append(batch, teacherImportRecord{
			Code:         code,
			Name:         t.Name,
			Department:   t.Department,
			Title:        t.Title,
			SearchVector: TeacherSearchVectorExpr(r.searchConfig, code, teacher.NewSearchName(t.Name)),
			LastSemester: semester,
		})
	}
	conflict := clause.OnConflict{
		Columns:   []clause.Column{{Name: "code"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "department", "title", "search_vector", "last_semester", "updated_at"}),
		Where:     clause.Where{Exprs: []clause.Expression{clause.Expr{SQL: "teachers.last_semester <= excluded.last_semester"}}},
	}
	if len(batch) > 0 {
		if err := gorm.G[teacherImportRecord](tx, conflict).CreateInBatches(ctx, &batch, importBatchSize); err != nil {
			return nil, err
		}
	}
	// A main teacher may already exist without appearing in this file's teaching teams.
	stored, err := gorm.G[TeacherEntity](tx).Select("id, code").Find(ctx)
	if err != nil {
		return nil, err
	}
	ids := make(map[string]int, len(stored))
	for _, t := range stored {
		ids[t.Code] = t.ID
	}
	return ids, nil
}

type importKey struct {
	code      string
	teacherID int
}

func aggregateCourses(semester string, rows []course.ImportRow, ids map[string]int) ([]CourseEntity, int) {
	indices := map[importKey]int{}
	var courses []CourseEntity
	skipped := 0
	for _, row := range rows {
		id := ids[row.MainTeacher.Code]
		if id == 0 {
			skipped++
			continue
		}
		key := importKey{row.CourseCode, id}
		index, ok := indices[key]
		if !ok {
			index = len(courses)
			indices[key] = index
			courses = append(courses, CourseEntity{Code: row.CourseCode, MainTeacherID: id, LastSemester: semester})
		}
		c := &courses[index]
		c.Name, c.Credit, c.Department = row.CourseName, row.Credit, row.Department
		if c.Language == "" {
			c.Language = row.Language
		}
		for _, year := range row.TargetYears {
			if !slices.Contains(c.TargetYears, year) {
				c.TargetYears = append(c.TargetYears, year)
			}
		}
		for _, cat := range row.Categories {
			if !slices.Contains(c.Categories, cat) {
				c.Categories = append(c.Categories, cat)
			}
		}
		for _, t := range row.AllTeachers {
			if tid := int64(ids[t.Code]); tid != 0 && !slices.Contains(c.TeacherIDs, tid) {
				c.TeacherIDs = append(c.TeacherIDs, tid)
			}
		}
	}
	return courses, skipped
}

func importOfferings(ctx context.Context, tx *gorm.DB, semester string, courses []CourseEntity) error {
	conflict := clause.OnConflict{
		Columns:   []clause.Column{{Name: "code"}, {Name: "main_teacher_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"department", "language", "last_semester", "target_years", "categories", "teacher_ids"}),
		Where:     clause.Where{Exprs: []clause.Expression{clause.Expr{SQL: "courses.last_semester <= excluded.last_semester"}}},
	}
	if err := gorm.G[CourseEntity](tx, conflict).CreateInBatches(ctx, &courses, importBatchSize); err != nil {
		return err
	}

	// PostgreSQL omits rows skipped by ON CONFLICT ... WHERE from RETURNING.
	stored, err := gorm.G[CourseEntity](tx).Select("id, code, main_teacher_id").Find(ctx)
	if err != nil {
		return err
	}
	ids := make(map[importKey]int, len(stored))
	for _, c := range stored {
		ids[importKey{c.Code, c.MainTeacherID}] = c.ID
	}
	offerings := make([]OfferedCourseEntity, 0, len(courses))
	for _, c := range courses {
		id := ids[importKey{c.Code, c.MainTeacherID}]
		if id == 0 {
			return fmt.Errorf("course ID missing after import: %s", c.Code)
		}
		offerings = append(offerings, OfferedCourseEntity{
			CourseID:    id,
			Semester:    semester,
			Language:    c.Language,
			TargetYears: c.TargetYears,
			Categories:  c.Categories,
			TeacherIDs:  c.TeacherIDs,
		})
	}
	return gorm.G[OfferedCourseEntity](tx, clause.OnConflict{
		Columns:   []clause.Column{{Name: "course_id"}, {Name: "semester"}},
		DoUpdates: clause.AssignmentColumns([]string{"language", "target_years", "categories", "teacher_ids", "created_at"}),
	}).CreateInBatches(ctx, &offerings, importBatchSize)
}
