# Chapter


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** |  | [default to undefined]
**novelId** | **string** |  | [default to undefined]
**volumeId** | **string** |  | [default to undefined]
**title** | **string** |  | [default to undefined]
**status** | [**ChapterStatus**](ChapterStatus.md) |  | [default to undefined]
**review** | [**ChapterReview**](ChapterReview.md) |  | [optional] [default to undefined]
**publishedAt** | **string** | When the published copy readers see was published; absent when never published | [optional] [default to undefined]
**hasUnpublishedChanges** | **boolean** | A published copy exists and the title or content differ from it (readers still see the published version) | [default to undefined]
**wordCount** | **number** | Characters of the content, whitespace not counted | [default to undefined]
**version** | **number** |  | [default to undefined]
**aiPending** | **boolean** |  | [default to undefined]
**createdAt** | **string** |  | [default to undefined]
**updatedAt** | **string** |  | [default to undefined]
**content** | **string** |  | [default to undefined]

## Example

```typescript
import { Chapter } from './api';

const instance: Chapter = {
    id,
    novelId,
    volumeId,
    title,
    status,
    review,
    publishedAt,
    hasUnpublishedChanges,
    wordCount,
    version,
    aiPending,
    createdAt,
    updatedAt,
    content,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
