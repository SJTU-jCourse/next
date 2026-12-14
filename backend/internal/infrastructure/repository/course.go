package repository

import (
	"context"
	"errors"
	"time"

	"github.com/lib/pq"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"jcourse/internal/domain/course"
)

const visibleCourseCondition = `courses.hidden_at IS NULL AND NOT EXISTS (
	SELECT 1
	FROM teachers AS hidden_teacher
	WHERE hidden_teacher.id = courses.main_teacher_id
	  AND hidden_teacher.hidden_at IS NOT NULL
)`

type CourseRepository struct {
	db           *gorm.DB
	cache        *redis.Client
	searchConfig string
}

func NewCourseRepository(db *gorm.DB, cache ...*redis.Client) *CourseRepository {
	var client *redis.Client
	if len(cache) > 0 {
		client = cache[0]
	}
	return &CourseRepository{db: db, cache: client, searchConfig: SearchConfig(db)}
}

func (r *CourseRepository) baseCourseQuery() gorm.ChainInterface[CourseEntity] {
	return gorm.G[CourseEntity](r.db).Joins(clause.LeftJoin.Association("MainTeacher"), nil)
}

func (r *CourseRepository) applyFilter(db gorm.ChainInterface[CourseEntity], f course.CourseFilter) gorm.ChainInterface[CourseEntity] {
	if len(f.CourseIDs) > 0 {
		db = db.Where("courses.id IN ?", f.CourseIDs)
	}
	if f.TeacherID > 0 {
		db = db.Where("courses.main_teacher_id = ?", f.TeacherID)
	}
	if f.ExcludeID > 0 {
		db = db.Where("courses.id != ?", f.ExcludeID)
	}
	if f.Q != "" {
		db = applyCourseSearchChainFilter(db, r.searchConfig, f.Q)
	}
	if f.Code != "" {
		db = db.Where("LOWER(courses.code) = LOWER(?)", f.Code)
	}
	if f.Name != "" {
		db = db.Where("courses.name = ?", f.Name)
	}
	if f.MainTeacherName != "" {
		db = db.Where(`"MainTeacher".name = ?`, f.MainTeacherName)
	}
	if f.Department != "" {
		db = db.Where("courses.department = ?", f.Department)
	}
	if f.Credit != nil {
		db = db.Where("courses.credit = ?", *f.Credit)
	}
	if f.HasReview != nil {
		if *f.HasReview {
			db = db.Where("courses.rating_count > 0")
		} else {
			db = db.Where("courses.rating_count = 0")
		}
	}
	if f.Language != "" {
		db = db.Where("courses.language = ?", f.Language)
	}
	if len(f.Categories) > 0 {
		db = db.Where("courses.categories && ?", pq.StringArray(f.Categories))
	}
	if len(f.TargetYears) > 0 {
		db = db.Where("courses.target_years && ?", pq.StringArray(f.TargetYears))
	}
	if f.ExcludeHidden {
		db = db.Where(visibleCourseCondition)
	}
	return db
}

func (r *CourseRepository) applySort(db gorm.ChainInterface[CourseEntity], f course.CourseFilter) gorm.ChainInterface[CourseEntity] {
	desc := !f.Ascend
	switch f.OrderBy {
	case "", "rating_score":
		return db.
			Order(clause.OrderByColumn{Column: clause.Column{Table: "courses", Name: "rating_score"}, Desc: desc}).
			Order(clause.OrderByColumn{Column: clause.Column{Table: "courses", Name: "rating_count"}, Desc: true}).
			Order(clause.OrderByColumn{Column: clause.Column{Table: "courses", Name: "code"}}).
			Order(clause.OrderByColumn{Column: clause.Column{Table: "courses", Name: "id"}})
	case "rating_count":
		return db.
			Order(clause.OrderByColumn{Column: clause.Column{Table: "courses", Name: "rating_count"}, Desc: desc}).
			Order(clause.OrderByColumn{Column: clause.Column{Table: "courses", Name: "rating_score"}, Desc: true}).
			Order(clause.OrderByColumn{Column: clause.Column{Table: "courses", Name: "code"}}).
			Order(clause.OrderByColumn{Column: clause.Column{Table: "courses", Name: "id"}})
	default:
		return db.
			Order(clause.OrderByColumn{Column: clause.Column{Table: "courses", Name: "code"}}).
			Order(clause.OrderByColumn{Column: clause.Column{Table: "courses", Name: "id"}})
	}
}

func (r *CourseRepository) applyPagination(db gorm.ChainInterface[CourseEntity], f course.CourseFilter) gorm.ChainInterface[CourseEntity] {
	if f.Page > 0 && f.PageSize > 0 {
		offset := (f.Page - 1) * f.PageSize
		db = db.Offset(offset).Limit(f.PageSize)
	}
	return db
}

func (r *CourseRepository) RefreshRatingScores(ctx context.Context, config course.RatingScoreConfig) error {
	priorCount := config.Normalized().PriorCount
	if err := r.db.WithContext(ctx).Exec(`
		WITH global_rating AS (
			SELECT COALESCE(AVG(rating), 0)::double precision AS avg_rating
			FROM reviews
		), course_rating AS (
			SELECT
				course_id,
				COUNT(*)::double precision AS rating_count,
				AVG(rating)::double precision AS rating_avg
			FROM reviews
			GROUP BY course_id
		), computed AS (
			SELECT
				c.id,
				COALESCE(cr.rating_count, 0) AS rating_count,
				COALESCE(cr.rating_avg, 0) AS rating_avg,
				CASE
					WHEN COALESCE(cr.rating_count, 0) = 0 THEN 0
					ELSE ((cr.rating_avg * cr.rating_count) + (? * gr.avg_rating)) / (cr.rating_count + ?)
				END AS rating_score
			FROM courses AS c
			CROSS JOIN global_rating AS gr
			LEFT JOIN course_rating AS cr ON cr.course_id = c.id
		)
		UPDATE courses AS c SET
			rating_count = computed.rating_count::integer,
			rating_avg = computed.rating_avg,
			rating_score = computed.rating_score
		FROM computed
		WHERE computed.id = c.id
	`, priorCount, priorCount).Error; err != nil {
		return err
	}
	cacheDeletePattern(ctx, r.cache, cacheKey("course", "*"))
	return nil
}

func (r *CourseRepository) OfferedCourseExists(ctx context.Context, courseID int, semester string) (bool, error) {
	key := cacheKey("course", courseID, "offered", semester)
	if cached, ok := cacheGetJSON[bool](ctx, r.cache, key); ok {
		return *cached, nil
	}

	count, err := gorm.G[OfferedCourseEntity](r.db).Where("course_id = ? AND semester = ?", courseID, semester).Count(ctx, "id")
	if err != nil {
		return false, err
	}
	exists := count > 0
	cacheSetJSON(ctx, r.cache, key, exists)
	return exists, nil
}

func (r *CourseRepository) OfferedSemesterExists(ctx context.Context, semester string) (bool, error) {
	key := cacheKey("course", "offered", "semester", semester)
	if cached, ok := cacheGetJSON[bool](ctx, r.cache, key); ok {
		return *cached, nil
	}

	count, err := gorm.G[OfferedCourseEntity](r.db).Where("semester = ?", semester).Count(ctx, "id")
	if err != nil {
		return false, err
	}
	exists := count > 0
	cacheSetJSON(ctx, r.cache, key, exists)
	return exists, nil
}

func (r *CourseRepository) FindOfferedCourses(ctx context.Context, courseID int) ([]course.OfferedCourseView, error) {
	entities, err := gorm.G[OfferedCourseEntity](r.db).
		Where("course_id = ?", courseID).
		Order(clause.OrderByColumn{Column: clause.Column{Table: "offered_courses", Name: "semester"}, Desc: true}).
		Find(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]course.OfferedCourseView, 0, len(entities))
	for _, e := range entities {
		oc := course.OfferedCourseView{
			ID:          e.ID,
			Semester:    e.Semester,
			Language:    e.Language,
			TargetYears: e.TargetYears,
			Categories:  e.Categories,
		}
		result = append(result, oc)
	}
	return result, nil
}

func (r *CourseRepository) FindBy(ctx context.Context, filter course.CourseFilter) ([]course.CourseView, int64, error) {
	db := r.baseCourseQuery()
	db = r.applyFilter(db, filter)

	countDB := r.baseCourseQuery()
	countDB = r.applyFilter(countDB, filter)
	countKey := courseFindByCountCacheKey(filter)
	total := int64(0)
	if cached, ok := cacheGetJSON[int64](ctx, r.cache, countKey); ok {
		total = *cached
	} else {
		count, err := countDB.Count(ctx, "courses.id")
		if err != nil {
			return nil, 0, err
		}
		total = count
		cacheSetJSONWithTTL(ctx, r.cache, countKey, total, findByCountCacheTTL)
	}

	db = r.applySort(db, filter)
	db = r.applyPagination(db, filter)

	entities, err := db.Find(ctx)
	if err != nil {
		return nil, 0, err
	}

	cs := make([]course.CourseView, len(entities))
	for i, e := range entities {
		cv := newCourseViewFromEntity(&e)
		cs[i] = *cv
	}
	return cs, total, nil
}

func (r *CourseRepository) Get(ctx context.Context, courseID int) (*course.CourseView, error) {
	key := cacheKey("course", courseID)
	if cached, ok := cacheGetJSON[course.CourseView](ctx, r.cache, key); ok {
		return cached, nil
	}

	e, err := gorm.G[CourseEntity](r.db).
		Joins(clause.LeftJoin.Association("MainTeacher"), nil).
		Where("courses.id = ?", courseID).
		Take(ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	c := newCourseViewFromEntity(&e)
	cacheSetJSON(ctx, r.cache, key, c)
	return c, nil
}

func (r *CourseRepository) GetDetail(ctx context.Context, courseID int) (*course.CourseDetailView, error) {
	key := cacheKey("course", courseID, "detail")
	if cached, ok := cacheGetJSON[course.CourseDetailView](ctx, r.cache, key); ok {
		return cached, nil
	}

	entity, err := gorm.G[CourseEntity](r.db).
		Joins(clause.LeftJoin.Association("MainTeacher"), nil).
		Where("courses.id = ?", courseID).
		Take(ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	result := newCourseDetailViewFromEntity(&entity)

	type ratingCount struct {
		Rating int
		Count  int
	}
	var dist []ratingCount
	if err := gorm.G[ReviewEntity](r.db).
		Select("rating, COUNT(*) AS count").
		Where("course_id = ?", courseID).
		Group("rating").
		Scan(ctx, &dist); err != nil {
		return nil, err
	}
	for _, d := range dist {
		if d.Rating >= 1 && d.Rating <= 5 {
			result.Rating.Distribution[d.Rating-1] = d.Count
		}
	}

	offeredCourses, err := r.FindOfferedCourses(ctx, courseID)
	if err != nil {
		return nil, err
	}
	result.OfferedCourses = offeredCourses

	cacheSetJSON(ctx, r.cache, key, result)
	return result, nil
}

func (r *CourseRepository) UpdateModeratorRemark(ctx context.Context, courseID int, moderatorRemark string) error {
	if err := r.db.WithContext(ctx).Model(&CourseEntity{}).
		Where("id = ?", courseID).
		Update("moderator_remark", moderatorRemark).Error; err != nil {
		return err
	}
	cacheDelete(ctx, r.cache, cacheKey("course", courseID), cacheKey("course", courseID, "detail"))
	return nil
}

func (r *CourseRepository) HideCourse(ctx context.Context, courseID int, reason string) error {
	if err := r.db.WithContext(ctx).Model(&CourseEntity{}).
		Where("id = ?", courseID).
		Updates(map[string]any{
			"hidden_at":     time.Now(),
			"hidden_reason": reason,
		}).Error; err != nil {
		return err
	}
	r.invalidateVisibilityCaches(ctx)
	return nil
}

func (r *CourseRepository) UnhideCourse(ctx context.Context, courseID int) error {
	if err := r.db.WithContext(ctx).Model(&CourseEntity{}).
		Where("id = ?", courseID).
		Updates(map[string]any{
			"hidden_at":     nil,
			"hidden_reason": "",
		}).Error; err != nil {
		return err
	}
	r.invalidateVisibilityCaches(ctx)
	return nil
}

func (r *CourseRepository) invalidateVisibilityCaches(ctx context.Context) {
	cacheDeletePattern(ctx, r.cache, cacheKey("course", "*"))
	cacheDeletePattern(ctx, r.cache, cacheKey("review", "find_by", "count", "*"))
}

func (r *CourseRepository) GetFilters(ctx context.Context) (*course.CourseFilters, error) {
	key := cacheKey("course", "filters")
	if cached, ok := cacheGetJSON[course.CourseFilters](ctx, r.cache, key); ok {
		return cached, nil
	}

	var credits []course.FilterItem
	if err := r.db.WithContext(ctx).Model(&CourseEntity{}).
		Select("CAST(credit AS TEXT) AS name, COUNT(*) AS count").
		Where(visibleCourseCondition).
		Group("credit").Order("credit").
		Scan(&credits).Error; err != nil {
		return nil, err
	}

	var departments []course.FilterItem
	if err := r.db.WithContext(ctx).Model(&CourseEntity{}).
		Select("department AS name, COUNT(*) AS count").
		Where(visibleCourseCondition).
		Group("department").Order("department").
		Scan(&departments).Error; err != nil {
		return nil, err
	}

	var categories []course.FilterItem
	if err := r.db.WithContext(ctx).Model(&CourseEntity{}).
		Select("category AS name, COUNT(*) AS count").
		Joins("CROSS JOIN LATERAL unnest(courses.categories) AS category").
		Where(visibleCourseCondition).
		Group("category").Order("category").
		Scan(&categories).Error; err != nil {
		return nil, err
	}

	var targetYears []course.FilterItem
	if err := r.db.WithContext(ctx).Model(&CourseEntity{}).
		Select("year AS name, COUNT(*) AS count").
		Joins("CROSS JOIN LATERAL unnest(courses.target_years) AS year").
		Where(visibleCourseCondition).
		Group("year").Order("year DESC").
		Scan(&targetYears).Error; err != nil {
		return nil, err
	}

	var languages []course.FilterItem
	if err := r.db.WithContext(ctx).Model(&CourseEntity{}).
		Select("language AS name, COUNT(*) AS count").
		Where("language != ''").
		Where(visibleCourseCondition).
		Group("language").Order("language").
		Scan(&languages).Error; err != nil {
		return nil, err
	}

	var semesters []course.FilterItem
	if err := r.db.WithContext(ctx).Model(&OfferedCourseEntity{}).
		Select("semester AS name, COUNT(DISTINCT course_id) AS count").
		Where("semester != ''").
		Where(`NOT EXISTS (
			SELECT 1
			FROM courses AS hidden_course
			LEFT JOIN teachers AS hidden_teacher ON hidden_teacher.id = hidden_course.main_teacher_id
			WHERE hidden_course.id = offered_courses.course_id
			  AND (hidden_course.hidden_at IS NOT NULL OR hidden_teacher.hidden_at IS NOT NULL)
		)`).
		Group("semester").Order("semester DESC").
		Scan(&semesters).Error; err != nil {
		return nil, err
	}

	filters := &course.CourseFilters{
		Credits:     credits,
		Departments: departments,
		Categories:  categories,
		TargetYears: targetYears,
		Languages:   languages,
		Semesters:   semesters,
	}
	cacheSetJSON(ctx, r.cache, key, filters)
	return filters, nil
}

var _ course.CourseRepository = (*CourseRepository)(nil)
