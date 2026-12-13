# AuthorProfile

The author\'s own view of their profile (values are stored trimmed)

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
**createdAt** | **string** |  | [default to undefined]
**updatedAt** | **string** |  | [default to undefined]

## Example

```typescript
import { AuthorProfile } from './api';

const instance: AuthorProfile = {
    userId,
    penName,
    bio,
    genres,
    announcement,
    contactEmail,
    links,
    createdAt,
    updatedAt,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
