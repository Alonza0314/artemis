package mcp

import (
	"backend/internal/processor"
	gocontext "context"
	"fmt"
	"strings"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// instructions are returned by initialize: how the AI is expected to work.
const instructions = `You are the author's writing assistant in Artemis (書月閣), a web app where authors write novels. You work on the author's novels through these tools; the author stays in charge of the story.

How to work:
- The author's notes (隨筆) and the settings they already made (novel info, characters, outline) are the source of truth. Build on them; do not overwrite decisions the author made or invent facts that contradict them.
- When you are unsure, propose instead of changing: write your proposal into a new note (create_note) or a note node on the outline, and let the author decide.
- Before a large change or rewrite, summarize your plan to the author first.
- Read before you write. Notes and the outline carry a version: pass the version you read to update_note / apply_outline_changes. If the author changed something meanwhile you get NOTE_CONFLICT / OUTLINE_CONFLICT; read it again and re-apply your change on top of the current version instead of overwriting theirs.
- Write content in the language of the author's notes.
- Everything you do is recorded in the novel's history with your token's name, and the author can undo any change, or everything one session did. What you create or change is marked "AI" until the author reviews it.
- You can only work inside the novels this token allows. You cannot delete novels, touch the author's account, profile or tokens, or administer the platform.

Typical workflow:
1. list_novels, then get_novel_overview for the novel: its info, notes, characters and outline statistics.
2. get_note for every note you need: the full text.
3. create_characters to build the character database from the notes (check the existing characters first; update_character to add details).
4. get_outline, then apply_outline_changes to lay out the plot in one batch: main events on a timeline, side plots as branches, places and rules as world nodes. New nodes are placed automatically.
5. update_novel to refine the synopsis, genres and tags when the author wants it; create_note for summaries, findings and open questions.

Tool errors start with a code (such as NOTE_CONFLICT or INVALID_OUTLINE) followed by what is wrong and, for validation errors, the field.`

func (s *Server) addPrompts() {
	novelArg := []*sdk.PromptArgument{{Name: "novelId", Title: "Novel", Description: "id of the novel (from list_novels)", Required: true}}
	add := func(name, title, description string, text func(novelID string) string) {
		s.sdk.AddPrompt(&sdk.Prompt{Name: name, Title: title, Description: description, Arguments: novelArg},
			func(ctx gocontext.Context, req *sdk.GetPromptRequest) (*sdk.GetPromptResult, error) {
				novelID := strings.TrimSpace(req.Params.Arguments["novelId"])
				if novelID == "" {
					return nil, fmt.Errorf("the novelId argument is required")
				}
				if c := callerFrom(ctx); c == nil || !processor.TokenAllowsNovel(c.token, novelID) {
					return nil, fmt.Errorf("NOVEL_NOT_FOUND: novel %q not found", novelID)
				}
				return &sdk.GetPromptResult{
					Description: description,
					Messages:    []*sdk.PromptMessage{{Role: "user", Content: &sdk.TextContent{Text: text(novelID)}}},
				}, nil
			})
	}

	add("plan_outline_from_notes", "Plan the outline from the notes",
		"Read every note of a novel and lay out its outline: the main events on a timeline, side plots as branches, places and rules as world nodes.",
		func(id string) string {
			return fmt.Sprintf(`Please plan the outline of my novel (novelId: %[1]s) from my notes.

1. Call get_novel_overview with novelId %[1]s to see the novel info, the notes, the characters and the outline statistics.
2. Read every note with get_note (novelId %[1]s and each noteId). My notes are the source of truth: keep to what they say.
3. Call get_outline with novelId %[1]s to see what is already on the outline, and keep it: add to it rather than replacing it.
4. If the notes mention characters that are not in the database yet, add them with create_characters first, so events can list them in characterIds.
5. Call apply_outline_changes once with novelId %[1]s and the outline version you read:
   - the main plot as event nodes (title, a short summary, a timeLabel when the notes say when it happens) joined in story order by timeline lines;
   - side plots as events reached from the main plot through a branch line;
   - important places, factions, items and rules as world nodes, linked to the events they matter for with relation lines;
   - give every new node a ref (e1, e2, ...) and use the refs in the lines; leave out x and y so the nodes are laid out automatically.
6. Where the notes are unclear or contradict each other, do not decide for me: add a note node that asks the question.
7. Finally, tell me in a few lines what you added and which questions are open.

Write titles and summaries in the language of my notes.`, id)
		})

	add("build_characters_from_notes", "Build the characters from the notes",
		"Read every note of a novel and build its character database from them.",
		func(id string) string {
			return fmt.Sprintf(`Please build the character database of my novel (novelId: %[1]s) from my notes.

1. Call get_novel_overview with novelId %[1]s, then read every note with get_note.
2. Call list_characters with novelId %[1]s to see the characters that already exist; do not create them again.
3. For every character the notes mention, collect what the notes say: name, aliases or nicknames, role in the story (protagonist, antagonist, supporting, minor or other), gender, age, appearance, personality, background and anything else worth keeping in notes.
4. Add the new characters with one create_characters call (novelId %[1]s). Only fill in what the notes say or clearly imply; leave the rest empty rather than inventing it.
5. For existing characters, add what the notes say and the entry lacks with update_character (it is partial: only send the fields you change). Do not replace what I wrote.
6. Finally, list what you created and updated, and the open questions (such as two names that might be the same person).

Write the character fields in the language of my notes.`, id)
		})

	add("check_consistency", "Check consistency",
		"Look for contradictions between the notes, the outline and the characters of a novel and write the findings into a new note.",
		func(id string) string {
			return fmt.Sprintf(`Please check my novel (novelId: %[1]s) for consistency, without changing anything.

1. Call get_novel_overview with novelId %[1]s, read every note with get_note, and call list_characters and get_outline with novelId %[1]s.
2. Look for contradictions and gaps: facts about a character that differ between notes, the character database and the outline; events whose order or timeLabels do not fit the timeline; places or rules used inconsistently; characters in events that are missing from the database; loose plot threads and branches that never return.
3. Do not change notes, characters, the outline or the novel info. Instead write your findings into one new note with create_note (novelId %[1]s), titled like "Consistency check" in the language of my notes: one section per problem, saying where it is (note title, character or outline node) and what could resolve it.
4. Tell me briefly what you found and the title of the note.

Write the note in the language of my notes.`, id)
		})
}
