# ReviewSubmission


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** |  | [default to undefined]
**status** | [**SubmissionStatus**](SubmissionStatus.md) |  | [default to undefined]
**createdAt** | **string** |  | [default to undefined]
**closedAt** | **string** |  | [optional] [default to undefined]
**ownNovel** | **boolean** | The reviewer wrote this novel; a reviewer\&#39;s decisions are refused (REVIEW_OWN_NOVEL), a manager\&#39;s are not | [default to undefined]
**novel** | [**ReviewNovel**](ReviewNovel.md) |  | [default to undefined]
**items** | [**Array&lt;ReviewSubmissionItem&gt;**](ReviewSubmissionItem.md) |  | [default to undefined]

## Example

```typescript
import { ReviewSubmission } from './api';

const instance: ReviewSubmission = {
    id,
    status,
    createdAt,
    closedAt,
    ownNovel,
    novel,
    items,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
