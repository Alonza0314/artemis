# PublicChapterSummary


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** |  | [default to undefined]
**title** | **string** | The published title | [default to undefined]
**wordCount** | **number** |  | [default to undefined]
**publishedAt** | **string** |  | [default to undefined]
**read** | **boolean** | Whether the signed-in member has read the chapter: its read was recorded (recordChapterRead), except the chapter of the saved position (saveReadingPosition) while it is below 0.97. Always false in one\&#39;s own novel, whose reads are not recorded.  | [default to undefined]

## Example

```typescript
import { PublicChapterSummary } from './api';

const instance: PublicChapterSummary = {
    id,
    title,
    wordCount,
    publishedAt,
    read,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
