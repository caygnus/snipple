package public

import (
	"bytes"
	_ "embed"
	"html/template"
	"net/http"
	"regexp"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	domain "github.com/omkar273/snipple/server/internal/domain/public"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	postgres "github.com/omkar273/snipple/server/internal/repository/postgres/public"
)

//go:embed page.html
var pageHTML string

const contentSecurityPolicy = "default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

var slugPattern = regexp.MustCompile(`^[a-z2-7]{26}$`)

type view struct {
	Title   string
	Heading string
	Items   []domain.Item
	Empty   bool
	Message string
}

type handler struct {
	repo     domain.Repository
	logger   *zap.Logger
	template *template.Template
}

func NewHandler(pool *pgxpool.Pool, logger *zap.Logger) http.Handler {
	return &handler{repo: postgres.New(pool), logger: logger, template: template.Must(template.New("page").Parse(pageHTML))}
}

func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if !slugPattern.MatchString(slug) {
		h.fail(w, http.StatusNotFound, "Not found", "That page isn't here.")

		return
	}

	page, err := h.repo.Page(r.Context(), slug)

	switch {
	case ierr.Is(err, ierr.CodeNotFound):
		h.fail(w, http.StatusNotFound, "Not found", "That page isn't here.")
	case err != nil:
		h.logger.Error("public_page_failed", zap.Error(err))
		h.fail(w, http.StatusInternalServerError, "Something went wrong", "Please try again in a moment.")
	default:
		h.render(w, http.StatusOK, view{
			Title: page.Name, Heading: page.Name, Items: page.Items, Empty: len(page.Items) == 0, Message: "Nothing here yet",
		})
	}
}

func (h *handler) fail(w http.ResponseWriter, status int, heading, message string) {
	h.render(w, status, view{Title: heading, Heading: heading, Empty: true, Message: message})
}

func (h *handler) render(w http.ResponseWriter, status int, v view) {
	var body bytes.Buffer
	if err := h.template.Execute(&body, v); err != nil {
		h.logger.Error("public_page_failed", zap.Error(err))
		http.Error(w, "Something went wrong", http.StatusInternalServerError)

		return
	}

	header := w.Header()
	header.Set("Content-Type", "text/html; charset=utf-8")
	header.Set("Content-Security-Policy", contentSecurityPolicy)
	header.Set("Referrer-Policy", "no-referrer")
	header.Set("X-Content-Type-Options", "nosniff")

	if status == http.StatusOK {
		header.Set("Cache-Control", "public, max-age=60")
	} else {
		header.Set("Cache-Control", "no-store")
	}

	w.WriteHeader(status)
	_, _ = w.Write(body.Bytes())
}
