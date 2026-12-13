# Revision


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** |  | [default to undefined]
**novelId** | **string** |  | [default to undefined]
**seq** | **number** | Increases with every new revision of the novel | [default to undefined]
**target** | [**RevisionTarget**](RevisionTarget.md) |  | [default to undefined]
**targetId** | **string** |  | [default to undefined]
**action** | [**RevisionAction**](RevisionAction.md) |  | [default to undefined]
**actor** | [**RevisionActor**](RevisionActor.md) |  | [default to undefined]
**sessionId** | **string** | AI only; revisions of one AI session share it | [optional] [default to undefined]
**summary** | **string** | The item\&#39;s title or name at the time (empty for the outline) | [default to undefined]
**createdAt** | **string** |  | [default to undefined]
**updatedAt** | **string** | Later than createdAt when author saves were merged into it | [default to undefined]
**before** | **{ [key: string]: any; }** | The item before (a Novel, Note, Character or Outline); absent for create | [optional] [default to undefined]
**after** | **{ [key: string]: any; }** | The item after; absent for delete | [optional] [default to undefined]

## Example

```typescript
import { Revision } from './api';

const instance: Revision = {
    id,
    novelId,
    seq,
    target,
    targetId,
    action,
    actor,
    sessionId,
    summary,
    createdAt,
    updatedAt,
    before,
    after,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
