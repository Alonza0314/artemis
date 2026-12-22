# User


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** |  | [default to undefined]
**username** | **string** |  | [default to undefined]
**displayName** | **string** | Shown name; equals username until the user changes it. Other members only see it when it differs from the username | [default to undefined]
**isAuthor** | **boolean** |  | [default to undefined]
**adminRole** | [**AdminRole**](AdminRole.md) |  | [default to undefined]
**disabled** | **boolean** |  | [default to undefined]
**createdAt** | **string** |  | [default to undefined]
**hasPassword** | **boolean** | False for an account made through Google sign-in until it sets a password | [default to undefined]

## Example

```typescript
import { User } from './api';

const instance: User = {
    id,
    username,
    displayName,
    isAuthor,
    adminRole,
    disabled,
    createdAt,
    hasPassword,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
