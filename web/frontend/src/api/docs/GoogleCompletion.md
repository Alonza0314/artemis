# GoogleCompletion


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**result** | **string** | signedIn (session started, &#x60;user&#x60; set), signup (a new Google account, &#x60;email&#x60; set; ask before POST /api/auth/google/signup) or linked | [default to undefined]
**user** | [**User**](User.md) |  | [optional] [default to undefined]
**email** | **string** |  | [optional] [default to undefined]

## Example

```typescript
import { GoogleCompletion } from './api';

const instance: GoogleCompletion = {
    result,
    user,
    email,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
