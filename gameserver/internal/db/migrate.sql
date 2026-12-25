CREATE TABLE IF NOT EXISTS schema_migrations (
  version TEXT PRIMARY KEY,
  applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS game_scores (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  game_id TEXT NOT NULL,
  user_id UUID NOT NULL,
  username TEXT NOT NULL DEFAULT '',
  score INT NOT NULL CHECK (score >= 0),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS game_scores_game_score_idx
  ON game_scores (game_id, score DESC, created_at ASC);

CREATE INDEX IF NOT EXISTS game_scores_user_game_idx
  ON game_scores (user_id, game_id, score DESC);

CREATE TABLE IF NOT EXISTS manila_rooms (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  code TEXT NOT NULL UNIQUE,
  host_user_id UUID NOT NULL,
  status TEXT NOT NULL DEFAULT 'open',
  max_players INT NOT NULL DEFAULT 5 CHECK (max_players BETWEEN 3 AND 5),
  is_private BOOLEAN NOT NULL DEFAULT false,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS manila_rooms_status_idx ON manila_rooms (status, updated_at DESC);

CREATE TABLE IF NOT EXISTS manila_match_results (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  room_id UUID REFERENCES manila_rooms(id) ON DELETE SET NULL,
  room_code TEXT,
  finished_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS manila_match_result_players (
  match_id UUID NOT NULL REFERENCES manila_match_results(id) ON DELETE CASCADE,
  user_id UUID NOT NULL,
  username TEXT NOT NULL,
  rank INT NOT NULL CHECK (rank >= 1),
  fortune INT NOT NULL,
  PRIMARY KEY (match_id, user_id)
);

CREATE INDEX IF NOT EXISTS manila_match_results_finished_idx
  ON manila_match_results (finished_at DESC);

CREATE TABLE IF NOT EXISTS houzhang_rooms (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  code TEXT NOT NULL UNIQUE,
  host_user_id UUID NOT NULL,
  status TEXT NOT NULL DEFAULT 'open',
  is_private BOOLEAN NOT NULL DEFAULT false,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS houzhang_match_results (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  room_id UUID REFERENCES houzhang_rooms(id) ON DELETE SET NULL,
  room_code TEXT,
  finished_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS houzhang_match_result_players (
  match_id UUID NOT NULL REFERENCES houzhang_match_results(id) ON DELETE CASCADE,
  user_id UUID NOT NULL,
  username TEXT NOT NULL,
  rank INT NOT NULL CHECK (rank >= 1),
  score INT NOT NULL,
  cash INT NOT NULL,
  renqing INT NOT NULL,
  PRIMARY KEY (match_id, user_id)
);

INSERT INTO schema_migrations (version) VALUES ('001_init')
ON CONFLICT DO NOTHING;

CREATE TABLE IF NOT EXISTS users (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  username TEXT NOT NULL,
  avatar_url TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS user_identities (
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  provider TEXT NOT NULL,
  provider_user_id TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (provider, provider_user_id),
  UNIQUE (user_id, provider)
);

CREATE INDEX IF NOT EXISTS user_identities_user_idx ON user_identities (user_id);

INSERT INTO schema_migrations (version) VALUES ('002_game_users')
ON CONFLICT DO NOTHING;

CREATE UNIQUE INDEX IF NOT EXISTS users_username_uidx ON users (username);

ALTER TABLE houzhang_rooms ADD COLUMN IF NOT EXISTS max_players INT NOT NULL DEFAULT 4;
ALTER TABLE houzhang_rooms ADD COLUMN IF NOT EXISTS rounds INT NOT NULL DEFAULT 10;

INSERT INTO schema_migrations (version) VALUES ('003_game_profile_hz_options')
ON CONFLICT DO NOTHING;
