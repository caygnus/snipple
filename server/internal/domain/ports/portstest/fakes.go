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

func scripted[T any](results []T, i int) T { //nolint:ireturn // a generic element, not an interface
	var zero T
	if len(results) == 0 {
		return zero
	}

	return results[min(i, len(results)-1)]
}

type SaveCall struct {
	UserID uuid.UUID
	Req    ports.SaveRequest
}

type FakeSaver struct {
	mu      sync.Mutex
	Calls   []SaveCall
	ErrFor  map[string]error
	PanicOn string
	Result  ports.SaveResult
}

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
	RelatedCards []items.Card // what Related returns, at most n of them
}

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

func (f *FakeSearcher) Related(_ context.Context, userID uuid.UUID, itemID string, n int) ([]items.Card, error) {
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

func (f *FakeAI) Embed(_ context.Context, texts []string, _ ports.EmbedKind) ([][]float32, error) { //nolint:forbidigo // embedding vectors are floats
	f.mu.Lock()
	defer f.mu.Unlock()

	f.EmbedCalls = append(f.EmbedCalls, texts)

	if f.EmbedErr != nil {
		return nil, f.EmbedErr
	}

	return lo.Map(texts, func(text string, _ int) []float32 { return embedding(text) }), nil //nolint:forbidigo // embedding vectors are floats
}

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

func (f *FakeAI) Transcribe(_ context.Context, audioPath string, _ uuid.UUID) (ports.Transcript, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.TranscribeCalls = append(f.TranscribeCalls, audioPath)

	if f.TranscribeErr != nil {
		return ports.Transcript{}, f.TranscribeErr
	}

	return f.Transcript, nil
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

func (f *FakeQuota) Reserve(_ context.Context, userID uuid.UUID, kind ports.QuotaKind, n int64) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.Calls = append(f.Calls, QuotaCall{UserID: userID, Kind: kind, N: n})

	if f.Err != nil {
		return false, f.Err
	}

	return !f.Refuse[kind], nil
}

func (f *FakeQuota) Record(_ context.Context, userID uuid.UUID, kind ports.QuotaKind, n int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.Calls = append(f.Calls, QuotaCall{UserID: userID, Kind: kind, N: n, Record: true})

	return f.Err
}

type FakeBilling struct {
	mu    sync.Mutex
	Calls []uuid.UUID
	Err   error
}

func (f *FakeBilling) CancelSubscription(_ context.Context, userID uuid.UUID) error {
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

func (f *FakeTelegram) SendToUser(_ context.Context, userID uuid.UUID, text string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.Calls = append(f.Calls, TelegramCall{UserID: userID, Text: text})

	if f.NotLinked[userID] {
		return false, nil
	}

	return true, f.Err
}
