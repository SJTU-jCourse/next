package repository

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"jcourse/internal/domain/review"
	"jcourse/pkg/logx"
)

type ReviewVoteRepository struct {
	db    *gorm.DB
	cache *redis.Client
}

func NewReviewVoteRepository(db *gorm.DB, cache ...*redis.Client) *ReviewVoteRepository {
	var client *redis.Client
	if len(cache) > 0 {
		client = cache[0]
	}
	return &ReviewVoteRepository{db: db, cache: client}
}

func newVoteEntity(v *review.Vote) ReviewVoteEntity {
	return ReviewVoteEntity{
		ReviewID:  v.ReviewID,
		UserID:    v.UserID,
		VoteType:  v.VoteType,
		CreatedAt: v.CreatedAt,
		UpdatedAt: v.UpdatedAt,
	}
}

func newVoteDomain(e *ReviewVoteEntity) review.Vote {
	return review.Vote{
		ReviewID:  e.ReviewID,
		UserID:    e.UserID,
		VoteType:  e.VoteType,
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
	}
}

func (r *ReviewVoteRepository) FindByReviewAndUser(ctx context.Context, reviewID, userID int) (*review.Vote, error) {
	key := cacheKey("review_vote", reviewID, userID)
	if cached, ok := cacheGetJSON[review.Vote](ctx, r.cache, key); ok {
		return cached, nil
	}

	e, err := gorm.G[ReviewVoteEntity](r.db).Where("review_id = ? AND user_id = ?", reviewID, userID).First(ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	v := newVoteDomain(&e)
	cacheSetJSON(ctx, r.cache, key, &v)
	return &v, nil
}

func uniqueReviewIDs(reviewIDs []int) []int {
	ids := make([]int, 0, len(reviewIDs))
	seen := make(map[int]struct{}, len(reviewIDs))
	for _, id := range reviewIDs {
		if id == 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	return ids
}

func decodeCachedVote(value any) (review.Vote, bool) {
	data, ok := value.(string)
	if !ok {
		return review.Vote{}, false
	}
	var vote review.Vote
	if err := json.Unmarshal([]byte(data), &vote); err != nil {
		return review.Vote{}, false
	}
	return vote, true
}

func (r *ReviewVoteRepository) loadCachedVotes(
	ctx context.Context,
	ids []int,
	userID int,
	votes map[int]review.Vote,
) []int {
	keys := make([]string, len(ids))
	for i, reviewID := range ids {
		keys[i] = cacheKey("review_vote", reviewID, userID)
	}
	cached, err := r.cache.MGet(ctx, keys...).Result()
	if err != nil {
		logx.Warn(ctx, "cache access failed", "operation", "mget", "keys", keys, "err", err)
		return ids
	}
	missing := make([]int, 0, len(ids))
	for i, value := range cached {
		vote, ok := decodeCachedVote(value)
		if !ok {
			cacheDelete(ctx, r.cache, keys[i])
			missing = append(missing, ids[i])
			continue
		}
		votes[vote.ReviewID] = vote
	}
	return missing
}

func (r *ReviewVoteRepository) FindByReviewsAndUser(ctx context.Context, reviewIDs []int, userID int) (map[int]review.Vote, error) {
	votes := make(map[int]review.Vote)
	if userID == 0 {
		return votes, nil
	}
	ids := uniqueReviewIDs(reviewIDs)
	if len(ids) == 0 {
		return votes, nil
	}

	missing := ids
	if r.cache != nil {
		missing = r.loadCachedVotes(ctx, ids, userID, votes)
	}

	if len(missing) == 0 {
		return votes, nil
	}

	entities, err := gorm.G[ReviewVoteEntity](r.db).
		Where("user_id = ? AND review_id IN ?", userID, missing).
		Find(ctx)
	if err != nil {
		return nil, err
	}

	for _, entity := range entities {
		vote := newVoteDomain(&entity)
		votes[vote.ReviewID] = vote
		cacheSetJSON(ctx, r.cache, cacheKey("review_vote", vote.ReviewID, userID), &vote)
	}

	return votes, nil
}

func (r *ReviewVoteRepository) CountTodayByUser(ctx context.Context, userID int) (int64, error) {
	now := time.Now()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	return gorm.G[ReviewVoteEntity](r.db).
		Where("user_id = ? AND updated_at >= ?", userID, startOfDay).
		Count(ctx, "review_id")
}

func (r *ReviewVoteRepository) Save(ctx context.Context, v *review.Vote) error {
	e := newVoteEntity(v)
	if err := r.db.Transaction(func(tx *gorm.DB) error {
		if err := gorm.G[ReviewVoteEntity](tx, clause.OnConflict{
			Columns: []clause.Column{{Name: "review_id"}, {Name: "user_id"}},
			DoUpdates: clause.Assignments(map[string]any{
				"vote_type":  e.VoteType,
				"created_at": e.CreatedAt,
				"updated_at": e.UpdatedAt,
			}),
		}).Create(ctx, &e); err != nil {
			return err
		}
		return r.updateReviewVoteCounts(ctx, tx, v.ReviewID)
	}); err != nil {
		return err
	}
	cacheDelete(ctx, r.cache,
		cacheKey("review", v.ReviewID, "view"),
		cacheKey("review_vote", v.ReviewID, v.UserID),
	)
	return nil
}

func (r *ReviewVoteRepository) Delete(ctx context.Context, reviewID, userID int) error {
	if err := r.db.Transaction(func(tx *gorm.DB) error {
		if _, err := gorm.G[ReviewVoteEntity](tx).
			Where("review_id = ? AND user_id = ?", reviewID, userID).
			Delete(ctx); err != nil {
			return err
		}
		return r.updateReviewVoteCounts(ctx, tx, reviewID)
	}); err != nil {
		return err
	}
	cacheDelete(ctx, r.cache,
		cacheKey("review", reviewID, "view"),
		cacheKey("review_vote", reviewID, userID),
	)
	return nil
}

func (r *ReviewVoteRepository) updateReviewVoteCounts(ctx context.Context, tx *gorm.DB, reviewID int) error {
	return gorm.G[ReviewEntity](tx).Exec(ctx, `UPDATE reviews SET
		like_count = (SELECT COUNT(*) FROM review_votes WHERE review_id = ? AND vote_type = 1),
		dislike_count = (SELECT COUNT(*) FROM review_votes WHERE review_id = ? AND vote_type = -1)
		WHERE id = ?`, reviewID, reviewID, reviewID)
}

var _ review.VoteRepository = (*ReviewVoteRepository)(nil)
