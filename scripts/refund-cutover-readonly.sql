-- REFUND-IMPLEMENT-01 cutover: run only after backfill parity is clean and
-- REFUND_ORCHESTRATOR_ENABLED=true. This makes the old Order refund ledger
-- read-only; it is intentionally NOT a migration (dropping the triggers is the
-- rollback path).
DELIMITER //
CREATE TRIGGER trg_refund_applications_ro_ins BEFORE INSERT ON refund_applications
FOR EACH ROW BEGIN SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'refund_applications is read-only after cutover'; END//
CREATE TRIGGER trg_refund_applications_ro_upd BEFORE UPDATE ON refund_applications
FOR EACH ROW BEGIN SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'refund_applications is read-only after cutover'; END//
CREATE TRIGGER trg_refund_applications_ro_del BEFORE DELETE ON refund_applications
FOR EACH ROW BEGIN SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'refund_applications is read-only after cutover'; END//
CREATE TRIGGER trg_refund_batches_ro_ins BEFORE INSERT ON refund_batches
FOR EACH ROW BEGIN SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'refund_batches is read-only after cutover'; END//
CREATE TRIGGER trg_refund_batches_ro_upd BEFORE UPDATE ON refund_batches
FOR EACH ROW BEGIN SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'refund_batches is read-only after cutover'; END//
CREATE TRIGGER trg_refund_batches_ro_del BEFORE DELETE ON refund_batches
FOR EACH ROW BEGIN SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'refund_batches is read-only after cutover'; END//
DELIMITER ;
