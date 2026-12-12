package processor

import "backend/model"

// ValidateNovelInfo checks req by the rules of UpdateMyNovel without saving
// anything: nil or INVALID_NOVEL with the first invalid field. The MCP
// server uses it to refuse a create_novel call before anything is written.
func ValidateNovelInfo(req *model.RequestNovel) *model.ErrorDetail {
	if _, fieldErr := normalizeNovel(req); fieldErr != nil {
		return invalidField(model.ErrCodeInvalidNovel, "novel", fieldErr)
	}
	return nil
}

// ValidateCharacter checks req by the rules of CreateMyCharacter without
// saving anything: nil or INVALID_CHARACTER with the first invalid field. The
// MCP server uses it to validate a whole create_characters batch up front.
func ValidateCharacter(req *model.RequestCharacter) *model.ErrorDetail {
	if _, fieldErr := normalizeCharacter(req); fieldErr != nil {
		return invalidField(model.ErrCodeInvalidCharacter, "character", fieldErr)
	}
	return nil
}
