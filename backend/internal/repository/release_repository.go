package repository

import (
	"context"

	"github.com/jmoiron/sqlx"
	"tun-linux/internal/model"
)

type ReleaseRepository struct {
	db *sqlx.DB
}

func NewReleaseRepository(db *sqlx.DB) *ReleaseRepository {
	return &ReleaseRepository{db: db}
}

// GetLatest - Son sürümü getir
func (r *ReleaseRepository) GetLatest(ctx context.Context) (*model.Release, error) {
	var release model.Release
	query := `SELECT * FROM releases WHERE is_latest = true LIMIT 1`
	
	if err := r.db.GetContext(ctx, &release, query); err != nil {
		return nil, err
	}
	
	return &release, nil
}

// GetAll - Tüm sürümleri listele
func (r *ReleaseRepository) GetAll(ctx context.Context, limit, offset int) ([]model.Release, int, error) {
	var total int
	if err := r.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM releases`); err != nil {
		return nil, 0, err
	}

	var releases []model.Release
	query := `
		SELECT * FROM releases
		ORDER BY release_date DESC
		LIMIT $1 OFFSET $2
	`
	
	if err := r.db.SelectContext(ctx, &releases, query, limit, offset); err != nil {
		return nil, 0, err
	}
	
	return releases, total, nil
}

// Create - Yeni sürüm ekle
func (r *ReleaseRepository) Create(ctx context.Context, release *model.Release) error {
	// Önceki latest'i unchecked et
	_, _ = r.db.ExecContext(ctx, `UPDATE releases SET is_latest = false`)
	
	query := `
		INSERT INTO releases (version, codename, iso_filename, iso_size, sha256, sha512, gpg_signature, release_date, is_latest, changelog, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NOW())
		RETURNING id, created_at
	`
	
	return r.db.GetContext(ctx, release, query,
		release.Version, release.Codename, release.ISOFilename, release.ISOSize,
		release.SHA256, release.SHA512, release.GPGSignature, release.ReleaseDate, true, release.Changelog,
	)
}

// GetMirrors - Mirror listesi
func (r *ReleaseRepository) GetMirrors(ctx context.Context) ([]model.Mirror, error) {
	var mirrors []model.Mirror
	query := `SELECT * FROM mirrors WHERE is_active = true ORDER BY speed_score DESC`
	
	if err := r.db.SelectContext(ctx, &mirrors, query); err != nil {
		return nil, err
	}
	
	return mirrors, nil
}

// GetMirrorsByCountry - Ülkeye göre mirror
func (r *ReleaseRepository) GetMirrorsByCountry(ctx context.Context, country string) ([]model.Mirror, error) {
	var mirrors []model.Mirror
	query := `SELECT * FROM mirrors WHERE is_active = true AND country = $1 ORDER BY speed_score DESC`
	
	if err := r.db.SelectContext(ctx, &mirrors, query, country); err != nil {
		return nil, err
	}
	
	return mirrors, nil
}
