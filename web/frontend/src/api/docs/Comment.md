# Comment

A comment as the signed-in member sees it

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** |  | [default to undefined]
**parentId** | **string** | The top-level comment a reply answers; missing for a top-level comment | [optional] [default to undefined]
**authorName** | **string** | The pen name when the novel\&#39;s author wrote it, else the writer\&#39;s public display name; empty when they have none (show a neutral placeholder). Never a username. | [default to undefined]
**isNovelAuthor** | **boolean** | Written by the novel\&#39;s author | [default to undefined]
**isMine** | **boolean** | Written by the signed-in member (who may edit it) | [default to undefined]
**canDelete** | **boolean** | The signed-in member may delete it (its writer, the novel\&#39;s author, reviewers and managers) | [default to undefined]
**content** | **string** |  | [default to undefined]
**createdAt** | **string** |  | [default to undefined]
**editedAt** | **string** | When it was last edited; missing when never | [optional] [default to undefined]
**replies** | [**Array&lt;Comment&gt;**](Comment.md) | Replies of a top-level comment, oldest first; empty for a reply | [default to undefined]

## Example

```typescript
import { Comment } from './api';

const instance: Comment = {
    id,
    parentId,
    authorName,
    isNovelAuthor,
    isMine,
    canDelete,
    content,
    createdAt,
    editedAt,
    replies,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
