package repository

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"jcourse/internal/domain/announcement"
)

type AnnouncementRepository struct {
	db *gorm.DB
}

func NewAnnouncementRepository(db *gorm.DB) *AnnouncementRepository {
	return &AnnouncementRepository{db: db}
}

func newAnnouncementDomain(e *AnnouncementEntity) announcement.Announcement {
	return announcement.Announcement{
		ID:        e.ID,
		Title:     e.Title,
		Body:      e.Body,
		Priority:  e.Priority,
		ShowStart: e.ShowStart,
		ShowEnd:   e.ShowEnd,
		LinkURL:   e.LinkURL,
		LinkTitle: e.LinkTitle,
		CreatedAt: e.CreatedAt,
	}
}

func newAnnouncementView(e *AnnouncementEntity) announcement.AnnouncementView {
	return announcement.AnnouncementView{
		ID:        e.ID,
		Title:     e.Title,
		Body:      e.Body,
		Priority:  e.Priority,
		ShowStart: e.ShowStart,
		ShowEnd:   e.ShowEnd,
		LinkURL:   e.LinkURL,
		LinkTitle: e.LinkTitle,
		CreatedAt: e.CreatedAt,
	}
}

func newAnnouncementEntity(d *announcement.Announcement) AnnouncementEntity {
	return AnnouncementEntity{
		ID:        d.ID,
		Title:     d.Title,
		Body:      d.Body,
		Priority:  d.Priority,
		ShowStart: d.ShowStart,
		ShowEnd:   d.ShowEnd,
		LinkURL:   d.LinkURL,
		LinkTitle: d.LinkTitle,
		CreatedAt: d.CreatedAt,
	}
}

func (r *AnnouncementRepository) FindActive(ctx context.Context) ([]announcement.AnnouncementView, error) {
	now := time.Now()
	entities, err := gorm.G[AnnouncementEntity](r.db).
		Where("show_start <= ? AND show_end >= ?", now, now).
		Order("priority DESC, created_at DESC").
		Find(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]announcement.AnnouncementView, len(entities))
	for i, e := range entities {
		result[i] = newAnnouncementView(&e)
	}
	return result, nil
}

func (r *AnnouncementRepository) FindAll(ctx context.Context) ([]announcement.AnnouncementView, error) {
	entities, err := gorm.G[AnnouncementEntity](r.db).
		Order("priority DESC, created_at DESC, id DESC").
		Find(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]announcement.AnnouncementView, len(entities))
	for i, e := range entities {
		result[i] = newAnnouncementView(&e)
	}
	return result, nil
}

func (r *AnnouncementRepository) GetByID(ctx context.Context, id int) (*announcement.Announcement, error) {
	e, err := gorm.G[AnnouncementEntity](r.db).Where("id = ?", id).Take(ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return new(newAnnouncementDomain(&e)), nil
}

func (r *AnnouncementRepository) Create(ctx context.Context, item *announcement.Announcement) error {
	e := newAnnouncementEntity(item)
	if err := gorm.G[AnnouncementEntity](r.db).Create(ctx, &e); err != nil {
		return err
	}
	item.ID = e.ID
	item.CreatedAt = e.CreatedAt
	return nil
}

func (r *AnnouncementRepository) Update(ctx context.Context, item *announcement.Announcement) error {
	e := newAnnouncementEntity(item)
	rows, err := gorm.G[AnnouncementEntity](r.db).
		Where("id = ?", item.ID).
		Set(clause.Assignments(map[string]any{
			"title":      e.Title,
			"body":       e.Body,
			"priority":   e.Priority,
			"show_start": e.ShowStart,
			"show_end":   e.ShowEnd,
			"link_url":   e.LinkURL,
			"link_title": e.LinkTitle,
		})).
		Update(ctx)
	if err != nil {
		return err
	}
	if rows == 0 {
		return announcement.ErrAnnouncementNotFound
	}
	return nil
}

func (r *AnnouncementRepository) Delete(ctx context.Context, id int) (bool, error) {
	rows, err := gorm.G[AnnouncementEntity](r.db).Where("id = ?", id).Delete(ctx)
	if err != nil {
		return false, err
	}
	return rows > 0, nil
}

var _ announcement.AnnouncementRepository = (*AnnouncementRepository)(nil)
