package dto

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/caygnus/snipple/server/internal/types"
)

// Kind says which prefix an ID carries.
type Kind interface{ Prefix() string }

// ID is an entity id on the wire: a prefix naming the kind, then a ULID (see types/uid.go).
type ID[K Kind] string

// Schema is a string with the kind's prefix in its pattern, so a client can tell kinds apart.
func (ID[K]) Schema(huma.Registry) *huma.Schema {
	var k K

	return &huma.Schema{
		Type:    huma.TypeString,
		Pattern: "^" + k.Prefix() + "_[0-9A-HJKMNP-TV-Z]{26}$",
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

func (ItemKind) Prefix() string     { return types.PrefixItem }
func (FolderKind) Prefix() string   { return types.PrefixFolder }
func (ImportKind) Prefix() string   { return types.PrefixImport }
func (ReminderKind) Prefix() string { return types.PrefixReminder }
func (DigestKind) Prefix() string   { return types.PrefixDigest }

// The id types of each entity; the API calls a folder a collection.
type (
	ItemID     = ID[ItemKind]
	FolderID   = ID[FolderKind]
	ImportID   = ID[ImportKind]
	ReminderID = ID[ReminderKind]
	DigestID   = ID[DigestKind]
)
