# AiToken


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** |  | [default to undefined]
**name** | **string** |  | [default to undefined]
**prefix** | **string** | The first characters of the secret (e.g. artm_AbC1), to tell tokens apart | [default to undefined]
**allNovels** | **boolean** | The token works on all my novels (and may create novels); otherwise only on novelIds | [default to undefined]
**novelIds** | **Array&lt;string&gt;** |  | [default to undefined]
**createdAt** | **string** |  | [default to undefined]
**expiresAt** | **string** | Absent when the token never expires | [optional] [default to undefined]
**lastUsedAt** | **string** | Absent when never used; updated at most once a minute | [optional] [default to undefined]

## Example

```typescript
import { AiToken } from './api';

const instance: AiToken = {
    id,
    name,
    prefix,
    allNovels,
    novelIds,
    createdAt,
    expiresAt,
    lastUsedAt,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
