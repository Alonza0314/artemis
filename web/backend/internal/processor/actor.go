package processor

import (
	"backend/internal/context"
	"backend/model"
)

// ActorKind is who makes a change: the author through the web app, or an AI
// through an AI access token (the MCP endpoint).
type ActorKind = model.RevisionActorKind

const (
	ActorAuthor ActorKind = model.RevisionActorAuthor
	ActorAI     ActorKind = model.RevisionActorAI
)

// Actor is who makes a change; every processor method that writes novel data
// takes one. UserID is the novel owner the change is made as (for the AI, the
// token's owner); TokenID / TokenName are set for the AI only and are
// recorded in the revision.
type Actor struct {
	UserID    string
	Kind      ActorKind
	TokenID   string
	TokenName string
}

// AuthorActor is the author userID acting through the web app.
func AuthorActor(userID string) Actor {
	return Actor{UserID: userID, Kind: ActorAuthor}
}

// AIActor is an AI acting through token (on behalf of the token's owner).
func AIActor(token *context.ApiTokenRecord) Actor {
	return Actor{UserID: token.UserID, Kind: ActorAI, TokenID: token.ID, TokenName: token.Name}
}

// IsAI reports whether a is an AI.
func (a Actor) IsAI() bool { return a.Kind == ActorAI }
