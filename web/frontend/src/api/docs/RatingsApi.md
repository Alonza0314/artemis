# RatingsApi

All URIs are relative to *http://localhost*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**rateNovel**](#ratenovel) | **PUT** /api/novels/{novelId}/rating | Rate a novel (1 to 5 stars)|
|[**unrateNovel**](#unratenovel) | **DELETE** /api/novels/{novelId}/rating | Remove one\&#39;s rating of a novel|

# **rateNovel**
> NovelRating rateNovel(ratingRequest)

Sets the signed-in member\'s star rating of a listed novel, replacing their earlier one. The novel\'s author cannot rate it (403 CANNOT_RATE_OWN_NOVEL); a member rates only a novel they have read at least one chapter of (403 RATING_NEEDS_READING). Answers the novel\'s rating as the member now sees it. See docs/ratings.md. 

### Example

```typescript
import {
    RatingsApi,
    Configuration,
    RatingRequest
} from './api';

const configuration = new Configuration();
const apiInstance = new RatingsApi(configuration);

let novelId: string; // (default to undefined)
let ratingRequest: RatingRequest; //

const { status, data } = await apiInstance.rateNovel(
    novelId,
    ratingRequest
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **ratingRequest** | **RatingRequest**|  | |
| **novelId** | [**string**] |  | defaults to undefined|


### Return type

**NovelRating**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**400** | INVALID_RATING (field stars), INVALID_REQUEST (bad body) |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | CANNOT_RATE_OWN_NOVEL, RATING_NEEDS_READING |  -  |
|**404** | NOVEL_NOT_FOUND (unknown, not listed, or its author disabled) |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **unrateNovel**
> NovelRating unrateNovel()

Removes the signed-in member\'s rating (none is fine) and answers the novel\'s rating.

### Example

```typescript
import {
    RatingsApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new RatingsApi(configuration);

let novelId: string; // (default to undefined)

const { status, data } = await apiInstance.unrateNovel(
    novelId
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **novelId** | [**string**] |  | defaults to undefined|


### Return type

**NovelRating**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**404** | NOVEL_NOT_FOUND |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

