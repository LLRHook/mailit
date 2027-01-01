-- Locate teams active in one hour without scanning past days for every run.
CREATE INDEX idx_email_metrics_hour ON email_metrics (period_start, team_id)
    WHERE period_type = 'hourly';
