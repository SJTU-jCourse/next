package repository

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"jcourse/internal/domain/stat"
)

type SiteDailyStatRepository struct {
	db    *gorm.DB
	cache *redis.Client
}

func NewSiteDailyStatRepository(db *gorm.DB, cache ...*redis.Client) *SiteDailyStatRepository {
	var client *redis.Client
	if len(cache) > 0 {
		client = cache[0]
	}
	return &SiteDailyStatRepository{db: db, cache: client}
}

func metricsToJSONMap(metrics stat.Metrics) datatypes.JSONMap {
	if metrics == nil {
		return datatypes.JSONMap{}
	}
	jm := make(datatypes.JSONMap, len(metrics))
	for k, v := range metrics {
		jm[k] = v
	}
	return jm
}

func jsonMapToMetrics(metrics datatypes.JSONMap) stat.Metrics {
	if metrics == nil {
		return stat.Metrics{}
	}
	result := make(stat.Metrics, len(metrics))
	for k, v := range metrics {
		switch n := v.(type) {
		case int64:
			result[k] = n
		case int:
			result[k] = int64(n)
		case float64:
			result[k] = int64(n)
		case json.Number:
			if iv, err := n.Int64(); err == nil {
				result[k] = iv
			}
		}
	}
	return result
}

func newDailyStatView(e *SiteDailyStatEntity) stat.DailyStatView {
	metrics := jsonMapToMetrics(e.Metrics)
	return stat.DailyStatView{
		StatDate:            e.StatDate,
		TotalUserCount:      metrics[stat.MetricTotalUserCount],
		TotalReviewCount:    metrics[stat.MetricTotalReviewCount],
		ActiveUserCount:     metrics[stat.MetricActiveUserCount],
		NewUserCount:        metrics[stat.MetricNewUserCount],
		NewReviewCount:      metrics[stat.MetricNewReviewCount],
		NewPointAmount:      metrics[stat.MetricNewPointAmount],
		ReviewAuthorCount:   metrics[stat.MetricReviewAuthorCount],
		ReviewedCourseTotal: metrics[stat.MetricReviewedCourseTotal],
		NewLikeCount:        metrics[stat.MetricNewLikeCount],
		NewDislikeCount:     metrics[stat.MetricNewDislikeCount],
		GeneratedAt:         e.GeneratedAt,
		UpdatedAt:           e.UpdatedAt,
	}
}

func newDailyStatEntity(s *stat.DailyStat) SiteDailyStatEntity {
	return SiteDailyStatEntity{
		StatDate:    s.StatDate,
		Metrics:     metricsToJSONMap(s.Metrics),
		GeneratedAt: s.GeneratedAt,
		UpdatedAt:   s.UpdatedAt,
	}
}

func (r *SiteDailyStatRepository) Collect(ctx context.Context, periodStart, periodEnd time.Time) (stat.Metrics, error) {
	totalUsers, err := gorm.G[UserEntity](r.db).Count(ctx, "id")
	if err != nil {
		return nil, err
	}

	totalReviews, err := gorm.G[ReviewEntity](r.db).Count(ctx, "id")
	if err != nil {
		return nil, err
	}

	activeUsers, err := gorm.G[UserEntity](r.db).
		Where("last_seen_at >= ? AND last_seen_at < ?", periodStart, periodEnd).
		Count(ctx, "id")
	if err != nil {
		return nil, err
	}

	newUsers, err := gorm.G[UserEntity](r.db).
		Where("created_at >= ? AND created_at < ?", periodStart, periodEnd).
		Count(ctx, "id")
	if err != nil {
		return nil, err
	}

	newReviews, err := gorm.G[ReviewEntity](r.db).
		Where("created_at >= ? AND created_at < ?", periodStart, periodEnd).
		Count(ctx, "id")
	if err != nil {
		return nil, err
	}

	reviewAuthors, err := gorm.G[ReviewEntity](r.db).
		Where("created_at >= ? AND created_at < ?", periodStart, periodEnd).
		Distinct("user_id").
		Count(ctx, "user_id")
	if err != nil {
		return nil, err
	}

	var pointTotal struct {
		Total int64
	}
	if err := gorm.G[UserPointRecordEntity](r.db).
		Select("COALESCE(SUM(amount), 0) AS total").
		Where("created_at >= ? AND created_at < ? AND amount > 0", periodStart, periodEnd).
		Scan(ctx, &pointTotal); err != nil {
		return nil, err
	}
	newPointAmount := pointTotal.Total

	reviewedCourses, err := gorm.G[ReviewEntity](r.db).
		Where("created_at < ?", periodEnd).
		Distinct("course_id").
		Count(ctx, "course_id")
	if err != nil {
		return nil, err
	}

	newLikes, err := gorm.G[ReviewVoteEntity](r.db).
		Where("updated_at >= ? AND updated_at < ? AND vote_type = ?", periodStart, periodEnd, 1).
		Count(ctx, "review_id")
	if err != nil {
		return nil, err
	}

	newDislikes, err := gorm.G[ReviewVoteEntity](r.db).
		Where("updated_at >= ? AND updated_at < ? AND vote_type = ?", periodStart, periodEnd, -1).
		Count(ctx, "review_id")
	if err != nil {
		return nil, err
	}

	return stat.Metrics{
		stat.MetricTotalUserCount:      totalUsers,
		stat.MetricTotalReviewCount:    totalReviews,
		stat.MetricActiveUserCount:     activeUsers,
		stat.MetricNewUserCount:        newUsers,
		stat.MetricNewReviewCount:      newReviews,
		stat.MetricNewPointAmount:      newPointAmount,
		stat.MetricReviewAuthorCount:   reviewAuthors,
		stat.MetricReviewedCourseTotal: reviewedCourses,
		stat.MetricNewLikeCount:        newLikes,
		stat.MetricNewDislikeCount:     newDislikes,
	}, nil
}

func (r *SiteDailyStatRepository) Upsert(ctx context.Context, s *stat.DailyStat) error {
	if err := gorm.G[SiteDailyStatEntity](r.db, clause.OnConflict{
		Columns: []clause.Column{{Name: "stat_date"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"metrics",
			"generated_at",
			"updated_at",
		}),
	}).Create(ctx, new(newDailyStatEntity(s))); err != nil {
		return err
	}
	cacheDelete(ctx, r.cache, cacheKey("site_daily_stat", s.StatDate.Format(time.DateOnly)))
	return nil
}

func (r *SiteDailyStatRepository) GetByDate(ctx context.Context, statDate time.Time) (*stat.DailyStatView, error) {
	key := cacheKey("site_daily_stat", statDate.Format(time.DateOnly))
	if cached, ok := cacheGetJSON[stat.DailyStatView](ctx, r.cache, key); ok {
		return cached, nil
	}

	e, err := gorm.G[SiteDailyStatEntity](r.db).Where("stat_date = ?", statDate).First(ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	v := newDailyStatView(&e)
	cacheSetJSON(ctx, r.cache, key, &v)
	return &v, nil
}

func (r *SiteDailyStatRepository) FindByDateRange(ctx context.Context, filter stat.DailyStatFilter) ([]stat.DailyStatView, error) {
	entities, err := gorm.G[SiteDailyStatEntity](r.db).
		Where("stat_date >= ? AND stat_date <= ?", filter.StartDate, filter.EndDate).
		Order(clause.OrderByColumn{
			Column: clause.Column{Table: "site_daily_stats", Name: "stat_date"},
			Desc:   true,
		}).
		Find(ctx)
	if err != nil {
		return nil, err
	}

	items := make([]stat.DailyStatView, len(entities))
	for i, e := range entities {
		items[i] = newDailyStatView(&e)
	}
	return items, nil
}

var _ stat.DailyStatCollector = (*SiteDailyStatRepository)(nil)
var _ stat.DailyStatCommandRepository = (*SiteDailyStatRepository)(nil)
var _ stat.DailyStatQuery = (*SiteDailyStatRepository)(nil)
