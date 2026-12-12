# DefaultApi

All URIs are relative to *http://localhost*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**changePassword**](#changepassword) | **PUT** /api/me/password | Change the signed-in user\&#39;s password|
|[**createCharacter**](#createcharacter) | **POST** /api/me/novels/{novelId}/characters | Add a character|
|[**createNote**](#createnote) | **POST** /api/me/novels/{novelId}/notes | Add a note|
|[**createNovel**](#createnovel) | **POST** /api/me/novels | Create a novel with just a title (authors only)|
|[**deleteCharacter**](#deletecharacter) | **DELETE** /api/me/novels/{novelId}/characters/{characterId} | Delete a character|
|[**deleteMyNovel**](#deletemynovel) | **DELETE** /api/me/novels/{novelId} | Delete a novel with its characters and outline|
|[**deleteNote**](#deletenote) | **DELETE** /api/me/novels/{novelId}/notes/{noteId} | Delete a note|
|[**disableAuthor**](#disableauthor) | **DELETE** /api/me/author | Turn off the author area for the signed-in user|
|[**downloadBackup**](#downloadbackup) | **GET** /api/admin/backup | Download a backup of all data as a zip (manager only)|
|[**enableAuthor**](#enableauthor) | **POST** /api/me/author | Turn on the author area for the signed-in user|
|[**getAuthor**](#getauthor) | **GET** /api/authors/{userId} | An author\&#39;s public profile (any signed-in user)|
|[**getMe**](#getme) | **GET** /api/me | The signed-in user|
|[**getMyAuthorProfile**](#getmyauthorprofile) | **GET** /api/me/author/profile | The signed-in author\&#39;s profile (authors only)|
|[**getMyNovel**](#getmynovel) | **GET** /api/me/novels/{novelId} | One of the signed-in author\&#39;s novels|
|[**getNote**](#getnote) | **GET** /api/me/novels/{novelId}/notes/{noteId} | One note with its content|
|[**getOutline**](#getoutline) | **GET** /api/me/novels/{novelId}/outline | The novel\&#39;s outline graph (empty, version 0, until first saved)|
|[**getReviewQueue**](#getreviewqueue) | **GET** /api/admin/review/queue | Items waiting for review (reviewer or manager)|
|[**listCharacters**](#listcharacters) | **GET** /api/me/novels/{novelId}/characters | The novel\&#39;s character database, ordered by creation|
|[**listMyNovels**](#listmynovels) | **GET** /api/me/novels | The signed-in author\&#39;s novels, most recently updated first (authors only)|
|[**listNotes**](#listnotes) | **GET** /api/me/novels/{novelId}/notes | The novel\&#39;s notes (隨筆) without their content, pinned first, then most recently updated|
|[**listUsers**](#listusers) | **GET** /api/admin/users | All users (manager only)|
|[**login**](#login) | **POST** /api/login | Login|
|[**logout**](#logout) | **POST** /api/logout | Logout|
|[**register**](#register) | **POST** /api/register | Register a new account (a reader) and sign in|
|[**restoreBackup**](#restorebackup) | **POST** /api/admin/backup/restore | Replace all data with the contents of a backup zip (manager only)|
|[**setUserRole**](#setuserrole) | **PUT** /api/admin/users/{userId}/role | Set a user\&#39;s admin role (manager only)|
|[**setUserStatus**](#setuserstatus) | **PUT** /api/admin/users/{userId}/status | Disable or re-enable a user (manager only)|
|[**updateCharacter**](#updatecharacter) | **PUT** /api/me/novels/{novelId}/characters/{characterId} | Update a character (same validation as create)|
|[**updateMe**](#updateme) | **PATCH** /api/me | Update the signed-in user\&#39;s profile|
|[**updateMyAuthorProfile**](#updatemyauthorprofile) | **PUT** /api/me/author/profile | Create or replace the signed-in author\&#39;s profile (authors only)|
|[**updateMyNovel**](#updatemynovel) | **PUT** /api/me/novels/{novelId} | Update a novel\&#39;s info|
|[**updateNote**](#updatenote) | **PUT** /api/me/novels/{novelId}/notes/{noteId} | Replace a note\&#39;s title, content and pin|
|[**updateOutline**](#updateoutline) | **PUT** /api/me/novels/{novelId}/outline | Replace the whole outline graph|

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

# **createCharacter**
> Character createCharacter(characterInput)

Validation (400 INVALID_CHARACTER, `field` names the first bad field, in this order): name trimmed 1-50 characters; aliases at most 10, each trimmed 1-50, no duplicates; role from CharacterRole; gender at most 20; age at most 20; appearance, personality and background at most 2000 each; notes at most 2000; color from CharacterColor. At most 500 characters per novel (400 INVALID_CHARACTER with field `novel`). Names need not be unique. 

### Example

```typescript
import {
    DefaultApi,
    Configuration,
    CharacterInput
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)
let characterInput: CharacterInput; //

const { status, data } = await apiInstance.createCharacter(
    novelId,
    characterInput
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **characterInput** | **CharacterInput**|  | |
| **novelId** | [**string**] |  | defaults to undefined|


### Return type

**Character**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**201** | Created |  -  |
|**400** | INVALID_REQUEST or INVALID_CHARACTER |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | NOT_AUTHOR |  -  |
|**404** | NOVEL_NOT_FOUND (also for another author\&#39;s novel) |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **createNote**
> Note createNote(createNoteRequest)

Validation (400 INVALID_NOTE, `field` names the first bad field): title trimmed, at most 100 characters (may be empty); content (Markdown, stored as sent, not trimmed) at most 50000 characters. At most 1000 notes per novel (field `novel`). Lengths count characters (runes). 

### Example

```typescript
import {
    DefaultApi,
    Configuration,
    CreateNoteRequest
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)
let createNoteRequest: CreateNoteRequest; //

const { status, data } = await apiInstance.createNote(
    novelId,
    createNoteRequest
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **createNoteRequest** | **CreateNoteRequest**|  | |
| **novelId** | [**string**] |  | defaults to undefined|


### Return type

**Note**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**201** | Created (version 1, not pinned) |  -  |
|**400** | INVALID_REQUEST or INVALID_NOTE |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | NOT_AUTHOR |  -  |
|**404** | NOVEL_NOT_FOUND |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **createNovel**
> Novel createNovel(createNovelRequest)


### Example

```typescript
import {
    DefaultApi,
    Configuration,
    CreateNovelRequest
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let createNovelRequest: CreateNovelRequest; //

const { status, data } = await apiInstance.createNovel(
    createNovelRequest
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **createNovelRequest** | **CreateNovelRequest**|  | |


### Return type

**Novel**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**201** | Created (synopsis empty, genres/tags empty, status draft) |  -  |
|**400** | INVALID_REQUEST or INVALID_NOVEL (field title) |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | NOT_AUTHOR |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **deleteCharacter**
> deleteCharacter()

Also removes the character from the outline in the same transaction: its character nodes and their edges, its character-line edges, and its id from every event node\'s characterIds. The outline version is bumped when anything changed, so an editor holding the old version gets OUTLINE_CONFLICT and reloads. 

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)
let characterId: string; // (default to undefined)

const { status, data } = await apiInstance.deleteCharacter(
    novelId,
    characterId
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **novelId** | [**string**] |  | defaults to undefined|
| **characterId** | [**string**] |  | defaults to undefined|


### Return type

void (empty response body)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**204** | Deleted |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | NOT_AUTHOR |  -  |
|**404** | NOVEL_NOT_FOUND or CHARACTER_NOT_FOUND |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **deleteMyNovel**
> deleteMyNovel()


### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)

const { status, data } = await apiInstance.deleteMyNovel(
    novelId
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **novelId** | [**string**] |  | defaults to undefined|


### Return type

void (empty response body)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**204** | Deleted |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | NOT_AUTHOR |  -  |
|**404** | NOVEL_NOT_FOUND (also for another author\&#39;s novel) |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **deleteNote**
> deleteNote()


### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)
let noteId: string; // (default to undefined)

const { status, data } = await apiInstance.deleteNote(
    novelId,
    noteId
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **novelId** | [**string**] |  | defaults to undefined|
| **noteId** | [**string**] |  | defaults to undefined|


### Return type

void (empty response body)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**204** | Deleted |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | NOT_AUTHOR |  -  |
|**404** | NOVEL_NOT_FOUND or NOTE_NOT_FOUND |  -  |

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

# **getMyNovel**
> Novel getMyNovel()


### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)

const { status, data } = await apiInstance.getMyNovel(
    novelId
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **novelId** | [**string**] |  | defaults to undefined|


### Return type

**Novel**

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
|**403** | NOT_AUTHOR |  -  |
|**404** | NOVEL_NOT_FOUND (also for another author\&#39;s novel) |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getNote**
> Note getNote()


### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)
let noteId: string; // (default to undefined)

const { status, data } = await apiInstance.getNote(
    novelId,
    noteId
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **novelId** | [**string**] |  | defaults to undefined|
| **noteId** | [**string**] |  | defaults to undefined|


### Return type

**Note**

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
|**403** | NOT_AUTHOR |  -  |
|**404** | NOVEL_NOT_FOUND or NOTE_NOT_FOUND |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getOutline**
> Outline getOutline()


### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)

const { status, data } = await apiInstance.getOutline(
    novelId
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **novelId** | [**string**] |  | defaults to undefined|


### Return type

**Outline**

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
|**403** | NOT_AUTHOR |  -  |
|**404** | NOVEL_NOT_FOUND (also for another author\&#39;s novel) |  -  |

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

# **listCharacters**
> Array<Character> listCharacters()


### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)

const { status, data } = await apiInstance.listCharacters(
    novelId
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **novelId** | [**string**] |  | defaults to undefined|


### Return type

**Array<Character>**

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
|**403** | NOT_AUTHOR |  -  |
|**404** | NOVEL_NOT_FOUND (also for another author\&#39;s novel) |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **listMyNovels**
> Array<Novel> listMyNovels()


### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

const { status, data } = await apiInstance.listMyNovels();
```

### Parameters
This endpoint does not have any parameters.


### Return type

**Array<Novel>**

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
|**403** | NOT_AUTHOR |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **listNotes**
> Array<NoteSummary> listNotes()


### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)

const { status, data } = await apiInstance.listNotes(
    novelId
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **novelId** | [**string**] |  | defaults to undefined|


### Return type

**Array<NoteSummary>**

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
|**403** | NOT_AUTHOR |  -  |
|**404** | NOVEL_NOT_FOUND |  -  |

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

# **updateCharacter**
> Character updateCharacter(characterInput)


### Example

```typescript
import {
    DefaultApi,
    Configuration,
    CharacterInput
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)
let characterId: string; // (default to undefined)
let characterInput: CharacterInput; //

const { status, data } = await apiInstance.updateCharacter(
    novelId,
    characterId,
    characterInput
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **characterInput** | **CharacterInput**|  | |
| **novelId** | [**string**] |  | defaults to undefined|
| **characterId** | [**string**] |  | defaults to undefined|


### Return type

**Character**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | Saved |  -  |
|**400** | INVALID_REQUEST or INVALID_CHARACTER |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | NOT_AUTHOR |  -  |
|**404** | NOVEL_NOT_FOUND or CHARACTER_NOT_FOUND |  -  |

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

# **updateMyNovel**
> Novel updateMyNovel(novelInput)

Validation (400 INVALID_NOVEL, `field` names the first bad field, in this order): title trimmed 1-100 characters; synopsis at most 2000; genres at most 5 from Genre, no duplicates; tags at most 10, each trimmed 1-20 characters, no case-insensitive duplicates; status from NovelStatus. Lengths count characters (runes). 

### Example

```typescript
import {
    DefaultApi,
    Configuration,
    NovelInput
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)
let novelInput: NovelInput; //

const { status, data } = await apiInstance.updateMyNovel(
    novelId,
    novelInput
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **novelInput** | **NovelInput**|  | |
| **novelId** | [**string**] |  | defaults to undefined|


### Return type

**Novel**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | Saved |  -  |
|**400** | INVALID_REQUEST or INVALID_NOVEL |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | NOT_AUTHOR |  -  |
|**404** | NOVEL_NOT_FOUND (also for another author\&#39;s novel) |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **updateNote**
> Note updateNote(noteInput)

Same validation as create. Optimistic concurrency: `version` must equal the stored version, else 409 NOTE_CONFLICT and nothing changes; on success the version is incremented. 

### Example

```typescript
import {
    DefaultApi,
    Configuration,
    NoteInput
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)
let noteId: string; // (default to undefined)
let noteInput: NoteInput; //

const { status, data } = await apiInstance.updateNote(
    novelId,
    noteId,
    noteInput
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **noteInput** | **NoteInput**|  | |
| **novelId** | [**string**] |  | defaults to undefined|
| **noteId** | [**string**] |  | defaults to undefined|


### Return type

**Note**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | Saved |  -  |
|**400** | INVALID_REQUEST or INVALID_NOTE |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | NOT_AUTHOR |  -  |
|**404** | NOVEL_NOT_FOUND or NOTE_NOT_FOUND |  -  |
|**409** | NOTE_CONFLICT (saved elsewhere in the meantime; reload) |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **updateOutline**
> Outline updateOutline(outlineInput)

Optimistic concurrency: `version` must equal the stored version (0 for a never-saved outline), else 409 OUTLINE_CONFLICT and nothing changes. On success the version is incremented and the saved outline returned.  Validation (400 INVALID_OUTLINE, `field` names the problem: nodes, edges, or the offending id): at most 500 nodes and 2000 edges; node and edge ids non-empty, at most 64 characters, unique within their list; node kind from OutlineNodeKind; x and y finite numbers; title at most 100 characters, summary/description at most 2000, timeLabel at most 50; world nodes need a category from WorldCategory, other kinds must not set one; character nodes need a characterId of a character of this novel; event nodes\' characterIds must all be characters of this novel (no duplicates), other kinds must not set characterIds; edges need existing source and target nodes, source != target, kind from OutlineEdgeKind, label at most 50; character edges need a characterId of this novel, other kinds must not set one. Character references are checked in the same transaction as the write. 

### Example

```typescript
import {
    DefaultApi,
    Configuration,
    OutlineInput
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)
let outlineInput: OutlineInput; //

const { status, data } = await apiInstance.updateOutline(
    novelId,
    outlineInput
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **outlineInput** | **OutlineInput**|  | |
| **novelId** | [**string**] |  | defaults to undefined|


### Return type

**Outline**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | Saved |  -  |
|**400** | INVALID_REQUEST or INVALID_OUTLINE |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | NOT_AUTHOR |  -  |
|**404** | NOVEL_NOT_FOUND (also for another author\&#39;s novel) |  -  |
|**409** | OUTLINE_CONFLICT (someone saved a newer version; reload) |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

