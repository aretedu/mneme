SELECT 'CREATE ROLE mneme LOGIN PASSWORD ''mneme'''
WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'mneme')
\gexec

SELECT 'CREATE DATABASE mneme OWNER mneme'
WHERE NOT EXISTS (SELECT 1 FROM pg_database WHERE datname = 'mneme')
\gexec

REVOKE ALL ON DATABASE mneme FROM PUBLIC;

\connect mneme

SELECT format('CREATE SCHEMA IF NOT EXISTS %I AUTHORIZATION mneme', name)
FROM unnest(ARRAY['users', 'cards', 'drive', 'billing', 'assistant', 'admin']) AS name
\gexec

REVOKE CREATE ON SCHEMA public FROM PUBLIC;
