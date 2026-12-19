# ContinueReadingItem


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**novelId** | **string** |  | [default to undefined]
**title** | **string** |  | [default to undefined]
**authorName** | **string** |  | [default to undefined]
**hasCover** | **boolean** |  | [default to undefined]
**coverUpdatedAt** | **string** |  | [optional] [default to undefined]
**lastChapterId** | **string** |  | [default to undefined]
**lastChapterTitle** | **string** | Published title of the last read chapter; empty when it is no longer published | [default to undefined]
**nextChapterId** | **string** | The first unread published chapter after the last read one (or from the start when that one is gone); absent when there is none | [optional] [default to undefined]
**chaptersRead** | **number** | Read chapters that are published now | [default to undefined]
**publishedChapterCount** | **number** |  | [default to undefined]
**lastReadAt** | **string** |  | [default to undefined]
**resumeChapterId** | **string** | Where 繼續閱讀 opens, resolved like ReadingResume; absent when there is nowhere to continue | [optional] [default to undefined]
**resumeProgress** | **number** | How far down resumeChapterId to open (0..1); absent or 0 &#x3D; the top | [optional] [default to undefined]

## Example

```typescript
import { ContinueReadingItem } from './api';

const instance: ContinueReadingItem = {
    novelId,
    title,
    authorName,
    hasCover,
    coverUpdatedAt,
    lastChapterId,
    lastChapterTitle,
    nextChapterId,
    chaptersRead,
    publishedChapterCount,
    lastReadAt,
    resumeChapterId,
    resumeProgress,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
