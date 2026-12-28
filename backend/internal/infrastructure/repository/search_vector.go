package repository

import (
	"context"
	"fmt"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const preferredChineseSearchConfig = "jiebacfg"
const fallbackSearchConfig = "simple"

type pgTSConfigEntity struct {
	CfgName string `gorm:"column:cfgname"`
}

func (pgTSConfigEntity) TableName() string {
	return "pg_ts_config"
}

func SearchConfig(db *gorm.DB) string {
	configs, err := gorm.G[pgTSConfigEntity](db).
		Select("cfgname").
		Where("cfgname = ?", preferredChineseSearchConfig).
		Limit(1).
		Find(context.Background())
	if err == nil && len(configs) > 0 {
		return preferredChineseSearchConfig
	}
	return fallbackSearchConfig
}

func searchQuery(q string) string {
	return strings.TrimSpace(q)
}

func applySearchVectorFilter[T any](db gorm.ChainInterface[T], config, column, q string) gorm.ChainInterface[T] {
	query := searchQuery(q)
	if query == "" {
		return db
	}
	return db.Where(column+" @@ websearch_to_tsquery(?::regconfig, ?)", config, query)
}

func applySearchVectorOrNameChainFilter[T any](db gorm.ChainInterface[T], config, vectorColumn, nameColumn, q string) gorm.ChainInterface[T] {
	query := searchQuery(q)
	if query == "" {
		return db
	}
	nameLike := "%" + query + "%"
	condition := fmt.Sprintf("(%s @@ websearch_to_tsquery(?::regconfig, ?) OR %s ILIKE ?)", vectorColumn, nameColumn)
	return db.Where(condition, config, query, nameLike)
}

func applyCourseSearchChainFilter[T any](db gorm.ChainInterface[T], config, q string) gorm.ChainInterface[T] {
	query := searchQuery(q)
	if query == "" {
		return db
	}
	nameLike := "%" + query + "%"
	codeLike := "%" + query + "%"
	return db.Where(
		`(courses.search_vector @@ websearch_to_tsquery(?::regconfig, ?)
			OR courses.code ILIKE ?
			OR courses.name ILIKE ?)`,
		config,
		query,
		codeLike,
		nameLike,
	)
}

func searchRankOrder(column string, q string) string {
	query := searchQuery(q)
	if query == "" {
		return ""
	}
	return "ts_rank(" + column + ", websearch_to_tsquery(?::regconfig, ?)) DESC"
}

func TeacherSearchVectorExpr(config, code, searchName string) clause.Expr {
	return clause.Expr{
		SQL: `
			setweight(to_tsvector('simple', coalesce(?, '')), 'A') ||
			setweight(to_tsvector(?::regconfig, coalesce(?, '')), 'A')
		`,
		Vars: []any{code, config, searchName},
	}
}

func RefreshCourseSearchVectors(db *gorm.DB, semesters ...string) error {
	return refreshCourseSearchVectors(db.Statement.Context, db, SearchConfig(db), semesters...)
}

func refreshCourseSearchVectors(ctx context.Context, db *gorm.DB, config string, semesters ...string) error {
	query := `
		UPDATE courses AS c
		SET search_vector =
			setweight(to_tsvector(?::regconfig, coalesce(c.name, '')), 'A') ||
			setweight(to_tsvector('simple', coalesce(c.code, '')), 'A') ||
			setweight(to_tsvector(?::regconfig, coalesce(t.name, '')), 'B')
		FROM teachers AS t
		WHERE c.main_teacher_id = t.id
	`
	args := []any{config, config}
	if len(semesters) > 0 {
		query += "\n\t\tAND c.last_semester IN ?"
		args = append(args, semesters)
	}
	return gorm.G[CourseEntity](db).Exec(ctx, query, args...)
}

func RefreshReviewSearchVectors(db *gorm.DB) error {
	config := SearchConfig(db)
	return gorm.G[ReviewEntity](db).Exec(context.Background(), `
		UPDATE reviews
		SET search_vector =
			setweight(to_tsvector(?::regconfig, coalesce(content, '')), 'A')
	`, config)
}

func refreshReviewSearchVector(ctx context.Context, tx *gorm.DB, config string, reviewID int) error {
	return gorm.G[ReviewEntity](tx).Exec(ctx, `
		UPDATE reviews
		SET search_vector =
			setweight(to_tsvector(?::regconfig, coalesce(content, '')), 'A')
		WHERE id = ?
	`, config, reviewID)
}
