# ReviewNovel


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** |  | [default to undefined]
**title** | **string** |  | [default to undefined]
**synopsis** | **string** |  | [default to undefined]
**genres** | [**Array&lt;Genre&gt;**](Genre.md) |  | [default to undefined]
**tags** | **Array&lt;string&gt;** |  | [default to undefined]
**status** | [**NovelStatus**](NovelStatus.md) |  | [default to undefined]
**authorName** | **string** |  | [default to undefined]
**hasCover** | **boolean** |  | [default to undefined]
**coverUpdatedAt** | **string** |  | [optional] [default to undefined]
**listedAt** | **string** |  | [optional] [default to undefined]

## Example

```typescript
import { ReviewNovel } from './api';

const instance: ReviewNovel = {
    id,
    title,
    synopsis,
    genres,
    tags,
    status,
    authorName,
    hasCover,
    coverUpdatedAt,
    listedAt,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
