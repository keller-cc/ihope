-- Runs only on first Postgres volume init. Existing volumes: gameserver EnsureDatabase.
SELECT 'CREATE DATABASE ihope_games'
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'ihope_games')\gexec
