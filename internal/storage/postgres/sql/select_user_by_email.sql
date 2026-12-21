SELECT id, email FROM users."user" WHERE lower(email) = lower($1) LIMIT 1;
