# AnalyticsTotals

Totals of the range

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**pageViews** | **number** |  | [default to undefined]
**visitors** | **number** | Distinct members who visited | [default to undefined]
**newVisitors** | **number** | Of them, joined in the range | [default to undefined]
**returningVisitors** | **number** |  | [default to undefined]
**sessions** | **number** | Visits; a pause of 30 minutes starts a new one | [default to undefined]
**activeSeconds** | **number** | Time on the site | [default to undefined]
**readingSeconds** | **number** | Time on chapters | [default to undefined]
**avgSessionSeconds** | **number** |  | [default to undefined]
**pagesPerSession** | **number** |  | [default to undefined]
**peakOnline** | **number** |  | [default to undefined]
**newMembers** | **number** |  | [default to undefined]
**chaptersRead** | **number** | First reads of a chapter by a member | [default to undefined]
**chaptersOpened** | **number** |  | [default to undefined]
**chaptersFinished** | **number** | Chapters read to the end | [default to undefined]
**completionRate** | **number** | chaptersFinished / chaptersOpened, 0..1 | [default to undefined]
**wordsWritten** | **number** |  | [default to undefined]
**shelfAdds** | **number** |  | [default to undefined]
**novelsCreated** | **number** |  | [default to undefined]

## Example

```typescript
import { AnalyticsTotals } from './api';

const instance: AnalyticsTotals = {
    pageViews,
    visitors,
    newVisitors,
    returningVisitors,
    sessions,
    activeSeconds,
    readingSeconds,
    avgSessionSeconds,
    pagesPerSession,
    peakOnline,
    newMembers,
    chaptersRead,
    chaptersOpened,
    chaptersFinished,
    completionRate,
    wordsWritten,
    shelfAdds,
    novelsCreated,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
