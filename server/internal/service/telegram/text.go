package telegram

import (
	"regexp"
	"strings"

	"github.com/go-telegram/bot/models"
	"github.com/samber/lo"
)

//nolint:unused // used by the message handler in L3-05a/b
const helpText = "Forward me a post or send a link and I will save it.\nPlain text adds a note to the last save.\n/find <query> searches your saves.\n/remind <days> reminds you about the last save."

//nolint:unused // used by the message handler in L3-05a/b
var urlRE = regexp.MustCompile(`https?://\S+`)

//nolint:unused // used by the message handler in L3-05a/b
func messageText(m *models.Message) string {
	text, entities := m.Text, m.Entities
	if text == "" {
		text = m.Caption
	}
	if len(entities) == 0 {
		entities = m.CaptionEntities
	}
	parts := []string{text}
	for _, e := range entities {
		if e.Type == models.MessageEntityTypeTextLink && e.URL != "" {
			parts = append(parts, e.URL)
		}
	}

	return strings.TrimSpace(strings.Join(parts, " "))
}

//nolint:unused // used by the message handler in L3-05a/b
func extractURLs(text string) []string {
	return lo.Uniq(lo.Map(urlRE.FindAllString(text, -1), func(u string, _ int) string {
		return strings.TrimRight(u, ".,);]>'\"")
	}))
}

//nolint:unused,nonamedreturns // used by the message handler in L3-05a/b; named results tell cmd from arg
func parseCommand(text string) (cmd, arg string, ok bool) {
	if !strings.HasPrefix(text, "/") {
		return "", "", false
	}

	head := strings.Fields(text)[0]
	cmd, _, _ = strings.Cut(strings.ToLower(head), "@")

	return cmd, strings.TrimSpace(strings.TrimPrefix(text, head)), true
}
