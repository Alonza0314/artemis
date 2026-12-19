# ChapterReview

The latest reviewer decision on a chapter

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**submissionId** | **string** |  | [default to undefined]
**decision** | [**ReviewDecision**](ReviewDecision.md) |  | [default to undefined]
**feedback** | **string** | The reviewer\&#39;s suggestions; always set for a rejection, may be empty for an approval | [default to undefined]
**reviewerName** | **string** | The reviewer\&#39;s public name (pen name, else display name; empty when the display name is the username, never the username itself) | [default to undefined]
**decidedAt** | **string** |  | [default to undefined]

## Example

```typescript
import { ChapterReview } from './api';

const instance: ChapterReview = {
    submissionId,
    decision,
    feedback,
    reviewerName,
    decidedAt,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
