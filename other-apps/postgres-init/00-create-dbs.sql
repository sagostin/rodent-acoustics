-- Runs once on first Postgres boot (empty data volume only).
-- Creates one database per app; all owned by the rodent_apps role
-- that the container's POSTGRES_USER defines.

CREATE DATABASE "hi-events";
CREATE DATABASE listmonk;
CREATE DATABASE n8n;
