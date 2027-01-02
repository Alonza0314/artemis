# NovelRankingEntry

One row of 書月榜; never a username

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**rank** | **number** | 1-based; equal values share a rank (1, 2, 2, 4) | [default to undefined]
**novelId** | **string** | Opens the novel page (/read/{novelId}) | [default to undefined]
**title** | **string** |  | [default to undefined]
**authorName** | **string** | The author\&#39;s pen name, else their display name; empty when they have no public name | [default to undefined]
**hasCover** | **boolean** |  | [default to undefined]
**coverUpdatedAt** | **string** | Absent without a cover; changes with every upload (use it to refresh a cached image) | [optional] [default to undefined]
**readerCount** | **number** | Members who read at least one chapter | [default to undefined]
**ratingAverage** | **number** | Average star rating, two decimals; 0 without ratings (the rating board\&#39;s value) | [default to undefined]
**ratingCount** | **number** | Members who rated it | [default to undefined]

## Example

```typescript
import { NovelRankingEntry } from './api';

const instance: NovelRankingEntry = {
    rank,
    novelId,
    title,
    authorName,
    hasCover,
    coverUpdatedAt,
    readerCount,
    ratingAverage,
    ratingCount,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
