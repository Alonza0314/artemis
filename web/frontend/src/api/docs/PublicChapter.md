# PublicChapter


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** |  | [default to undefined]
**novelId** | **string** |  | [default to undefined]
**volumeId** | **string** |  | [default to undefined]
**volumeTitle** | **string** |  | [default to undefined]
**title** | **string** |  | [default to undefined]
**content** | **string** | The published text (plain text, paragraphs separated by line breaks) | [default to undefined]
**wordCount** | **number** |  | [default to undefined]
**publishedAt** | **string** |  | [default to undefined]
**prevChapterId** | **string** | The previous published chapter in reading order; absent for the first | [optional] [default to undefined]
**nextChapterId** | **string** | The next published chapter in reading order; absent for the last | [optional] [default to undefined]

## Example

```typescript
import { PublicChapter } from './api';

const instance: PublicChapter = {
    id,
    novelId,
    volumeId,
    volumeTitle,
    title,
    content,
    wordCount,
    publishedAt,
    prevChapterId,
    nextChapterId,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
