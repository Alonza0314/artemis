# MaintenanceStatus


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**state** | [**MaintenanceState**](MaintenanceState.md) |  | [default to undefined]
**startsAt** | **string** | When the lock starts (started); absent for none | [optional] [default to undefined]
**lockedAt** | **string** | Since when the platform is locked (locking / locked only) | [optional] [default to undefined]
**message** | **string** | The manager\&#39;s optional message to the members | [default to undefined]
**inFlight** | **number** | Requests still running that started before the lock (managers only; 0 for others) | [default to undefined]
**scheduledBy** | **string** | Display name of the manager who set the lock (managers only) | [optional] [default to undefined]
**updatedAt** | **string** | When the lock was last set; absent for none | [optional] [default to undefined]
**serverTime** | **string** | The server clock, so countdowns don\&#39;t depend on the browser\&#39;s | [default to undefined]

## Example

```typescript
import { MaintenanceStatus } from './api';

const instance: MaintenanceStatus = {
    state,
    startsAt,
    lockedAt,
    message,
    inFlight,
    scheduledBy,
    updatedAt,
    serverTime,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
