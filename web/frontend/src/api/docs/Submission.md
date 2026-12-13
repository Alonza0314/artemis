# Submission


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** |  | [default to undefined]
**novelId** | **string** |  | [default to undefined]
**novelTitle** | **string** |  | [default to undefined]
**authorName** | **string** |  | [default to undefined]
**status** | [**SubmissionStatus**](SubmissionStatus.md) |  | [default to undefined]
**createdAt** | **string** |  | [default to undefined]
**closedAt** | **string** |  | [optional] [default to undefined]
**items** | [**Array&lt;SubmissionItem&gt;**](SubmissionItem.md) | In manuscript order at submit time | [default to undefined]

## Example

```typescript
import { Submission } from './api';

const instance: Submission = {
    id,
    novelId,
    novelTitle,
    authorName,
    status,
    createdAt,
    closedAt,
    items,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
