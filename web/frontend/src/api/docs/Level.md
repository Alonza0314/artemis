# Level


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**points** | **number** | 月光 points earned in total | [default to undefined]
**moons** | **number** | floor(points / 100), in 新月 | [default to undefined]
**tiers** | [**LevelTiers**](LevelTiers.md) |  | [default to undefined]
**headline** | [**LevelHeadline**](LevelHeadline.md) |  | [default to undefined]
**track** | [**LevelTrack**](LevelTrack.md) |  | [default to undefined]
**progress** | [**LevelProgress**](LevelProgress.md) |  | [default to undefined]
**recent** | [**Array&lt;LevelGain&gt;**](LevelGain.md) | The last 20 sources that grew, newest first | [default to undefined]

## Example

```typescript
import { Level } from './api';

const instance: Level = {
    points,
    moons,
    tiers,
    headline,
    track,
    progress,
    recent,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
