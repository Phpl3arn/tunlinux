package repository

import (
	"context"

	"github.com/jmoiron/sqlx"
	"tun-linux/internal/model"
)

type PackageRepository struct {
	db *sqlx.DB
}

func NewPackageRepository(db *sqlx.DB) *PackageRepository {
	return &PackageRepository{db: db}
}

// GetAll - TUR paketleri listeleme
func (r *PackageRepository) GetAll(ctx context.Context, limit, offset int) ([]model.Package, int, error) {
	var total int
	countQuery := `SELECT COUNT(*) FROM packages WHERE build_status = 'approved'`
	
	if err := r.db.GetContext(ctx, &total, countQuery); err != nil {
		return nil, 0, err
	}

	var packages []model.Package
	query := `
		SELECT * FROM packages 
		WHERE build_status = 'approved'
		ORDER BY votes DESC, created_at DESC
		LIMIT $1 OFFSET $2
	`
	
	if err := r.db.SelectContext(ctx, &packages, query, limit, offset); err != nil {
		return nil, 0, err
	}
	
	return packages, total, nil
}

// GetByName - Paket detayı
func (r *PackageRepository) GetByName(ctx context.Context, name string) (*model.Package, error) {
	var pkg model.Package
	query := `SELECT * FROM packages WHERE name = $1`
	
	if err := r.db.GetContext(ctx, &pkg, query, name); err != nil {
		return nil, err
	}
	
	return &pkg, nil
}

// Create - Paket gön derme
func (r *PackageRepository) Create(ctx context.Context, pkg *model.Package) error {
	query := `
		INSERT INTO packages (name, version, description, category, pkgbuild_url, source_url, checksum_sha256, gpg_signature, maintainer_id, build_status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`
	
	return r.db.GetContext(ctx, pkg, query,
		pkg.Name, pkg.Version, pkg.Description, pkg.Category, pkg.PkgbuildURL,
		pkg.SourceURL, pkg.ChecksumSHA256, pkg.GPGSignature, pkg.MaintainerID, "pending",
	)
}

// UpdateStatus - Paket durumunu güncelle
func (r *PackageRepository) UpdateStatus(ctx context.Context, packageID string, status string) error {
	query := `UPDATE packages SET build_status = $1, updated_at = NOW() WHERE id = $2`
	
	_, err := r.db.ExecContext(ctx, query, status, packageID)
	return err
}

// UpdateVotes - Paket oylaması
func (r *PackageRepository) UpdateVotes(ctx context.Context, packageID string, delta int) error {
	query := `UPDATE packages SET votes = votes + $1, updated_at = NOW() WHERE id = $2`
	
	_, err := r.db.ExecContext(ctx, query, delta, packageID)
	return err
}
