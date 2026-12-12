# Character


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**name** | **string** |  | [default to undefined]
**aliases** | **Array&lt;string&gt;** |  | [default to undefined]
**role** | [**CharacterRole**](CharacterRole.md) |  | [default to undefined]
**gender** | **string** |  | [default to undefined]
**age** | **string** | Free text (e.g. 17, 外表二十歲, 不詳) | [default to undefined]
**appearance** | **string** |  | [default to undefined]
**personality** | **string** |  | [default to undefined]
**background** | **string** |  | [default to undefined]
**notes** | **string** |  | [default to undefined]
**color** | [**CharacterColor**](CharacterColor.md) |  | [default to undefined]
**id** | **string** |  | [default to undefined]
**novelId** | **string** |  | [default to undefined]
**aiPending** | **boolean** | The AI created or changed the character and the author has not seen it yet | [default to undefined]
**createdAt** | **string** |  | [default to undefined]
**updatedAt** | **string** |  | [default to undefined]

## Example

```typescript
import { Character } from './api';

const instance: Character = {
    name,
    aliases,
    role,
    gender,
    age,
    appearance,
    personality,
    background,
    notes,
    color,
    id,
    novelId,
    aiPending,
    createdAt,
    updatedAt,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
