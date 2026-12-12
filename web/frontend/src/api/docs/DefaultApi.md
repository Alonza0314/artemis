# DefaultApi

All URIs are relative to *http://localhost*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**changePassword**](#changepassword) | **PUT** /api/me/password | Change the signed-in user\&#39;s password|
|[**disableAuthor**](#disableauthor) | **DELETE** /api/me/author | Turn off the author area for the signed-in user|
|[**downloadBackup**](#downloadbackup) | **GET** /api/admin/backup | Download a backup of all data as a zip (manager only)|
|[**enableAuthor**](#enableauthor) | **POST** /api/me/author | Turn on the author area for the signed-in user|
|[**getAuthor**](#getauthor) | **GET** /api/authors/{userId} | An author\&#39;s public profile (any signed-in user)|
|[**getMe**](#getme) | **GET** /api/me | The signed-in user|
|[**getMyAuthorProfile**](#getmyauthorprofile) | **GET** /api/me/author/profile | The signed-in author\&#39;s profile (authors only)|
|[**getReviewQueue**](#getreviewqueue) | **GET** /api/admin/review/queue | Items waiting for review (reviewer or manager)|
|[**listUsers**](#listusers) | **GET** /api/admin/users | All users (manager only)|
|[**login**](#login) | **POST** /api/login | Login|
|[**logout**](#logout) | **POST** /api/logout | Logout|
|[**register**](#register) | **POST** /api/register | Register a new account (a reader) and sign in|
|[**restoreBackup**](#restorebackup) | **POST** /api/admin/backup/restore | Replace all data with the contents of a backup zip (manager only)|
|[**setUserRole**](#setuserrole) | **PUT** /api/admin/users/{userId}/role | Set a user\&#39;s admin role (manager only)|
|[**setUserStatus**](#setuserstatus) | **PUT** /api/admin/users/{userId}/status | Disable or re-enable a user (manager only)|
|[**updateMe**](#updateme) | **PATCH** /api/me | Update the signed-in user\&#39;s profile|
|[**updateMyAuthorProfile**](#updatemyauthorprofile) | **PUT** /api/me/author/profile | Create or replace the signed-in author\&#39;s profile (authors only)|

# **changePassword**
> changePassword(changePasswordRequest)


### Example

```typescript
import {
    DefaultApi,
    Configuration,
    ChangePasswordRequest
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let changePasswordRequest: ChangePasswordRequest; //

const { status, data } = await apiInstance.changePassword(
    changePasswordRequest
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **changePasswordRequest** | **ChangePasswordRequest**|  | |


### Return type

void (empty response body)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**204** | Changed |  -  |
|**400** | INVALID_REQUEST or WRONG_PASSWORD |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **disableAuthor**
> User disableAuthor()


### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

const { status, data } = await apiInstance.disableAuthor();
```

### Parameters
This endpoint does not have any parameters.


### Return type

**User**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK, isAuthor is now false (idempotent) |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **downloadBackup**
> File downloadBackup()

A logical, database-independent export: `manifest.json` plus one JSON file per data type under `data/`. It contains password hashes, so keep it safe. The filename is in Content-Disposition (artemis-backup-YYYYMMDD-HHMMSS.zip). 

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

const { status, data } = await apiInstance.downloadBackup();
```

### Parameters
This endpoint does not have any parameters.


### Return type

**File**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/zip, application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | The backup zip |  * Content-Disposition -  <br>  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | Error, see &#x60;code&#x60; |  -  |
|**500** | Error, see &#x60;code&#x60; |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **enableAuthor**
> User enableAuthor()


### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

const { status, data } = await apiInstance.enableAuthor();
```

### Parameters
This endpoint does not have any parameters.


### Return type

**User**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK, isAuthor is now true (idempotent) |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getAuthor**
> PublicAuthorProfile getAuthor()

404 AUTHOR_NOT_FOUND unless the user exists, is enabled, has the author area on and has set up a profile.

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let userId: string; // (default to undefined)

const { status, data } = await apiInstance.getAuthor(
    userId
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **userId** | [**string**] |  | defaults to undefined|


### Return type

**PublicAuthorProfile**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**404** | AUTHOR_NOT_FOUND |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getMe**
> User getMe()


### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

const { status, data } = await apiInstance.getMe();
```

### Parameters
This endpoint does not have any parameters.


### Return type

**User**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getMyAuthorProfile**
> AuthorProfile getMyAuthorProfile()


### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

const { status, data } = await apiInstance.getMyAuthorProfile();
```

### Parameters
This endpoint does not have any parameters.


### Return type

**AuthorProfile**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | NOT_AUTHOR (the author area is not turned on) |  -  |
|**404** | AUTHOR_PROFILE_NOT_FOUND (not set up yet) |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getReviewQueue**
> ReviewQueue getReviewQueue()

Nothing is reviewable yet, so this is an empty list for now; it fixes the permission boundary.

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

const { status, data } = await apiInstance.getReviewQueue();
```

### Parameters
This endpoint does not have any parameters.


### Return type

**ReviewQueue**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | FORBIDDEN (no admin role) |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **listUsers**
> Array<User> listUsers()


### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

const { status, data } = await apiInstance.listUsers();
```

### Parameters
This endpoint does not have any parameters.


### Return type

**Array<User>**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK, ordered by createdAt ascending |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | FORBIDDEN (not a manager) |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **login**
> AuthResponse login(loginRequest)


### Example

```typescript
import {
    DefaultApi,
    Configuration,
    LoginRequest
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let loginRequest: LoginRequest; //

const { status, data } = await apiInstance.login(
    loginRequest
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **loginRequest** | **LoginRequest**|  | |


### Return type

**AuthResponse**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**400** | Error, see &#x60;code&#x60; |  -  |
|**401** | INVALID_CREDENTIALS |  -  |
|**403** | ACCOUNT_DISABLED |  -  |
|**500** | Error, see &#x60;code&#x60; |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **logout**
> logout()


### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

const { status, data } = await apiInstance.logout();
```

### Parameters
This endpoint does not have any parameters.


### Return type

void (empty response body)

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: Not defined


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**204** | No Content |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **register**
> AuthResponse register(registerRequest)


### Example

```typescript
import {
    DefaultApi,
    Configuration,
    RegisterRequest
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let registerRequest: RegisterRequest; //

const { status, data } = await apiInstance.register(
    registerRequest
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **registerRequest** | **RegisterRequest**|  | |


### Return type

**AuthResponse**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**201** | Created, signed in |  -  |
|**400** | Error, see &#x60;code&#x60; |  -  |
|**409** | USERNAME_TAKEN |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **restoreBackup**
> RestoreResponse restoreBackup()

Validates the whole backup first (format, version, sizes, unique usernames, at least one enabled manager) and then replaces all data in one transaction: on any error nothing changes. Accounts that are not in the backup are gone afterwards, so their tokens (possibly the caller\'s own) answer 401 from then on. 

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let file: File; // (default to undefined)

const { status, data } = await apiInstance.restoreBackup(
    file
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **file** | [**File**] |  | defaults to undefined|


### Return type

**RestoreResponse**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: multipart/form-data
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | Restored |  -  |
|**400** | INVALID_REQUEST (no file) or INVALID_BACKUP |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | Error, see &#x60;code&#x60; |  -  |
|**413** | BACKUP_TOO_LARGE |  -  |
|**500** | Error, see &#x60;code&#x60; |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **setUserRole**
> User setUserRole(setRoleRequest)


### Example

```typescript
import {
    DefaultApi,
    Configuration,
    SetRoleRequest
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let userId: string; // (default to undefined)
let setRoleRequest: SetRoleRequest; //

const { status, data } = await apiInstance.setUserRole(
    userId,
    setRoleRequest
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **setRoleRequest** | **SetRoleRequest**|  | |
| **userId** | [**string**] |  | defaults to undefined|


### Return type

**User**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**400** | INVALID_REQUEST, CANNOT_MODIFY_SELF or LAST_MANAGER |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | Error, see &#x60;code&#x60; |  -  |
|**404** | USER_NOT_FOUND |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **setUserStatus**
> User setUserStatus(setStatusRequest)


### Example

```typescript
import {
    DefaultApi,
    Configuration,
    SetStatusRequest
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let userId: string; // (default to undefined)
let setStatusRequest: SetStatusRequest; //

const { status, data } = await apiInstance.setUserStatus(
    userId,
    setStatusRequest
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **setStatusRequest** | **SetStatusRequest**|  | |
| **userId** | [**string**] |  | defaults to undefined|


### Return type

**User**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**400** | CANNOT_MODIFY_SELF or LAST_MANAGER |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | Error, see &#x60;code&#x60; |  -  |
|**404** | USER_NOT_FOUND |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **updateMe**
> User updateMe(updateProfileRequest)


### Example

```typescript
import {
    DefaultApi,
    Configuration,
    UpdateProfileRequest
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let updateProfileRequest: UpdateProfileRequest; //

const { status, data } = await apiInstance.updateMe(
    updateProfileRequest
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **updateProfileRequest** | **UpdateProfileRequest**|  | |


### Return type

**User**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**400** | Error, see &#x60;code&#x60; |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **updateMyAuthorProfile**
> AuthorProfile updateMyAuthorProfile(authorProfileInput)

Validation (400 INVALID_AUTHOR_PROFILE, `field` names the first bad field): penName trimmed 1-30 characters; bio at most 1000 characters; announcement at most 200; genres at most 5, each from Genre, no duplicates; contactEmail empty or a valid address; links at most 5, each label trimmed 1-30 characters and url an absolute http(s) URL of at most 300 characters. Lengths count characters (runes), not bytes. The pen name is unique case-insensitively across all authors (409). 

### Example

```typescript
import {
    DefaultApi,
    Configuration,
    AuthorProfileInput
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let authorProfileInput: AuthorProfileInput; //

const { status, data } = await apiInstance.updateMyAuthorProfile(
    authorProfileInput
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **authorProfileInput** | **AuthorProfileInput**|  | |


### Return type

**AuthorProfile**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | Saved |  -  |
|**400** | INVALID_REQUEST (malformed body) or INVALID_AUTHOR_PROFILE |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | NOT_AUTHOR |  -  |
|**409** | PEN_NAME_TAKEN |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

