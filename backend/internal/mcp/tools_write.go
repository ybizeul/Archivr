package mcp

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/archivr/backend/internal/archive"
)

const (
	maxTagsPerCall = 50
	maxTagRunes    = 100
)

func (t *tools) registerWrite(srv *mcp.Server) {
	no, yes := false, true
	mcp.AddTool(srv, &mcp.Tool{
		Name: "update_document",
		Description: "Change a document's metadata. Only the fields you pass are changed; the rest stay as they are. " +
			"An empty string clears document_date, type, correspondent and valid_until. tags replaces the whole tag list " +
			"(an empty list removes every tag); use add_document_tags or remove_document_tags to change single tags. " +
			"type is a type name and creates the type when it does not exist yet; see list_catalog for the existing ones. " +
			"A new title renames the file and a new folder_id moves it. The file's content and OCR text are never changed. " +
			"Returns the document as it is afterwards.",
		Annotations: &mcp.ToolAnnotations{
			Title: "Update document metadata", DestructiveHint: &yes, IdempotentHint: true, OpenWorldHint: &no,
		},
	}, t.updateDocument)
	mcp.AddTool(srv, &mcp.Tool{
		Name: "add_document_tags",
		Description: "Add tags to a document and keep the ones it already has. Tags that are already on the document " +
			"are ignored, and a tag that does not exist yet is created. Returns the document as it is afterwards.",
		Annotations: &mcp.ToolAnnotations{
			Title: "Add tags to a document", DestructiveHint: &no, IdempotentHint: true, OpenWorldHint: &no,
		},
	}, t.addDocumentTags)
	mcp.AddTool(srv, &mcp.Tool{
		Name: "remove_document_tags",
		Description: "Remove tags from a document and keep the others. Names are matched without regard to case; " +
			"a tag the document does not have is ignored. A tag no document carries any more is deleted. " +
			"Returns the document as it is afterwards.",
		Annotations: &mcp.ToolAnnotations{
			Title: "Remove tags from a document", DestructiveHint: &yes, IdempotentHint: true, OpenWorldHint: &no,
		},
	}, t.removeDocumentTags)
}

// UpdateInput is the input of update_document. A field that is left out is not changed.
type UpdateInput struct {
	ID            int64     `json:"id" jsonschema:"the document number"`
	Title         *string   `json:"title,omitempty" jsonschema:"new title, 1 to 300 characters"`
	DocumentDate  *string   `json:"document_date,omitempty" jsonschema:"the date on the document, YYYY-MM-DD; empty string clears it"`
	Type          *string   `json:"type,omitempty" jsonschema:"document type name, created when new; empty string clears the type"`
	Correspondent *string   `json:"correspondent,omitempty" jsonschema:"sender or counterparty, up to 200 characters; empty string clears it"`
	Comment       *string   `json:"comment,omitempty" jsonschema:"optional comment, up to 2000 characters; empty string clears it"`
	Stamp         *string   `json:"stamp,omitempty" jsonschema:"optional stamp displayed on the document, up to 100 characters; empty string clears it"`
	Tags          *[]string `json:"tags,omitempty" jsonschema:"the complete new tag list; an empty list removes every tag"`
	FolderID      *int64    `json:"folder_id,omitempty" jsonschema:"move the document to this folder; see list_folders"`
	ValidUntil    *string   `json:"valid_until,omitempty" jsonschema:"last valid day, YYYY-MM-DD; the document moves to Trash after it; empty string clears it"`
}

// TagsInput is the input of add_document_tags and remove_document_tags.
type TagsInput struct {
	ID   int64    `json:"id" jsonschema:"the document number"`
	Tags []string `json:"tags" jsonschema:"tag names, at most 50 per call"`
}

// actor makes the archive act for the signed-in user: a document or folder the user cannot
// see is then reported as not found, and a hidden folder is no valid destination.
func (t *tools) actor(ctx context.Context) context.Context {
	return archive.WithActor(ctx, t.user.ID)
}

// patch applies a change to a document the user can see and returns the result.
func (t *tools) patch(ctx context.Context, id int64, p archive.Patch) (Doc, error) {
	ctx = t.actor(ctx)
	// Archive.Update checks visibility too; this check comes first so that a hidden document
	// is never touched, whatever the archive layer does.
	if _, err := t.document(ctx, id); err != nil {
		return Doc{}, t.fail(err, "document")
	}
	doc, err := t.Archive.Update(ctx, id, p)
	if err != nil {
		return Doc{}, t.fail(err, "document")
	}
	// The favorite flag is per user, so it is read again for this user.
	one, err := t.document(ctx, doc.ID)
	if err != nil {
		return Doc{}, t.fail(err, "document")
	}
	return toDoc(one), nil
}

func (t *tools) updateDocument(ctx context.Context, _ *mcp.CallToolRequest, in UpdateInput) (*mcp.CallToolResult, Doc, error) {
	if in.ID <= 0 {
		return nil, Doc{}, userError("id must be a positive number")
	}
	if in.Title == nil && in.DocumentDate == nil && in.Type == nil && in.Correspondent == nil &&
		in.Comment == nil && in.Stamp == nil && in.Tags == nil && in.FolderID == nil && in.ValidUntil == nil {
		return nil, Doc{}, userError("nothing to change: pass at least one of title, document_date, type, correspondent, comment, stamp, tags, folder_id or valid_until")
	}
	p := archive.Patch{
		Title: in.Title, DocumentDate: in.DocumentDate, Type: in.Type, Correspondent: in.Correspondent,
		Comment: in.Comment, Stamp: in.Stamp, FolderID: in.FolderID, ValidUntil: in.ValidUntil,
	}
	if in.Tags != nil {
		tags, err := cleanTags(*in.Tags)
		if err != nil {
			return nil, Doc{}, err
		}
		p.Tags = &tags
	}
	doc, err := t.patch(ctx, in.ID, p)
	return nil, doc, err
}

func (t *tools) addDocumentTags(ctx context.Context, _ *mcp.CallToolRequest, in TagsInput) (*mcp.CallToolResult, Doc, error) {
	return t.changeTags(ctx, in, func(have, given []string) []string { return append(have, given...) })
}

func (t *tools) removeDocumentTags(ctx context.Context, _ *mcp.CallToolRequest, in TagsInput) (*mcp.CallToolResult, Doc, error) {
	return t.changeTags(ctx, in, func(have, given []string) []string {
		drop := map[string]bool{}
		for _, g := range given {
			drop[strings.ToLower(g)] = true
		}
		keep := make([]string, 0, len(have))
		for _, h := range have {
			if !drop[strings.ToLower(h)] {
				keep = append(keep, h)
			}
		}
		return keep
	})
}

// changeTags computes a new tag list from the document's current tags and the ones given.
func (t *tools) changeTags(ctx context.Context, in TagsInput, change func(have, given []string) []string) (*mcp.CallToolResult, Doc, error) {
	if in.ID <= 0 {
		return nil, Doc{}, userError("id must be a positive number")
	}
	given, err := cleanTags(in.Tags)
	if err != nil {
		return nil, Doc{}, err
	}
	if len(given) == 0 {
		return nil, Doc{}, userError("tags needs at least one tag name")
	}
	ctx = t.actor(ctx)
	cur, err := t.document(ctx, in.ID)
	if err != nil {
		return nil, Doc{}, t.fail(err, "document")
	}
	next := change(append([]string{}, cur.Tags...), given)
	doc, err := t.patch(ctx, in.ID, archive.Patch{Tags: &next})
	return nil, doc, err
}

// cleanTags collapses whitespace, drops empty names and repeats, and checks the limits.
func cleanTags(in []string) ([]string, error) {
	if len(in) > maxTagsPerCall {
		return nil, userError("at most 50 tags per call")
	}
	out := make([]string, 0, len(in))
	seen := map[string]bool{}
	for _, raw := range in {
		name := strings.Join(strings.Fields(raw), " ")
		if name == "" {
			continue
		}
		if utf8.RuneCountInString(name) > maxTagRunes {
			return nil, userError("a tag name is at most 100 characters")
		}
		key := strings.ToLower(name)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, name)
	}
	return out, nil
}
