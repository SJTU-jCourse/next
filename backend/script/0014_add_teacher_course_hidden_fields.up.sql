ALTER TABLE teachers
    ADD COLUMN IF NOT EXISTS hidden_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS hidden_reason TEXT NOT NULL DEFAULT '';

ALTER TABLE teachers
    DROP CONSTRAINT IF EXISTS chk_teachers_hidden_reason;
ALTER TABLE teachers
    ADD CONSTRAINT chk_teachers_hidden_reason
        CHECK ((hidden_at IS NULL AND hidden_reason = '')
            OR (hidden_at IS NOT NULL AND hidden_reason <> ''));

ALTER TABLE courses
    ADD COLUMN IF NOT EXISTS hidden_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS hidden_reason TEXT NOT NULL DEFAULT '';

ALTER TABLE courses
    DROP CONSTRAINT IF EXISTS chk_courses_hidden_reason;
ALTER TABLE courses
    ADD CONSTRAINT chk_courses_hidden_reason
        CHECK ((hidden_at IS NULL AND hidden_reason = '')
            OR (hidden_at IS NOT NULL AND hidden_reason <> ''));
