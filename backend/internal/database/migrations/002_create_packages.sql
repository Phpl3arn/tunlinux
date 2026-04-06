-- 002_create_packages.sql
-- TUR Paket Deposu (AUR benzeri sistem)

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    username VARCHAR(50) NOT NULL UNIQUE,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role VARCHAR(20) DEFAULT 'user',
    gpg_key TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_users_username ON users(username);
CREATE INDEX idx_users_email ON users(email);

CREATE TABLE packages (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) NOT NULL UNIQUE,
    version VARCHAR(30) NOT NULL,
    description TEXT NOT NULL,
    category VARCHAR(80) NOT NULL,
    pkgbuild_url TEXT NOT NULL,
    source_url TEXT,
    checksum_sha256 CHAR(64),
    gpg_signature TEXT,
    maintainer_id UUID REFERENCES users(id),
    votes INTEGER DEFAULT 0,
    out_of_date BOOLEAN DEFAULT false,
    build_status VARCHAR(20) DEFAULT 'pending',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_packages_name ON packages(name);
CREATE INDEX idx_packages_status ON packages(build_status);
CREATE INDEX idx_packages_category ON packages(category);
