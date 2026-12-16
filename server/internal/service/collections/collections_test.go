package collections_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/omkar273/snipple/server/internal/api/dto"
	"github.com/omkar273/snipple/server/internal/config"
	domain "github.com/omkar273/snipple/server/internal/domain/collections"
	"github.com/omkar273/snipple/server/internal/domain/ports/portstest"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	"github.com/omkar273/snipple/server/internal/repository"
	"github.com/omkar273/snipple/server/internal/service/collections"
	"github.com/omkar273/snipple/server/internal/testdb"
	"github.com/omkar273/snipple/server/internal/types"
)

type rig struct {
	env  *testdb.Env
	svc  collections.CollectionService
	user uuid.UUID
}

func newRig(t *testing.T) rig {
	t.Helper()

	env := testdb.New(t)

	return rig{env: env, svc: collections.NewCollectionService(repository.NewCollectionRepository(repository.NewParams(env.Pool)), &portstest.FakeBilling{Paid: true}, &config.Configuration{}), user: env.NewUser(t).ID}
}

func (r rig) folder(t *testing.T) domain.Collection {
	t.Helper()

	c, err := r.svc.Create(types.WithUserID(t.Context(), r.user), dto.CollectionName{Name: "Dinner " + uuid.NewString()})
	require.NoError(t, err)

	return *c
}

func (r rig) find(t *testing.T, user uuid.UUID, id string) (domain.Collection, bool) {
	t.Helper()

	list, err := r.svc.List(types.WithUserID(t.Context(), user))
	require.NoError(t, err)

	return lo.Find(list, func(c domain.Collection) bool { return c.ID == id })
}

func TestAddCollectionItemsIsolation(t *testing.T) {
	r := newRig(t)
	other := r.env.NewUser(t).ID
	mine, theirs := r.env.NewItem(t, r.user, testdb.Item{Title: "mine"}), r.env.NewItem(t, other, testdb.Item{Title: "theirs"})
	folder := r.folder(t)

	require.NoError(t, r.svc.AddItems(types.WithUserID(t.Context(), r.user), dto.AddCollectionItemsRequest{ID: dto.FolderID(folder.ID), ItemIDs: []dto.ItemID{dto.ItemID(mine), dto.ItemID(theirs)}}))

	got, ok := r.find(t, r.user, folder.ID)
	require.True(t, ok)
	assert.Equal(t, 1, got.ItemCount)

	var foreign int
	require.NoError(t, r.env.Owner.QueryRow(t.Context(), `select count(*) from app.collection_items where item_id = $1`, theirs).Scan(&foreign))
	assert.Zero(t, foreign)

	err := r.svc.AddItems(types.WithUserID(t.Context(), other), dto.AddCollectionItemsRequest{ID: dto.FolderID(folder.ID), ItemIDs: []dto.ItemID{dto.ItemID(theirs)}})
	assert.True(t, ierr.Is(err, ierr.CodeCollectionNotFound))

	_, visible := r.find(t, other, folder.ID)
	assert.False(t, visible)

	_, err = r.svc.Publish(types.WithUserID(t.Context(), other), folder.ID)
	assert.True(t, ierr.Is(err, ierr.CodeCollectionNotFound))
	assert.True(t, ierr.Is(r.svc.Delete(types.WithUserID(t.Context(), other), folder.ID), ierr.CodeCollectionNotFound))
}

func TestCollectionsArchived(t *testing.T) {
	r := newRig(t)
	item := r.env.NewItem(t, r.user, testdb.Item{Title: "mine"})
	archivedItem := r.env.NewItem(t, r.user, testdb.Item{Title: "archived", Archived: true})
	kept, deleted := r.folder(t), r.folder(t)

	require.NoError(t, r.svc.AddItems(types.WithUserID(t.Context(), r.user), dto.AddCollectionItemsRequest{ID: dto.FolderID(kept.ID), ItemIDs: []dto.ItemID{dto.ItemID(item), dto.ItemID(archivedItem)}}))
	require.NoError(t, r.svc.AddItems(types.WithUserID(t.Context(), r.user), dto.AddCollectionItemsRequest{ID: dto.FolderID(deleted.ID), ItemIDs: []dto.ItemID{dto.ItemID(item)}}))
	require.NoError(t, r.svc.Delete(types.WithUserID(t.Context(), r.user), deleted.ID))

	got, ok := r.find(t, r.user, kept.ID)
	require.True(t, ok)
	assert.Equal(t, 1, got.ItemCount)

	_, ok = r.find(t, r.user, deleted.ID)
	assert.False(t, ok)

	assert.True(t, ierr.Is(r.svc.AddItems(types.WithUserID(t.Context(), r.user), dto.AddCollectionItemsRequest{ID: dto.FolderID(deleted.ID), ItemIDs: []dto.ItemID{dto.ItemID(item)}}), ierr.CodeCollectionNotFound))
	assert.True(t, ierr.Is(r.svc.Delete(types.WithUserID(t.Context(), r.user), deleted.ID), ierr.CodeCollectionNotFound))

	require.NoError(t, r.svc.RemoveItem(types.WithUserID(t.Context(), r.user), dto.RemoveCollectionItemInput{ID: dto.FolderID(kept.ID), ItemID: dto.ItemID(item)}))
	assert.True(t, ierr.Is(r.svc.RemoveItem(types.WithUserID(t.Context(), r.user), dto.RemoveCollectionItemInput{ID: dto.FolderID(kept.ID), ItemID: dto.ItemID(item)}), ierr.CodeCollectionNotFound))

	got, _ = r.find(t, r.user, kept.ID)
	assert.Zero(t, got.ItemCount)
}

func TestPublishKeepsSlugUntilUnpublished(t *testing.T) {
	r := newRig(t)
	folder := r.folder(t)

	first, err := r.svc.Publish(types.WithUserID(t.Context(), r.user), folder.ID)
	require.NoError(t, err)
	again, err := r.svc.Publish(types.WithUserID(t.Context(), r.user), folder.ID)
	require.NoError(t, err)

	assert.Regexp(t, `^[a-z2-7]{26}$`, first.PublicSlug)
	assert.Equal(t, first.PublicSlug, again.PublicSlug)
	assert.Equal(t, "/c/"+first.PublicSlug, r.svc.PublicURL(first.PublicSlug))

	off, err := r.svc.Unpublish(types.WithUserID(t.Context(), r.user), folder.ID)
	require.NoError(t, err)
	assert.Empty(t, off.PublicSlug)
}
