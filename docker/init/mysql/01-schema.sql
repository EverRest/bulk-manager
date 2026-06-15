-- Consolidated schema from m-async-process-manager Laravel migrations (bulk tables only).

CREATE TABLE IF NOT EXISTS bulk_processes (
    `key` VARCHAR(255) NOT NULL PRIMARY KEY,
    name VARCHAR(45) NULL,
    bulk_process_key VARCHAR(255) NULL,
    status ENUM('created', 'processing', 'paused', 'finished', 'failed', 'killed') NOT NULL DEFAULT 'created',
    busy TINYINT(1) NOT NULL DEFAULT 0,
    chunk_size BIGINT UNSIGNED NOT NULL DEFAULT 0,
    svc VARCHAR(20) NULL,
    items BIGINT UNSIGNED NOT NULL DEFAULT 0,
    processed BIGINT UNSIGNED NOT NULL DEFAULT 0,
    failed BIGINT UNSIGNED NOT NULL DEFAULT 0,
    client_id BIGINT UNSIGNED NULL,
    event_id BIGINT UNSIGNED NULL,
    user_id BIGINT UNSIGNED NULL,
    user_email VARCHAR(255) NULL,
    user_name VARCHAR(255) NULL,
    created_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_bulk_processes_status (status),
    INDEX idx_bulk_processes_svc (svc),
    INDEX idx_bulk_processes_bulk_process_key (bulk_process_key)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS bulk_process_errors (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    bulk_process_key VARCHAR(255) NOT NULL,
    payload TEXT NOT NULL,
    status ENUM('skipped', 'failed') NOT NULL DEFAULT 'failed',
    message VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_bulk_process_errors_key (bulk_process_key)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS bulk_process_tags (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    tag VARCHAR(45) NOT NULL,
    bulk_process_key VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_bulk_process_tags_key (bulk_process_key),
    INDEX idx_bulk_process_tags_tag (tag)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS process_notifications (
    bulk_process_key VARCHAR(255) NOT NULL,
    type VARCHAR(255) NOT NULL,
    value VARCHAR(255) NOT NULL,
    INDEX idx_process_notifications_key (bulk_process_key)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS process_notification_users (
    bulk_process_key VARCHAR(255) NOT NULL,
    user_id BIGINT UNSIGNED NOT NULL,
    INDEX idx_process_notification_users_key (bulk_process_key)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS schedulable_services (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    scheme ENUM('http', 'https') NOT NULL DEFAULT 'http',
    host VARCHAR(255) NOT NULL,
    port INT NOT NULL,
    active TINYINT(1) NOT NULL DEFAULT 1,
    created_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_schedulable_services_name (name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Local compose: resolve WFA via schedulable_services when SERVICE_WFA_URL is unset.
INSERT INTO schedulable_services (name, scheme, host, port, active)
VALUES ('wfa', 'http', 'mock-wfa', 8080, 1);
