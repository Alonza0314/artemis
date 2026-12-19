# ReadingPositionRequest


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**chapterId** | **string** | A published chapter of the novel | [default to undefined]
**progress** | **number** | How far down the chapter text the member is (0 &#x3D; top, 1 &#x3D; the end) | [default to undefined]

## Example

```typescript
import { ReadingPositionRequest } from './api';

const instance: ReadingPositionRequest = {
    chapterId,
    progress,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
