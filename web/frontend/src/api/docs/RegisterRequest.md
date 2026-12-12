# RegisterRequest


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**username** | **string** | Trimmed; unique, case-insensitive | [default to undefined]
**password** | **string** | Any non-empty string (no rules yet) | [default to undefined]
**displayName** | **string** | Optional; defaults to username | [optional] [default to undefined]

## Example

```typescript
import { RegisterRequest } from './api';

const instance: RegisterRequest = {
    username,
    password,
    displayName,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
