package repository

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"jcourse/internal/domain/point"
)

func newPointRewardEntity(r *point.Reward) PointRewardEntity {
	return PointRewardEntity{
		ID:          r.ID,
		UserID:      r.UserID,
		Reason:      string(r.Reason),
		Amount:      r.Amount,
		SourceType:  r.SourceType,
		SourceKey:   r.SourceKey,
		Description: r.Description,
		Status:      string(r.Status),
		CreatedAt:   r.CreatedAt,
		GrantedAt:   r.GrantedAt,
	}
}

func newPointRewardDomain(e *PointRewardEntity) point.Reward {
	return point.Reward{
		ID:          e.ID,
		UserID:      e.UserID,
		Reason:      point.RewardReason(e.Reason),
		Amount:      e.Amount,
		SourceType:  e.SourceType,
		SourceKey:   e.SourceKey,
		Description: e.Description,
		Status:      point.RewardStatus(e.Status),
		CreatedAt:   e.CreatedAt,
		GrantedAt:   e.GrantedAt,
	}
}

func (r *PointRepository) GrantReward(ctx context.Context, rewardID int, now time.Time) error {
	var userID int
	if err := r.db.Transaction(func(tx *gorm.DB) error {
		entity, err := gorm.G[PointRewardEntity](tx, clause.Locking{Strength: "UPDATE"}).Where("id = ?", rewardID).Take(ctx)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil
			}
			return err
		}
		userID = entity.UserID

		reward := newPointRewardDomain(&entity)
		if reward.Status == point.RewardStatusGranted || reward.Status == point.RewardStatusCanceled {
			return nil
		}

		if err := gorm.G[UserPointRecordEntity](tx).Create(ctx, new(newPointRecordEntity(reward.GrantRecord(now)))); err != nil {
			return err
		}

		_, err = gorm.G[PointRewardEntity](tx).
			Where("id = ?", rewardID).
			Set(clause.Assignments(map[string]any{
				"status":     string(point.RewardStatusGranted),
				"granted_at": now,
			})).
			Update(ctx)
		return err
	}); err != nil {
		return err
	}
	if userID != 0 {
		cacheDelete(ctx, r.cache, cacheKey("point", userID, "sum"))
	}
	return nil
}

func (r *PointRepository) RevokeRewardsBySources(ctx context.Context, sources []point.RewardSource, now time.Time) error {
	if len(sources) == 0 {
		return nil
	}
	userIDs := map[int]struct{}{}
	if err := r.db.Transaction(func(tx *gorm.DB) error {
		for _, source := range sources {
			entities, err := gorm.G[PointRewardEntity](tx, clause.Locking{Strength: "UPDATE"}).
				Where("user_id = ? AND reason = ? AND source_type = ? AND source_key = ?", source.UserID, string(source.Reason), source.SourceType, source.SourceKey).
				Find(ctx)
			if err != nil {
				return err
			}

			for _, entity := range entities {
				reward := newPointRewardDomain(&entity)
				switch reward.Status {
				case point.RewardStatusCanceled:
					continue
				case point.RewardStatusPending:
					if _, err := gorm.G[PointRewardEntity](tx).
						Where("id = ?", reward.ID).
						Update(ctx, "status", string(point.RewardStatusCanceled)); err != nil {
						return err
					}
				case point.RewardStatusGranted:
					if err := gorm.G[UserPointRecordEntity](tx).Create(ctx, new(newPointRecordEntity(reward.RevokeRecord(now)))); err != nil {
						return err
					}
					if _, err := gorm.G[PointRewardEntity](tx).
						Where("id = ?", reward.ID).
						Update(ctx, "status", string(point.RewardStatusCanceled)); err != nil {
						return err
					}
				}
				userIDs[reward.UserID] = struct{}{}
			}
		}
		return nil
	}); err != nil {
		return err
	}

	keys := make([]string, 0, len(userIDs))
	for userID := range userIDs {
		keys = append(keys, cacheKey("point", userID, "sum"))
	}
	cacheDelete(ctx, r.cache, keys...)
	return nil
}

var _ point.RewardRepository = (*PointRepository)(nil)
