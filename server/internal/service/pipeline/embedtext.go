package pipeline

import (
	"strings"
	"unicode/utf8"

	"github.com/samber/lo"
)

const maxEmbedRunes = 16000

type EmbedFields struct {
	Title, Summary, SummaryOriginal              string
	Tags                                         []string
	Note, Caption, OCRText, Transcript, PageText string
}

func EmbedText(f EmbedFields) string {
	parts := lo.Filter([]string{
		f.Title, f.Summary, f.SummaryOriginal, strings.Join(f.Tags, " "),
		f.Note, f.Caption, f.OCRText, f.Transcript, f.PageText,
	}, func(p string, _ int) bool { return p != "" })

	return clipRunes(strings.Join(parts, "\n"), maxEmbedRunes)
}

func clipRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}

	return string([]rune(s)[:n])
}
