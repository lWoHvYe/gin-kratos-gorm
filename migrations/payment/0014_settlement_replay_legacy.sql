-- ADR-0032: a FAILED_PERMANENT task created before the TCC marker rollout has
-- an empty dtm_gid, which is not proof that it was a direct MarkPaid task.
-- Mark those historical rows so the Admin replay path fails closed; new direct
-- tasks created after the rollout still have an empty dtm_gid and may replay.
UPDATE payment_settlement_tasks
SET dtm_gid = 'legacy-unknown', updated_at = NOW(3)
WHERE state = 'FAILED_PERMANENT' AND dtm_gid = '';
