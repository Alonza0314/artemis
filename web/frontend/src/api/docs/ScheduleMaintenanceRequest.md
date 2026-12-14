# ScheduleMaintenanceRequest


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**startsAt** | **string** | RFC 3339; at most 30 days ahead; within 30 seconds (or past) locks now | [default to undefined]
**message** | **string** | Optional, at most 300 characters | [optional] [default to undefined]

## Example

```typescript
import { ScheduleMaintenanceRequest } from './api';

const instance: ScheduleMaintenanceRequest = {
    startsAt,
    message,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
