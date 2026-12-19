# RankingEntry

One row of a ranking; never a username

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**rank** | **number** | 1-based; equal points share a rank (1, 2, 2, 4) | [default to undefined]
**name** | **string** | Pen name (authors) or display name (readers); empty when the member has no public name (display name equal to the username) | [default to undefined]
**level** | [**LevelSummary**](LevelSummary.md) |  | [default to undefined]
**authorId** | **string** | Author ranking only, links to the public author page (/authors/{authorId}) | [optional] [default to undefined]
**isMe** | **boolean** | The signed-in member\&#39;s own row | [default to undefined]

## Example

```typescript
import { RankingEntry } from './api';

const instance: RankingEntry = {
    rank,
    name,
    level,
    authorId,
    isMe,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
