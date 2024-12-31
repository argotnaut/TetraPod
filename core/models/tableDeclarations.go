package models

import (
	"database/sql"
)

func CreatePodcastTables(db *sql.DB) error {
	createTableSQL := []string{}

	createTableSQL = append(createTableSQL, `CREATE TABLE IF NOT EXISTS Podcasts (
		"ID" INTEGER PRIMARY KEY AUTOINCREMENT,
		"Title" TEXT,
		"Description" TEXT,
		"FeedUrl" TEXT,
		"Updated" INTEGER,
		"ImageUrl" TEXT
	);`)
	// NOTE: 'Updated' will be a time.Time stored as a Unix time (see https://sqlite.org/datatype3.html)

	for i := 0; i < len(createTableSQL); i++ {
		statement, err := db.Prepare(createTableSQL[i])
		if err != nil {
			return err
		}
		statement.Exec()
	}
	return nil
}

func CreateEpisodeTables(db *sql.DB) error {
	createTableSQL := []string{}

	createTableSQL = append(createTableSQL, `CREATE TABLE IF NOT EXISTS Episodes (
		"ID" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
		"Title" TEXT,
		"Description" TEXT,
		"Subtitle" TEXT,
		"Published" INTEGER,
		"Guid" INTEGER,
		"AudioUrl" TEXT,
		"Length" INTEGER,
		"ImageUrl" TEXT,
		"Played" INTEGER,
		"PodcastID" INTEGER
	  );`)
	// NOTE: 'Published' will be a time.Time stored as a Unix time (see https://sqlite.org/datatype3.html)

	for i := 0; i < len(createTableSQL); i++ {
		statement, err := db.Prepare(createTableSQL[i])
		if err != nil {
			return err
		}
		statement.Exec()
	}
	return nil
}
