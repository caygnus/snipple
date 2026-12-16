package portstest

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"math"
	"sync"

	"github.com/google/uuid"
	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	"github.com/omkar273/snipple/server/internal/types"
)

const embedDims = 1024

func scripted[T any](results []T, i int) T {
	var zero T
	if len(results) == 0 {
		return zero
	}

	return results[min(i, len(results)-1)]
}

type SaveCall struct {
	UserID      uuid.UUID
	URL, Source string
}

type FakeSaver struct {
	mu      sync.Mutex
	Calls   []SaveCall
	ErrFor  map[string]error
	PanicOn string
	Result  ports.SaveResult
}

func (f *FakeSaver) SaveURL(ctx context.Context, url, source string) (*ports.SaveResult, error) {
	userID := types.UserID(ctx)

	f.mu.Lock()
	defer f.mu.Unlock()

	f.Calls = append(f.Calls, SaveCall{UserID: userID, URL: url, Source: source})

	if f.PanicOn != "" && url == f.PanicOn {
		panic("portstest: FakeSaver.PanicOn") //nolint:forbidigo // the fake exists to test recover paths
	}

	if err := f.ErrFor[url]; err != nil {
		return nil, err
	}

	if f.Result.ItemID == "" {
		return &ports.SaveResult{ItemID: types.GenerateUIDWithPrefix(types.PrefixItem), Status: "queued"}, nil
	}

	result := f.Result

	return &result, nil
}

type (
	SearchCall struct {
		UserID uuid.UUID
		Params ports.SearchParams
	}
	RelatedCall struct {
		UserID uuid.UUID
		ItemID string
		N      int
	}
)

type FakeSearcher struct {
	mu           sync.Mutex
	Calls        []SearchCall
	Results      []ports.SearchResult
	Err          error
	RelatedCalls []RelatedCall
	RelatedCards []items.Card
}

func (f *FakeSearcher) Search(ctx context.Context, p ports.SearchParams) (*ports.SearchResult, error) {
	userID := types.UserID(ctx)

	f.mu.Lock()
	defer f.mu.Unlock()

	i := len(f.Calls)
	f.Calls = append(f.Calls, SearchCall{UserID: userID, Params: p})

	if f.Err != nil {
		return nil, f.Err
	}

	result := scripted(f.Results, i)

	return &result, nil
}

func (f *FakeSearcher) Related(ctx context.Context, itemID string, n int) ([]items.Card, error) {
	userID := types.UserID(ctx)

	f.mu.Lock()
	defer f.mu.Unlock()

	f.RelatedCalls = append(f.RelatedCalls, RelatedCall{UserID: userID, ItemID: itemID, N: n})

	return f.RelatedCards[:min(n, len(f.RelatedCards))], nil
}

type FakeAI struct {
	mu              sync.Mutex
	CompleteCalls   []ports.CompleteRequest
	Responses       []ports.CompleteResponse
	CompleteErr     error
	EmbedCalls      [][]string
	EmbedErr        error
	Transcript      ports.Transcript
	TranscribeCalls []string
	TranscribeErr   error
}

func (f *FakeAI) Complete(_ context.Context, r ports.CompleteRequest) (*ports.CompleteResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	i := len(f.CompleteCalls)
	f.CompleteCalls = append(f.CompleteCalls, r)

	if f.CompleteErr != nil {
		return nil, f.CompleteErr
	}

	response := scripted(f.Responses, i)

	return &response, nil
}

func (f *FakeAI) Embed(_ context.Context, texts []string, _ ports.EmbedKind) ([][]float32, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.EmbedCalls = append(f.EmbedCalls, texts)

	if f.EmbedErr != nil {
		return nil, f.EmbedErr
	}

	return lo.Map(texts, func(text string, _ int) []float32 { return embedding(text) }), nil
}

func embedding(text string) []float32 {
	vec := make([]float32, embedDims)
	sum := sha256.Sum256([]byte(text))

	var norm float64

	for i := range vec {
		block := sha256.Sum256(append(sum[:], byte(i), byte(i>>8)))
		vec[i] = float32(binary.BigEndian.Uint32(block[:4]))/float32(math.MaxUint32) - 0.5
		norm += float64(vec[i]) * float64(vec[i])
	}

	scale := float32(1 / math.Sqrt(norm))
	for i := range vec {
		vec[i] *= scale
	}

	return vec
}

func (f *FakeAI) Transcribe(_ context.Context, audioPath string) (*ports.Transcript, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.TranscribeCalls = append(f.TranscribeCalls, audioPath)

	if f.TranscribeErr != nil {
		return nil, f.TranscribeErr
	}

	transcript := f.Transcript

	return &transcript, nil
}

type QuotaCall struct {
	UserID uuid.UUID
	Kind   ports.QuotaKind
	N      int64
	Record bool
}

type FakeQuota struct {
	mu     sync.Mutex
	Calls  []QuotaCall
	Refuse map[ports.QuotaKind]bool
	Err    error
}

func (f *FakeQuota) Reserve(ctx context.Context, kind ports.QuotaKind, n int64) (bool, error) {
	userID := types.UserID(ctx)

	f.mu.Lock()
	defer f.mu.Unlock()

	f.Calls = append(f.Calls, QuotaCall{UserID: userID, Kind: kind, N: n})

	if f.Err != nil {
		return false, f.Err
	}

	return !f.Refuse[kind], nil
}

func (f *FakeQuota) Record(ctx context.Context, kind ports.QuotaKind, n int64) error {
	userID := types.UserID(ctx)

	f.mu.Lock()
	defer f.mu.Unlock()

	f.Calls = append(f.Calls, QuotaCall{UserID: userID, Kind: kind, N: n, Record: true})

	return f.Err
}

type FakeBilling struct {
	mu    sync.Mutex
	Calls []uuid.UUID
	Err   error
	Paid  bool
}

func (f *FakeBilling) IsPaid(context.Context) (bool, error) { return f.Paid, f.Err }

func (f *FakeBilling) CancelSubscription(ctx context.Context) error {
	userID := types.UserID(ctx)

	f.mu.Lock()
	defer f.mu.Unlock()

	f.Calls = append(f.Calls, userID)

	return f.Err
}

type TelegramCall struct {
	UserID uuid.UUID
	Text   string
}

type FakeTelegram struct {
	mu        sync.Mutex
	Calls     []TelegramCall
	NotLinked map[uuid.UUID]bool
	Err       error
}

func (f *FakeTelegram) SendToUser(ctx context.Context, text string) (bool, error) {
	userID := types.UserID(ctx)

	f.mu.Lock()
	defer f.mu.Unlock()

	f.Calls = append(f.Calls, TelegramCall{UserID: userID, Text: text})

	if f.NotLinked[userID] {
		return false, nil
	}

	return true, f.Err
}
