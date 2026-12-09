CREATE TABLE IF NOT EXISTS code_scan_admission (
 project_id BIGINT UNSIGNED NOT NULL,
 github_setting_id BIGINT UNSIGNED NOT NULL,
 scan_type VARCHAR(16) NOT NULL,
 started_at DATETIME NOT NULL,
 PRIMARY KEY (project_id, github_setting_id, scan_type)
) ENGINE=InnoDB;
