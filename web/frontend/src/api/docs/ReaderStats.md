# ReaderStats


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**novelsRead** | **number** | Novels with at least one chapter read | [default to undefined]
**chaptersRead** | **number** |  | [default to undefined]
**wordsRead** | **number** | Published words of the read chapters, each counted once | [default to undefined]
**readingDays** | **number** | Days with any chapter read (kept history) | [default to undefined]
**currentStreak** | **number** | Consecutive reading days up to today, or up to yesterday when today has none yet | [default to undefined]
**longestStreak** | **number** |  | [default to undefined]
**continueReading** | [**Array&lt;ContinueReadingItem&gt;**](ContinueReadingItem.md) | Up to 3 most recently read novels that are still listed | [default to undefined]
**daily** | [**Array&lt;DailyReading&gt;**](DailyReading.md) |  | [default to undefined]

## Example

```typescript
import { ReaderStats } from './api';

const instance: ReaderStats = {
    novelsRead,
    chaptersRead,
    wordsRead,
    readingDays,
    currentStreak,
    longestStreak,
    continueReading,
    daily,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
