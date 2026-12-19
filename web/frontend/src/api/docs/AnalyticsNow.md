# AnalyticsNow

The platform right now

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**online** | **number** | Members active in the last 5 minutes | [default to undefined]
**reading** | **number** | Of them, on a chapter | [default to undefined]
**dailyActive** | **number** | Members who visited today | [default to undefined]
**weeklyActive** | **number** | In the last 7 days | [default to undefined]
**monthlyActive** | **number** | In the last 30 days | [default to undefined]
**members** | **number** | All members (staff excluded) | [default to undefined]
**listedNovels** | **number** | Novels in explore | [default to undefined]

## Example

```typescript
import { AnalyticsNow } from './api';

const instance: AnalyticsNow = {
    online,
    reading,
    dailyActive,
    weeklyActive,
    monthlyActive,
    members,
    listedNovels,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
