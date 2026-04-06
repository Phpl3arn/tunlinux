-- 004_create_advisories.sql
-- Güvenlik Danışmanlıkları (Arch ASA benzeri)

CREATE TABLE advisories (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    advisory_id VARCHAR(20) NOT NULL UNIQUE,
    title VARCHAR(200) NOT NULL,
    severity VARCHAR(10) NOT NULL,
    affected_pkg VARCHAR(100) NOT NULL,
    fixed_version VARCHAR(30),
    cve_ids TEXT[],
    description TEXT NOT NULL,
    workaround TEXT,
    published_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ
);

CREATE INDEX idx_advisories_severity ON advisories(severity);
CREATE INDEX idx_advisories_affected ON advisories(affected_pkg);
CREATE INDEX idx_advisories_advisory_id ON advisories(advisory_id);
