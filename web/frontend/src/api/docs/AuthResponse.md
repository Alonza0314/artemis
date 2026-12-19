# AuthResponse

A new session: the JWT goes into the HttpOnly `artemis_session` cookie and a CSRF token into the `artemis_csrf` cookie, never into the body. 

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
