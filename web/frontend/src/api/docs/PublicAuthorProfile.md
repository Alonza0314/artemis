# PublicAuthorProfile

What readers see; same fields as AuthorProfile minus timestamps of edits, plus when the author joined

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**userId** | **string** |  | [default to undefined]
**penName** | **string** |  | [default to undefined]
**bio** | **string** |  | [default to undefined]
**genres** | [**Array&lt;Genre&gt;**](Genre.md) |  | [default to undefined]
**announcement** | **string** |  | [default to undefined]
**contactEmail** | **string** |  | [default to undefined]
**links** | [**Array&lt;AuthorLink&gt;**](AuthorLink.md) |  | [default to undefined]
**memberSince** | **string** | The account\&#39;s createdAt | [default to undefined]
**authorLevel** | [**LevelSummary**](LevelSummary.md) |  | [default to undefined]

## Example

```typescript
import { PublicAuthorProfile } from './api';

const instance: PublicAuthorProfile = {
    userId,
    penName,
    bio,
    genres,
    announcement,
    contactEmail,
    links,
    memberSince,
    authorLevel,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
