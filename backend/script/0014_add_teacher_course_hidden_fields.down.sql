ALTER TABLE courses
    DROP CONSTRAINT IF EXISTS chk_courses_hidden_reason;
ALTER TABLE courses
    DROP COLUMN IF EXISTS hidden_reason,
    DROP COLUMN IF EXISTS hidden_at;

ALTER TABLE teachers
    DROP CONSTRAINT IF EXISTS chk_teachers_hidden_reason;
ALTER TABLE teachers
    DROP COLUMN IF EXISTS hidden_reason,
    DROP COLUMN IF EXISTS hidden_at;
