-- Seed data for local development.
-- Safe to run multiple times.

BEGIN;

-- Dummy users with fixed UUIDs used by /dummyLogin.
INSERT INTO users (id, email, role, password_hash)
VALUES
    ('00000000-0000-0000-0000-000000000001', 'seed-admin@example.com', 'admin', NULL),
    ('00000000-0000-0000-0000-000000000002', 'seed-user@example.com', 'user', NULL)
ON CONFLICT (id) DO NOTHING;

-- Additional demo users for /register and /login flows.
INSERT INTO users (id, email, role, password_hash)
VALUES
    (
        '00000000-0000-0000-0000-000000000003',
        'seed-user-1@example.com',
        'user',
        '$2a$10$CwTycUXWue0Thq9StjUM0uJ8N4r0M6P6M5C6z7f8K9V0q1R2s3T4u'
    ),
    (
        '00000000-0000-0000-0000-000000000004',
        'seed-admin-1@example.com',
        'admin',
        '$2a$10$CwTycUXWue0Thq9StjUM0uJ8N4r0M6P6M5C6z7f8K9V0q1R2s3T4u'
    )
ON CONFLICT (id) DO NOTHING;

INSERT INTO rooms (id, name, description, capacity)
VALUES
    (
        '10000000-0000-0000-0000-000000000001',
        'Sky',
        'Small room for daily standups',
        6
    ),
    (
        '10000000-0000-0000-0000-000000000002',
        'Ocean',
        'Large room for planning sessions',
        12
    )
ON CONFLICT (id) DO NOTHING;

INSERT INTO schedules (id, room_id, days_of_week, start_time, end_time)
VALUES
    (
        '11000000-0000-0000-0000-000000000001',
        '10000000-0000-0000-0000-000000000001',
        ARRAY[1,2,3,4,5],
        '09:00',
        '18:00'
    ),
    (
        '11000000-0000-0000-0000-000000000002',
        '10000000-0000-0000-0000-000000000002',
        ARRAY[1,2,3,4,5],
        '10:00',
        '19:00'
    )
ON CONFLICT (room_id) DO NOTHING;

-- Future slots so they remain bookable.
INSERT INTO slots (id, room_id, start_at, end_at)
VALUES
    (
        '20000000-0000-0000-0000-000000000001',
        '10000000-0000-0000-0000-000000000001',
        '2030-01-10T09:00:00Z',
        '2030-01-10T09:30:00Z'
    ),
    (
        '20000000-0000-0000-0000-000000000002',
        '10000000-0000-0000-0000-000000000001',
        '2030-01-10T09:30:00Z',
        '2030-01-10T10:00:00Z'
    ),
    (
        '20000000-0000-0000-0000-000000000003',
        '10000000-0000-0000-0000-000000000002',
        '2030-01-10T10:00:00Z',
        '2030-01-10T10:30:00Z'
    ),
    (
        '20000000-0000-0000-0000-000000000004',
        '10000000-0000-0000-0000-000000000002',
        '2030-01-10T10:30:00Z',
        '2030-01-10T11:00:00Z'
    )
ON CONFLICT (id) DO NOTHING;

INSERT INTO bookings (id, slot_id, user_id, status, conference_link)
VALUES
    (
        '30000000-0000-0000-0000-000000000001',
        '20000000-0000-0000-0000-000000000001',
        '00000000-0000-0000-0000-000000000002',
        'active',
        'https://conference.local/30000000-0000-0000-0000-000000000001'
    )
ON CONFLICT (id) DO NOTHING;

COMMIT;
