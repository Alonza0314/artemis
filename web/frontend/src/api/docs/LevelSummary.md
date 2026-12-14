# LevelSummary

A level without its history, as other members see an author\'s

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**points** | **number** | 月光 points earned in total | [default to undefined]
**moons** | **number** | floor(points / 100), in 新月 | [default to undefined]
**tiers** | [**LevelTiers**](LevelTiers.md) |  | [default to undefined]
**headline** | [**LevelHeadline**](LevelHeadline.md) |  | [default to undefined]

## Example

```typescript
import { LevelSummary } from './api';

const instance: LevelSummary = {
    points,
    moons,
    tiers,
    headline,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
