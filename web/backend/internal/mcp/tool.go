package mcp

import (
	"backend/internal/processor"
	"backend/model"
	gocontext "context"
	"fmt"
	"slices"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// toolError is a failed tool call. It reaches the AI as a tool error
// (isError: true) whose text starts with the code, e.g.
// "NOTE_CONFLICT: This note was changed elsewhere (field: title). <hint>".
type toolError struct {
	Code   model.ErrorCode
	Detail string
	Field  string
	Hint   string
}

func (e *toolError) Text() string {
	var b strings.Builder
	b.WriteString(string(e.Code))
	b.WriteString(": ")
	b.WriteString(e.Detail)
	if e.Field != "" {
		fmt.Fprintf(&b, " (field: %s)", e.Field)
	}
	if hint := e.hint(); hint != "" {
		if !strings.HasSuffix(b.String(), ".") {
			b.WriteString(".")
		}
		b.WriteString(" ")
		b.WriteString(hint)
	}
	return b.String()
}

// hint tells the AI what to do next; an explicit Hint wins.
func (e *toolError) hint() string {
	if e.Hint != "" {
		return e.Hint
	}
	switch e.Code {
	case model.ErrCodeNoteConflict:
		return "The note was changed since you read it: read it again with get_note and re-apply your change on top of the current version."
	case model.ErrCodeOutlineConflict:
		return "The outline was changed since you read it: read it again with get_outline and build your operations on the current version."
	case model.ErrCodeChapterConflict:
		return "The chapter was changed since you read it: read it again with get_chapter and re-apply your change on top of the current version."
	case model.ErrCodeChapterInReview:
		return "The chapter is in review and locked; the author can withdraw the submission to edit it. Do not retry: tell the author, or work on another chapter."
	case model.ErrCodeManuscriptOrderMismatch:
		return "Volumes or chapters were added or removed since you read the manuscript: call get_manuscript again and send the complete order."
	case model.ErrCodeVolumeNotEmpty:
		return "Move its chapters to another volume with reorder_manuscript, or delete them, first."
	case model.ErrCodeVolumeNotFound, model.ErrCodeChapterNotFound:
		return "Use get_manuscript to see the volumes and chapters of the novel."
	case model.ErrCodeNovelNotFound:
		return "Use list_novels to see the novels you can work on."
	case model.ErrCodeNoteNotFound:
		return "Use list_notes to see the notes of the novel."
	case model.ErrCodeCharacterNotFound:
		return "Use list_characters to see the characters of the novel."
	case model.ErrCodeInvalidNovel, model.ErrCodeInvalidNote, model.ErrCodeInvalidCharacter,
		model.ErrCodeInvalidOutline, model.ErrCodeInvalidRequest, model.ErrCodeInvalidVolume, model.ErrCodeInvalidChapter:
		return "Nothing was saved; fix the arguments and call the tool again."
	case model.ErrCodeInternal:
		return "This is a server problem; try again later."
	}
	return ""
}

func fromDetail(e *model.ErrorDetail) *toolError {
	return &toolError{Code: e.Code, Detail: e.Detail, Field: e.Field}
}

func newToolError(code model.ErrorCode, format string, args ...any) *toolError {
	return &toolError{Code: code, Detail: fmt.Sprintf(format, args...)}
}

func errNovelNotFound() *toolError {
	return newToolError(model.ErrCodeNovelNotFound, "Novel not found")
}

// novelScoped is implemented by the arguments of every per-novel tool.
type novelScoped interface{ novel() string }

// NovelRef is embedded in the arguments of every per-novel tool.
type NovelRef struct {
	NovelID string `json:"novelId" jsonschema:"id of the novel (from list_novels)"`
}

func (r NovelRef) novel() string { return r.NovelID }

// toolSpec describes one tool for addTool.
type toolSpec struct {
	name        string
	title       string
	description string
	// the code invalid arguments (missing, wrong type or enum) are reported with
	argCode     model.ErrorCode
	readOnly    bool
	destructive bool
	// enums lists the allowed values of string properties ("role", or
	// "operations.op" for a property of the items of an array property)
	enums map[string][]string
}

// addTool registers a typed tool. The handler runs with the authenticated
// caller; for a per-novel tool the token's scope is checked before it runs
// (a novel outside the scope is NOVEL_NOT_FOUND, as if it did not exist).
// Every call is logged with the tool, user, token, novel and outcome.
func addTool[In, Out any](s *Server, spec toolSpec, h func(ctx gocontext.Context, c *caller, in In) (*Out, *toolError)) {
	inSchema, err := jsonschema.For[In](nil)
	if err != nil {
		panic(fmt.Sprintf("mcp: schema of %s: %v", spec.name, err))
	}
	for path, values := range spec.enums {
		setEnum(inSchema, path, values)
	}
	destructive := spec.destructive
	openWorld := false
	tool := &sdk.Tool{
		Name:        spec.name,
		Title:       spec.title,
		Description: spec.description,
		InputSchema: inSchema,
		Annotations: &sdk.ToolAnnotations{
			Title:           spec.title,
			ReadOnlyHint:    spec.readOnly,
			DestructiveHint: &destructive,
			OpenWorldHint:   &openWorld,
		},
	}
	argCode := spec.argCode
	if argCode == "" {
		argCode = model.ErrCodeInvalidRequest
	}
	s.argCodes[spec.name] = argCode

	sdk.AddTool(s.sdk, tool, func(ctx gocontext.Context, _ *sdk.CallToolRequest, in In) (*sdk.CallToolResult, *Out, error) {
		c := callerFrom(ctx)
		if c == nil {
			// the HTTP handler always authenticates first; this is a wiring bug
			s.log.Errorf("MCP tool %s called without an authenticated caller", spec.name)
			return errorResult(newToolError(model.ErrCodeUnauthorized, "Not authenticated")), nil, nil
		}
		novelID := ""
		scoped, isScoped := any(in).(novelScoped)
		if isScoped {
			novelID = scoped.novel()
		}
		var (
			out     *Out
			toolErr *toolError
		)
		if isScoped && !processor.TokenAllowsNovel(c.token, novelID) {
			toolErr = errNovelNotFound()
		} else {
			out, toolErr = h(ctx, c, in)
		}
		if toolErr != nil {
			if toolErr.Code == model.ErrCodeInternal {
				s.log.Errorf("MCP %s failed for user %s (token %s, novel %q): %s %s", spec.name, c.user.ID, c.token.ID, novelID, toolErr.Code, toolErr.Detail)
			} else {
				s.log.Warnf("MCP %s refused for user %s (token %s, novel %q): %s %s", spec.name, c.user.ID, c.token.ID, novelID, toolErr.Code, toolErr.Detail)
			}
			return errorResult(toolErr), nil, nil
		}
		s.log.Infof("MCP %s succeeded for user %s (token %s, novel %q)", spec.name, c.user.ID, c.token.ID, novelID)
		return nil, out, nil
	})
}

// errorResult is the tool result of a failed call. It does not use SetError,
// so argumentErrors can tell it from the SDK's own argument errors.
func errorResult(e *toolError) *sdk.CallToolResult {
	return &sdk.CallToolResult{IsError: true, Content: []sdk.Content{&sdk.TextContent{Text: e.Text()}}}
}

// argumentErrors rewrites the tool errors the SDK makes itself (arguments
// that do not match the input schema, or cannot be decoded) so they start
// with an error code like every other tool error.
func (s *Server) argumentErrors(next sdk.MethodHandler) sdk.MethodHandler {
	return func(ctx gocontext.Context, method string, req sdk.Request) (sdk.Result, error) {
		res, err := next(ctx, method, req)
		if method != "tools/call" || err != nil {
			return res, err
		}
		result, ok := res.(*sdk.CallToolResult)
		if !ok || result == nil || !result.IsError || result.GetError() == nil {
			return res, err
		}
		name := ""
		if call, ok := req.(*sdk.CallToolRequest); ok && call.Params != nil {
			name = call.Params.Name
		}
		code := s.argCodes[name]
		if code == "" {
			code = model.ErrCodeInvalidRequest
		}
		msg := strings.TrimPrefix(result.GetError().Error(), `validating "arguments": `)
		msg = strings.TrimPrefix(msg, "validating root: ")
		toolErr := &toolError{Code: code, Detail: "invalid arguments: " + msg,
			Hint: "Nothing was saved; check the tool's input schema and call it again."}
		if c := callerFrom(ctx); c != nil {
			s.log.Warnf("MCP %s refused for user %s (token %s): invalid arguments: %s", name, c.user.ID, c.token.ID, msg)
		}
		result.Content = []sdk.Content{&sdk.TextContent{Text: toolErr.Text()}}
		return result, nil
	}
}

// setEnum restricts the string property at path ("a" or "a.b" for property b
// of the items of array property a) to values.
func setEnum(s *jsonschema.Schema, path string, values []string) {
	parts := strings.Split(path, ".")
	cur := s
	for i, part := range parts {
		prop := cur.Properties[part]
		if prop == nil {
			panic(fmt.Sprintf("mcp: no property %q in schema", path))
		}
		if i == len(parts)-1 {
			prop.Enum = make([]any, 0, len(values)+1)
			for _, v := range values {
				prop.Enum = append(prop.Enum, v)
			}
			if slices.Contains(prop.Types, "null") {
				// an optional (pointer) property may also be an explicit null
				prop.Enum = append(prop.Enum, nil)
			}
			return
		}
		if prop.Items == nil {
			panic(fmt.Sprintf("mcp: property %q of %q is not an array", part, path))
		}
		cur = prop.Items
	}
}

func enumOf[T ~string](values ...T) []string {
	out := make([]string, len(values))
	for i, v := range values {
		out[i] = string(v)
	}
	return out
}
