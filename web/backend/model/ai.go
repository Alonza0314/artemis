package model

import (
	"encoding/json"
	"time"
)

// AiToken is an AI access token (a personal access token for the MCP
// endpoint) as its owner sees it; the secret is never part of it.
// NovelIDs is never nil.
type AiToken struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Prefix     string     `json:"prefix"`
	AllNovels  bool       `json:"allNovels"`
	NovelIDs   []string   `json:"novelIds"`
	CreatedAt  time.Time  `json:"createdAt"`
	ExpiresAt  *time.Time `json:"expiresAt,omitempty"`
	LastUsedAt *time.Time `json:"lastUsedAt,omitempty"`
}

// RequestCreateAiToken is the body of POST /api/me/ai-tokens
// (CreateAiTokenRequest).
type RequestCreateAiToken struct {
	Name          string   `json:"name"`
	AllNovels     bool     `json:"allNovels"`
	NovelIDs      []string `json:"novelIds"`
	ExpiresInDays int      `json:"expiresInDays"`
}

// CreatedAiToken answers POST /api/me/ai-tokens; Secret is shown only once.
type CreatedAiToken struct {
	Token  AiToken `json:"token"`
	Secret string  `json:"secret"`
}

// RevisionTarget is what a revision changed. Keep in sync with
// RevisionTarget in web/openapi.yaml.
type RevisionTarget string

const (
	RevisionTargetNovel     RevisionTarget = "novel"
	RevisionTargetNote      RevisionTarget = "note"
	RevisionTargetCharacter RevisionTarget = "character"
	RevisionTargetOutline   RevisionTarget = "outline"
	RevisionTargetVolume    RevisionTarget = "volume"
	RevisionTargetChapter   RevisionTarget = "chapter"
	// the order of the volumes and chapters; the target id is the novel id
	RevisionTargetManuscript RevisionTarget = "manuscript"
)

// Valid reports whether t is one of the known targets.
func (t RevisionTarget) Valid() bool {
	switch t {
	case RevisionTargetNovel, RevisionTargetNote, RevisionTargetCharacter, RevisionTargetOutline,
		RevisionTargetVolume, RevisionTargetChapter, RevisionTargetManuscript:
		return true
	}
	return false
}

// RevisionAction is what a revision did. Keep in sync with RevisionAction in
// web/openapi.yaml.
type RevisionAction string

const (
	RevisionActionCreate  RevisionAction = "create"
	RevisionActionUpdate  RevisionAction = "update"
	RevisionActionDelete  RevisionAction = "delete"
	RevisionActionRestore RevisionAction = "restore"
)

// Valid reports whether a is one of the known actions.
func (a RevisionAction) Valid() bool {
	switch a {
	case RevisionActionCreate, RevisionActionUpdate, RevisionActionDelete, RevisionActionRestore:
		return true
	}
	return false
}

// RevisionActorKind is who made a change. Keep in sync with
// RevisionActorKind in web/openapi.yaml.
type RevisionActorKind string

const (
	RevisionActorAuthor RevisionActorKind = "author"
	RevisionActorAI     RevisionActorKind = "ai"
)

// Valid reports whether k is one of the known actor kinds.
func (k RevisionActorKind) Valid() bool {
	return k == RevisionActorAuthor || k == RevisionActorAI
}

// RevisionActor is who made a revision; the token fields are set for the AI
// only.
type RevisionActor struct {
	Kind      RevisionActorKind `json:"kind"`
	TokenID   string            `json:"tokenId,omitempty"`
	TokenName string            `json:"tokenName,omitempty"`
}

// RevisionSummary is one entry of a novel's change history.
type RevisionSummary struct {
	ID        string         `json:"id"`
	NovelID   string         `json:"novelId"`
	Seq       int64          `json:"seq"`
	Target    RevisionTarget `json:"target"`
	TargetID  string         `json:"targetId"`
	Action    RevisionAction `json:"action"`
	Actor     RevisionActor  `json:"actor"`
	SessionID string         `json:"sessionId,omitempty"`
	Summary   string         `json:"summary"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
}

// Revision is a revision with the item before and after it (a Novel, Note,
// Character, Outline, Volume, Chapter or ManuscriptOrder as JSON); Before is
// absent for create, After for delete.
type Revision struct {
	RevisionSummary
	Before json.RawMessage `json:"before,omitempty"`
	After  json.RawMessage `json:"after,omitempty"`
}

// RevisionPage answers GET /api/me/novels/{novelId}/revisions. Items is never
// nil.
type RevisionPage struct {
	Items     []RevisionSummary `json:"items"`
	LatestSeq int64             `json:"latestSeq"`
	HasMore   bool              `json:"hasMore"`
}

// RequestUndoSession is the body of POST .../revisions/undo-session.
type RequestUndoSession struct {
	SessionID string `json:"sessionId"`
}

// UndoSessionResponse answers POST .../revisions/undo-session.
type UndoSessionResponse struct {
	Restored int `json:"restored"`
	Skipped  int `json:"skipped"`
}

// RequestAiReview is the body of POST /api/me/novels/{novelId}/ai-review. An
// empty Target clears every AI mark of the novel.
type RequestAiReview struct {
	Target   RevisionTarget `json:"target"`
	TargetID string         `json:"targetId"`
}
