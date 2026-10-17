-- Runs once on first Postgres boot (empty data volume only).
-- Creates one database per app; all owned by the rodent_apps role
-- that the container's POSTGRES_USER defines.
-- (hi.events moved to its own node and no longer has a database here;
-- an already-initialised volume keeps the old unused "hi-events" DB —
-- drop it by hand if you like.)

CREATE DATABASE listmonk;
CREATE DATABASE n8n;
