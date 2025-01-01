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

func RemovePodcast(sql *sql.DB, feedLink string) ([]int64, error) {
	selectPodcastSQL := `SELECT ID FROM Podcasts WHERE FeedUrl=?`
	statement, err := sql.Prepare(selectPodcastSQL)
	if err != nil {
		return nil, err
	}
	rows, err := statement.Query(feedLink)
	if err != nil {
		return nil, err
	}
	statement.Close()

	var deletePodIDs []int64
	for rows.Next() {
		var podcastID int64
		if err := rows.Scan(&podcastID); err != nil {
			return nil, err
		}
		deletePodIDs = append(deletePodIDs, podcastID)
	}
	rows.Close()
	for _, id := range deletePodIDs {
		deleteEpisodesSQL := "DELETE FROM Episodes WHERE PodcastID=?"
		_, err := sql.Exec(deleteEpisodesSQL, id)
		if err != nil {
			return nil, err
		}
		deletePodcastSQL := "DELETE FROM Podcasts WHERE ID=?"
		_, err = sql.Exec(deletePodcastSQL, id)
		if err != nil {
			return nil, err
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return deletePodIDs, nil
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
