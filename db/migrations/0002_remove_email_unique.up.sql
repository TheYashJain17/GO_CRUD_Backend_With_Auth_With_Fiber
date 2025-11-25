DO $$
DECLARE
    c_name text;
BEGIN
    SELECT constraint_name
    INTO c_name
    FROM information_schema.table_constraints
    WHERE table_name = 'users'
      AND constraint_type = 'UNIQUE'
      AND constraint_name LIKE 'users_email%';
    
    IF c_name IS NOT NULL THEN
        EXECUTE format('ALTER TABLE users DROP CONSTRAINT %I', c_name);
    END IF;
END $$;
