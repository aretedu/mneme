SELECT format('CREATE ROLE %I LOGIN PASSWORD %L', name, name)
FROM unnest(ARRAY['cards', 'users', 'drive', 'audio', 'poetry', 'assistant', 'billing']) AS name
WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = name)
\gexec

SELECT format('CREATE DATABASE %I OWNER %I', name, name)
FROM unnest(ARRAY['cards', 'users', 'drive', 'audio', 'poetry', 'assistant', 'billing']) AS name
WHERE NOT EXISTS (SELECT 1 FROM pg_database WHERE datname = name)
\gexec

SELECT format('REVOKE ALL ON DATABASE %I FROM PUBLIC', name)
FROM unnest(ARRAY['cards', 'users', 'drive', 'audio', 'poetry', 'assistant', 'billing']) AS name
\gexec
