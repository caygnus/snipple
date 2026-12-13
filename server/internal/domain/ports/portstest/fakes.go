// Package portstest has fakes of the ports for other lanes' tests: each records its calls in
// Calls and returns what the test scripted. Set the fields before use and read Calls after the code under test returns.
package portstest

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"math"
	"sync"

	"github.com/google/uuid"
	"github.com/samber/lo"

	"github.com/caygnus/snipple/server/internal/domain/items"
	"github.com/caygnus/snipple/server/internal/domain/ports"
	"github.com/caygnus/snipple/server/internal/types"
)

const embedDims = 1024

// scripted is entry i of results, the last one repeating, or the zero value when empty.
func scripted[T any](results []T, i int) T { //nolint:ireturn // a generic element, not an interface
	var zero T
	if len(results) == 0 {
		return zero
	}

	return results[min(i, len(results)-1)]
}

// SaveCall is one SaveURL call.
type SaveCall struct {
	UserID uuid.UUID
	Req    ports.SaveRequest
}

// FakeSaver is a scripted ports.ItemSaver. ErrFor is keyed by Req.Post.URL; PanicOn is a URL whose call panics.
type FakeSaver struct {
	mu      sync.Mutex
	Calls   []SaveCall
	ErrFor  map[string]error
	PanicOn string
	Result  ports.SaveResult
}

// SaveURL records the call, then panics, fails or returns Result as scripted.
func (f *FakeSaver) SaveURL(_ context.Context, userID uuid.UUID, r ports.SaveRequest) (ports.SaveResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.Calls = append(f.Calls, SaveCall{UserID: userID, Req: r})

	if f.PanicOn != "" && r.Post.URL == f.PanicOn {
		panic("portstest: FakeSaver.PanicOn") //nolint:forbidigo // the fake exists to test recover paths
	}

	if err := f.ErrFor[r.Post.URL]; err != nil {
		return ports.SaveResult{}, err
	}

	if f.Result.ItemID == "" {
		return ports.SaveResult{ItemID: types.GenerateUIDWithPrefix(types.PrefixItem), Status: "queued"}, nil
	}

	return f.Result, nil
}

// SearchCall is one Search call; RelatedCall one Related call.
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

// FakeSearcher is a scripted ports.Searcher: call i returns Results[i], the last repeating.
type FakeSearcher struct {
	mu           sync.Mutex
	Calls        []SearchCall
	Results      []ports.SearchResult
	Err          error
	RelatedCalls []RelatedCall
	RelatedCards []items.Card // what Related returns, at most n of them
}

// Search records the call and returns the next scripted result or Err.
func (f *FakeSearcher) Search(_ context.Context, userID uuid.UUID, p ports.SearchParams) (ports.SearchResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	i := len(f.Calls)
	f.Calls = append(f.Calls, SearchCall{UserID: userID, Params: p})

	if f.Err != nil {
		return ports.SearchResult{}, f.Err
	}

	return scripted(f.Results, i), nil
}

// Related records the call and returns at most n of RelatedCards.
func (f *FakeSearcher) Related(_ context.Context, userID uuid.UUID, itemID string, n int) ([]items.Card, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.RelatedCalls = append(f.RelatedCalls, RelatedCall{UserID: userID, ItemID: itemID, N: n})

	return f.RelatedCards[:min(n, len(f.RelatedCards))], nil
}

// FakeAI is a scripted ports.AI. Complete returns Responses[i] (the last repeating) or CompleteErr;
// Embed is deterministic and unit length unless EmbedErr; Transcribe returns Transcript or TranscribeErr.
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

// Complete records the request and returns the next scripted response.
func (f *FakeAI) Complete(_ context.Context, r ports.CompleteRequest) (ports.CompleteResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	i := len(f.CompleteCalls)
	f.CompleteCalls = append(f.CompleteCalls, r)

	if f.CompleteErr != nil {
		return ports.CompleteResponse{}, f.CompleteErr
	}

	return scripted(f.Responses, i), nil
}

// Embed records the texts and returns one deterministic unit vector per text.
func (f *FakeAI) Embed(_ context.Context, texts []string, _ ports.EmbedKind) ([][]float32, error) { //nolint:forbidigo // embedding vectors are floats
	f.mu.Lock()
	defer f.mu.Unlock()

	f.EmbedCalls = append(f.EmbedCalls, texts)

	if f.EmbedErr != nil {
		return nil, f.EmbedErr
	}

	return lo.Map(texts, func(text string, _ int) []float32 { return embedding(text) }), nil //nolint:forbidigo // embedding vectors are floats
}

// embedding expands the SHA-256 of text to 1024 floats and scales them to length 1.
func embedding(text string) []float32 { //nolint:forbidigo // embedding vectors are floats
	vec := make([]float32, embedDims) //nolint:forbidigo // embedding vectors are floats
	sum := sha256.Sum256([]byte(text))

	var norm float64 //nolint:forbidigo // a vector length

	for i := range vec {
		block := sha256.Sum256(append(sum[:], byte(i), byte(i>>8)))
		vec[i] = float32(binary.BigEndian.Uint32(block[:4]))/float32(math.MaxUint32) - 0.5 //nolint:forbidigo // embedding vectors are floats
		norm += float64(vec[i]) * float64(vec[i])                                          //nolint:forbidigo // a vector length
	}

	scale := float32(1 / math.Sqrt(norm)) //nolint:forbidigo // embedding vectors are floats
	for i := range vec {
		vec[i] *= scale
	}

	return vec
}

// Transcribe records the path and returns Transcript or TranscribeErr.
func (f *FakeAI) Transcribe(_ context.Context, audioPath string, _ uuid.UUID) (ports.Transcript, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.TranscribeCalls = append(f.TranscribeCalls, audioPath)

	if f.TranscribeErr != nil {
		return ports.Transcript{}, f.TranscribeErr
	}

	return f.Transcript, nil
}

// QuotaCall is one Reserve (Record false) or Record call.
type QuotaCall struct {
	UserID uuid.UUID
	Kind   ports.QuotaKind
	N      int64
	Record bool
}

// FakeQuota is a ports.Quota: Reserve refuses the kinds in Refuse or fails with Err; Record never refuses.
type FakeQuota struct {
	mu     sync.Mutex
	Calls  []QuotaCall
	Refuse map[ports.QuotaKind]bool
	Err    error
}

// Reserve records the call and returns whether the kind is allowed.
func (f *FakeQuota) Reserve(_ context.Context, userID uuid.UUID, kind ports.QuotaKind, n int64) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.Calls = append(f.Calls, QuotaCall{UserID: userID, Kind: kind, N: n})

	if f.Err != nil {
		return false, f.Err
	}

	return !f.Refuse[kind], nil
}

// Record records the call and returns Err.
func (f *FakeQuota) Record(_ context.Context, userID uuid.UUID, kind ports.QuotaKind, n int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.Calls = append(f.Calls, QuotaCall{UserID: userID, Kind: kind, N: n, Record: true})

	return f.Err
}

// FakeBilling is a ports.BillingAccount that records the users whose subscription was canceled.
type FakeBilling struct {
	mu    sync.Mutex
	Calls []uuid.UUID
	Err   error
}

// CancelSubscription records the call and returns Err.
func (f *FakeBilling) CancelSubscription(_ context.Context, userID uuid.UUID) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.Calls = append(f.Calls, userID)

	return f.Err
}

// TelegramCall is one SendToUser call.
type TelegramCall struct {
	UserID uuid.UUID
	Text   string
}

// FakeTelegram is a ports.TelegramSender: a NotLinked user gets (false, nil), anyone else (true, Err).
type FakeTelegram struct {
	mu        sync.Mutex
	Calls     []TelegramCall
	NotLinked map[uuid.UUID]bool
	Err       error
}

// SendToUser records the call and reports whether the message was sent.
func (f *FakeTelegram) SendToUser(_ context.Context, userID uuid.UUID, text string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.Calls = append(f.Calls, TelegramCall{UserID: userID, Text: text})

	if f.NotLinked[userID] {
		return false, nil
	}

	return true, f.Err
}
