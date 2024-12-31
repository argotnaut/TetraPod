package models

import (
	"database/sql"
)

func StorePodcast(sql *sql.DB, podcast Podcast) (int64, error) {
	insertSQL := `INSERT OR IGNORE INTO Podcasts (
		"Title",
		"Description",
		"FeedUrl",
		"Updated",
		"ImageUrl"
	) VALUES (?, ?, ?, ?, ?)`
	statement, err := sql.Prepare(insertSQL)
	if err != nil {
		return -1, err
	}
	result, err := statement.Exec(
		podcast.Title,
		podcast.Description,
		podcast.FeedUrl,
		podcast.Updated,
		podcast.ImageUrl,
	)
	if err != nil {
		return -1, err
	}
	PodcastID, err := result.LastInsertId()
	if err != nil {
		return -1, err
	}
	return PodcastID, nil
}

func StoreEpisode(sql *sql.DB, episode Episode, podcastID int64) (int64, error) {
	insertSQL := `INSERT OR IGNORE INTO Episodes (
		"Title",
		"Description",
		"Subtitle",
		"Published",
		"Guid",
		"AudioUrl",
		"Length",
		"ImageUrl",
		"Played",
		"PodcastID"
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	statement, err := sql.Prepare(insertSQL)
	if err != nil {
		return -1, err
	}
	result, err := statement.Exec(
		episode.Title,
		episode.Description,
		episode.Subtitle,
		episode.Published.Unix(),
		episode.Guid,
		episode.AudioUrl,
		episode.Length,
		episode.ImageUrl,
		episode.Played,
		podcastID,
	)
	if err != nil {
		return -1, err
	}
	PodcastID, err := result.LastInsertId()
	if err != nil {
		return -1, err
	}
	return PodcastID, nil
}
