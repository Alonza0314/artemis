package mcp

import (
	"backend/model"
	gocontext "context"
)

type notesOut struct {
	Notes []model.NoteSummary `json:"notes"`
}

type noteOut struct {
	Note model.Note `json:"note"`
}

type deletedOut struct {
	Deleted bool `json:"deleted"`
}

type noteIn struct {
	NovelRef
	NoteID string `json:"noteId" jsonschema:"id of the note (from list_notes or get_novel_overview)"`
}

type createNoteIn struct {
	NovelRef
	Title   string `json:"title,omitempty" jsonschema:"optional title, at most 100 characters"`
	Content string `json:"content" jsonschema:"the note text in Markdown, at most 50000 characters"`
}

type updateNoteIn struct {
	NovelRef
	NoteID  string  `json:"noteId" jsonschema:"id of the note"`
	Version int     `json:"version" jsonschema:"the version of the note your change is based on (from get_note); a stale version is refused with NOTE_CONFLICT"`
	Title   *string `json:"title,omitempty" jsonschema:"new title, at most 100 characters; omit to keep"`
	Content *string `json:"content,omitempty" jsonschema:"new Markdown content (replaces the whole text), at most 50000 characters; omit to keep"`
	Pinned  *bool   `json:"pinned,omitempty" jsonschema:"pin the note to the top of the list; omit to keep"`
}

func (s *Server) addNoteTools() {
	addTool(s, toolSpec{
		name:     "list_notes",
		title:    "List notes",
		readOnly: true,
		description: "List the notes (隨筆) of a novel: pinned first, then the most recently updated. Each has its id, title, a short excerpt and its version; " +
			"read the full Markdown text with get_note. The author's notes are the source of truth for the story.",
	}, func(_ gocontext.Context, c *caller, in novelIn) (*notesOut, *toolError) {
		notes, errDetail := s.proc.ListMyNotes(c.user.ID, in.NovelID)
		if errDetail != nil {
			return nil, fromDetail(errDetail)
		}
		if notes == nil {
			notes = []model.NoteSummary{}
		}
		return &notesOut{Notes: notes}, nil
	})

	addTool(s, toolSpec{
		name:        "get_note",
		title:       "Read a note",
		readOnly:    true,
		description: "Read one note with its full Markdown content and its version (pass the version to update_note).",
	}, func(_ gocontext.Context, c *caller, in noteIn) (*noteOut, *toolError) {
		note, errDetail := s.proc.GetMyNote(c.user.ID, in.NovelID, in.NoteID)
		if errDetail != nil {
			return nil, fromDetail(errDetail)
		}
		return &noteOut{Note: *note}, nil
	})

	addTool(s, toolSpec{
		name:    "create_note",
		title:   "Create a note",
		argCode: model.ErrCodeInvalidNote,
		description: "Add a new note to the novel (Markdown, title at most 100 characters, content at most 50000). " +
			"Use notes for your proposals, summaries, research and findings, so the author can read and decide. " +
			"Write in the language of the author's notes.",
	}, func(_ gocontext.Context, c *caller, in createNoteIn) (*noteOut, *toolError) {
		note, errDetail := s.proc.CreateMyNote(c.actor(), in.NovelID, &model.RequestCreateNote{Title: in.Title, Content: in.Content})
		if errDetail != nil {
			return nil, fromDetail(errDetail)
		}
		return &noteOut{Note: *note}, nil
	})

	addTool(s, toolSpec{
		name:    "update_note",
		title:   "Update a note",
		argCode: model.ErrCodeInvalidNote,
		description: "Change a note. Partial: title, content and pinned keep their current value when omitted (content replaces the whole text when given). " +
			"version is required: the version you read with get_note. If the note changed since (the author may be editing it), the update is refused " +
			"with NOTE_CONFLICT; read it again and re-apply your change. Be careful with the author's own notes: prefer adding to them, " +
			"or writing a new note with your proposal, over rewriting what they wrote.",
	}, func(_ gocontext.Context, c *caller, in updateNoteIn) (*noteOut, *toolError) {
		cur, errDetail := s.proc.GetMyNote(c.user.ID, in.NovelID, in.NoteID)
		if errDetail != nil {
			return nil, fromDetail(errDetail)
		}
		// the version the AI passed goes to the processor, so a change based
		// on a stale read is a NOTE_CONFLICT even though the merge used the
		// current values
		req := &model.RequestNote{Version: in.Version, Title: cur.Title, Content: cur.Content, Pinned: cur.Pinned}
		if in.Title != nil {
			req.Title = *in.Title
		}
		if in.Content != nil {
			req.Content = *in.Content
		}
		if in.Pinned != nil {
			req.Pinned = *in.Pinned
		}
		note, errDetail := s.proc.UpdateMyNote(c.actor(), in.NovelID, in.NoteID, req)
		if errDetail != nil {
			return nil, fromDetail(errDetail)
		}
		return &noteOut{Note: *note}, nil
	})

	addTool(s, toolSpec{
		name:        "delete_note",
		title:       "Delete a note",
		destructive: true,
		description: "Delete a note. Only delete notes you created yourself or that the author asked you to delete; the author's notes are their material. " +
			"The deletion is recorded and the author can undo it.",
	}, func(_ gocontext.Context, c *caller, in noteIn) (*deletedOut, *toolError) {
		if errDetail := s.proc.DeleteMyNote(c.actor(), in.NovelID, in.NoteID); errDetail != nil {
			return nil, fromDetail(errDetail)
		}
		return &deletedOut{Deleted: true}, nil
	})
}
