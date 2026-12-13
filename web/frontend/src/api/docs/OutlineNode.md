# OutlineNode


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** | Chosen by the client (e.g. a UUID) | [default to undefined]
**kind** | [**OutlineNodeKind**](OutlineNodeKind.md) |  | [default to undefined]
**x** | **number** |  | [default to undefined]
**y** | **number** |  | [default to undefined]
**title** | **string** | Ignored for character nodes (the character\&#39;s name is shown) | [default to undefined]
**summary** | **string** | Event summary, world description, or the note text | [default to undefined]
**timeLabel** | **string** | Event nodes only; free text such as 第一年・春 | [optional] [default to undefined]
**category** | [**WorldCategory**](WorldCategory.md) |  | [optional] [default to undefined]
**characterId** | **string** | Character nodes only | [optional] [default to undefined]
**characterIds** | **Array&lt;string&gt;** | Event nodes only; characters involved | [optional] [default to undefined]

## Example

```typescript
import { OutlineNode } from './api';

const instance: OutlineNode = {
    id,
    kind,
    x,
    y,
    title,
    summary,
    timeLabel,
    category,
    characterId,
    characterIds,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
