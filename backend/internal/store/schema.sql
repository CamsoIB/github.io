CREATE TABLE IF NOT EXISTS resources (
  id BIGSERIAL PRIMARY KEY,
  title TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  author TEXT NOT NULL DEFAULT '',
  type TEXT NOT NULL CHECK (type IN ('book','exam','course','other')),
  subject TEXT NOT NULL DEFAULT '',
  level TEXT NOT NULL DEFAULT '',
  year INTEGER NOT NULL DEFAULT 0,
  file_url TEXT NOT NULL,
  uploader_id BIGINT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS resources_search_idx ON resources USING GIN (to_tsvector('simple', title || ' ' || author || ' ' || description || ' ' || subject));
CREATE INDEX IF NOT EXISTS resources_filters_idx ON resources(type, subject, level, created_at DESC);
CREATE TABLE IF NOT EXISTS favorites (user_id BIGINT NOT NULL, resource_id BIGINT NOT NULL REFERENCES resources(id) ON DELETE CASCADE, created_at TIMESTAMPTZ NOT NULL DEFAULT now(), PRIMARY KEY(user_id,resource_id));
CREATE TABLE IF NOT EXISTS views (id BIGSERIAL PRIMARY KEY, user_id BIGINT NOT NULL, resource_id BIGINT NOT NULL REFERENCES resources(id) ON DELETE CASCADE, viewed_at TIMESTAMPTZ NOT NULL DEFAULT now());
CREATE INDEX IF NOT EXISTS views_user_idx ON views(user_id,viewed_at DESC);
