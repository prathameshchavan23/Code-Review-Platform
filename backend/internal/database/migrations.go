package database

import (
	"database/sql"
	"log"
)

var migrations = []string{
	`CREATE TABLE IF NOT EXISTS users (
		id CHAR(36) PRIMARY KEY,
		username VARCHAR(50) UNIQUE NOT NULL,
		email VARCHAR(255) UNIQUE NOT NULL,
		password_hash VARCHAR(255) NOT NULL,
		avatar_url TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

	`CREATE TABLE IF NOT EXISTS reviews (
		id CHAR(36) PRIMARY KEY,
		title VARCHAR(255) NOT NULL,
		description TEXT,
		code_content LONGTEXT NOT NULL,
		language VARCHAR(50) NOT NULL,
		status VARCHAR(20) DEFAULT 'pending',
		author_id CHAR(36) NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		FOREIGN KEY (author_id) REFERENCES users(id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

	`CREATE TABLE IF NOT EXISTS comments (
		id CHAR(36) PRIMARY KEY,
		review_id CHAR(36) NOT NULL,
		author_id CHAR(36) NOT NULL,
		line_number INT NOT NULL,
		content TEXT NOT NULL,
		parent_id CHAR(36) DEFAULT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (review_id) REFERENCES reviews(id) ON DELETE CASCADE,
		FOREIGN KEY (author_id) REFERENCES users(id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

	`CREATE TABLE IF NOT EXISTS analysis_results (
		id CHAR(36) PRIMARY KEY,
		review_id CHAR(36) NOT NULL,
		line_number INT,
		severity VARCHAR(20),
		message TEXT NOT NULL,
		rule_name VARCHAR(100),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (review_id) REFERENCES reviews(id) ON DELETE CASCADE
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

	`CREATE TABLE IF NOT EXISTS notifications (
		id CHAR(36) PRIMARY KEY,
		user_id CHAR(36) NOT NULL,
		type VARCHAR(50) NOT NULL,
		message TEXT NOT NULL,
		review_id CHAR(36),
		is_read TINYINT(1) DEFAULT 0,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id),
		FOREIGN KEY (review_id) REFERENCES reviews(id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
}

func RunMigrations(db *sql.DB) error {
	for i, m := range migrations {
		if _, err := db.Exec(m); err != nil {
			log.Printf("Migration %d failed: %v", i, err)
			return err
		}
	}
	log.Println("All migrations ran successfully")
	return nil
}
