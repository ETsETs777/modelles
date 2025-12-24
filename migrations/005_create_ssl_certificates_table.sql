CREATE TABLE IF NOT EXISTS ssl_certificates (
    id SERIAL PRIMARY KEY,
    monitor_id INTEGER NOT NULL UNIQUE REFERENCES monitors(id) ON DELETE CASCADE,
    expires_at TIMESTAMP NOT NULL,
    issuer VARCHAR(255),
    subject VARCHAR(255),
    is_valid BOOLEAN NOT NULL DEFAULT TRUE,
    last_checked TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_ssl_monitor_id ON ssl_certificates(monitor_id);
CREATE INDEX idx_ssl_expires_at ON ssl_certificates(expires_at);

