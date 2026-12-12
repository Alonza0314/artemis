# NoteSummary


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** |  | [default to undefined]
**novelId** | **string** |  | [default to undefined]
**title** | **string** |  | [default to undefined]
**excerpt** | **string** | The first 160 characters of the content with whitespace collapsed (Markdown not stripped) | [default to undefined]
**pinned** | **boolean** |  | [default to undefined]
**aiPending** | **boolean** | The AI created or changed the note and the author has not seen it yet | [default to undefined]
**version** | **number** |  | [default to undefined]
**createdAt** | **string** |  | [default to undefined]
**updatedAt** | **string** |  | [default to undefined]

## Example

```typescript
import { NoteSummary } from './api';

const instance: NoteSummary = {
    id,
    novelId,
    title,
    excerpt,
    pinned,
    aiPending,
    version,
    createdAt,
    updatedAt,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
