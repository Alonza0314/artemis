# ReadingResume

Where the signed-in member continues the novel (繼續閱讀). The saved position (saveReadingPosition) when its chapter is still published; the top of the next published chapter when that one was finished (progress >= 0.97); otherwise, once something was read, the top of the next unread chapter. Absent when the member has not started the novel or has nowhere left to continue (everything read). 

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**chapterId** | **string** |  | [default to undefined]
**chapterTitle** | **string** | Published title (may be empty) | [default to undefined]
**progress** | **number** | How far down the chapter text to open, 0 &#x3D; the top | [default to undefined]

## Example

```typescript
import { ReadingResume } from './api';

const instance: ReadingResume = {
    chapterId,
    chapterTitle,
    progress,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
