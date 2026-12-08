-- Tutto3D Products Schema for Supabase PostgreSQL
-- Safe to run multiple times (idempotent)

CREATE TABLE IF NOT EXISTS products (
    id                TEXT PRIMARY KEY,
    slug              TEXT NOT NULL UNIQUE,
    name              TEXT NOT NULL,
    tagline           TEXT NOT NULL DEFAULT '',
    description       TEXT NOT NULL DEFAULT '',
    category          TEXT NOT NULL,
    category_short    TEXT NOT NULL DEFAULT '',
    price             NUMERIC(12, 2) NOT NULL DEFAULT 0,
    currency          TEXT NOT NULL DEFAULT 'ARS',
    installments_text TEXT NOT NULL DEFAULT '',
    image             TEXT NOT NULL DEFAULT '',
    gallery_images    JSONB NOT NULL DEFAULT '[]'::jsonb,
    dimensions        JSONB NOT NULL DEFAULT '{}'::jsonb,
    specs             JSONB NOT NULL DEFAULT '{}'::jsonb,
    finishes          JSONB NOT NULL DEFAULT '[]'::jsonb,
    stock_status      TEXT NOT NULL DEFAULT 'in_stock' CHECK (stock_status IN ('in_stock', 'made_to_order')),
    stock_text        TEXT NOT NULL DEFAULT '',
    featured          BOOLEAN NOT NULL DEFAULT FALSE,
    is_hero           BOOLEAN NOT NULL DEFAULT FALSE,
    is_paused         BOOLEAN NOT NULL DEFAULT FALSE,
    rating            DOUBLE PRECISION NOT NULL DEFAULT 5.0,
    reviews_count     INTEGER NOT NULL DEFAULT 0,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE products ADD COLUMN IF NOT EXISTS is_hero BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE products ADD COLUMN IF NOT EXISTS is_paused BOOLEAN NOT NULL DEFAULT FALSE;

CREATE INDEX IF NOT EXISTS idx_products_category ON products (category);
CREATE INDEX IF NOT EXISTS idx_products_featured ON products (featured);
CREATE INDEX IF NOT EXISTS idx_products_stock_status ON products (stock_status);

CREATE OR REPLACE FUNCTION set_products_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_products_updated_at ON products;
CREATE TRIGGER trg_products_updated_at
    BEFORE UPDATE ON products
    FOR EACH ROW
    EXECUTE FUNCTION set_products_updated_at();
