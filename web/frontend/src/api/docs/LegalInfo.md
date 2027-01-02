# LegalInfo


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**version** | **string** | Effective date (YYYY-MM-DD) of the current terms of service and privacy policy | [default to undefined]
**operator** | **string** | Who runs the site (backend.legal.operator); empty means the site name | [default to undefined]
**contactEmail** | **string** | Where privacy requests and copyright notices go (backend.legal.contactEmail); may be empty | [default to undefined]

## Example

```typescript
import { LegalInfo } from './api';

const instance: LegalInfo = {
    version,
    operator,
    contactEmail,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
