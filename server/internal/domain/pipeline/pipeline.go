package pipeline

type EmbedSource struct {
	ID                                           string
	Title, Summary, SummaryOriginal              string
	Tags                                         []string
	Note, Caption, OCRText, Transcript, PageText string
}
