# Outline


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**novelId** | **string** |  | [default to undefined]
**version** | **number** |  | [default to undefined]
**aiPendingNodeIds** | **Array&lt;string&gt;** | Nodes the AI created or changed that the author has not seen yet (cleared when the author changes the node) | [default to undefined]
**nodes** | [**Array&lt;OutlineNode&gt;**](OutlineNode.md) |  | [default to undefined]
**edges** | [**Array&lt;OutlineEdge&gt;**](OutlineEdge.md) |  | [default to undefined]
**updatedAt** | **string** | Zero time (0001-01-01T00:00:00Z) for a never-saved outline | [default to undefined]

## Example

```typescript
import { Outline } from './api';

const instance: Outline = {
    novelId,
    version,
    aiPendingNodeIds,
    nodes,
    edges,
    updatedAt,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
