package repository

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"jcourse/internal/domain/point"
)

func newPointTransferEntity(t *point.Transfer) PointTransferEntity {
	return PointTransferEntity{
		ID:              t.ID,
		SenderUserID:    t.SenderUserID,
		RecipientUserID: t.RecipientUserID,
		Amount:          t.Amount,
		Fee:             t.Fee,
		FeePayer:        string(t.FeePayer),
		SenderDelta:     t.SenderDelta,
		RecipientDelta:  t.RecipientDelta,
		CreatedAt:       t.CreatedAt,
	}
}

func newPointRecordEntity(r point.Record) UserPointRecordEntity {
	return UserPointRecordEntity{
		ID:          r.ID,
		UserID:      r.UserID,
		Reason:      string(r.Reason),
		Amount:      r.Amount,
		Description: r.Description,
		CreatedAt:   r.CreatedAt,
	}
}

func (r *PointRepository) CreateTransfer(ctx context.Context, t *point.Transfer, senderRecord point.Record, recipientRecord point.Record) error {
	if err := r.db.Transaction(func(tx *gorm.DB) error {
		if _, err := gorm.G[UserEntity](tx, clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", t.SenderUserID).
			Take(ctx); err != nil {
			return err
		}

		var balance struct {
			Total int64
		}
		if err := gorm.G[UserPointRecordEntity](tx).
			Where("user_id = ?", t.SenderUserID).
			Select("COALESCE(SUM(amount), 0) AS total").
			Scan(ctx, &balance); err != nil {
			return err
		}
		if balance.Total+int64(t.SenderDelta) < 0 {
			return point.ErrInsufficientBalance
		}

		transferEntity := newPointTransferEntity(t)
		if err := gorm.G[PointTransferEntity](tx).Create(ctx, &transferEntity); err != nil {
			return err
		}
		t.ID = transferEntity.ID

		if err := gorm.G[UserPointRecordEntity](tx).Create(ctx, new(newPointRecordEntity(senderRecord))); err != nil {
			return err
		}
		return gorm.G[UserPointRecordEntity](tx).Create(ctx, new(newPointRecordEntity(recipientRecord)))
	}); err != nil {
		return err
	}
	cacheDelete(ctx, r.cache,
		cacheKey("point", t.SenderUserID, "sum"),
		cacheKey("point", t.RecipientUserID, "sum"),
	)
	return nil
}

var _ point.TransferRepository = (*PointRepository)(nil)
