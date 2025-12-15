CREATE TABLE IF NOT EXISTS exam_schedules (
    id             VARCHAR(255) NOT NULL PRIMARY KEY,

    create_at      DATE NOT NULL,
    updated_at    DATE NOT NULL,

    served         BOOLEAN NOT NULL DEFAULT FALSE,

    clientName    VARCHAR(255) NOT NULL,
    contactNumber   VARCHAR(50)  NOT NULL,
    examesImgPath   VARCHAR(512) NULL

) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;