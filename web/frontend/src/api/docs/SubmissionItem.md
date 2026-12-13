# SubmissionItem


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**chapterId** | **string** |  | [default to undefined]
**chapterTitle** | **string** | The title at submit time | [default to undefined]
**wordCount** | **number** | The word count at submit time | [default to undefined]
**decision** | [**SubmissionItemDecision**](SubmissionItemDecision.md) |  | [default to undefined]
**feedback** | **string** |  | [default to undefined]
**reviewerName** | **string** | Public name of the reviewer who decided (absent while pending or when withdrawn) | [optional] [default to undefined]
**decidedAt** | **string** |  | [optional] [default to undefined]

## Example

```typescript
import { SubmissionItem } from './api';

const instance: SubmissionItem = {
    chapterId,
    chapterTitle,
    wordCount,
    decision,
    feedback,
    reviewerName,
    decidedAt,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
