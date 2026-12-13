package mcp

import (
	"backend/internal/context"
	"backend/internal/processor"
	"backend/model"
	gocontext "context"
	"fmt"
	"strings"
)

// at most this many characters per create_characters call
const maxCharactersPerCall = 50

// palette is the order automatic colors are picked in.
var palette = []model.CharacterColor{
	model.CharacterColorTeal, model.CharacterColorSky, model.CharacterColorViolet, model.CharacterColorRose,
	model.CharacterColorCoral, model.CharacterColorAmber, model.CharacterColorLime, model.CharacterColorSlate,
}

var (
	roleValues = enumOf(model.CharacterRoleProtagonist, model.CharacterRoleAntagonist, model.CharacterRoleSupporting,
		model.CharacterRoleMinor, model.CharacterRoleOther)
	colorValues = enumOf(palette...)
)

type charactersOut struct {
	Characters []model.Character `json:"characters"`
}

type characterOut struct {
	Character model.Character `json:"character"`
}

type characterIn struct {
	NovelRef
	CharacterID string `json:"characterId" jsonschema:"id of the character (from list_characters or get_novel_overview)"`
}

// newCharacter is one character of create_characters.
type newCharacter struct {
	Name        string   `json:"name" jsonschema:"the name, 1-50 characters"`
	Aliases     []string `json:"aliases,omitempty" jsonschema:"other names, nicknames or titles; at most 10, each 1-50 characters"`
	Role        string   `json:"role,omitempty" jsonschema:"role in the story: protagonist, antagonist, supporting, minor or other (the default)"`
	Gender      string   `json:"gender,omitempty" jsonschema:"at most 20 characters"`
	Age         string   `json:"age,omitempty" jsonschema:"free text such as 17 or about thirty, at most 20 characters"`
	Appearance  string   `json:"appearance,omitempty" jsonschema:"at most 2000 characters"`
	Personality string   `json:"personality,omitempty" jsonschema:"at most 2000 characters"`
	Background  string   `json:"background,omitempty" jsonschema:"history and circumstances, at most 2000 characters"`
	Notes       string   `json:"notes,omitempty" jsonschema:"anything else, at most 2000 characters"`
	Color       string   `json:"color,omitempty" jsonschema:"palette color of the character in the app: teal, sky, violet, rose, coral, amber, lime or slate; picked automatically when omitted"`
}

type createCharactersIn struct {
	NovelRef
	Characters []newCharacter `json:"characters" jsonschema:"the characters to add, 1-50, in order"`
}

type updateCharacterIn struct {
	NovelRef
	CharacterID string   `json:"characterId" jsonschema:"id of the character"`
	Name        *string  `json:"name,omitempty" jsonschema:"new name, 1-50 characters; omit to keep"`
	Aliases     []string `json:"aliases,omitempty" jsonschema:"new aliases (replaces the list), at most 10; omit to keep"`
	Role        *string  `json:"role,omitempty" jsonschema:"protagonist, antagonist, supporting, minor or other; omit to keep"`
	Gender      *string  `json:"gender,omitempty" jsonschema:"at most 20 characters; omit to keep"`
	Age         *string  `json:"age,omitempty" jsonschema:"at most 20 characters; omit to keep"`
	Appearance  *string  `json:"appearance,omitempty" jsonschema:"at most 2000 characters; omit to keep"`
	Personality *string  `json:"personality,omitempty" jsonschema:"at most 2000 characters; omit to keep"`
	Background  *string  `json:"background,omitempty" jsonschema:"at most 2000 characters; omit to keep"`
	Notes       *string  `json:"notes,omitempty" jsonschema:"at most 2000 characters; omit to keep"`
	Color       *string  `json:"color,omitempty" jsonschema:"teal, sky, violet, rose, coral, amber, lime or slate; omit to keep"`
}

func (s *Server) addCharacterTools() {
	addTool(s, toolSpec{
		name:        "list_characters",
		title:       "List characters",
		readOnly:    true,
		description: "List every character of the novel's character database with all fields, in creation order.",
	}, func(_ gocontext.Context, c *caller, in novelIn) (*charactersOut, *toolError) {
		chars, errDetail := s.proc.ListMyCharacters(c.user.ID, in.NovelID)
		if errDetail != nil {
			return nil, fromDetail(errDetail)
		}
		if chars == nil {
			chars = []model.Character{}
		}
		return &charactersOut{Characters: chars}, nil
	})

	addTool(s, toolSpec{
		name:        "get_character",
		title:       "Read a character",
		readOnly:    true,
		description: "Read one character with all fields.",
	}, func(_ gocontext.Context, c *caller, in characterIn) (*characterOut, *toolError) {
		ch, toolErr := s.findCharacter(c, in.NovelID, in.CharacterID)
		if toolErr != nil {
			return nil, toolErr
		}
		return &characterOut{Character: *ch}, nil
	})

	addTool(s, toolSpec{
		name:    "create_characters",
		title:   "Create characters",
		argCode: model.ErrCodeInvalidCharacter,
		enums:   map[string][]string{"characters.role": roleValues, "characters.color": colorValues},
		description: "Add one or more characters to the novel's character database in one call (1-50). Only name is required; role defaults to other " +
			"and a color is picked automatically (one not used yet where possible). Base the fields on what the author's notes say and leave out " +
			"what they do not say rather than inventing it; check list_characters first so you do not add a character twice. " +
			"All characters are validated before any is created, so an invalid one means none was created.",
	}, func(_ gocontext.Context, c *caller, in createCharactersIn) (*charactersOut, *toolError) {
		return s.createCharacters(c, in)
	})

	addTool(s, toolSpec{
		name:    "update_character",
		title:   "Update a character",
		argCode: model.ErrCodeInvalidCharacter,
		enums:   map[string][]string{"role": roleValues, "color": colorValues},
		description: "Change a character. Partial: fields you omit keep their current value (aliases replaces the whole list when given). " +
			"Add to what the author wrote rather than replacing it.",
	}, func(_ gocontext.Context, c *caller, in updateCharacterIn) (*characterOut, *toolError) {
		cur, toolErr := s.findCharacter(c, in.NovelID, in.CharacterID)
		if toolErr != nil {
			return nil, toolErr
		}
		req := &model.RequestCharacter{
			Name: cur.Name, Aliases: cur.Aliases, Role: cur.Role, Gender: cur.Gender, Age: cur.Age,
			Appearance: cur.Appearance, Personality: cur.Personality, Background: cur.Background, Notes: cur.Notes, Color: cur.Color,
		}
		setIf(&req.Name, in.Name)
		if in.Aliases != nil {
			req.Aliases = in.Aliases
		}
		if in.Role != nil {
			req.Role = model.CharacterRole(*in.Role)
		}
		setIf(&req.Gender, in.Gender)
		setIf(&req.Age, in.Age)
		setIf(&req.Appearance, in.Appearance)
		setIf(&req.Personality, in.Personality)
		setIf(&req.Background, in.Background)
		setIf(&req.Notes, in.Notes)
		if in.Color != nil {
			req.Color = model.CharacterColor(*in.Color)
		}
		ch, errDetail := s.proc.UpdateMyCharacter(c.actor(), in.NovelID, in.CharacterID, req)
		if errDetail != nil {
			return nil, fromDetail(errDetail)
		}
		return &characterOut{Character: *ch}, nil
	})

	addTool(s, toolSpec{
		name:        "delete_character",
		title:       "Delete a character",
		destructive: true,
		description: "Delete a character from the database. This also removes the character from the outline (its character nodes, its character lines " +
			"and its place in events' characterIds). Only do this when the author asked for it or for a duplicate you created yourself; " +
			"the deletion is recorded and the author can undo it.",
	}, func(_ gocontext.Context, c *caller, in characterIn) (*deletedOut, *toolError) {
		if errDetail := s.proc.DeleteMyCharacter(c.actor(), in.NovelID, in.CharacterID); errDetail != nil {
			return nil, fromDetail(errDetail)
		}
		return &deletedOut{Deleted: true}, nil
	})
}

func setIf(dst *string, v *string) {
	if v != nil {
		*dst = *v
	}
}

// findCharacter returns characterID of novelID (CHARACTER_NOT_FOUND if the
// novel has no such character).
func (s *Server) findCharacter(c *caller, novelID, characterID string) (*model.Character, *toolError) {
	chars, errDetail := s.proc.ListMyCharacters(c.user.ID, novelID)
	if errDetail != nil {
		return nil, fromDetail(errDetail)
	}
	for i := range chars {
		if chars[i].ID == characterID {
			return &chars[i], nil
		}
	}
	return nil, newToolError(model.ErrCodeCharacterNotFound, "Character not found")
}

// createCharacters validates the whole batch, then creates the characters in
// order.
func (s *Server) createCharacters(c *caller, in createCharactersIn) (*charactersOut, *toolError) {
	if len(in.Characters) == 0 || len(in.Characters) > maxCharactersPerCall {
		return nil, &toolError{Code: model.ErrCodeInvalidCharacter, Field: "characters",
			Detail: fmt.Sprintf("Invalid characters: give 1-%d characters per call", maxCharactersPerCall)}
	}
	existing, errDetail := s.proc.ListMyCharacters(c.user.ID, in.NovelID)
	if errDetail != nil {
		return nil, fromDetail(errDetail)
	}
	if len(existing)+len(in.Characters) > context.MaxCharactersPerNovel {
		return nil, &toolError{Code: model.ErrCodeInvalidCharacter, Field: "characters",
			Detail: fmt.Sprintf("Invalid characters: a novel can have at most %d characters and this one has %d", context.MaxCharactersPerNovel, len(existing))}
	}
	used := make(map[model.CharacterColor]int, len(palette))
	for _, ch := range existing {
		used[ch.Color]++
	}
	reqs := make([]*model.RequestCharacter, 0, len(in.Characters))
	for i, nc := range in.Characters {
		req := &model.RequestCharacter{
			Name: nc.Name, Aliases: orEmpty(nc.Aliases), Role: model.CharacterRole(nc.Role),
			Gender: nc.Gender, Age: nc.Age, Appearance: nc.Appearance, Personality: nc.Personality,
			Background: nc.Background, Notes: nc.Notes, Color: model.CharacterColor(nc.Color),
		}
		if req.Role == "" {
			req.Role = model.CharacterRoleOther
		}
		if req.Color == "" {
			req.Color = pickColor(used)
		}
		if errDetail := processor.ValidateCharacter(req); errDetail != nil {
			e := fromDetail(errDetail)
			e.Detail = fmt.Sprintf("character %d (%q): %s", i+1, strings.TrimSpace(nc.Name), errDetail.Detail)
			e.Field = fmt.Sprintf("characters[%d].%s", i, errDetail.Field)
			e.Hint = "No character was created; fix this one and send the batch again."
			return nil, e
		}
		used[req.Color]++
		reqs = append(reqs, req)
	}

	out := &charactersOut{Characters: make([]model.Character, 0, len(reqs))}
	actor := c.actor()
	for i, req := range reqs {
		ch, errDetail := s.proc.CreateMyCharacter(actor, in.NovelID, req)
		if errDetail != nil {
			e := fromDetail(errDetail)
			e.Detail = fmt.Sprintf("character %d (%q): %s", i+1, req.Name, errDetail.Detail)
			if len(out.Characters) == 0 {
				e.Hint = "No character was created."
			} else {
				created := make([]string, 0, len(out.Characters))
				for _, done := range out.Characters {
					created = append(created, fmt.Sprintf("%s (%s)", done.Name, done.ID))
				}
				e.Hint = "These characters were created before the failure: " + strings.Join(created, ", ") + ". Do not create them again."
			}
			return nil, e
		}
		out.Characters = append(out.Characters, *ch)
	}
	return out, nil
}

// pickColor returns the least used palette color (the first such in palette
// order), so colors rotate through the palette and unused ones come first.
func pickColor(used map[model.CharacterColor]int) model.CharacterColor {
	best := palette[0]
	for _, col := range palette[1:] {
		if used[col] < used[best] {
			best = col
		}
	}
	return best
}
