package dodotest

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/omkar273/snipple/server/pkg/payments"
)

const (
	keyMessage    = "message"
	keyCustomerID = "customer_id"
	keyEmail      = "email"
	keyName       = "name"
)

type call struct {
	method string
	path   string
	body   []byte
}

type failure struct {
	method string
	prefix string
	status int
	left   int
}

type queue struct {
	states []payments.Subscription
	next   int
}

func (q *queue) current() payments.Subscription {
	return q.states[min(q.next, len(q.states)-1)]
}

type Server struct {
	*httptest.Server

	mu        sync.Mutex
	subs      map[string]*queue
	customers int
	calls     []call
	failures  []*failure
}

func NewServer(tb testing.TB) *Server {
	tb.Helper()
	s := &Server{subs: map[string]*queue{}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /subscriptions/{id}", s.getSubscription)
	mux.HandleFunc("PATCH /subscriptions/{id}", s.patchSubscription)
	mux.HandleFunc("POST /customers", s.createCustomer)
	mux.HandleFunc("POST /checkouts", createCheckout)
	mux.HandleFunc("POST /customers/{id}/customer-portal/session", createPortal)
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		r.Body = io.NopCloser(strings.NewReader(string(body)))
		if status := s.record(r, body); status != 0 {
			writeJSON(w, status, map[string]any{keyMessage: "dodotest: injected failure"})

			return
		}
		mux.ServeHTTP(w, r)
	}))
	tb.Cleanup(s.Close)

	return s
}

func (s *Server) SetSubscription(id string, states ...payments.Subscription) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(states) == 0 {
		delete(s.subs, id)

		return
	}
	s.subs[id] = &queue{states: states}
}

func (s *Server) Calls(method, pathPrefix string) int {
	return len(s.Bodies(method, pathPrefix))
}

func (s *Server) Bodies(method, pathPrefix string) [][]byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out [][]byte
	for _, c := range s.calls {
		if c.method == method && strings.HasPrefix(c.path, pathPrefix) {
			out = append(out, c.body)
		}
	}

	return out
}

func (s *Server) Fail(method, pathPrefix string, status, times int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failures = append(s.failures, &failure{method: method, prefix: pathPrefix, status: status, left: times})
}

func (s *Server) record(r *http.Request, body []byte) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls = append(s.calls, call{method: r.Method, path: r.URL.Path, body: body})
	for _, f := range s.failures {
		if f.left > 0 && f.method == r.Method && strings.HasPrefix(r.URL.Path, f.prefix) {
			f.left--

			return f.status
		}
	}

	return 0
}

func (s *Server) getSubscription(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	q, ok := s.subs[r.PathValue("id")]
	var sub payments.Subscription
	if ok {
		sub = q.current()
		q.next++
	}
	s.mu.Unlock()
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]any{keyMessage: "subscription not found"})

		return
	}
	writeJSON(w, http.StatusOK, subscriptionJSON(sub))
}

func (s *Server) patchSubscription(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	q, ok := s.subs[r.PathValue("id")]
	var sub payments.Subscription
	if ok {
		sub = q.current()
	}
	s.mu.Unlock()
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]any{keyMessage: "subscription not found"})

		return
	}
	writeJSON(w, http.StatusOK, subscriptionJSON(sub))
}

func (s *Server) createCustomer(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
		Name  string `json:"name"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	s.mu.Lock()
	s.customers++
	id := fmt.Sprintf("cus_test_%d", s.customers)
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{
		keyCustomerID: id, keyEmail: req.Email, keyName: req.Name,
		"business_id": "bus_test", "created_at": "2027-01-15T00:00:00Z",
	})
}

func createCheckout(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"session_id": "s_1", "checkout_url": "https://test.checkout/s_1"})
}

func createPortal(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"link": "https://test.portal/p_1"})
}

func subscriptionJSON(s payments.Subscription) map[string]any {
	return map[string]any{
		"subscription_id":             s.ID,
		"customer":                    map[string]any{keyCustomerID: s.CustomerID, keyEmail: "test@example.com", keyName: "Test"},
		"status":                      string(s.Status),
		"next_billing_date":           s.PeriodEnd.UTC().Format(time.RFC3339),
		"cancel_at_next_billing_date": s.CancelAtPeriodEnd,
		"metadata":                    s.Metadata,
	}
}

func writeJSON(w http.ResponseWriter, status int, v map[string]any) {
	b, err := json.Marshal(v)
	if err != nil {
		fail("dodotest: " + err.Error())
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(b)
}
