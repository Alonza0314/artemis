# NovelRating

The star rating of a novel as the signed-in member sees it

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**average** | **number** | Average of every rating, two decimals; 0 without ratings | [default to undefined]
**count** | **number** |  | [default to undefined]
**stars** | **Array&lt;number&gt;** | How many gave each value: stars[0] is 1 star, stars[4] is 5 stars (always 5 entries) | [default to undefined]
**myRating** | **number** | The member\&#39;s own rating (1 to 5), 0 when none | [default to undefined]
**canRate** | **boolean** | Not the novel\&#39;s author and has read at least one chapter | [default to undefined]

## Example

```typescript
import { NovelRating } from './api';

const instance: NovelRating = {
    average,
    count,
    stars,
    myRating,
    canRate,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
