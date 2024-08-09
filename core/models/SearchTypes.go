package models

type SearchResult struct {
	WrapperType            string
	Kind                   string
	ArtistId               int
	CollectionId           int
	TrackId                int
	ArtistName             string
	CollectionName         string
	TrackName              string
	CollectionCensoredName string
	TrackCensoredName      string
	ArtistViewUrl          string
	CollectionViewUrl      string
	FeedUrl                string
	TrackViewUrl           string
	ArtworkUrl30           string
	ArtworkUrl60           string
	ArtworkUrl100          string
	CollectionPrice        float32
	TrackPrice             float32
	CollectionHdPrice      float32
	ReleaseDate            string
	CollectionExplicitness string
	TrackExplicitness      string
	TrackCount             int
	TrackTimeMillis        int
	Country                string
	Currency               string
	PrimaryGenreName       string
	ContentAdvisoryRating  string
	ArtworkUrlint          string
	GenreIds               []string
	Genres                 []string
}

type SearchResponse struct {
	ResultCount int
	Results     []SearchResult
}
