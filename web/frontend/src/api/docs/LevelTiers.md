# LevelTiers

The base-10 breakdown of the moons; crown is unbounded

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**newMoon** | **number** | 新月, 0 to 9 | [default to undefined]
**lastQuarter** | **number** | 下弦月, 0 to 9 | [default to undefined]
**firstQuarter** | **number** | 上弦月, 0 to 9 | [default to undefined]
**fullMoon** | **number** | 滿月, 0 to 9 | [default to undefined]
**crown** | **number** | 月冠, 0 or more | [default to undefined]

## Example

```typescript
import { LevelTiers } from './api';

const instance: LevelTiers = {
    newMoon,
    lastQuarter,
    firstQuarter,
    fullMoon,
    crown,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
