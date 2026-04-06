package model

// User - Sistem kullanıcısı
type User struct {
	ID           string `json:"id" db:"id"`
	Username     string `json:"username" db:"username"`
	Email        string `json:"email" db:"email"`
	PasswordHash string `json:"-" db:"password_hash"`
	Role         string `json:"role" db:"role"`
	GPGKey       *string `json:"gpg_key,omitempty" db:"gpg_key"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

// Package - TUR paketi
type Package struct {
	ID            string     `json:"id" db:"id"`
	Name          string     `json:"name" db:"name"`
	Version       string     `json:"version" db:"version"`
	Description   string     `json:"description" db:"description"`
	Category      string     `json:"category" db:"category"`
	PkgbuildURL   string     `json:"pkgbuild_url" db:"pkgbuild_url"`
	SourceURL     *string    `json:"source_url" db:"source_url"`
	ChecksumSHA256 *string   `json:"checksum_sha256" db:"checksum_sha256"`
	GPGSignature  *string    `json:"gpg_signature" db:"gpg_signature"`
	MaintainerID  *string    `json:"maintainer_id" db:"maintainer_id"`
	Votes         int        `json:"votes" db:"votes"`
	OutOfDate     bool       `json:"out_of_date" db:"out_of_date"`
	BuildStatus   string     `json:"build_status" db:"build_status"`
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at" db:"updated_at"`
}
