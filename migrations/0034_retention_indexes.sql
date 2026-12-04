-- The retention sweeps delete by (status, created_date), and the bookkeeping
-- tables only grow, so give each predicate an index. Created after upstream's
-- feature rather than in its table definition.
CREATE INDEX idx_notification_outbox_status_created_date
    ON notification_outbox (status, created_date);

CREATE INDEX idx_policy_evaluation_created_date
    ON policy_evaluation (created_date);
