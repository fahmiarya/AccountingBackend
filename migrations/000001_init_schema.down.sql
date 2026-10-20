-- Rollback Initial Schema Migration

DROP TABLE IF EXISTS idempotency_keys CASCADE;
DROP TABLE IF EXISTS journals CASCADE;
DROP TABLE IF EXISTS transactions CASCADE;
DROP TABLE IF EXISTS accounts CASCADE;
