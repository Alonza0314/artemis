# CommentRequest


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**content** | **string** | 1 to 1000 characters after trimming | [default to undefined]
**parentId** | **string** | A top-level comment of the same thread to reply to | [optional] [default to undefined]

## Example

```typescript
import { CommentRequest } from './api';

const instance: CommentRequest = {
    content,
    parentId,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
