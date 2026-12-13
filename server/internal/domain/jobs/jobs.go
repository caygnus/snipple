package jobs

import (
	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
)

const (
	QueueLive     = "live"     // 8 workers
	QueueBulk     = "bulk"     // 3
	QueueFetch    = "fetch"    // 4
	QueuePeriodic = "periodic" // 2
)

const (
	PriorityLive   = 1 // a save or an open the user is waiting on
	PriorityDeepen = 2 // deepen_item, send_reminder
	PriorityImport = 3 // imports and requeues
	PriorityDigest = 4 // weekly_digest
)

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

type ImportFile struct {
	UserID   uuid.UUID `json:"user_id"`
	ImportID string    `json:"import_id"`
}

func (ImportFile) Kind() string { return KindImportFile }

func (ImportFile) InsertOpts() river.InsertOpts { return river.InsertOpts{Queue: QueueBulk} }

type ImportTick struct{}

func (ImportTick) Kind() string { return KindImportTick }

func (ImportTick) InsertOpts() river.InsertOpts { return river.InsertOpts{Queue: QueuePeriodic} }

type DeepenItem struct {
	UserID uuid.UUID `json:"user_id"`
	ItemID string    `json:"item_id"`
}

func (DeepenItem) Kind() string { return KindDeepenItem }

func (DeepenItem) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: QueueLive, Priority: PriorityDeepen, MaxAttempts: attemptsItem, UniqueOpts: unique()}
}

type Reembed struct {
	UserID  uuid.UUID `json:"user_id"`
	ItemIDs []string  `json:"item_ids"`
}

func (Reembed) Kind() string { return KindReembed }

func (Reembed) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: QueueBulk, UniqueOpts: unique()}
}

type MediaSweep struct{}

func (MediaSweep) Kind() string { return KindMediaSweep }

func (MediaSweep) InsertOpts() river.InsertOpts { return river.InsertOpts{Queue: QueuePeriodic} }

type TelegramItemReady struct {
	UserID uuid.UUID `json:"user_id"`
	ItemID string    `json:"item_id"`
}

func (TelegramItemReady) Kind() string { return KindTelegramItemReady }

func (TelegramItemReady) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: QueueLive, Priority: PriorityLive, MaxAttempts: attemptsNotify}
}

type OpsAlerts struct{}

func (OpsAlerts) Kind() string { return KindOpsAlerts }

func (OpsAlerts) InsertOpts() river.InsertOpts { return river.InsertOpts{Queue: QueuePeriodic} }

type DigestTick struct{}

func (DigestTick) Kind() string { return KindDigestTick }

func (DigestTick) InsertOpts() river.InsertOpts { return river.InsertOpts{Queue: QueuePeriodic} }

type WeeklyDigest struct {
	UserID uuid.UUID `json:"user_id"`
}

func (WeeklyDigest) Kind() string { return KindWeeklyDigest }

func (WeeklyDigest) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: QueueLive, Priority: PriorityDigest, MaxAttempts: attemptsNotify, UniqueOpts: unique()}
}

type SendReminder struct {
	UserID     uuid.UUID `json:"user_id"`
	ReminderID string    `json:"reminder_id"`
}

func (SendReminder) Kind() string { return KindSendReminder }

func (SendReminder) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: QueueLive, Priority: PriorityDeepen, MaxAttempts: attemptsNotify}
}

type MonthlyQuotaReset struct{}

func (MonthlyQuotaReset) Kind() string { return KindMonthlyQuotaReset }

func (MonthlyQuotaReset) InsertOpts() river.InsertOpts { return river.InsertOpts{Queue: QueuePeriodic} }

type RequeueOverQuota struct {
	UserID uuid.UUID `json:"user_id"`
}

func (RequeueOverQuota) Kind() string { return KindRequeueOverQuota }

func (RequeueOverQuota) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: QueueBulk, UniqueOpts: unique()}
}
