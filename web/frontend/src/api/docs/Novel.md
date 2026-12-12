# Novel


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** |  | [default to undefined]
**authorId** | **string** |  | [default to undefined]
**title** | **string** |  | [default to undefined]
**synopsis** | **string** |  | [default to undefined]
**genres** | [**Array&lt;Genre&gt;**](Genre.md) |  | [default to undefined]
**tags** | **Array&lt;string&gt;** |  | [default to undefined]
**status** | [**NovelStatus**](NovelStatus.md) |  | [default to undefined]
**characterCount** | **number** |  | [default to undefined]
**aiPending** | **boolean** | The AI changed the novel\&#39;s info and the author has not seen it yet | [default to undefined]
**aiPendingCount** | **number** | Number of AI marks in the whole novel (info, notes, characters, outline nodes) | [default to undefined]
**createdAt** | **string** |  | [default to undefined]
**updatedAt** | **string** | Bumped by info, note, character and outline changes | [default to undefined]

## Example

```typescript
import { Novel } from './api';

const instance: Novel = {
    id,
    authorId,
    title,
    synopsis,
    genres,
    tags,
    status,
    characterCount,
    aiPending,
    aiPendingCount,
    createdAt,
    updatedAt,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
