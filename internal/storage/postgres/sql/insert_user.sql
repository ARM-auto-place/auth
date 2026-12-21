WITH account AS (
    INSERT INTO users."user" (id, email, password_hash, name, phone)
    SELECT gen_random_uuid(), $1, $2, '', ''
    WHERE NOT EXISTS (SELECT 1 FROM users."user" WHERE lower(email) = lower($1))
    ON CONFLICT DO NOTHING
    RETURNING id
)
INSERT INTO users.user_role (user_id, role)
SELECT id, 'owner' FROM account
RETURNING user_id;
