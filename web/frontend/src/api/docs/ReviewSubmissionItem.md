# ReviewSubmissionItem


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
**chapterExists** | **boolean** | False when the chapter was deleted since (only for decided or withdrawn items); title, content and the volume are empty then | [default to undefined]
**title** | **string** | The chapter\&#39;s current title | [default to undefined]
**content** | **string** | The chapter\&#39;s current text | [default to undefined]
**volumeId** | **string** |  | [default to undefined]
**volumeTitle** | **string** |  | [default to undefined]

## Example

```typescript
import { ReviewSubmissionItem } from './api';

const instance: ReviewSubmissionItem = {
    chapterId,
    chapterTitle,
    wordCount,
    decision,
    feedback,
    reviewerName,
    decidedAt,
    chapterExists,
    title,
    content,
    volumeId,
    volumeTitle,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
