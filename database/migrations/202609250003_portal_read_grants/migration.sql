-- Every initial staff account can read the main portal. Laboratory access
-- remains explicitly scoped by its existing per-application grant.
INSERT INTO "access_grants" ("id", "user_id", "application_id", "role_id", "is_active") VALUES
  ('50000000-0000-4000-8000-000000000004', '40000000-0000-4000-8000-000000000002', '30000000-0000-4000-8000-000000000001', '20000000-0000-4000-8000-000000000001', true),
  ('50000000-0000-4000-8000-000000000005', '40000000-0000-4000-8000-000000000003', '30000000-0000-4000-8000-000000000001', '20000000-0000-4000-8000-000000000001', true)
ON CONFLICT ("user_id", "application_id", "role_id") DO UPDATE SET
  "is_active" = true,
  "updated_at" = CURRENT_TIMESTAMP;
