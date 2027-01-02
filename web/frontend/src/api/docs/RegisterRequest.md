# RegisterRequest


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**acceptTerms** | **boolean** | Must be true, the user agrees to the current terms of service and privacy policy (TERMS_NOT_ACCEPTED otherwise) | [default to undefined]
**username** | **string** | Trimmed; unique, case-insensitive | [default to undefined]
**password** | **string** | At least 8 characters, at most 72 bytes in UTF-8 (WEAK_PASSWORD / PASSWORD_TOO_LONG) | [default to undefined]
**displayName** | **string** | Optional; defaults to username. Other members never see a display name equal to the username (they see a placeholder) | [optional] [default to undefined]

## Example

```typescript
import { RegisterRequest } from './api';

const instance: RegisterRequest = {
    acceptTerms,
    username,
    password,
    displayName,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
