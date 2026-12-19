# AuthResponse

A new session: the access token goes into the HttpOnly `artemis_session` cookie, the refresh token into the HttpOnly `artemis_refresh` cookie and a CSRF token into the `artemis_csrf` cookie, never into the body. 

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**message** | **string** |  | [default to undefined]
**user** | [**User**](User.md) |  | [default to undefined]

## Example

```typescript
import { AuthResponse } from './api';

const instance: AuthResponse = {
    message,
    user,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
