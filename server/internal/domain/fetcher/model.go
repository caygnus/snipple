package fetcher

type Item struct {
	ID, URL, CanonicalURL, Platform, ExternalID, Source, Status string
	Caption, PageText, Transcript                               string
	Processed                                                   bool
}

func (i Item) HasText() bool { return i.Caption != "" || i.PageText != "" || i.Transcript != "" }

type Fetched struct {
	PageText     string
	TextPartial  bool
	ThumbnailURL string
	AudioSeconds *int
}

type Outcome struct {
	Status, Error string
	Gone          bool
}
