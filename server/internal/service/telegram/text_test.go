package telegram

import (
	"testing"

	"github.com/go-telegram/bot/models"
	"github.com/stretchr/testify/assert"
)

func TestMessageTextAppendsHiddenLinks(t *testing.T) {
	linked := &models.Message{
		Text: "see this",
		Entities: []models.MessageEntity{
			{Type: models.MessageEntityTypeBold},
			{Type: models.MessageEntityTypeTextLink, URL: "https://a.com/p"},
		},
	}
	assert.Equal(t, "see this https://a.com/p", messageText(linked))

	caption := &models.Message{
		Caption:         "pic",
		CaptionEntities: []models.MessageEntity{{Type: models.MessageEntityTypeTextLink, URL: "https://b.com"}},
	}
	assert.Equal(t, "pic https://b.com", messageText(caption))

	assert.Empty(t, messageText(&models.Message{}))
}

func TestExtractURLsStripsTrailingPunctuation(t *testing.T) {
	for _, text := range []string{"see https://a.com/p.", "(https://a.com/p)", "https://a.com/p, nice", "'https://a.com/p'"} {
		assert.Equal(t, []string{"https://a.com/p"}, extractURLs(text), text)
	}
}

func TestExtractURLsOrderedUnique(t *testing.T) {
	got := extractURLs("https://a.com/1\nhttps://b.com/2 and https://a.com/1 again, https://c.com/3.")
	assert.Equal(t, []string{urlA1, "https://b.com/2", "https://c.com/3"}, got)
}

func TestParseCommand(t *testing.T) {
	cases := []struct {
		text, cmd, arg string
		ok             bool
	}{
		{"/find@snipple_bot stripe", "/find", "stripe", true},
		{"/find\nstripe", "/find", "stripe", true},
		{"/settings", "/settings", "", true},
		{"hello", "", "", false},
	}

	for _, c := range cases {
		cmd, arg, ok := parseCommand(c.text)
		assert.Equal(t, c.cmd, cmd, c.text)
		assert.Equal(t, c.arg, arg, c.text)
		assert.Equal(t, c.ok, ok, c.text)
	}
}
