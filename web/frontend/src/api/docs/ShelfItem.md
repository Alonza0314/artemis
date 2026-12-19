# ShelfItem

A novel on the member\'s bookshelf with its public info and the member\'s reading progress

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**novelId** | **string** |  | [default to undefined]
**groupId** | **string** | Absent when ungrouped | [optional] [default to undefined]
**addedAt** | **string** |  | [default to undefined]
**updatedAt** | **string** | When it was added or last moved | [default to undefined]
**available** | **boolean** | False when the novel cannot be read now (its author\&#39;s account is disabled); then only the title is filled in | [default to undefined]
**title** | **string** |  | [default to undefined]
**authorId** | **string** |  | [default to undefined]
**authorName** | **string** |  | [default to undefined]
**authorLevel** | [**LevelSummary**](LevelSummary.md) |  | [default to undefined]
**hasCover** | **boolean** |  | [default to undefined]
**coverUpdatedAt** | **string** |  | [optional] [default to undefined]
**status** | [**NovelStatus**](NovelStatus.md) |  | [default to undefined]
**genres** | [**Array&lt;Genre&gt;**](Genre.md) |  | [default to undefined]
**publishedChapterCount** | **number** |  | [default to undefined]
**lastPublishedAt** | **string** |  | [optional] [default to undefined]
**chaptersRead** | **number** | Read chapters that are published now | [default to undefined]
**unreadCount** | **number** | Published chapters not read yet | [default to undefined]
**lastChapterId** | **string** | The last chapter read; absent when nothing was read | [optional] [default to undefined]
**lastChapterTitle** | **string** | Published title of the last read chapter; absent when nothing was read or it is no longer published | [optional] [default to undefined]
**lastReadAt** | **string** |  | [optional] [default to undefined]
**nextChapterId** | **string** | The first unread published chapter after the last read one, or the first chapter when nothing was read; absent when everything is read | [optional] [default to undefined]
**resumeChapterId** | **string** | Where 繼續閱讀 opens, resolved like ReadingResume; absent when nothing was started or there is nowhere to continue | [optional] [default to undefined]
**resumeProgress** | **number** | How far down resumeChapterId to open (0..1); absent or 0 &#x3D; the top | [optional] [default to undefined]
**lastActivityAt** | **string** | max(lastReadAt, lastPublishedAt, addedAt), the order of the list | [default to undefined]

## Example

```typescript
import { ShelfItem } from './api';

const instance: ShelfItem = {
    novelId,
    groupId,
    addedAt,
    updatedAt,
    available,
    title,
    authorId,
    authorName,
    authorLevel,
    hasCover,
    coverUpdatedAt,
    status,
    genres,
    publishedChapterCount,
    lastPublishedAt,
    chaptersRead,
    unreadCount,
    lastChapterId,
    lastChapterTitle,
    lastReadAt,
    nextChapterId,
    resumeChapterId,
    resumeProgress,
    lastActivityAt,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
