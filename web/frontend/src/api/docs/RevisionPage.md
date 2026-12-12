# RevisionPage


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**items** | [**Array&lt;RevisionSummary&gt;**](RevisionSummary.md) |  | [default to undefined]
**latestSeq** | **number** | The novel\&#39;s highest seq (0 when there is no revision), whatever the filters | [default to undefined]
**hasMore** | **boolean** | Older revisions match too (page back with before &#x3D; the last item\&#39;s seq) | [default to undefined]

## Example

```typescript
import { RevisionPage } from './api';

const instance: RevisionPage = {
    items,
    latestSeq,
    hasMore,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
