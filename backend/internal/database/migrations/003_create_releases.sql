-- 003_create_releases.sql
-- ISO Surum ve Mirror Yönetimi

CREATE TABLE releases (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    version VARCHAR(30) NOT NULL UNIQUE,
    codename VARCHAR(50),
    iso_filename VARCHAR(200) NOT NULL,
    iso_size BIGINT NOT NULL,
    sha256 CHAR(64) NOT NULL,
    sha512 CHAR(128),
    gpg_signature TEXT NOT NULL,
    release_date DATE NOT NULL,
    is_latest BOOLEAN DEFAULT false,
    changelog TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_releases_version ON releases(version);
CREATE INDEX idx_releases_latest ON releases(is_latest);

CREATE TABLE mirrors (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) NOT NULL,
    base_url TEXT NOT NULL,
    country CHAR(2) NOT NULL,
    protocol VARCHAR(10) DEFAULT 'https',
    is_active BOOLEAN DEFAULT true,
    last_sync TIMESTAMPTZ,
    speed_score INTEGER DEFAULT 50,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_mirrors_country ON mirrors(country);
CREATE INDEX idx_mirrors_active ON mirrors(is_active);
