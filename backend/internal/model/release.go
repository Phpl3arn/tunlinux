package model

// Release - ISO Sürümü
type Release struct {
	ID           string    `json:"id" db:"id"`
	Version      string    `json:"version" db:"version"`
	Codename     *string   `json:"codename" db:"codename"`
	ISOFilename  string    `json:"iso_filename" db:"iso_filename"`
	ISOSize      int64     `json:"iso_size" db:"iso_size"`
	SHA256       string    `json:"sha256" db:"sha256"`
	SHA512       *string   `json:"sha512" db:"sha512"`
	GPGSignature string    `json:"gpg_signature" db:"gpg_signature"`
	ReleaseDate  string    `json:"release_date" db:"release_date"`
	IsLatest     bool      `json:"is_latest" db:"is_latest"`
	Changelog    *string   `json:"changelog" db:"changelog"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

// Mirror - İndirme Mirror'ı
type Mirror struct {
	ID         string     `json:"id" db:"id"`
	Name       string     `json:"name" db:"name"`
	BaseURL    string     `json:"base_url" db:"base_url"`
	Country    string     `json:"country" db:"country"`
	Protocol   string     `json:"protocol" db:"protocol"`
	IsActive   bool       `json:"is_active" db:"is_active"`
	LastSync   *time.Time `json:"last_sync" db:"last_sync"`
	SpeedScore int        `json:"speed_score" db:"speed_score"`
	CreatedAt  time.Time  `json:"created_at" db:"created_at"`
}

// Advisory - Güvenlik Danışmanlığı
type Advisory struct {
	ID           string    `json:"id" db:"id"`
	AdvisoryID   string    `json:"advisory_id" db:"advisory_id"`
	Title        string    `json:"title" db:"title"`
	Severity     string    `json:"severity" db:"severity"`
	AffectedPkg  string    `json:"affected_pkg" db:"affected_pkg"`
	FixedVersion *string   `json:"fixed_version" db:"fixed_version"`
	CVEIDs       []string  `json:"cve_ids" db:"cve_ids"`
	Description  string    `json:"description" db:"description"`
	Workaround   *string   `json:"workaround" db:"workaround"`
	PublishedAt  time.Time `json:"published_at" db:"published_at"`
	UpdatedAt    *time.Time `json:"updated_at" db:"updated_at"`
}
