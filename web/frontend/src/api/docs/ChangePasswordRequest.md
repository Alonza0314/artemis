# ChangePasswordRequest


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**currentPassword** | **string** | Required when the account has a password | [optional] [default to undefined]
**newPassword** | **string** | At least 8 characters, at most 72 bytes in UTF-8 (WEAK_PASSWORD / PASSWORD_TOO_LONG) | [default to undefined]

## Example

```typescript
import { ChangePasswordRequest } from './api';

const instance: ChangePasswordRequest = {
    currentPassword,
    newPassword,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
