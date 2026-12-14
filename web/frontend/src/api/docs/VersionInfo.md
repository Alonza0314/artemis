# VersionInfo


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**version** | **string** | git describe of the build, or dev | [default to undefined]
**commit** | **string** | Short commit sha, or dev | [default to undefined]
**buildTime** | **string** | UTC build time (RFC 3339), or dev | [default to undefined]
**startedAt** | **string** | When this server process started | [default to undefined]

## Example

```typescript
import { VersionInfo } from './api';

const instance: VersionInfo = {
    version,
    commit,
    buildTime,
    startedAt,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
