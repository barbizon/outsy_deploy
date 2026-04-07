INSERT INTO admin_users (email, password_hash, name)
VALUES (
    'admin@outsy.local',
    '$2a$10$GlMAcaL6v2Z/K04a6CRWBudSPU5w1Z0CkDtm8S5q/O3ZpECvhGnki',
    'Admin'
)
ON CONFLICT (email) DO NOTHING;
