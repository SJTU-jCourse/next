package repository

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"jcourse/internal/domain/teacher"
)

type TeacherRepository struct {
	db           *gorm.DB
	cache        *redis.Client
	searchConfig string
}

func NewTeacherRepository(db *gorm.DB, cache ...*redis.Client) *TeacherRepository {
	var client *redis.Client
	if len(cache) > 0 {
		client = cache[0]
	}
	return &TeacherRepository{db: db, cache: client, searchConfig: SearchConfig(db)}
}

func (r *TeacherRepository) baseTeacherQuery() gorm.ChainInterface[TeacherEntity] {
	return gorm.G[TeacherEntity](r.db).Where("1 = 1")
}

func newTeacherViewFromEntity(e *TeacherEntity) teacher.TeacherView {
	return teacher.TeacherView{
		ID:           e.ID,
		Code:         e.Code,
		Name:         e.Name,
		Department:   e.Department,
		Title:        e.Title,
		HiddenAt:     e.HiddenAt,
		HiddenReason: e.HiddenReason,
	}
}

func (r *TeacherRepository) applyFilter(db gorm.ChainInterface[TeacherEntity], filter teacher.TeacherFilter) gorm.ChainInterface[TeacherEntity] {
	if len(filter.TeacherIDs) > 0 {
		db = db.Where("id IN ?", filter.TeacherIDs)
	}
	if filter.Department != "" {
		db = db.Where("department = ?", filter.Department)
	}
	if filter.Title != "" {
		db = db.Where("title = ?", filter.Title)
	}
	if filter.Q != "" {
		db = applySearchVectorOrNameChainFilter(db, r.searchConfig, "search_vector", "name", filter.Q)
	}
	if filter.Code != "" {
		db = db.Where("LOWER(code) = LOWER(?)", filter.Code)
	}
	if filter.Name != "" {
		db = db.Where("name = ?", filter.Name)
	}
	if !filter.IncludeHidden {
		db = db.Where("hidden_at IS NULL")
	}
	return db
}

func (r *TeacherRepository) applySort(db gorm.ChainInterface[TeacherEntity]) gorm.ChainInterface[TeacherEntity] {
	return db.
		Order(clause.OrderByColumn{Column: clause.Column{Name: "code"}}).
		Order(clause.OrderByColumn{Column: clause.Column{Name: "id"}})
}

func (r *TeacherRepository) applyPagination(db gorm.ChainInterface[TeacherEntity], filter teacher.TeacherFilter) gorm.ChainInterface[TeacherEntity] {
	if filter.Page > 0 && filter.PageSize > 0 {
		offset := (filter.Page - 1) * filter.PageSize
		db = db.Offset(offset).Limit(filter.PageSize)
	}
	return db
}

func (r *TeacherRepository) FindBy(ctx context.Context, filter teacher.TeacherFilter) ([]teacher.TeacherView, int64, error) {
	db := r.applyFilter(r.baseTeacherQuery(), filter)
	countDB := r.applyFilter(r.baseTeacherQuery(), filter)

	total := int64(0)
	countKey := teacherFindByCountCacheKey(filter)
	if cached, ok := cacheGetJSON[int64](ctx, r.cache, countKey); ok {
		total = *cached
	} else {
		count, err := countDB.Count(ctx, "id")
		if err != nil {
			return nil, 0, err
		}
		total = count
		cacheSetJSONWithTTL(ctx, r.cache, countKey, total, findByCountCacheTTL)
	}

	db = r.applySort(db)
	db = r.applyPagination(db, filter)

	entities, err := db.Find(ctx)
	if err != nil {
		return nil, 0, err
	}

	result := make([]teacher.TeacherView, len(entities))
	for i, e := range entities {
		result[i] = newTeacherViewFromEntity(&e)
	}
	return result, total, nil
}

func (r *TeacherRepository) GetByID(ctx context.Context, teacherID int) (*teacher.TeacherView, error) {
	key := cacheKey("teacher", teacherID)
	if cached, ok := cacheGetJSON[teacher.TeacherView](ctx, r.cache, key); ok {
		return cached, nil
	}

	e, err := gorm.G[TeacherEntity](r.db).Where("id = ?", teacherID).Take(ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	v := newTeacherViewFromEntity(&e)
	cacheSetJSON(ctx, r.cache, key, &v)
	return &v, nil
}

func (r *TeacherRepository) GetFilters(ctx context.Context) (*teacher.TeacherFilters, error) {
	key := cacheKey("teacher", "filters")
	if cached, ok := cacheGetJSON[teacher.TeacherFilters](ctx, r.cache, key); ok {
		return cached, nil
	}

	var departments []teacher.FilterItem
	if err := r.db.WithContext(ctx).Model(&TeacherEntity{}).
		Select("department AS name, COUNT(*) AS count").
		Where("hidden_at IS NULL").
		Group("department").Order("department").
		Scan(&departments).Error; err != nil {
		return nil, err
	}

	var titles []teacher.FilterItem
	if err := r.db.WithContext(ctx).Model(&TeacherEntity{}).
		Select("title AS name, COUNT(*) AS count").
		Where("hidden_at IS NULL").
		Group("title").Order("title").
		Scan(&titles).Error; err != nil {
		return nil, err
	}

	filters := &teacher.TeacherFilters{
		Departments: departments,
		Titles:      titles,
	}
	cacheSetJSON(ctx, r.cache, key, filters)
	return filters, nil
}

func (r *TeacherRepository) Hide(ctx context.Context, teacherID int, reason string) error {
	now := time.Now()
	if err := r.db.WithContext(ctx).Model(&TeacherEntity{}).
		Where("id = ?", teacherID).
		Updates(map[string]any{
			"hidden_at":     now,
			"hidden_reason": reason,
			"updated_at":    now,
		}).Error; err != nil {
		return err
	}
	r.invalidateVisibilityCaches(ctx)
	return nil
}

func (r *TeacherRepository) Unhide(ctx context.Context, teacherID int) error {
	if err := r.db.WithContext(ctx).Model(&TeacherEntity{}).
		Where("id = ?", teacherID).
		Updates(map[string]any{
			"hidden_at":     nil,
			"hidden_reason": "",
			"updated_at":    time.Now(),
		}).Error; err != nil {
		return err
	}
	r.invalidateVisibilityCaches(ctx)
	return nil
}

func (r *TeacherRepository) invalidateVisibilityCaches(ctx context.Context) {
	cacheDeletePattern(ctx, r.cache, cacheKey("teacher", "*"))
	cacheDeletePattern(ctx, r.cache, cacheKey("course", "*"))
	cacheDeletePattern(ctx, r.cache, cacheKey("review", "find_by", "count", "*"))
}

var (
	_ teacher.TeacherQuery      = (*TeacherRepository)(nil)
	_ teacher.CommandRepository = (*TeacherRepository)(nil)
)
