package collections

import (
	"context"
	"crypto/rand"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/api/dto"
	"github.com/omkar273/snipple/server/internal/config"
	domain "github.com/omkar273/snipple/server/internal/domain/collections"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	"github.com/omkar273/snipple/server/internal/types"
)

type CollectionService interface {
	PublicURL(slug string) string
	List(ctx context.Context) ([]domain.Collection, error)
	Create(ctx context.Context, req dto.CollectionName) (*domain.Collection, error)
	Rename(ctx context.Context, req dto.UpdateCollectionRequest) (*domain.Collection, error)
	Delete(ctx context.Context, id string) error
	AddItems(ctx context.Context, req dto.AddCollectionItemsRequest) error
	RemoveItem(ctx context.Context, req dto.RemoveCollectionItemInput) error
	Publish(ctx context.Context, id string) (*domain.Collection, error)
	Unpublish(ctx context.Context, id string) (*domain.Collection, error)
	Outcome(ctx context.Context, req dto.GetFolderOutcomeInput) (*Outcome, error)
}

type collectionService struct {
	repo      domain.Repository
	billing   ports.BillingService
	publicURL string
}

func NewCollectionService(repo domain.Repository, billing ports.BillingService, cfg *config.Configuration) CollectionService {
	return &collectionService{repo: repo, billing: billing, publicURL: cfg.Server.PublicURL}
}

func (s *collectionService) PublicURL(slug string) string {
	if slug == "" {
		return ""
	}

	return s.publicURL + "/c/" + slug
}

func (s *collectionService) List(ctx context.Context) ([]domain.Collection, error) {
	page, err := s.repo.List(ctx, domain.ListFilter{Limit: types.NoLimit, Expand: []types.Expand{types.ExpandItems}})
	if err != nil {
		return nil, err
	}

	return page.Items, nil
}

func (s *collectionService) Create(ctx context.Context, req dto.CollectionName) (*domain.Collection, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	return s.repo.Create(ctx, domain.Collection{ID: types.GenerateUIDWithPrefix(types.PrefixFolder), Name: req.Name})
}

func (s *collectionService) Rename(ctx context.Context, req dto.UpdateCollectionRequest) (*domain.Collection, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	return s.repo.Update(ctx, string(req.ID), domain.Changes{Name: &req.Name})
}

func (s *collectionService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

func (s *collectionService) AddItems(ctx context.Context, req dto.AddCollectionItemsRequest) error {
	_, err := s.repo.AddItems(ctx, string(req.ID), dto.ItemIDStrings(req.ItemIDs))

	return err
}

func (s *collectionService) RemoveItem(ctx context.Context, req dto.RemoveCollectionItemInput) error {
	return s.repo.RemoveItem(ctx, string(req.ID), string(req.ItemID))
}

func (s *collectionService) Publish(ctx context.Context, id string) (*domain.Collection, error) {
	return s.repo.Update(ctx, id, domain.Changes{PublicSlug: new(strings.ToLower(rand.Text()))})
}

func (s *collectionService) Unpublish(ctx context.Context, id string) (*domain.Collection, error) {
	return s.repo.Update(ctx, id, domain.Changes{PublicSlug: new("")})
}

const (
	KindShoppingList = "shopping_list"
	KindMap          = "map"

	mapsChunk = 10
)

var quantityPattern = regexp.MustCompile(`(?i)^\s*((?:[0-9]+(?:[./][0-9]+)?|[½¼¾⅓⅔])(?:\s*(?:g|kg|ml|l|cups?|tbsp|tsp|pinch))?)(?:\s+|$)`)

var esSuffixes = []string{"oes", "ches", "shes", "sses", "xes"}

var keepSuffixes = []string{"ss", "us", "is"}

type Outcome struct {
	Kind     string
	Items    []OutcomeItem
	MapsURLs []string
}

type OutcomeItem struct {
	Name       string
	Quantities []string
	Address    string
	ItemIDs    []string
}

func (s *collectionService) Outcome(ctx context.Context, req dto.GetFolderOutcomeInput) (*Outcome, error) {
	rows, err := s.repo.OutcomeRows(ctx, string(req.ID))
	if err != nil {
		return nil, err
	}

	list := shoppingList(rows)
	places := mapPlaces(rows)

	paid, err := s.billing.IsPaid(ctx)
	if err != nil {
		return nil, fmt.Errorf("check paid plan: %w", err)
	}

	if !paid {
		return nil, ierr.New(ierr.CodePaidFeature, "Folder outcomes are on the paid plan.").WithDetails(map[string]any{
			"kinds":  outcomeKinds(list.recipes, len(places)),
			"counts": map[string]int{"ingredients": len(list.items), "recipes": list.recipes, "places": len(places)},
		})
	}

	if req.Kind == KindMap {
		return &Outcome{Kind: req.Kind, Items: places, MapsURLs: mapsURLs(lo.Map(places, placeLabel))}, nil
	}

	return &Outcome{Kind: req.Kind, Items: list.items, MapsURLs: []string{}}, nil
}

func outcomeKinds(recipes, places int) []string {
	kinds := []string{}

	if recipes > 0 {
		kinds = append(kinds, KindShoppingList)
	}

	if places > 0 {
		kinds = append(kinds, KindMap)
	}

	return kinds
}

type shopping struct {
	items   []OutcomeItem
	recipes int
}

func shoppingList(rows []domain.OutcomeRow) shopping {
	items := []OutcomeItem{}
	index := map[string]int{}
	recipes := 0

	for _, row := range rows {
		touched := lo.Reduce(row.Ingredients, func(n int, line string, _ int) int {
			return n + addIngredient(&items, index, row.ItemID, line)
		}, 0)

		if touched > 0 {
			recipes++
		}
	}

	return shopping{items: items, recipes: recipes}
}

func addIngredient(items *[]OutcomeItem, index map[string]int, itemID, line string) int {
	qty, name := splitQuantity(line)
	if name = singular(name); name == "" {
		return 0
	}

	at, seen := index[name]
	if !seen {
		at = len(*items)
		index[name] = at
		*items = append(*items, OutcomeItem{Name: name, Quantities: []string{}, ItemIDs: []string{}})
	}

	row := &(*items)[at]
	if qty != "" {
		row.Quantities = append(row.Quantities, qty)
	}

	if !lo.Contains(row.ItemIDs, itemID) {
		row.ItemIDs = append(row.ItemIDs, itemID)
	}

	return 1
}

func mapPlaces(rows []domain.OutcomeRow) []OutcomeItem {
	items := []OutcomeItem{}

	for _, row := range rows {
		for _, p := range row.Places {
			if name := strings.TrimSpace(p.Name); name != "" {
				items = append(items, OutcomeItem{Name: name, Quantities: []string{}, Address: placeAddress(p), ItemIDs: []string{row.ItemID}})
			}
		}
	}

	return items
}

func placeAddress(p domain.Place) string {
	if address := strings.TrimSpace(p.Address); address != "" {
		return address
	}

	return strings.Join(lo.Compact([]string{strings.TrimSpace(p.City), strings.TrimSpace(p.Country)}), ", ")
}

func placeLabel(p OutcomeItem, _ int) string {
	if p.Address == "" {
		return p.Name
	}

	return p.Name + ", " + p.Address
}

func splitQuantity(s string) (qty, name string) {
	m := quantityPattern.FindStringSubmatch(s)
	if m == nil {
		return "", strings.TrimSpace(s)
	}

	return strings.TrimSpace(m[1]), strings.TrimSpace(s[len(m[0]):])
}

func singular(name string) string {
	words := strings.Fields(strings.ToLower(name))
	if len(words) == 0 {
		return ""
	}

	last := len(words) - 1
	words[last] = singularWord(words[last])

	return strings.Join(words, " ")
}

func singularWord(w string) string {
	hasSuffix := func(suffix string) bool { return strings.HasSuffix(w, suffix) }

	switch {
	case hasSuffix("ies") && len(w) > 4:
		return strings.TrimSuffix(w, "ies") + "y"
	case lo.SomeBy(esSuffixes, hasSuffix):
		return strings.TrimSuffix(w, "es")
	case hasSuffix("s") && !lo.SomeBy(keepSuffixes, hasSuffix):
		return strings.TrimSuffix(w, "s")
	default:
		return w
	}
}

func mapsURLs(places []string) []string {
	return lo.Map(lo.Chunk(places, mapsChunk), func(chunk []string, _ int) string {
		last := len(chunk) - 1
		q := url.Values{"api": {"1"}, "destination": {chunk[last]}}

		if last > 0 {
			q.Set("waypoints", strings.Join(chunk[:last], "|"))
		}

		return "https://www.google.com/maps/dir/?" + q.Encode()
	})
}
