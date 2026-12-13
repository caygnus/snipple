package items

import (
	"github.com/google/uuid"
	"github.com/riverqueue/river"

	"github.com/omkar273/snipple/server/internal/domain/jobs"
	"github.com/omkar273/snipple/server/pkg/sources"
)

func firstJob(info sources.Info, userID uuid.UUID, itemID string, hasText, hasAudio bool, frames int) river.JobArgs { //nolint:ireturn // River takes any job args
	switch {
	case hasAudio:
		return jobs.FetchItem{UserID: userID, ItemIDs: []string{itemID}, Want: "prepare", Live: true}
	case frames > 0 || (hasText && !info.HasMedia):
		return jobs.ProcessItem{UserID: userID, ItemID: itemID, Depth: "full", Live: true}
	default:
		return jobs.FetchItem{UserID: userID, ItemIDs: []string{itemID}, Want: "media", Live: true}
	}
}
