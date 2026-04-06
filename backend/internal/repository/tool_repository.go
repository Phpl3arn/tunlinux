package repository

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
	"tun-linux/internal/model"
)

type ToolRepository struct {
	db *sqlx.DB
}

func NewToolRepository(db *sqlx.DB) *ToolRepository {
	return &ToolRepository{db: db}
}

// GetAll - Araçları getir (sayfalama ve filtreleme ile)
func (r *ToolRepository) GetAll(ctx context.Context, category, search string, limit, offset int) ([]model.Tool, int, error) {
	countQuery := `SELECT COUNT(*) FROM tools WHERE is_active = true`
	dataQuery := `SELECT * FROM tools WHERE is_active = true`
	var args []interface{}
	argIdx := 1

	if category != "" {
		countQuery += fmt.Sprintf(` AND category = $%d`, argIdx)
		dataQuery += fmt.Sprintf(` AND category = $%d`, argIdx)
		args = append(args, category)
		argIdx++
	}

	if search != "" {
		countQuery += fmt.Sprintf(` AND (name ILIKE $%d OR description ILIKE $%d)`, argIdx, argIdx)
		dataQuery += fmt.Sprintf(` AND (name ILIKE $%d OR description ILIKE $%d)`, argIdx, argIdx)
		args = append(args, "%"+search+"%")
		argIdx++
	}

	// Count
	var total int
	if err := r.db.GetContext(ctx, &total, countQuery, args...); err != nil {
		return nil, 0, err
	}

	// Data
	dataQuery += fmt.Sprintf(` ORDER BY votes DESC LIMIT $%d OFFSET $%d`, argIdx, argIdx+1)
	args = append(args, limit, offset)

	var tools []model.Tool
	if err := r.db.SelectContext(ctx, &tools, dataQuery, args...); err != nil {
		return nil, 0, err
	}

	return tools, total, nil
}

// GetBySlug - Tek araç getir
func (r *ToolRepository) GetBySlug(ctx context.Context, slug string) (*model.Tool, error) {
	var tool model.Tool
	query := `SELECT * FROM tools WHERE slug = $1 AND is_active = true`
	
	if err := r.db.GetContext(ctx, &tool, query, slug); err != nil {
		return nil, err
	}
	
	return &tool, nil
}

// GetCategories - Kategorileri getir
func (r *ToolRepository) GetCategories(ctx context.Context) ([]model.Category, error) {
	var categories []model.Category
	query := `SELECT id, name, slug, repo_url, tool_count, created_at FROM categories ORDER BY name`
	
	if err := r.db.SelectContext(ctx, &categories, query); err != nil {
		return nil, err
	}
	
	return categories, nil
}

// Create - Yeni araç ekle
func (r *ToolRepository) Create(ctx context.Context, tool *model.Tool) error {
	query := `
		INSERT INTO tools (name, slug, category, url, description, description_en, description_ar, description_ru, tun_repo, votes, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`
	
	return r.db.GetContext(ctx, tool, query,
		tool.Name, tool.Slug, tool.Category, tool.URL, tool.Description,
		tool.DescriptionEN, tool.DescriptionAR, tool.DescriptionRU, tool.TunRepo, tool.Votes, tool.IsActive,
	)
}

// UpdateVotes - Oy sayısını güncelle
func (r *ToolRepository) UpdateVotes(ctx context.Context, toolID string, delta int) error {
	query := `UPDATE tools SET votes = votes + $1, updated_at = NOW() WHERE id = $2`
	
	_, err := r.db.ExecContext(ctx, query, delta, toolID)
	return err
}
