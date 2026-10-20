-- Runs once, when the PostgreSQL container starts with an empty data folder.
-- Synapse requires the C collation for its database.
CREATE DATABASE synapse OWNER hyggr ENCODING 'UTF8' LC_COLLATE 'C' LC_CTYPE 'C' TEMPLATE template0;
