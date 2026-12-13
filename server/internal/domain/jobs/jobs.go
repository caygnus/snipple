// Package jobs defines every background job: its kind, arguments, queue and retry rules.
// Lanes enqueue only through these types and never import another lane's package.
package jobs

import (
	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
)

// Queues and their worker counts (set when the worker client is built, A-07b).
const (
	QueueLive     = "live"     // 8 workers
	QueueBulk     = "bulk"     // 3
	QueueFetch    = "fetch"    // 4
	QueuePeriodic = "periodic" // 2
)

// Priorities: 1 is served first.
const (
	PriorityLive   = 1 // a save or an open the user is waiting on
	PriorityDeepen = 2 // deepen_item, send_reminder
	PriorityImport = 3 // imports and requeues
	PriorityDigest = 4 // weekly_digest
)

// Job kinds.
const (
	KindProcessItem       = "process_item"
	KindFetchItem         = "fetch_item"
	KindImportFile        = "import_file"
	KindImportTick        = "import_tick"
	KindDeepenItem        = "deepen_item"
	KindReembed           = "reembed"
	KindMediaSweep        = "media_sweep"
	KindTelegramItemReady = "telegram_item_ready"
	KindOpsAlerts         = "ops_alerts"
	KindDigestTick        = "digest_tick"
	KindWeeklyDigest      = "weekly_digest"
	KindSendReminder      = "send_reminder"
	KindMonthlyQuotaReset = "monthly_quota_reset"
	KindRequeueOverQuota  = "requeue_over_quota"
)

// Attempts: a stuck item reaches failed within hours, not weeks.
const (
	attemptsItem   = 6
	attemptsNotify = 5
)

// AllKinds lists every job kind; the worker registers a worker for each.
func AllKinds() []string {
	return []string{
		KindProcessItem, KindFetchItem, KindImportFile, KindImportTick, KindDeepenItem, KindReembed, KindMediaSweep,
		KindTelegramItemReady, KindOpsAlerts, KindDigestTick, KindWeeklyDigest, KindSendReminder, KindMonthlyQuotaReset,
		KindRequeueOverQuota,
	}
}

// unique is unique among unfinished jobs only: River's default also counts completed ones, which
// would silently drop a legitimate re-run such as a requeue after over_quota.
func unique() river.UniqueOpts {
	return river.UniqueOpts{
		ByArgs: true,
		ByState: []rivertype.JobState{
			rivertype.JobStateAvailable, rivertype.JobStatePending, rivertype.JobStateRunning,
			rivertype.JobStateRetryable, rivertype.JobStateScheduled,
		},
	}
}

// ProcessItem runs the item pipeline. Lane 1.
type ProcessItem struct {
	UserID uuid.UUID `json:"user_id"`
	ItemID string    `json:"item_id"`
	Depth  string    `json:"depth"` // text or full
	Live   bool      `json:"live"`
}

func (ProcessItem) Kind() string { return KindProcessItem }

func (a ProcessItem) InsertOpts() river.InsertOpts {
	if a.Live {
		return river.InsertOpts{Queue: QueueLive, Priority: PriorityLive, MaxAttempts: attemptsItem, UniqueOpts: unique()}
	}

	return river.InsertOpts{Queue: QueueBulk, Priority: PriorityImport, MaxAttempts: attemptsItem, UniqueOpts: unique()}
}

// FetchItem fetches one item, or up to 50 YouTube ids of one user. Lane 2.
type FetchItem struct {
	UserID  uuid.UUID `json:"user_id"`
	ItemIDs []string  `json:"item_ids"`
	Want    string    `json:"want"` // metadata, media or prepare
	Live    bool      `json:"live"`
}

func (FetchItem) Kind() string { return KindFetchItem }

func (a FetchItem) InsertOpts() river.InsertOpts {
	priority := PriorityImport
	if a.Live {
		priority = PriorityLive
	}

	return river.InsertOpts{Queue: QueueFetch, Priority: priority, MaxAttempts: attemptsItem, UniqueOpts: unique()}
}

// ImportFile parses one uploaded export. Lane 2.
type ImportFile struct {
	UserID   uuid.UUID `json:"user_id"`
	ImportID string    `json:"import_id"`
}

func (ImportFile) Kind() string { return KindImportFile }

func (ImportFile) InsertOpts() river.InsertOpts { return river.InsertOpts{Queue: QueueBulk} }

// ImportTick advances running imports; periodic every 30 s. Lane 2.
type ImportTick struct{}

func (ImportTick) Kind() string { return KindImportTick }

func (ImportTick) InsertOpts() river.InsertOpts { return river.InsertOpts{Queue: QueuePeriodic} }

// DeepenItem adds the audio, frames and transcript to a text-depth item. Lane 1.
type DeepenItem struct {
	UserID uuid.UUID `json:"user_id"`
	ItemID string    `json:"item_id"`
}

func (DeepenItem) Kind() string { return KindDeepenItem }

func (DeepenItem) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: QueueLive, Priority: PriorityDeepen, MaxAttempts: attemptsItem, UniqueOpts: unique()}
}

// Reembed recomputes embeddings; no ItemIDs means all the user's items. Lane 1.
type Reembed struct {
	UserID  uuid.UUID `json:"user_id"`
	ItemIDs []string  `json:"item_ids"`
}

func (Reembed) Kind() string { return KindReembed }

func (Reembed) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: QueueBulk, UniqueOpts: unique()}
}

// MediaSweep removes stale media; periodic hourly. Lane 2.
type MediaSweep struct{}

func (MediaSweep) Kind() string { return KindMediaSweep }

func (MediaSweep) InsertOpts() river.InsertOpts { return river.InsertOpts{Queue: QueuePeriodic} }

// TelegramItemReady tells a Telegram user their item is ready. Lane 3.
type TelegramItemReady struct {
	UserID uuid.UUID `json:"user_id"`
	ItemID string    `json:"item_id"`
}

func (TelegramItemReady) Kind() string { return KindTelegramItemReady }

func (TelegramItemReady) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: QueueLive, Priority: PriorityLive, MaxAttempts: attemptsNotify}
}

// OpsAlerts checks for trouble; periodic every 5 minutes. Lane 3.
type OpsAlerts struct{}

func (OpsAlerts) Kind() string { return KindOpsAlerts }

func (OpsAlerts) InsertOpts() river.InsertOpts { return river.InsertOpts{Queue: QueuePeriodic} }

// DigestTick finds who is due a weekly digest; periodic hourly at :00. Lane 6.
type DigestTick struct{}

func (DigestTick) Kind() string { return KindDigestTick }

func (DigestTick) InsertOpts() river.InsertOpts { return river.InsertOpts{Queue: QueuePeriodic} }

// WeeklyDigest builds and sends one user's digest. Lane 6.
type WeeklyDigest struct {
	UserID uuid.UUID `json:"user_id"`
}

func (WeeklyDigest) Kind() string { return KindWeeklyDigest }

func (WeeklyDigest) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: QueueLive, Priority: PriorityDigest, MaxAttempts: attemptsNotify, UniqueOpts: unique()}
}

// SendReminder sends one reminder; insert it with ScheduledAt = due_at. Lane 6.
type SendReminder struct {
	UserID     uuid.UUID `json:"user_id"`
	ReminderID string    `json:"reminder_id"`
}

func (SendReminder) Kind() string { return KindSendReminder }

func (SendReminder) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: QueueLive, Priority: PriorityDeepen, MaxAttempts: attemptsNotify}
}

// MonthlyQuotaReset acts on day 1; periodic daily at 00:05 UTC. Lane 7.
type MonthlyQuotaReset struct{}

func (MonthlyQuotaReset) Kind() string { return KindMonthlyQuotaReset }

func (MonthlyQuotaReset) InsertOpts() river.InsertOpts { return river.InsertOpts{Queue: QueuePeriodic} }

// RequeueOverQuota requeues a user's over_quota items after an upgrade. Lane 7.
type RequeueOverQuota struct {
	UserID uuid.UUID `json:"user_id"`
}

func (RequeueOverQuota) Kind() string { return KindRequeueOverQuota }

func (RequeueOverQuota) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: QueueBulk, UniqueOpts: unique()}
}
