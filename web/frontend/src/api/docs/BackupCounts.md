# BackupCounts

Number of records per data type

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**users** | **number** |  | [default to undefined]
**authorProfiles** | **number** |  | [default to undefined]
**novels** | **number** |  | [default to undefined]
**characters** | **number** |  | [default to undefined]
**outlines** | **number** |  | [default to undefined]
**notes** | **number** |  | [default to undefined]
**aiTokens** | **number** |  | [default to undefined]
**revisions** | **number** |  | [default to undefined]
**aiPending** | **number** | AI marks (items the AI changed that the author has not seen) | [default to undefined]
**covers** | **number** |  | [default to undefined]
**volumes** | **number** |  | [default to undefined]
**chapters** | **number** |  | [default to undefined]
**submissions** | **number** | Review submissions | [default to undefined]
**readingProgress** | **number** | Reading progress records (one per member and novel) | [default to undefined]
**activity** | **number** | Daily activity records (one per member and day) | [default to undefined]
**levelCredits** | **number** | Level credits (one per member, track and source of 月光 points) | [default to undefined]
**shelfGroups** | **number** | Bookshelf groups | [default to undefined]
**shelfEntries** | **number** | Novels on bookshelves (one per member and novel) | [default to undefined]
**comments** | **number** | Comments on novels and chapters, replies included | [default to undefined]
**ratings** | **number** | Star ratings of novels | [default to undefined]
**analyticsDays** | **number** | Days of platform analytics | [default to undefined]
**analyticsMemberDays** | **number** | Platform analytics, which days each member was active (one per day and member) | [default to undefined]

## Example

```typescript
import { BackupCounts } from './api';

const instance: BackupCounts = {
    users,
    authorProfiles,
    novels,
    characters,
    outlines,
    notes,
    aiTokens,
    revisions,
    aiPending,
    covers,
    volumes,
    chapters,
    submissions,
    readingProgress,
    activity,
    levelCredits,
    shelfGroups,
    shelfEntries,
    comments,
    ratings,
    analyticsDays,
    analyticsMemberDays,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
