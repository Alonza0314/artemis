# ReviewDecisionInput


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**chapterId** | **string** |  | [default to undefined]
**decision** | [**ReviewDecision**](ReviewDecision.md) |  | [default to undefined]
**feedback** | **string** | Required (1..2000 characters after trimming) when rejecting, optional (at most 2000) when approving | [optional] [default to undefined]

## Example

```typescript
import { ReviewDecisionInput } from './api';

const instance: ReviewDecisionInput = {
    chapterId,
    decision,
    feedback,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
