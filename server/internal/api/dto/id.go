package dto

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/omkar273/snipple/server/internal/types"
)

type Kind interface{ Prefix() string }

type ID[K Kind] string

func (ID[K]) Schema(huma.Registry) *huma.Schema {
	var k K

	return &huma.Schema{
		Type:    huma.TypeString,
		Pattern: "^" + k.Prefix() + "_[0-9A-HJKMNP-TV-Z]{26}$",
	}
}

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

type (
	ItemID     = ID[ItemKind]
	FolderID   = ID[FolderKind]
	ImportID   = ID[ImportKind]
	ReminderID = ID[ReminderKind]
	DigestID   = ID[DigestKind]
)
