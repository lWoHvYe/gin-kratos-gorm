-- IDENTITY-SEC-01: admin disable locks/serializes on the admin role row and
-- scans user_roles by role_id; the PK (user_id, role_id) cannot serve that.
ALTER TABLE user_roles ADD KEY idx_user_roles_role (role_id, user_id);
