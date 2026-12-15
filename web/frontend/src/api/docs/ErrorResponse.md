# ErrorResponse


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**code** | [**ErrorCode**](ErrorCode.md) |  | [default to undefined]
**message** | **string** | English, for logs; the UI translates &#x60;code&#x60; instead | [default to undefined]
**field** | **string** | For INVALID_AUTHOR_PROFILE, INVALID_NOVEL, INVALID_CHARACTER, INVALID_NOTE, INVALID_VOLUME, INVALID_CHAPTER, INVALID_REVIEW, INVALID_SHELF and INVALID_OUTLINE, the first invalid field (or, for outlines, the offending node/edge id); for CHAPTER_NOT_SUBMITTABLE and CHAPTER_NOT_APPROVED the chapter id; for WEAK_PASSWORD and PASSWORD_TOO_LONG &#x60;password&#x60; (register) or &#x60;newPassword&#x60; (change password) | [optional] [default to undefined]

## Example

```typescript
import { ErrorResponse } from './api';

const instance: ErrorResponse = {
    code,
    message,
    field,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
