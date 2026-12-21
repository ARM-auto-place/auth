SELECT id, email, password_hash FROM users."user"
WHERE lower(email) = lower($1) AND password_hash IS NOT NULL;
