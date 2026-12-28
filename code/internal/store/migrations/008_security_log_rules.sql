-- The app's own account may not rewrite the security log (ADR-014). It deletes
-- only entries that are at least 90 days old. The owner of the table is not
-- bound by these rules.
ALTER TABLE security_log ENABLE ROW LEVEL SECURITY;
CREATE POLICY security_log_read ON security_log FOR SELECT USING (true);
CREATE POLICY security_log_add ON security_log FOR INSERT WITH CHECK (true);
CREATE POLICY security_log_trim ON security_log FOR DELETE USING (at <= now() - interval '90 days');
