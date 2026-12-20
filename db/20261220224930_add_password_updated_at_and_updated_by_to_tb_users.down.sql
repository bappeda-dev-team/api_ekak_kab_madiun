ALTER TABLE tb_users
    DROP COLUMN IF EXISTS password_updated_at,
    DROP COLUMN IF EXISTS updated_by;
