# AuthorStats


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**novelCount** | **number** |  | [default to undefined]
**listedNovelCount** | **number** |  | [default to undefined]
**chapterCount** | **number** |  | [default to undefined]
**publishedChapterCount** | **number** |  | [default to undefined]
**totalWords** | **number** | Words in all chapters now | [default to undefined]
**publishedWords** | **number** |  | [default to undefined]
**wordsWrittenToday** | **number** |  | [default to undefined]
**wordsWrittenThisWeek** | **number** | The last 7 days, today included | [default to undefined]
**wordsWrittenThisMonth** | **number** | The last 30 days, today included | [default to undefined]
**writingDays** | **number** | Days with words written (kept history) | [default to undefined]
**currentStreak** | **number** |  | [default to undefined]
**longestStreak** | **number** |  | [default to undefined]
**noteCount** | **number** |  | [default to undefined]
**characterCount** | **number** |  | [default to undefined]
**review** | [**ReviewCounts**](ReviewCounts.md) |  | [default to undefined]
**readers** | [**ReaderCounts**](ReaderCounts.md) |  | [default to undefined]
**shelvedBy** | **number** | Distinct other members with any of the author\&#39;s novels on their bookshelf | [default to undefined]
**topNovels** | [**Array&lt;TopNovel&gt;**](TopNovel.md) | Up to 3 listed novels with readers or on other members\&#39; shelves; most readers first, then chapter reads, then shelves | [default to undefined]
**daily** | [**Array&lt;DailyWriting&gt;**](DailyWriting.md) |  | [default to undefined]

## Example

```typescript
import { AuthorStats } from './api';

const instance: AuthorStats = {
    novelCount,
    listedNovelCount,
    chapterCount,
    publishedChapterCount,
    totalWords,
    publishedWords,
    wordsWrittenToday,
    wordsWrittenThisWeek,
    wordsWrittenThisMonth,
    writingDays,
    currentStreak,
    longestStreak,
    noteCount,
    characterCount,
    review,
    readers,
    shelvedBy,
    topNovels,
    daily,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
