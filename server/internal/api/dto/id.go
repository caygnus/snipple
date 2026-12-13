package dto

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/caygnus/snipple/server/internal/ids"
)

// Kind says which prefix an ID carries.
type Kind interface{ Prefix() ids.Prefix }

// ID is an entity id on the wire: a prefix naming the kind, then a UUIDv7 (see package ids).
type ID[K Kind] string

// Schema is a string with the kind's prefix in its pattern, so a client can tell kinds apart.
func (ID[K]) Schema(huma.Registry) *huma.Schema {
	var k K

	return &huma.Schema{
		Type:    huma.TypeString,
		Pattern: "^" + k.Prefix().String() + "_[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$",
	}
}

// ItemKind, FolderKind and the rest mark the id kinds the contract uses.
type (
	ItemKind     struct{}
	FolderKind   struct{}
	ImportKind   struct{}
	ReminderKind struct{}
	DigestKind   struct{}
)

func (ItemKind) Prefix() ids.Prefix     { return ids.Item }
func (FolderKind) Prefix() ids.Prefix   { return ids.Folder }
func (ImportKind) Prefix() ids.Prefix   { return ids.Import }
func (ReminderKind) Prefix() ids.Prefix { return ids.Reminder }
func (DigestKind) Prefix() ids.Prefix   { return ids.Digest }

// The id types of each entity; the API calls a folder a collection.
type (
	ItemID     = ID[ItemKind]
	FolderID   = ID[FolderKind]
	ImportID   = ID[ImportKind]
	ReminderID = ID[ReminderKind]
	DigestID   = ID[DigestKind]
)
