# ReviewItem


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** | The submission id | [default to undefined]
**kind** | **string** | What is being reviewed; &#x60;chapters&#x60; (a chapter submission) | [default to undefined]
**novelId** | **string** |  | [default to undefined]
**title** | **string** | The novel\&#39;s title | [default to undefined]
**authorName** | **string** |  | [default to undefined]
**chapterCount** | **number** | Chapters still waiting for a decision | [default to undefined]
**ownNovel** | **boolean** | The reviewer wrote this novel (they cannot decide on it) | [default to undefined]
**createdAt** | **string** |  | [default to undefined]

## Example

```typescript
import { ReviewItem } from './api';

const instance: ReviewItem = {
    id,
    kind,
    novelId,
    title,
    authorName,
    chapterCount,
    ownNovel,
    createdAt,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
