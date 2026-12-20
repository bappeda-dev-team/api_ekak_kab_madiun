ALTER TABLE tb_users
    ADD COLUMN password_updated_at DATETIME NULL,
    ADD COLUMN updated_by INT NULL;
