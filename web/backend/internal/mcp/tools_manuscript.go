package mcp

import (
	"backend/model"
	gocontext "context"
)

type manuscriptOut struct {
	Manuscript model.Manuscript `json:"manuscript"`
}

type chapterOut struct {
	Chapter model.Chapter `json:"chapter"`
}

type volumeOut struct {
	Volume model.Volume `json:"volume"`
}

type chapterIn struct {
	NovelRef
	ChapterID string `json:"chapterId" jsonschema:"id of the chapter (from get_manuscript)"`
}

type createVolumeIn struct {
	NovelRef
	Title string `json:"title,omitempty" jsonschema:"optional title of the volume, at most 100 characters (empty shows as untitled)"`
}

type updateVolumeIn struct {
	NovelRef
	VolumeID string `json:"volumeId" jsonschema:"id of the volume (from get_manuscript)"`
	Title    string `json:"title" jsonschema:"the new title, at most 100 characters (may be empty)"`
}

type volumeIn struct {
	NovelRef
	VolumeID string `json:"volumeId" jsonschema:"id of the volume (from get_manuscript)"`
}

type createChapterIn struct {
	NovelRef
	VolumeID string `json:"volumeId" jsonschema:"id of the volume the chapter is added to (at its end)"`
	Title    string `json:"title,omitempty" jsonschema:"optional chapter title, at most 100 characters"`
	Content  string `json:"content,omitempty" jsonschema:"optional chapter text: plain text (no Markdown), paragraphs separated by line breaks or blank lines, at most 100000 characters"`
}

type updateChapterIn struct {
	NovelRef
	ChapterID string  `json:"chapterId" jsonschema:"id of the chapter"`
	Version   int     `json:"version" jsonschema:"the version of the chapter your change is based on (from get_chapter); a stale version is refused with CHAPTER_CONFLICT"`
	Title     *string `json:"title,omitempty" jsonschema:"new title, at most 100 characters; omit to keep"`
	Content   *string `json:"content,omitempty" jsonschema:"new chapter text (replaces the whole text): plain text, paragraphs separated by line breaks or blank lines, at most 100000 characters; omit to keep"`
}

type orderVolumeIn struct {
	ID         string   `json:"id" jsonschema:"id of a volume"`
	ChapterIDs []string `json:"chapterIds" jsonschema:"ids of the chapters this volume should hold, in reading order"`
}

type reorderManuscriptIn struct {
	NovelRef
	Volumes []orderVolumeIn `json:"volumes" jsonschema:"the complete new order: every volume of the novel exactly once, in reading order, each with every chapter it should hold; every chapter exactly once"`
}

// chapterStatusHelp explains the chapter statuses to the AI.
const chapterStatusHelp = "Status: draft (being written), pending (in review, locked: it cannot be changed), rejected (the reviewer rejected it; " +
	"review.feedback says what to change), approved (passed review, not yet published) or published (readers can read it; " +
	"hasUnpublishedChanges means the text differs from what readers see)."

func (s *Server) addManuscriptTools() {
	addTool(s, toolSpec{
		name:     "get_manuscript",
		title:    "Table of contents",
		readOnly: true,
		description: "The table of contents of the novel's manuscript (正文): its volumes (卷) in reading order, each with its chapters (章) in order - id, title, " +
			"word count (characters without whitespace), version and review status - plus the word counts per volume and in total. " +
			chapterStatusHelp + " No chapter text: read a chapter with get_chapter.",
	}, func(_ gocontext.Context, c *caller, in novelIn) (*manuscriptOut, *toolError) {
		m, errDetail := s.proc.GetMyManuscript(c.user.ID, in.NovelID)
		if errDetail != nil {
			return nil, fromDetail(errDetail)
		}
		return &manuscriptOut{Manuscript: *m}, nil
	})

	addTool(s, toolSpec{
		name:     "get_chapter",
		title:    "Read a chapter",
		readOnly: true,
		description: "Read one chapter with its full text (plain text, paragraphs separated by line breaks) and its version (pass the version to update_chapter), " +
			"plus its review status, the reviewer's latest decision and feedback (review), publishedAt and hasUnpublishedChanges. " +
			"Read the chapters before the one you work on to match the author's style, voice and the story so far. " +
			"When a chapter was rejected, review.feedback says what the reviewer wants changed.",
	}, func(_ gocontext.Context, c *caller, in chapterIn) (*chapterOut, *toolError) {
		ch, errDetail := s.proc.GetMyChapter(c.user.ID, in.NovelID, in.ChapterID)
		if errDetail != nil {
			return nil, fromDetail(errDetail)
		}
		return &chapterOut{Chapter: *ch}, nil
	})

	addTool(s, toolSpec{
		name:    "create_volume",
		title:   "Create a volume",
		argCode: model.ErrCodeInvalidVolume,
		description: "Add a new volume (卷) at the end of the manuscript (title at most 100 characters, may be empty; at most 100 volumes). " +
			"Only structure the manuscript the way the author wants it.",
	}, func(_ gocontext.Context, c *caller, in createVolumeIn) (*volumeOut, *toolError) {
		v, errDetail := s.proc.CreateMyVolume(c.actor(), in.NovelID, &model.RequestVolume{Title: in.Title})
		if errDetail != nil {
			return nil, fromDetail(errDetail)
		}
		return &volumeOut{Volume: *v}, nil
	})

	addTool(s, toolSpec{
		name:        "update_volume",
		title:       "Rename a volume",
		argCode:     model.ErrCodeInvalidVolume,
		description: "Rename a volume (title at most 100 characters, may be empty). Do not rename the author's volumes unless asked.",
	}, func(_ gocontext.Context, c *caller, in updateVolumeIn) (*volumeOut, *toolError) {
		v, errDetail := s.proc.UpdateMyVolume(c.actor(), in.NovelID, in.VolumeID, &model.RequestVolume{Title: in.Title})
		if errDetail != nil {
			return nil, fromDetail(errDetail)
		}
		return &volumeOut{Volume: *v}, nil
	})

	addTool(s, toolSpec{
		name:        "delete_volume",
		title:       "Delete a volume",
		destructive: true,
		description: "Delete an empty volume. A volume that still has chapters is refused with VOLUME_NOT_EMPTY: move its chapters with reorder_manuscript " +
			"or delete them first. Only delete what you created or what the author asked you to delete; the author can undo it.",
	}, func(_ gocontext.Context, c *caller, in volumeIn) (*deletedOut, *toolError) {
		if errDetail := s.proc.DeleteMyVolume(c.actor(), in.NovelID, in.VolumeID); errDetail != nil {
			return nil, fromDetail(errDetail)
		}
		return &deletedOut{Deleted: true}, nil
	})

	addTool(s, toolSpec{
		name:    "create_chapter",
		title:   "Create a chapter",
		argCode: model.ErrCodeInvalidChapter,
		description: "Add a new chapter (status draft) at the end of a volume, optionally with its title and text. The text is plain text (no Markdown): " +
			"paragraphs separated by line breaks or blank lines, at most 100000 characters. At most 2000 chapters per novel. " +
			"Write in the language and style of the author's earlier chapters.",
	}, func(_ gocontext.Context, c *caller, in createChapterIn) (*chapterOut, *toolError) {
		ch, errDetail := s.proc.CreateMyChapter(c.actor(), in.NovelID, &model.RequestCreateChapter{VolumeID: in.VolumeID, Title: in.Title, Content: in.Content})
		if errDetail != nil {
			return nil, fromDetail(errDetail)
		}
		return &chapterOut{Chapter: *ch}, nil
	})

	addTool(s, toolSpec{
		name:    "update_chapter",
		title:   "Update a chapter",
		argCode: model.ErrCodeInvalidChapter,
		description: "Change a chapter's title or text. Partial: title and content keep their current value when omitted (content replaces the whole text when given; " +
			"plain text, paragraphs separated by line breaks or blank lines, at most 100000 characters). version is required: the version you read with " +
			"get_chapter. If the chapter changed since (the author may be writing in it), the update is refused with CHAPTER_CONFLICT; read it again and " +
			"re-apply your change. A chapter in review (status pending) is locked: the update is refused with CHAPTER_IN_REVIEW. " +
			"Changing an approved or published chapter sends it back to draft: it needs a new review before it can be published again " +
			"(readers keep seeing the published version meanwhile), so only do that when the author asked. A rejected chapter stays rejected until the author resubmits it. " +
			"You cannot change the status: submitting, publishing and reviewing are up to the author and the reviewers. " +
			"Never rewrite text the author wrote unless they asked.",
	}, func(_ gocontext.Context, c *caller, in updateChapterIn) (*chapterOut, *toolError) {
		cur, errDetail := s.proc.GetMyChapter(c.user.ID, in.NovelID, in.ChapterID)
		if errDetail != nil {
			return nil, fromDetail(errDetail)
		}
		// the version the AI passed goes to the processor, so a change based
		// on a stale read is a CHAPTER_CONFLICT even though the merge used the
		// current values
		req := &model.RequestChapter{Version: in.Version, Title: cur.Title, Content: cur.Content}
		if in.Title != nil {
			req.Title = *in.Title
		}
		if in.Content != nil {
			req.Content = *in.Content
		}
		ch, errDetail := s.proc.UpdateMyChapter(c.actor(), in.NovelID, in.ChapterID, req)
		if errDetail != nil {
			return nil, fromDetail(errDetail)
		}
		return &chapterOut{Chapter: *ch}, nil
	})

	addTool(s, toolSpec{
		name:        "delete_chapter",
		title:       "Delete a chapter",
		destructive: true,
		description: "Delete a chapter with its text. Only delete chapters you created or that the author asked you to delete. " +
			"The deletion is recorded and the author can undo it.",
	}, func(_ gocontext.Context, c *caller, in chapterIn) (*deletedOut, *toolError) {
		if errDetail := s.proc.DeleteMyChapter(c.actor(), in.NovelID, in.ChapterID); errDetail != nil {
			return nil, fromDetail(errDetail)
		}
		return &deletedOut{Deleted: true}, nil
	})

	addTool(s, toolSpec{
		name:  "reorder_manuscript",
		title: "Reorder volumes and chapters",
		description: "Reorder the volumes and move chapters within and between volumes, in one call. Pass the complete order (start from get_manuscript): " +
			"every volume of the novel exactly once, each with the ids of all the chapters it should hold, every chapter exactly once. " +
			"If a volume or chapter was added or removed meanwhile, the call is refused with MANUSCRIPT_ORDER_MISMATCH and nothing changes. " +
			"Returns the manuscript in its new order.",
	}, func(_ gocontext.Context, c *caller, in reorderManuscriptIn) (*manuscriptOut, *toolError) {
		req := &model.ManuscriptOrder{Volumes: make([]model.ManuscriptOrderVolume, 0, len(in.Volumes))}
		for _, v := range in.Volumes {
			req.Volumes = append(req.Volumes, model.ManuscriptOrderVolume{ID: v.ID, ChapterIDs: orEmpty(v.ChapterIDs)})
		}
		m, errDetail := s.proc.ReorderMyManuscript(c.actor(), in.NovelID, req)
		if errDetail != nil {
			return nil, fromDetail(errDetail)
		}
		return &manuscriptOut{Manuscript: *m}, nil
	})
}
