# PublicNovelDetail


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** |  | [default to undefined]
**title** | **string** |  | [default to undefined]
**synopsis** | **string** |  | [default to undefined]
**genres** | [**Array&lt;Genre&gt;**](Genre.md) |  | [default to undefined]
**tags** | **Array&lt;string&gt;** |  | [default to undefined]
**status** | [**NovelStatus**](NovelStatus.md) |  | [default to undefined]
**authorId** | **string** | Links to the author\&#39;s public page (/authors/{authorId}) | [default to undefined]
**authorName** | **string** | Pen name, else display name; empty when the display name is the username (never the username itself) | [default to undefined]
**hasCover** | **boolean** |  | [default to undefined]
**coverUpdatedAt** | **string** |  | [optional] [default to undefined]
**publishedChapterCount** | **number** |  | [default to undefined]
**publishedWordCount** | **number** | Characters of the published chapters, whitespace not counted | [default to undefined]
**readerCount** | **number** | Distinct members who have read at least one chapter | [default to undefined]
**shelfCount** | **number** | Distinct members who have it on their bookshelf | [default to undefined]
**ratingAverage** | **number** | Average star rating (1 to 5), two decimals; 0 without ratings | [default to undefined]
**ratingCount** | **number** | Members who rated it | [default to undefined]
**listedAt** | **string** |  | [default to undefined]
**lastPublishedAt** | **string** |  | [optional] [default to undefined]
**authorLevel** | [**LevelSummary**](LevelSummary.md) |  | [default to undefined]
**volumes** | [**Array&lt;PublicVolume&gt;**](PublicVolume.md) | Volumes with published chapters, in reading order | [default to undefined]
**inShelf** | **boolean** | Whether the signed-in member has it on their bookshelf | [default to undefined]
**shelfGroupId** | **string** | The shelf group it is in; absent when ungrouped or not on the shelf | [optional] [default to undefined]
**resume** | [**ReadingResume**](ReadingResume.md) |  | [optional] [default to undefined]
**rating** | [**NovelRating**](NovelRating.md) |  | [default to undefined]

## Example

```typescript
import { PublicNovelDetail } from './api';

const instance: PublicNovelDetail = {
    id,
    title,
    synopsis,
    genres,
    tags,
    status,
    authorId,
    authorName,
    hasCover,
    coverUpdatedAt,
    publishedChapterCount,
    publishedWordCount,
    readerCount,
    shelfCount,
    ratingAverage,
    ratingCount,
    listedAt,
    lastPublishedAt,
    authorLevel,
    volumes,
    inShelf,
    shelfGroupId,
    resume,
    rating,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
