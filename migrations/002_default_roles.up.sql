INSERT INTO roles (id, name, permissions) VALUES
    (uuid_generate_v4(), 'site_admin', '["*"]'),
    (uuid_generate_v4(), 'course_creator', '["course.create", "course.edit", "course.delete"]'),
    (uuid_generate_v4(), 'student', '["course.access"]');