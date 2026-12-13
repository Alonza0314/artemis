// Package mcp is the MCP (Model Context Protocol) server of Artemis: the
// endpoint (/mcp, Streamable HTTP) through which an author's own AI agent
// works on their novels as an assistant. Every request is authenticated with
// an AI access token (Authorization: Bearer artm_...); the tools call the
// processor as an AI actor, so every change is recorded and marked for the
// author.
package mcp

import (
	"backend/internal/context"
	"backend/internal/processor"
	"backend/model"
	gocontext "context"
	"encoding/json"
	"net/http"
	"strings"

	loggergoModel "github.com/Alonza0314/logger-go/v2/model"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	// ServerName is the implementation name the server reports on initialize
	ServerName = "artemis"
	// ServerVersion is the implementation version reported on initialize
	ServerVersion = "1.0.0"
	// Path is where the backend mounts the handler
	Path = "/mcp"
)

// Server is the Artemis MCP server: one SDK server shared by every request;
// the caller (user + token) travels in the request context.
type Server struct {
	proc *processor.Processor
	log  loggergoModel.LoggerInterface
	sdk  *sdk.Server
	// argument validation errors of a tool are reported with this code
	argCodes map[string]model.ErrorCode
}

// NewServer builds the MCP server with its tools and prompts.
func NewServer(proc *processor.Processor, log loggergoModel.LoggerInterface) *Server {
	s := &Server{
		proc:     proc,
		log:      log,
		argCodes: map[string]model.ErrorCode{},
	}
	s.sdk = sdk.NewServer(&sdk.Implementation{Name: ServerName, Title: "Artemis (書月閣)", Version: ServerVersion}, &sdk.ServerOptions{
		Instructions: instructions,
	})
	s.sdk.AddReceivingMiddleware(s.argumentErrors)
	s.addNovelTools()
	s.addNoteTools()
	s.addCharacterTools()
	s.addOutlineTools()
	s.addManuscriptTools()
	s.addPrompts()
	return s
}

// Handler is the http.Handler of the MCP endpoint: bearer-token
// authentication in front of the SDK's Streamable HTTP transport, stateless
// (every request is authenticated again and needs no session) and answering
// plain JSON.
func (s *Server) Handler() http.Handler {
	transport := sdk.NewStreamableHTTPHandler(func(*http.Request) *sdk.Server { return s.sdk }, &sdk.StreamableHTTPOptions{
		Stateless:    true,
		JSONResponse: true,
		// the endpoint needs a bearer token a DNS-rebinding page cannot know,
		// and Artemis is usually reached through a reverse proxy on the same
		// host, whose Host header the localhost check would reject
		DisableLocalhostProtection: true,
	})
	return s.authenticate(transport)
}

// ---- authentication ----

// caller is who calls a tool: the token's owner through the token.
type caller struct {
	user  *model.User
	token *context.ApiTokenRecord
}

func (c *caller) actor() processor.Actor { return processor.AIActor(c.token) }

type callerKey struct{}

func withCaller(ctx gocontext.Context, c *caller) gocontext.Context {
	return gocontext.WithValue(ctx, callerKey{}, c)
}

func callerFrom(ctx gocontext.Context) *caller {
	c, _ := ctx.Value(callerKey{}).(*caller)
	return c
}

// authenticate checks the AI access token on every HTTP request. A missing,
// unknown, revoked or expired token, or a disabled or deleted account,
// answers 401 with WWW-Authenticate: Bearer; an owner who turned the author
// area off answers 403 NOT_AUTHOR. Nothing of the JSON-RPC message is
// processed then. A login JWT is not an AI token and is refused.
func (s *Server) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		secret, ok := bearerToken(r.Header.Get("Authorization"))
		if !ok {
			s.log.Warnf("MCP request without a bearer token from %s", r.RemoteAddr)
			w.Header().Set("WWW-Authenticate", `Bearer realm="artemis"`)
			writeHTTPError(w, http.StatusUnauthorized, model.ErrCodeUnauthorized, "An AI access token is required (Authorization: Bearer artm_...)")
			return
		}
		user, token, errDetail := s.proc.AuthenticateAiToken(secret)
		if errDetail != nil {
			s.log.Warnf("MCP request refused (%s) from %s: %s", errDetail.Code, r.RemoteAddr, errDetail.Detail)
			switch errDetail.HttpStatus {
			case http.StatusUnauthorized:
				w.Header().Set("WWW-Authenticate", `Bearer realm="artemis", error="invalid_token"`)
			case http.StatusForbidden:
				w.Header().Set("WWW-Authenticate", `Bearer realm="artemis", error="insufficient_scope"`)
			}
			writeHTTPError(w, errDetail.HttpStatus, errDetail.Code, errDetail.Detail)
			return
		}
		next.ServeHTTP(w, r.WithContext(withCaller(r.Context(), &caller{user: user, token: token})))
	})
}

// bearerToken returns the token of an "Authorization: Bearer <token>" header.
func bearerToken(header string) (string, bool) {
	fields := strings.Fields(header)
	if len(fields) != 2 || !strings.EqualFold(fields[0], "Bearer") {
		return "", false
	}
	return fields[1], true
}

func writeHTTPError(w http.ResponseWriter, status int, code model.ErrorCode, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(model.ErrorResponse{Code: code, Message: message})
}
