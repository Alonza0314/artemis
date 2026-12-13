package mcp

import (
	"backend/internal/processor"
	"backend/model"
	gocontext "context"
)

// ---- arguments and results ----

type listNovelsIn struct{}

type novelsOut struct {
	Novels []model.Novel `json:"novels"`
}

type novelOut struct {
	Novel model.Novel `json:"novel"`
}

type novelIn struct {
	NovelRef
}

// characterBrief is a character in the overview.
type characterBrief struct {
	ID      string               `json:"id"`
	Name    string               `json:"name"`
	Aliases []string             `json:"aliases"`
	Role    model.CharacterRole  `json:"role"`
	Color   model.CharacterColor `json:"color"`
}

type nodesByKind struct {
	Event     int `json:"event"`
	World     int `json:"world"`
	Character int `json:"character"`
	Note      int `json:"note"`
}

type outlineStats struct {
	Version     int         `json:"version"`
	NodeCount   int         `json:"nodeCount"`
	EdgeCount   int         `json:"edgeCount"`
	NodesByKind nodesByKind `json:"nodesByKind"`
}

type manuscriptStats struct {
	VolumeCount  int `json:"volumeCount"`
	ChapterCount int `json:"chapterCount"`
	WordCount    int `json:"wordCount"`
}

type overviewOut struct {
	Novel      model.Novel         `json:"novel"`
	Notes      []model.NoteSummary `json:"notes"`
	Characters []characterBrief    `json:"characters"`
	Outline    outlineStats        `json:"outline"`
	Manuscript manuscriptStats     `json:"manuscript"`
}

type createNovelIn struct {
	Title    string   `json:"title" jsonschema:"the title, 1-100 characters"`
	Synopsis string   `json:"synopsis,omitempty" jsonschema:"optional synopsis, at most 2000 characters"`
	Genres   []string `json:"genres,omitempty" jsonschema:"optional genres, at most 5, each one of: fantasy, scifi, wuxia, xianxia, romance, mystery, horror, history, urban, campus, lightnovel, other"`
	Tags     []string `json:"tags,omitempty" jsonschema:"optional free tags, at most 10, each 1-20 characters, case-insensitively unique"`
}

type updateNovelIn struct {
	NovelRef
	Title    *string  `json:"title,omitempty" jsonschema:"new title, 1-100 characters; omit to keep"`
	Synopsis *string  `json:"synopsis,omitempty" jsonschema:"new synopsis, at most 2000 characters; omit to keep"`
	Genres   []string `json:"genres,omitempty" jsonschema:"new genres (replaces the list), at most 5, each one of: fantasy, scifi, wuxia, xianxia, romance, mystery, horror, history, urban, campus, lightnovel, other; omit to keep"`
	Tags     []string `json:"tags,omitempty" jsonschema:"new tags (replaces the list), at most 10, each 1-20 characters; omit to keep"`
	Status   *string  `json:"status,omitempty" jsonschema:"publication status: draft, serializing, completed or hiatus; omit to keep. Only change it when the author asked for it"`
}

func (s *Server) addNovelTools() {
	addTool(s, toolSpec{
		name:     "list_novels",
		title:    "List novels",
		readOnly: true,
		description: "List the author's novels this token may work on, most recently updated first. " +
			"Each novel has its id (pass it as novelId to the other tools), title, synopsis, genres, tags, status and counts. " +
			"aiPending / aiPendingCount tell how many of your earlier changes the author has not reviewed yet.",
	}, func(_ gocontext.Context, c *caller, _ listNovelsIn) (*novelsOut, *toolError) {
		novels, errDetail := s.proc.ListMyNovels(c.user.ID)
		if errDetail != nil {
			return nil, fromDetail(errDetail)
		}
		out := &novelsOut{Novels: []model.Novel{}}
		for _, n := range novels {
			if processor.TokenAllowsNovel(c.token, n.ID) {
				out.Novels = append(out.Novels, n)
			}
		}
		return out, nil
	})

	addTool(s, toolSpec{
		name:     "get_novel_overview",
		title:    "Novel overview",
		readOnly: true,
		description: "Everything you need to start working on a novel, in one call: the novel info, the list of notes (隨筆; title, excerpt, version - " +
			"read the full text with get_note), the characters (id, name, aliases, role, color - details with get_character) and outline statistics " +
			"(version, node and line counts, nodes by kind - the full graph with get_outline) and manuscript statistics (volume, chapter and word counts - " +
			"the table of contents with get_manuscript). Start here.",
	}, func(_ gocontext.Context, c *caller, in novelIn) (*overviewOut, *toolError) {
		novel, errDetail := s.proc.GetMyNovel(c.user.ID, in.NovelID)
		if errDetail != nil {
			return nil, fromDetail(errDetail)
		}
		notes, errDetail := s.proc.ListMyNotes(c.user.ID, in.NovelID)
		if errDetail != nil {
			return nil, fromDetail(errDetail)
		}
		chars, errDetail := s.proc.ListMyCharacters(c.user.ID, in.NovelID)
		if errDetail != nil {
			return nil, fromDetail(errDetail)
		}
		outline, errDetail := s.proc.GetMyOutline(c.user.ID, in.NovelID)
		if errDetail != nil {
			return nil, fromDetail(errDetail)
		}
		manuscript, errDetail := s.proc.GetMyManuscript(c.user.ID, in.NovelID)
		if errDetail != nil {
			return nil, fromDetail(errDetail)
		}
		out := &overviewOut{
			Novel:      *novel,
			Manuscript: manuscriptStats{VolumeCount: len(manuscript.Volumes), ChapterCount: manuscript.ChapterCount, WordCount: manuscript.WordCount},
			Notes:      notes,
			Characters: make([]characterBrief, 0, len(chars)),
			Outline:    outlineStats{Version: outline.Version, NodeCount: len(outline.Nodes), EdgeCount: len(outline.Edges)},
		}
		if out.Notes == nil {
			out.Notes = []model.NoteSummary{}
		}
		for _, ch := range chars {
			out.Characters = append(out.Characters, characterBrief{ID: ch.ID, Name: ch.Name, Aliases: ch.Aliases, Role: ch.Role, Color: ch.Color})
		}
		for _, n := range outline.Nodes {
			switch n.Kind {
			case model.OutlineNodeEvent:
				out.Outline.NodesByKind.Event++
			case model.OutlineNodeWorld:
				out.Outline.NodesByKind.World++
			case model.OutlineNodeCharacter:
				out.Outline.NodesByKind.Character++
			case model.OutlineNodeNote:
				out.Outline.NodesByKind.Note++
			}
		}
		return out, nil
	})

	addTool(s, toolSpec{
		name:    "create_novel",
		title:   "Create a novel",
		argCode: model.ErrCodeInvalidNovel,
		description: "Create a new novel (status draft) for the author, with an optional synopsis, genres and tags. " +
			"Only do this when the author asked for a new novel. Only tokens for all novels may create novels (FORBIDDEN otherwise). " +
			"The author can delete it; you cannot.",
	}, func(_ gocontext.Context, c *caller, in createNovelIn) (*novelOut, *toolError) {
		if !c.token.AllNovels {
			return nil, &toolError{Code: model.ErrCodeForbidden, Detail: "This token may only work on selected novels and cannot create novels",
				Hint: "Ask the author to create the novel in Artemis (or to use a token for all novels)."}
		}
		info := &model.RequestNovel{Title: in.Title, Synopsis: in.Synopsis, Genres: orEmpty(in.Genres), Tags: orEmpty(in.Tags), Status: model.NovelStatusDraft}
		// everything is validated before the novel is created, so a bad
		// genre does not leave a half-made novel behind
		if errDetail := processor.ValidateNovelInfo(info); errDetail != nil {
			return nil, fromDetail(errDetail)
		}
		actor := c.actor()
		novel, errDetail := s.proc.CreateMyNovel(actor, &model.RequestCreateNovel{Title: in.Title})
		if errDetail != nil {
			return nil, fromDetail(errDetail)
		}
		if in.Synopsis != "" || len(in.Genres) > 0 || len(in.Tags) > 0 {
			info.Title = novel.Title
			updated, errDetail := s.proc.UpdateMyNovel(actor, novel.ID, info)
			if errDetail != nil {
				e := fromDetail(errDetail)
				e.Hint = "The novel was created (id " + novel.ID + ") with just its title; set the rest with update_novel."
				return nil, e
			}
			novel = updated
		}
		return &novelOut{Novel: *novel}, nil
	})

	addTool(s, toolSpec{
		name:    "update_novel",
		title:   "Update novel info",
		argCode: model.ErrCodeInvalidNovel,
		enums: map[string][]string{
			"status": enumOf(model.NovelStatusDraft, model.NovelStatusSerializing, model.NovelStatusCompleted, model.NovelStatusHiatus),
		},
		description: "Update the novel info (title, synopsis, genres, tags, status). Partial: fields you omit keep their current value; " +
			"genres and tags replace the whole list when given. Build on what the author wrote (refine the synopsis rather than replacing their ideas) " +
			"and do not rename the novel unless asked. Same rules as in the app: title 1-100 characters, synopsis at most 2000, at most 5 genres, " +
			"at most 10 tags of 1-20 characters.",
	}, func(_ gocontext.Context, c *caller, in updateNovelIn) (*novelOut, *toolError) {
		cur, errDetail := s.proc.GetMyNovel(c.user.ID, in.NovelID)
		if errDetail != nil {
			return nil, fromDetail(errDetail)
		}
		req := &model.RequestNovel{Title: cur.Title, Synopsis: cur.Synopsis, Genres: cur.Genres, Tags: cur.Tags, Status: cur.Status}
		if in.Title != nil {
			req.Title = *in.Title
		}
		if in.Synopsis != nil {
			req.Synopsis = *in.Synopsis
		}
		if in.Genres != nil {
			req.Genres = in.Genres
		}
		if in.Tags != nil {
			req.Tags = in.Tags
		}
		if in.Status != nil {
			req.Status = model.NovelStatus(*in.Status)
		}
		novel, errDetail := s.proc.UpdateMyNovel(c.actor(), in.NovelID, req)
		if errDetail != nil {
			return nil, fromDetail(errDetail)
		}
		return &novelOut{Novel: *novel}, nil
	})
}

func orEmpty(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
