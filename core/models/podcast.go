package models

type Podcast struct {
	WrapperType            string   `toml:"kind"`
	Kind                   string   `toml:"kind"`
	ArtistId               int      `toml:"artistId"`
	CollectionId           int      `toml:"collectionId"`
	TrackId                int      `toml:"trackId"`
	ArtistName             string   `toml:"artistName"`
	CollectionName         string   `toml:"collectionName"`
	TrackName              string   `toml:"trackName"`
	CollectionCensoredName string   `toml:"collectionCensoredName"`
	TrackCensoredName      string   `toml:"trackCensoredName"`
	ArtistViewUrl          string   `toml:"artistViewUrl"`
	CollectionViewUrl      string   `toml:"collectionViewUrl"`
	FeedUrl                string   `toml:"feedUrl"`
	TrackViewUrl           string   `toml:"trackViewUrl"`
	ArtworkUrl30           string   `toml:"artworkUrl30"`
	ArtworkUrl60           string   `toml:"artworkUrl60"`
	ArtworkUrl100          string   `toml:"artworkUrl100"`
	CollectionPrice        int      `toml:"collectionPrice"`
	TrackPrice             int      `toml:"trackPrice"`
	CollectionHdPrice      int      `toml:"collectionHdPrice"`
	ReleaseDate            string   `toml:"releaseDate"`
	CollectionExplicitness string   `toml:"collectionExplicitness"`
	TrackExplicitness      string   `toml:"trackExplicitness"`
	TrackCount             int      `toml:"trackCount"`
	TrackTimeMillis        int      `toml:"trackTimeMillis"`
	Country                string   `toml:"country"`
	Currency               string   `toml:"currency"`
	PrimaryGenreName       string   `toml:"primaryGenreName"`
	ContentAdvisoryRating  string   `toml:"contentAdvisoryRating"`
	ArtworkUrlint          string   `toml:"artworkUrlint"`
	GenreIds               []string `toml:"GenreIds"`
	Genres                 []string `toml:"Genres"`
}
