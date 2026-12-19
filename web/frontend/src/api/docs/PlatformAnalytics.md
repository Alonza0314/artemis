# PlatformAnalytics

Platform analytics of the range from..to (server-local dates)

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**days** | **number** |  | [default to undefined]
**from** | **string** |  | [default to undefined]
**to** | **string** |  | [default to undefined]
**now** | [**AnalyticsNow**](AnalyticsNow.md) |  | [default to undefined]
**totals** | [**AnalyticsTotals**](AnalyticsTotals.md) |  | [default to undefined]
**daily** | [**Array&lt;AnalyticsDay&gt;**](AnalyticsDay.md) | Oldest first, zero-filled | [default to undefined]
**hours** | [**Array&lt;AnalyticsHour&gt;**](AnalyticsHour.md) | Hours with traffic of the last min(days, 90) days, oldest first | [default to undefined]
**retention** | [**Array&lt;AnalyticsRetention&gt;**](AnalyticsRetention.md) | Days 1, 7 and 30 after joining | [default to undefined]

## Example

```typescript
import { PlatformAnalytics } from './api';

const instance: PlatformAnalytics = {
    days,
    from,
    to,
    now,
    totals,
    daily,
    hours,
    retention,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
