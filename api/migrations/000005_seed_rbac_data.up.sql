INSERT INTO shared.roles (name, title) VALUES
                                           ('applicant',  '{"uz": "Arizachi", "en": "Applicant", "ru": "Заявитель"}'),
                                           ('commission', '{"uz": "Komissiya a''zosi", "en": "Commission member", "ru": "Член комиссии"}'),
                                           ('chairman',   '{"uz": "Rais", "en": "Chairman", "ru": "Председатель"}'),
                                           ('admin',      '{"uz": "Administrator", "en": "Administrator", "ru": "Администратор"}');

INSERT INTO shared.permissions (resource, action) VALUES
                                                      ('applications', 'own'),
                                                      ('reviews', 'read'),
                                                      ('reviews', 'vote'),
                                                      ('reviews', 'decide'),
                                                      ('details', 'request'),
                                                      ('details', 'moderate'),
                                                      ('users', 'manage'),
                                                      ('roles', 'manage'),
                                                      ('grants', 'manage');

-- applicant: faqat o'z arizalari
INSERT INTO shared.role_permissions (role_id, permission_id)
SELECT roles.id, permissions.id
FROM shared.roles, shared.permissions
WHERE roles.name = 'applicant'
  AND (permissions.resource, permissions.action) IN (('applications', 'own'));

-- commission: ko'rish, ovoz berish, ma'lumot so'rash
INSERT INTO shared.role_permissions (role_id, permission_id)
SELECT roles.id, permissions.id
FROM shared.roles, shared.permissions
WHERE roles.name = 'commission'
  AND (permissions.resource, permissions.action) IN (('reviews', 'read'), ('reviews', 'vote'), ('details', 'request'));

-- chairman: ko'rish, yakuniy qaror, so'rovlarni tasdiqlash
INSERT INTO shared.role_permissions (role_id, permission_id)
SELECT roles.id, permissions.id
FROM shared.roles, shared.permissions
WHERE roles.name = 'chairman'
  AND (permissions.resource, permissions.action) IN (('reviews', 'read'), ('reviews', 'decide'), ('details', 'moderate'));

-- admin: boshqaruv, lekin ovoz va qaror yo'q
INSERT INTO shared.role_permissions (role_id, permission_id)
SELECT roles.id, permissions.id
FROM shared.roles, shared.permissions
WHERE roles.name = 'admin'
  AND permissions.action = 'manage';

-- Yangi foydalanuvchiga applicant roli avtomatik beriladi.
CREATE OR REPLACE FUNCTION shared.assign_default_role()
    RETURNS TRIGGER AS $$
DECLARE
    default_role_id bigint;
BEGIN
    SELECT id INTO default_role_id
    FROM shared.roles
    WHERE name = 'applicant';

    IF default_role_id IS NOT NULL THEN
        INSERT INTO shared.user_roles (user_id, role_id)
        VALUES (NEW.id, default_role_id);
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_assign_default_role
    AFTER INSERT ON shared.users
    FOR EACH ROW
EXECUTE FUNCTION shared.assign_default_role();

-- Trigger faqat yangilar uchun ishlaydi, borlariga rolni shu yerda beramiz.
INSERT INTO shared.user_roles (user_id, role_id)
SELECT users.id, roles.id
FROM shared.users, shared.roles
WHERE roles.name = 'applicant'
ON CONFLICT DO NOTHING;