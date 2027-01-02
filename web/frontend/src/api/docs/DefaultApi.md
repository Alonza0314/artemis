# DefaultApi

All URIs are relative to *http://localhost*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**acceptTerms**](#acceptterms) | **POST** /api/me/terms | Accept the current terms of service and privacy policy|
|[**cancelMaintenance**](#cancelmaintenance) | **DELETE** /api/admin/maintenance | Cancel the schedule or lift the lock (manager only)|
|[**changePassword**](#changepassword) | **PUT** /api/me/password | Change the signed-in user\&#39;s password|
|[**createAiToken**](#createaitoken) | **POST** /api/me/ai-tokens | Create an AI access token; the secret is returned only in this response|
|[**createChapter**](#createchapter) | **POST** /api/me/novels/{novelId}/chapters | Add a chapter at the end of a volume|
|[**createChapterComment**](#createchaptercomment) | **POST** /api/novels/{novelId}/chapters/{chapterId}/comments | Comment on a published chapter (any signed-in member)|
|[**createCharacter**](#createcharacter) | **POST** /api/me/novels/{novelId}/characters | Add a character|
|[**createNote**](#createnote) | **POST** /api/me/novels/{novelId}/notes | Add a note|
|[**createNovel**](#createnovel) | **POST** /api/me/novels | Create a novel with just a title (authors only)|
|[**createNovelComment**](#createnovelcomment) | **POST** /api/novels/{novelId}/comments | Comment on a novel itself (any signed-in member)|
|[**createShelfGroup**](#createshelfgroup) | **POST** /api/me/shelf/groups | Add a shelf group at the end|
|[**createSubmission**](#createsubmission) | **POST** /api/me/novels/{novelId}/submissions | Send chapters to review (送審; authors only, the AI cannot)|
|[**createVolume**](#createvolume) | **POST** /api/me/novels/{novelId}/volumes | Add a volume (卷) at the end|
|[**decideReviewSubmission**](#decidereviewsubmission) | **POST** /api/admin/review/submissions/{submissionId}/decisions | Approve or reject chapters of a submission (reviewer or manager)|
|[**deleteAiToken**](#deleteaitoken) | **DELETE** /api/me/ai-tokens/{tokenId} | Revoke an AI access token (it stops working at once)|
|[**deleteChapter**](#deletechapter) | **DELETE** /api/me/novels/{novelId}/chapters/{chapterId} | Delete a chapter|
|[**deleteCharacter**](#deletecharacter) | **DELETE** /api/me/novels/{novelId}/characters/{characterId} | Delete a character|
|[**deleteComment**](#deletecomment) | **DELETE** /api/comments/{commentId} | Delete a comment|
|[**deleteCover**](#deletecover) | **DELETE** /api/me/novels/{novelId}/cover | Remove the cover|
|[**deleteMyNovel**](#deletemynovel) | **DELETE** /api/me/novels/{novelId} | Delete a novel with its characters and outline|
|[**deleteNote**](#deletenote) | **DELETE** /api/me/novels/{novelId}/notes/{noteId} | Delete a note|
|[**deleteShelfGroup**](#deleteshelfgroup) | **DELETE** /api/me/shelf/groups/{groupId} | Delete a shelf group; its novels become ungrouped|
|[**deleteVolume**](#deletevolume) | **DELETE** /api/me/novels/{novelId}/volumes/{volumeId} | Delete an empty volume|
|[**disableAuthor**](#disableauthor) | **DELETE** /api/me/author | Turn off the author area for the signed-in user|
|[**downloadBackup**](#downloadbackup) | **GET** /api/admin/backup | Download a backup of all data as a zip (manager only)|
|[**enableAuthor**](#enableauthor) | **POST** /api/me/author | Turn on the author area for the signed-in user|
|[**getAnalyticsLive**](#getanalyticslive) | **GET** /api/admin/analytics/live | Members online now and the last 24 hours by minute (manager only)|
|[**getAuthor**](#getauthor) | **GET** /api/authors/{userId} | An author\&#39;s public profile (any signed-in user)|
|[**getAuthorRanking**](#getauthorranking) | **GET** /api/rankings/authors | The author ranking (排行區 作者排行; any signed-in member)|
|[**getChapter**](#getchapter) | **GET** /api/me/novels/{novelId}/chapters/{chapterId} | One chapter with its content|
|[**getCover**](#getcover) | **GET** /api/me/novels/{novelId}/cover | The novel\&#39;s cover image|
|[**getLegalInfo**](#getlegalinfo) | **GET** /api/legal | Current terms version and who runs the site|
|[**getMaintenance**](#getmaintenance) | **GET** /api/maintenance | The maintenance lock status (public)|
|[**getManuscript**](#getmanuscript) | **GET** /api/me/novels/{novelId}/manuscript | The table of contents of the manuscript (正文) - volumes in order, each with its chapters in order (without content)|
|[**getMe**](#getme) | **GET** /api/me | The signed-in user|
|[**getMyAuthorProfile**](#getmyauthorprofile) | **GET** /api/me/author/profile | The signed-in author\&#39;s profile (authors only)|
|[**getMyLevels**](#getmylevels) | **GET** /api/me/levels | Reader and author levels of the signed-in member (月光 points and moons)|
|[**getMyNovel**](#getmynovel) | **GET** /api/me/novels/{novelId} | One of the signed-in author\&#39;s novels|
|[**getMyShelf**](#getmyshelf) | **GET** /api/me/shelf | The signed-in member\&#39;s bookshelf (我的書架)|
|[**getMyStats**](#getmystats) | **GET** /api/me/stats | Reading and writing statistics of the signed-in member (home page)|
|[**getNote**](#getnote) | **GET** /api/me/novels/{novelId}/notes/{noteId} | One note with its content|
|[**getNovelRanking**](#getnovelranking) | **GET** /api/rankings/novels | 書月榜, the novel ranking (排行區; any signed-in member)|
|[**getOutline**](#getoutline) | **GET** /api/me/novels/{novelId}/outline | The novel\&#39;s outline graph (empty, version 0, until first saved)|
|[**getPlatformAnalytics**](#getplatformanalytics) | **GET** /api/admin/analytics | Platform analytics over the last days (manager only)|
|[**getPublicChapter**](#getpublicchapter) | **GET** /api/novels/{novelId}/chapters/{chapterId} | The published copy of a chapter (any signed-in member)|
|[**getPublicCover**](#getpubliccover) | **GET** /api/novels/{novelId}/cover | The cover of a listed novel (any signed-in member)|
|[**getPublicNovel**](#getpublicnovel) | **GET** /api/novels/{novelId} | A listed novel with its published table of contents (any signed-in member)|
|[**getReaderRanking**](#getreaderranking) | **GET** /api/rankings/readers | The reader ranking (排行區 讀者排行; any signed-in member)|
|[**getReviewCover**](#getreviewcover) | **GET** /api/admin/review/submissions/{submissionId}/cover | The cover of the submitted novel (reviewer or manager)|
|[**getReviewQueue**](#getreviewqueue) | **GET** /api/admin/review/queue | Submissions waiting for review, oldest first (reviewer or manager)|
|[**getReviewSubmission**](#getreviewsubmission) | **GET** /api/admin/review/submissions/{submissionId} | A submission for review (reviewer or manager)|
|[**getRevision**](#getrevision) | **GET** /api/me/novels/{novelId}/revisions/{revisionId} | One revision with the item\&#39;s state before and after it|
|[**getVersion**](#getversion) | **GET** /api/version | The running build\&#39;s version (manager only)|
|[**listAiTokens**](#listaitokens) | **GET** /api/me/ai-tokens | My AI access tokens (for the MCP endpoint), oldest first; secrets are never returned|
|[**listChapterComments**](#listchaptercomments) | **GET** /api/novels/{novelId}/chapters/{chapterId}/comments | The comments on a published chapter (any signed-in member)|
|[**listCharacters**](#listcharacters) | **GET** /api/me/novels/{novelId}/characters | The novel\&#39;s character database, ordered by creation|
|[**listMyNovels**](#listmynovels) | **GET** /api/me/novels | The signed-in author\&#39;s novels, most recently updated first (authors only)|
|[**listNotes**](#listnotes) | **GET** /api/me/novels/{novelId}/notes | The novel\&#39;s notes (隨筆) without their content, pinned first, then most recently updated|
|[**listNovelComments**](#listnovelcomments) | **GET** /api/novels/{novelId}/comments | The comments on a novel itself (any signed-in member)|
|[**listPublicNovels**](#listpublicnovels) | **GET** /api/novels | Listed novels for readers (探索; any signed-in member)|
|[**listRevisions**](#listrevisions) | **GET** /api/me/novels/{novelId}/revisions | The novel\&#39;s change history, newest first, without snapshots|
|[**listSubmissions**](#listsubmissions) | **GET** /api/me/novels/{novelId}/submissions | The novel\&#39;s review submissions, newest first (authors only)|
|[**listUsers**](#listusers) | **GET** /api/admin/users | All users (manager only)|
|[**lockMaintenance**](#lockmaintenance) | **POST** /api/admin/maintenance/lock | Lock the platform now (manager only)|
|[**login**](#login) | **POST** /api/login | Login|
|[**logout**](#logout) | **POST** /api/logout | Sign out this browser (deletes the session cookies)|
|[**logoutAll**](#logoutall) | **POST** /api/me/logout-all | Sign out of every device|
|[**publishChapters**](#publishchapters) | **POST** /api/me/novels/{novelId}/chapters/publish | Publish approved chapters (authors only; the AI cannot)|
|[**putCover**](#putcover) | **PUT** /api/me/novels/{novelId}/cover | Upload or replace the cover|
|[**putShelfNovel**](#putshelfnovel) | **PUT** /api/me/shelf/novels/{novelId} | Put a novel on the shelf, or move it to another group|
|[**rateNovel**](#ratenovel) | **PUT** /api/novels/{novelId}/rating | Rate a novel (1 to 5 stars)|
|[**recordAnalyticsBeacon**](#recordanalyticsbeacon) | **POST** /api/analytics/beacon | Report a page view or that the page is still open (any signed-in member)|
|[**recordChapterRead**](#recordchapterread) | **POST** /api/novels/{novelId}/chapters/{chapterId}/read | Record that the signed-in member read a published chapter (any signed-in member)|
|[**refreshSession**](#refreshsession) | **POST** /api/auth/refresh | Renew the session with the refresh cookie|
|[**register**](#register) | **POST** /api/register | Register a new account (a reader) and sign in|
|[**removeShelfNovel**](#removeshelfnovel) | **DELETE** /api/me/shelf/novels/{novelId} | Take a novel off the shelf|
|[**renameShelfGroup**](#renameshelfgroup) | **PUT** /api/me/shelf/groups/{groupId} | Rename a shelf group|
|[**reorderManuscript**](#reordermanuscript) | **PUT** /api/me/novels/{novelId}/manuscript/order | Reorder volumes and move chapters between them|
|[**reorderShelfGroups**](#reordershelfgroups) | **PUT** /api/me/shelf/groups/order | Reorder the shelf groups|
|[**restoreBackup**](#restorebackup) | **POST** /api/admin/backup/restore | Replace all data with the contents of a backup zip (manager only)|
|[**restoreRevision**](#restorerevision) | **POST** /api/me/novels/{novelId}/revisions/{revisionId}/restore | Put the item back to its state before this revision|
|[**reviewAiChanges**](#reviewaichanges) | **POST** /api/me/novels/{novelId}/ai-review | Mark AI changes as seen|
|[**saveReadingPosition**](#savereadingposition) | **PUT** /api/novels/{novelId}/position | Save where the signed-in member left off in a novel (any signed-in member)|
|[**scheduleMaintenance**](#schedulemaintenance) | **PUT** /api/admin/maintenance | Schedule the maintenance lock, or replace the schedule (manager only)|
|[**setUserRole**](#setuserrole) | **PUT** /api/admin/users/{userId}/role | Set a user\&#39;s admin role (manager only)|
|[**setUserStatus**](#setuserstatus) | **PUT** /api/admin/users/{userId}/status | Disable or re-enable a user (manager only)|
|[**undoAiSession**](#undoaisession) | **POST** /api/me/novels/{novelId}/revisions/undo-session | Undo everything the AI did in one session|
|[**unrateNovel**](#unratenovel) | **DELETE** /api/novels/{novelId}/rating | Remove one\&#39;s rating of a novel|
|[**updateChapter**](#updatechapter) | **PUT** /api/me/novels/{novelId}/chapters/{chapterId} | Save a chapter (title, content)|
|[**updateCharacter**](#updatecharacter) | **PUT** /api/me/novels/{novelId}/characters/{characterId} | Update a character (same validation as create)|
|[**updateComment**](#updatecomment) | **PATCH** /api/comments/{commentId} | Edit one\&#39;s own comment|
|[**updateMe**](#updateme) | **PATCH** /api/me | Update the signed-in user\&#39;s profile|
|[**updateMyAuthorProfile**](#updatemyauthorprofile) | **PUT** /api/me/author/profile | Create or replace the signed-in author\&#39;s profile (authors only)|
|[**updateMyNovel**](#updatemynovel) | **PUT** /api/me/novels/{novelId} | Update a novel\&#39;s info|
|[**updateNote**](#updatenote) | **PUT** /api/me/novels/{novelId}/notes/{noteId} | Replace a note\&#39;s title, content and pin|
|[**updateOutline**](#updateoutline) | **PUT** /api/me/novels/{novelId}/outline | Replace the whole outline graph|
|[**updateVolume**](#updatevolume) | **PUT** /api/me/novels/{novelId}/volumes/{volumeId} | Rename a volume|
|[**withdrawSubmission**](#withdrawsubmission) | **DELETE** /api/me/novels/{novelId}/submissions/{submissionId} | Withdraw a submission (撤回送審; authors only)|

# **acceptTerms**
> User acceptTerms(acceptTermsRequest)

Records the version and the time. `version` must be the current one (409 TERMS_OUTDATED otherwise: the page showed older terms and reloads them). 

### Example

```typescript
import {
    DefaultApi,
    Configuration,
    AcceptTermsRequest
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let acceptTermsRequest: AcceptTermsRequest; //

const { status, data } = await apiInstance.acceptTerms(
    acceptTermsRequest
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **acceptTermsRequest** | **AcceptTermsRequest**|  | |


### Return type

**User**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | Accepted; the updated user |  -  |
|**400** | Error, see &#x60;code&#x60; |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**409** | TERMS_OUTDATED |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **cancelMaintenance**
> MaintenanceStatus cancelMaintenance()

Idempotent; answers the status (`none`).

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

const { status, data } = await apiInstance.cancelMaintenance();
```

### Parameters
This endpoint does not have any parameters.


### Return type

**MaintenanceStatus**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | The new status |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | Error, see &#x60;code&#x60; |  -  |
|**500** | Error, see &#x60;code&#x60; |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **changePassword**
> AuthResponse changePassword(changePasswordRequest)

Signs out every other device: the token version is bumped, so every token issued before answers 401. The response carries a fresh token for this device. 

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

**AuthResponse**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | Changed; a fresh token for this device |  -  |
|**400** | INVALID_REQUEST, WRONG_PASSWORD, WEAK_PASSWORD or PASSWORD_TOO_LONG (field newPassword) |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**429** | TOO_MANY_REQUESTS, over a rate limit; try again after &#x60;Retry-After&#x60; seconds |  * Retry-After - Seconds until the next attempt may succeed <br>  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **createAiToken**
> CreatedAiToken createAiToken(createAiTokenRequest)

Validation (400 INVALID_AI_TOKEN, `field` names the first bad field): name trimmed, 1-50 characters; expiresInDays 0 (never) to 365; allNovels false needs 1-50 novelIds, each one of my novels (field `novelIds`). At most 20 tokens per user (400 AI_TOKEN_LIMIT). 

### Example

```typescript
import {
    DefaultApi,
    Configuration,
    CreateAiTokenRequest
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let createAiTokenRequest: CreateAiTokenRequest; //

const { status, data } = await apiInstance.createAiToken(
    createAiTokenRequest
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **createAiTokenRequest** | **CreateAiTokenRequest**|  | |


### Return type

**CreatedAiToken**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**201** | Created |  -  |
|**400** | INVALID_REQUEST, INVALID_AI_TOKEN or AI_TOKEN_LIMIT |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | NOT_AUTHOR |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **createChapter**
> Chapter createChapter(createChapterRequest)

Validation (400 INVALID_CHAPTER, `field`): volumeId must be a volume of this novel (field `volumeId`); title trimmed, at most 100 characters, may be empty; content (plain text, stored as sent) at most 100000 characters. At most 2000 chapters per novel (field `novel`). Starts as a draft with version 1. 

### Example

```typescript
import {
    DefaultApi,
    Configuration,
    CreateChapterRequest
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)
let createChapterRequest: CreateChapterRequest; //

const { status, data } = await apiInstance.createChapter(
    novelId,
    createChapterRequest
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **createChapterRequest** | **CreateChapterRequest**|  | |
| **novelId** | [**string**] |  | defaults to undefined|


### Return type

**Chapter**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**201** | Created |  -  |
|**400** | INVALID_REQUEST or INVALID_CHAPTER |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | NOT_AUTHOR |  -  |
|**404** | NOVEL_NOT_FOUND |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **createChapterComment**
> Comment createChapterComment(commentRequest)

A top-level comment, or with `parentId` a reply to a top-level comment of the same thread (one level only). Content is trimmed, 1 to 1000 characters. At most `backend.rateLimit.commentsPerUser` new comments per member per `commentWindow` (default 10 a minute); refused comments do not count. 

### Example

```typescript
import {
    DefaultApi,
    Configuration,
    CommentRequest
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)
let chapterId: string; // (default to undefined)
let commentRequest: CommentRequest; //

const { status, data } = await apiInstance.createChapterComment(
    novelId,
    chapterId,
    commentRequest
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **commentRequest** | **CommentRequest**|  | |
| **novelId** | [**string**] |  | defaults to undefined|
| **chapterId** | [**string**] |  | defaults to undefined|


### Return type

**Comment**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**201** | Created |  -  |
|**400** | INVALID_COMMENT (&#x60;field&#x60; content or parentId) or INVALID_REQUEST |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**404** | NOVEL_NOT_FOUND, CHAPTER_NOT_FOUND, or COMMENT_NOT_FOUND (the parent) |  -  |
|**429** | TOO_MANY_REQUESTS, over a rate limit; try again after &#x60;Retry-After&#x60; seconds |  * Retry-After - Seconds until the next attempt may succeed <br>  |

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

[cookieAuth](../README.md#cookieAuth)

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

[cookieAuth](../README.md#cookieAuth)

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

[cookieAuth](../README.md#cookieAuth)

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

# **createNovelComment**
> Comment createNovelComment(commentRequest)

A top-level comment, or with `parentId` a reply to a top-level comment of the same thread (one level only). Content is trimmed, 1 to 1000 characters. At most `backend.rateLimit.commentsPerUser` new comments per member per `commentWindow` (default 10 a minute); refused comments do not count. 

### Example

```typescript
import {
    DefaultApi,
    Configuration,
    CommentRequest
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)
let commentRequest: CommentRequest; //

const { status, data } = await apiInstance.createNovelComment(
    novelId,
    commentRequest
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **commentRequest** | **CommentRequest**|  | |
| **novelId** | [**string**] |  | defaults to undefined|


### Return type

**Comment**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**201** | Created |  -  |
|**400** | INVALID_COMMENT (&#x60;field&#x60; content or parentId) or INVALID_REQUEST |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**404** | NOVEL_NOT_FOUND, or COMMENT_NOT_FOUND (the parent) |  -  |
|**429** | TOO_MANY_REQUESTS, over a rate limit; try again after &#x60;Retry-After&#x60; seconds |  * Retry-After - Seconds until the next attempt may succeed <br>  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **createShelfGroup**
> ShelfGroup createShelfGroup(shelfGroupRequest)


### Example

```typescript
import {
    DefaultApi,
    Configuration,
    ShelfGroupRequest
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let shelfGroupRequest: ShelfGroupRequest; //

const { status, data } = await apiInstance.createShelfGroup(
    shelfGroupRequest
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **shelfGroupRequest** | **ShelfGroupRequest**|  | |


### Return type

**ShelfGroup**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**201** | Created |  -  |
|**400** | INVALID_SHELF (field name) or INVALID_REQUEST |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**409** | SHELF_GROUP_EXISTS (name taken, case-insensitive) or SHELF_LIMIT (at most 50 groups) |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **createSubmission**
> Submission createSubmission(submissionRequest)

1 to 50 chapter ids, no duplicates (400 INVALID_SUBMISSION). Every chapter must be a chapter of the novel with status draft or rejected and non-blank content (409 CHAPTER_NOT_SUBMITTABLE, `field` = the chapter id). Before the novel is listed (`listedAt` absent) the novel needs at least 10 chapters and the submission must be exactly the chapters among the first 10 (manuscript order) that are not approved or published yet (409 FIRST_CHAPTERS_TOGETHER). After listing, any set of submittable chapters. The chapters become `pending` (locked until decided or withdrawn). Items are in manuscript order. Not recorded in the change history. 

### Example

```typescript
import {
    DefaultApi,
    Configuration,
    SubmissionRequest
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)
let submissionRequest: SubmissionRequest; //

const { status, data } = await apiInstance.createSubmission(
    novelId,
    submissionRequest
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **submissionRequest** | **SubmissionRequest**|  | |
| **novelId** | [**string**] |  | defaults to undefined|


### Return type

**Submission**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**201** | Submitted |  -  |
|**400** | INVALID_REQUEST or INVALID_SUBMISSION |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | NOT_AUTHOR |  -  |
|**404** | NOVEL_NOT_FOUND |  -  |
|**409** | CHAPTER_NOT_SUBMITTABLE or FIRST_CHAPTERS_TOGETHER |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **createVolume**
> Volume createVolume(volumeInput)

Validation (400 INVALID_VOLUME, `field`): title trimmed, at most 100 characters, may be empty (shown as untitled). At most 100 volumes per novel (field `novel`). 

### Example

```typescript
import {
    DefaultApi,
    Configuration,
    VolumeInput
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)
let volumeInput: VolumeInput; //

const { status, data } = await apiInstance.createVolume(
    novelId,
    volumeInput
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **volumeInput** | **VolumeInput**|  | |
| **novelId** | [**string**] |  | defaults to undefined|


### Return type

**Volume**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**201** | Created |  -  |
|**400** | INVALID_REQUEST or INVALID_VOLUME |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | NOT_AUTHOR |  -  |
|**404** | NOVEL_NOT_FOUND |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **decideReviewSubmission**
> ReviewSubmission decideReviewSubmission(reviewDecisionsRequest)

Decides one or more pending items at once, all or nothing. A rejection needs feedback (1 to 2000 characters after trimming), an approval may have some (at most 2000): 400 INVALID_REVIEW with `field` feedback. A chapter that is not in the submission (or listed twice) is INVALID_REVIEW `chapterId`, an unknown decision INVALID_REVIEW `decision`, no decisions INVALID_REVIEW `decisions`. An item that is not pending: 409 REVIEW_ITEM_DECIDED. A reviewer cannot decide on their own novel: 403 REVIEW_OWN_NOVEL (managers can). Each chapter becomes approved or rejected with the decision as its `review`; the submission closes when no item is pending. Not recorded in the change history. 

### Example

```typescript
import {
    DefaultApi,
    Configuration,
    ReviewDecisionsRequest
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let submissionId: string; // (default to undefined)
let reviewDecisionsRequest: ReviewDecisionsRequest; //

const { status, data } = await apiInstance.decideReviewSubmission(
    submissionId,
    reviewDecisionsRequest
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **reviewDecisionsRequest** | **ReviewDecisionsRequest**|  | |
| **submissionId** | [**string**] |  | defaults to undefined|


### Return type

**ReviewSubmission**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | Saved; the updated submission |  -  |
|**400** | INVALID_REQUEST or INVALID_REVIEW |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | FORBIDDEN (no admin role) or REVIEW_OWN_NOVEL |  -  |
|**404** | SUBMISSION_NOT_FOUND |  -  |
|**409** | REVIEW_ITEM_DECIDED |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **deleteAiToken**
> deleteAiToken()


### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let tokenId: string; // (default to undefined)

const { status, data } = await apiInstance.deleteAiToken(
    tokenId
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **tokenId** | [**string**] |  | defaults to undefined|


### Return type

void (empty response body)

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**204** | Revoked |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | NOT_AUTHOR |  -  |
|**404** | AI_TOKEN_NOT_FOUND |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **deleteChapter**
> deleteChapter()

A published chapter disappears for readers too. A pending chapter cannot be deleted (409 CHAPTER_IN_REVIEW).

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)
let chapterId: string; // (default to undefined)

const { status, data } = await apiInstance.deleteChapter(
    novelId,
    chapterId
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **novelId** | [**string**] |  | defaults to undefined|
| **chapterId** | [**string**] |  | defaults to undefined|


### Return type

void (empty response body)

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**204** | Deleted |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | NOT_AUTHOR |  -  |
|**404** | NOVEL_NOT_FOUND or CHAPTER_NOT_FOUND |  -  |
|**409** | CHAPTER_IN_REVIEW |  -  |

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

[cookieAuth](../README.md#cookieAuth)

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

# **deleteComment**
> deleteComment()

Its writer, the novel\'s author, reviewers and managers may (403 FORBIDDEN otherwise). A top-level comment takes its replies along.

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let commentId: string; // (default to undefined)

const { status, data } = await apiInstance.deleteComment(
    commentId
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **commentId** | [**string**] |  | defaults to undefined|


### Return type

void (empty response body)

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**204** | Deleted |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | FORBIDDEN |  -  |
|**404** | COMMENT_NOT_FOUND |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **deleteCover**
> deleteCover()


### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)

const { status, data } = await apiInstance.deleteCover(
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

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**204** | Removed |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | NOT_AUTHOR |  -  |
|**404** | NOVEL_NOT_FOUND or COVER_NOT_FOUND |  -  |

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

[cookieAuth](../README.md#cookieAuth)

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

[cookieAuth](../README.md#cookieAuth)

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

# **deleteShelfGroup**
> deleteShelfGroup()


### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let groupId: string; // (default to undefined)

const { status, data } = await apiInstance.deleteShelfGroup(
    groupId
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **groupId** | [**string**] |  | defaults to undefined|


### Return type

void (empty response body)

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**204** | Deleted |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**404** | SHELF_GROUP_NOT_FOUND |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **deleteVolume**
> deleteVolume()

A volume that still has chapters is refused (409 VOLUME_NOT_EMPTY); move or delete its chapters first.

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)
let volumeId: string; // (default to undefined)

const { status, data } = await apiInstance.deleteVolume(
    novelId,
    volumeId
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **novelId** | [**string**] |  | defaults to undefined|
| **volumeId** | [**string**] |  | defaults to undefined|


### Return type

void (empty response body)

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**204** | Deleted |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | NOT_AUTHOR |  -  |
|**404** | NOVEL_NOT_FOUND or VOLUME_NOT_FOUND |  -  |
|**409** | VOLUME_NOT_EMPTY |  -  |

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

[cookieAuth](../README.md#cookieAuth)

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

A logical, database-independent export: `manifest.json` plus one JSON file per data type under `data/`. It contains password hashes, so keep it safe. The filename is in Content-Disposition (artemis-backup-YYYYMMDD-HHMMSS.zip). The server builds the zip in a temporary file before it answers, so Content-Length is always set. 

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

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/zip, application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | The backup zip |  * Content-Disposition -  <br>  * Content-Length -  <br>  |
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

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK, isAuthor is now true (idempotent) |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getAnalyticsLive**
> AnalyticsLive getAnalyticsLive()


### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

const { status, data } = await apiInstance.getAnalyticsLive();
```

### Parameters
This endpoint does not have any parameters.


### Return type

**AnalyticsLive**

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
|**403** | Error, see &#x60;code&#x60; |  -  |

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

[cookieAuth](../README.md#cookieAuth)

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

# **getAuthorRanking**
> RankingPage getAuthorRanking()

Authors by author-level points, at most the top 100: enabled accounts with the author area on, an author profile and more than 0 author points. Ordered by points (descending), then who reached them first, then pen name; equal points share a rank (1, 2, 2, 4). Each row is the rank, the pen name, the level and the author id (for the public author page), never a username. `me` is where the signed-in member stands. See docs/rankings.md. 

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let page: number; //1-based page, default 1 (optional) (default to undefined)
let pageSize: number; //Default 50, at most 50 (optional) (default to undefined)

const { status, data } = await apiInstance.getAuthorRanking(
    page,
    pageSize
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **page** | [**number**] | 1-based page, default 1 | (optional) defaults to undefined|
| **pageSize** | [**number**] | Default 50, at most 50 | (optional) defaults to undefined|


### Return type

**RankingPage**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**400** | INVALID_REQUEST (page or pageSize out of range) |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getChapter**
> Chapter getChapter()


### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)
let chapterId: string; // (default to undefined)

const { status, data } = await apiInstance.getChapter(
    novelId,
    chapterId
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **novelId** | [**string**] |  | defaults to undefined|
| **chapterId** | [**string**] |  | defaults to undefined|


### Return type

**Chapter**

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
|**403** | NOT_AUTHOR |  -  |
|**404** | NOVEL_NOT_FOUND or CHAPTER_NOT_FOUND |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getCover**
> File getCover()

The image as uploaded (image/jpeg, image/png or image/webp). Cache-busting is up to the client (`Novel.coverUpdatedAt`).

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)

const { status, data } = await apiInstance.getCover(
    novelId
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **novelId** | [**string**] |  | defaults to undefined|


### Return type

**File**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: image/*, application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | The image |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | NOT_AUTHOR |  -  |
|**404** | NOVEL_NOT_FOUND or COVER_NOT_FOUND |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getLegalInfo**
> LegalInfo getLegalInfo()

For the legal pages (terms of service, privacy policy, copyright notice), which visitors can read too. `version` is the effective date of the current terms of service and privacy policy; the app asks a member whose `termsVersion` differs to accept them again. Answers during the maintenance lock. See docs/legal.md. 

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

const { status, data } = await apiInstance.getLegalInfo();
```

### Parameters
This endpoint does not have any parameters.


### Return type

**LegalInfo**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getMaintenance**
> MaintenanceStatus getMaintenance()

Public, works while the platform is locked. `state` is computed from the stored lock and the server clock on every call: `none`, `scheduled` (a lock time in the future; everything still works), `locking` (the lock time has passed, requests that started before it are still running) or `locked` (nothing is running any more: safe to deploy). With a manager\'s token the answer also carries `inFlight` and `scheduledBy`; for everyone else `inFlight` is 0. An invalid token is ignored here (never 401). 

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

const { status, data } = await apiInstance.getMaintenance();
```

### Parameters
This endpoint does not have any parameters.


### Return type

**MaintenanceStatus**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | The status |  -  |
|**500** | Error, see &#x60;code&#x60; |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getManuscript**
> Manuscript getManuscript()


### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)

const { status, data } = await apiInstance.getManuscript(
    novelId
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **novelId** | [**string**] |  | defaults to undefined|


### Return type

**Manuscript**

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
|**403** | NOT_AUTHOR |  -  |
|**404** | NOVEL_NOT_FOUND |  -  |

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

[cookieAuth](../README.md#cookieAuth)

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

[cookieAuth](../README.md#cookieAuth)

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

# **getMyLevels**
> UserLevels getMyLevels()

Every member has a reader level; `author` is present when the member has the author area on or already has author points (points are never taken away, also when the author area is turned off). 100 月光 points make 1 新月; 10 of a tier make 1 of the next (新月 → 下弦月 → 上弦月 → 滿月 → 月冠), and 月冠 grows without limit. Every source of points is counted once (see docs/levels.md). Only the member sees this history; others see the author level on author pages and novels and both levels (summary only) on the rankings. 

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

const { status, data } = await apiInstance.getMyLevels();
```

### Parameters
This endpoint does not have any parameters.


### Return type

**UserLevels**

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

[cookieAuth](../README.md#cookieAuth)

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

# **getMyShelf**
> Shelf getMyShelf()

Groups in their order, and every shelved novel with its public info and the member\'s reading progress, most recently active first (max of lastReadAt, lastPublishedAt, addedAt; then novel id). A novel whose author\'s account is disabled stays on the shelf with `available` false and only its title. The shelf is private: only the member sees it. 

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

const { status, data } = await apiInstance.getMyShelf();
```

### Parameters
This endpoint does not have any parameters.


### Return type

**Shelf**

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

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getMyStats**
> UserStats getMyStats()

Everyone gets `reader`; `author` is present only when the member has the author area turned on. Daily series cover the last `days` days up to today (server local time), oldest first, zero-filled. Words written count what the author and their AI assistant saved (never restores or undo); daily history is kept for about 400 days per member, so reading / writing days and streaks look back that far. 

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let days: number; //Length of the daily series, 7 to 90, default 30 (optional) (default to undefined)

const { status, data } = await apiInstance.getMyStats(
    days
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **days** | [**number**] | Length of the daily series, 7 to 90, default 30 | (optional) defaults to undefined|


### Return type

**UserStats**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**400** | INVALID_REQUEST (days out of range) |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |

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

[cookieAuth](../README.md#cookieAuth)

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

# **getNovelRanking**
> NovelRankingPage getNovelRanking()

One board of the novel ranking, chosen by `board` (default `readers`). `readers` (最多人讀): the novels listed in explore (author account enabled) with at least one reader, by distinct readers (members who read at least one chapter; an author\'s reads of their own novels are never recorded), at most the top 100. Equal counts share a rank (1, 2, 2, 4), ordered by who was listed first, then title. Each row is the rank, the novel (id, title, cover state), the author\'s public name (pen name, else display name; never a username) and the reader count. `rating` (評分最高): the same novels with at least 3 ratings, by average star rating (compared exactly), then more ratings; a rank is shared when both the average and the count are equal. Every row carries the reader count, the average and the rating count. See docs/rankings.md. 

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let board: NovelRankingBoard; //The board, default readers (optional) (default to undefined)
let page: number; //1-based page, default 1 (optional) (default to undefined)
let pageSize: number; //Default 50, at most 50 (optional) (default to undefined)

const { status, data } = await apiInstance.getNovelRanking(
    board,
    page,
    pageSize
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **board** | **NovelRankingBoard** | The board, default readers | (optional) defaults to undefined|
| **page** | [**number**] | 1-based page, default 1 | (optional) defaults to undefined|
| **pageSize** | [**number**] | Default 50, at most 50 | (optional) defaults to undefined|


### Return type

**NovelRankingPage**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**400** | INVALID_REQUEST (unknown board, page or pageSize out of range) |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |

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

[cookieAuth](../README.md#cookieAuth)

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

# **getPlatformAnalytics**
> PlatformAnalytics getPlatformAnalytics()

Traffic and activity of the members (staff excluded) over the last `days` days up to today (server local time): totals, a zero-filled daily series, the hours of the last min(days, 90) days, retention and breakdowns. Everything counted so far today is included. 

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let days: number; //Length of the range, 7 to 365, default 30 (optional) (default to undefined)

const { status, data } = await apiInstance.getPlatformAnalytics(
    days
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **days** | [**number**] | Length of the range, 7 to 365, default 30 | (optional) defaults to undefined|


### Return type

**PlatformAnalytics**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**400** | INVALID_REQUEST (days out of range) |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | Error, see &#x60;code&#x60; |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getPublicChapter**
> PublicChapter getPublicChapter()

What readers see, even when the author has edited the chapter since. Previous / next are the neighbouring published chapters in reading order across volumes. Not published or unknown is 404 CHAPTER_NOT_FOUND.

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)
let chapterId: string; // (default to undefined)

const { status, data } = await apiInstance.getPublicChapter(
    novelId,
    chapterId
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **novelId** | [**string**] |  | defaults to undefined|
| **chapterId** | [**string**] |  | defaults to undefined|


### Return type

**PublicChapter**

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
|**404** | NOVEL_NOT_FOUND or CHAPTER_NOT_FOUND |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getPublicCover**
> File getPublicCover()

Same image, ETag and 304 handling as getCover.

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)

const { status, data } = await apiInstance.getPublicCover(
    novelId
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **novelId** | [**string**] |  | defaults to undefined|


### Return type

**File**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: image/*, application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | The image |  -  |
|**304** | Not modified (If-None-Match matched the ETag) |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**404** | NOVEL_NOT_FOUND or COVER_NOT_FOUND |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getPublicNovel**
> PublicNovelDetail getPublicNovel()

Only published chapters, in reading order; volumes without published chapters are left out. Unknown or not listed (or the author disabled) is 404 NOVEL_NOT_FOUND.

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)

const { status, data } = await apiInstance.getPublicNovel(
    novelId
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **novelId** | [**string**] |  | defaults to undefined|


### Return type

**PublicNovelDetail**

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

# **getReaderRanking**
> RankingPage getReaderRanking()

Readers by reader-level points, at most the top 100: enabled accounts with more than 0 reader points, ordered like the author ranking. Each row is the rank, the display name and the level summary only: no username, no user id. A display name that is the same as the username is not public: `name` is empty and the UI shows a placeholder. Showing reader levels here is the one place other members see them. 

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let page: number; //1-based page, default 1 (optional) (default to undefined)
let pageSize: number; //Default 50, at most 50 (optional) (default to undefined)

const { status, data } = await apiInstance.getReaderRanking(
    page,
    pageSize
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **page** | [**number**] | 1-based page, default 1 | (optional) defaults to undefined|
| **pageSize** | [**number**] | Default 50, at most 50 | (optional) defaults to undefined|


### Return type

**RankingPage**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**400** | INVALID_REQUEST (page or pageSize out of range) |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getReviewCover**
> File getReviewCover()

Same image, ETag and 304 handling as getCover.

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let submissionId: string; // (default to undefined)

const { status, data } = await apiInstance.getReviewCover(
    submissionId
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **submissionId** | [**string**] |  | defaults to undefined|


### Return type

**File**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: image/*, application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | The image |  -  |
|**304** | Not modified (If-None-Match matched the ETag) |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | FORBIDDEN (no admin role) |  -  |
|**404** | SUBMISSION_NOT_FOUND or COVER_NOT_FOUND |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getReviewQueue**
> ReviewQueue getReviewQueue()

One item per pending submission (`kind` chapters). The reviewer\'s own novels are listed too, with `ownNovel` true (a reviewer cannot decide on them; a manager can).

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

[cookieAuth](../README.md#cookieAuth)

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

# **getReviewSubmission**
> ReviewSubmission getReviewSubmission()

Pending or closed. The novel\'s info and, per item, the chapter\'s current title and content (pending chapters are locked, so that is what was submitted) with its volume. 

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let submissionId: string; // (default to undefined)

const { status, data } = await apiInstance.getReviewSubmission(
    submissionId
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **submissionId** | [**string**] |  | defaults to undefined|


### Return type

**ReviewSubmission**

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
|**403** | FORBIDDEN (no admin role) |  -  |
|**404** | SUBMISSION_NOT_FOUND |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getRevision**
> Revision getRevision()


### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)
let revisionId: string; // (default to undefined)

const { status, data } = await apiInstance.getRevision(
    novelId,
    revisionId
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **novelId** | [**string**] |  | defaults to undefined|
| **revisionId** | [**string**] |  | defaults to undefined|


### Return type

**Revision**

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
|**403** | NOT_AUTHOR |  -  |
|**404** | NOVEL_NOT_FOUND or REVISION_NOT_FOUND |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getVersion**
> VersionInfo getVersion()

Injected at build time; `dev` when unknown. Works while the platform is locked.

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

const { status, data } = await apiInstance.getVersion();
```

### Parameters
This endpoint does not have any parameters.


### Return type

**VersionInfo**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | The version |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | Error, see &#x60;code&#x60; |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **listAiTokens**
> Array<AiToken> listAiTokens()


### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

const { status, data } = await apiInstance.listAiTokens();
```

### Parameters
This endpoint does not have any parameters.


### Return type

**Array<AiToken>**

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
|**403** | NOT_AUTHOR |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **listChapterComments**
> CommentPage listChapterComments()

One page of the thread\'s top-level comments, newest first, each with its replies oldest first (see docs/comments.md). Only listed novels and published chapters (otherwise 404, like getPublicChapter). Comments of disabled members are left out, with their replies. Names are public names, never usernames. 

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)
let chapterId: string; // (default to undefined)
let page: number; //1-based page, default 1 (optional) (default to undefined)
let pageSize: number; //Top-level comments per page, default 20, at most 50 (optional) (default to undefined)

const { status, data } = await apiInstance.listChapterComments(
    novelId,
    chapterId,
    page,
    pageSize
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **novelId** | [**string**] |  | defaults to undefined|
| **chapterId** | [**string**] |  | defaults to undefined|
| **page** | [**number**] | 1-based page, default 1 | (optional) defaults to undefined|
| **pageSize** | [**number**] | Top-level comments per page, default 20, at most 50 | (optional) defaults to undefined|


### Return type

**CommentPage**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**400** | INVALID_REQUEST (page or pageSize) |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**404** | NOVEL_NOT_FOUND or CHAPTER_NOT_FOUND |  -  |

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

[cookieAuth](../README.md#cookieAuth)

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

[cookieAuth](../README.md#cookieAuth)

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

[cookieAuth](../README.md#cookieAuth)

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

# **listNovelComments**
> CommentPage listNovelComments()

One page of the thread\'s top-level comments, newest first, each with its replies oldest first (see docs/comments.md). Only listed novels (otherwise 404, like getPublicNovel). Comments of disabled members are left out, with their replies. Names are public names, never usernames. 

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)
let page: number; //1-based page, default 1 (optional) (default to undefined)
let pageSize: number; //Top-level comments per page, default 20, at most 50 (optional) (default to undefined)

const { status, data } = await apiInstance.listNovelComments(
    novelId,
    page,
    pageSize
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **novelId** | [**string**] |  | defaults to undefined|
| **page** | [**number**] | 1-based page, default 1 | (optional) defaults to undefined|
| **pageSize** | [**number**] | Top-level comments per page, default 20, at most 50 | (optional) defaults to undefined|


### Return type

**CommentPage**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**400** | INVALID_REQUEST (page or pageSize) |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**404** | NOVEL_NOT_FOUND |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **listPublicNovels**
> PublicNovelPage listPublicNovels()

Novels whose first 10 chapters were published (`listedAt` set) and whose author\'s account is enabled, most recently published first (`lastPublishedAt`, then id). `q` matches the title or the author\'s name (case-insensitive substring), `genre` one genre id, `authorId` one author. 

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let page: number; //1-based page, default 1 (optional) (default to undefined)
let pageSize: number; //Default 20, at most 50 (optional) (default to undefined)
let q: string; // (optional) (default to undefined)
let genre: Genre; // (optional) (default to undefined)
let authorId: string; // (optional) (default to undefined)

const { status, data } = await apiInstance.listPublicNovels(
    page,
    pageSize,
    q,
    genre,
    authorId
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **page** | [**number**] | 1-based page, default 1 | (optional) defaults to undefined|
| **pageSize** | [**number**] | Default 20, at most 50 | (optional) defaults to undefined|
| **q** | [**string**] |  | (optional) defaults to undefined|
| **genre** | **Genre** |  | (optional) defaults to undefined|
| **authorId** | [**string**] |  | (optional) defaults to undefined|


### Return type

**PublicNovelPage**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**400** | INVALID_REQUEST (page or pageSize out of range) |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **listRevisions**
> RevisionPage listRevisions()

Every change to the novel\'s info, notes, characters and outline is recorded with who made it (the author, or the AI through which token). Consecutive saves of one item by the author within 10 minutes are merged into one revision. At most 500 revisions are kept per novel. Poll with `after` (the `latestSeq` of the previous answer) to see new changes, e.g. `actor=ai` to notice AI edits. 

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)
let after: number; //Only revisions with a seq greater than this (optional) (default to undefined)
let before: number; //Only revisions with a seq less than this (paging back) (optional) (default to undefined)
let limit: number; //1-100, default 50 (optional) (default to undefined)
let actor: RevisionActorKind; // (optional) (default to undefined)

const { status, data } = await apiInstance.listRevisions(
    novelId,
    after,
    before,
    limit,
    actor
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **novelId** | [**string**] |  | defaults to undefined|
| **after** | [**number**] | Only revisions with a seq greater than this | (optional) defaults to undefined|
| **before** | [**number**] | Only revisions with a seq less than this (paging back) | (optional) defaults to undefined|
| **limit** | [**number**] | 1-100, default 50 | (optional) defaults to undefined|
| **actor** | **RevisionActorKind** |  | (optional) defaults to undefined|


### Return type

**RevisionPage**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**400** | INVALID_REQUEST |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | NOT_AUTHOR |  -  |
|**404** | NOVEL_NOT_FOUND |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **listSubmissions**
> Array<Submission> listSubmissions()


### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)

const { status, data } = await apiInstance.listSubmissions(
    novelId
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **novelId** | [**string**] |  | defaults to undefined|


### Return type

**Array<Submission>**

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

[cookieAuth](../README.md#cookieAuth)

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

# **lockMaintenance**
> MaintenanceStatus lockMaintenance()

`startsAt` becomes now. A body is optional: a `message` in it replaces the stored one. Locking an already active lock keeps its start time. 

### Example

```typescript
import {
    DefaultApi,
    Configuration,
    LockMaintenanceRequest
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let lockMaintenanceRequest: LockMaintenanceRequest; // (optional)

const { status, data } = await apiInstance.lockMaintenance(
    lockMaintenanceRequest
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **lockMaintenanceRequest** | **LockMaintenanceRequest**|  | |


### Return type

**MaintenanceStatus**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | The new status |  -  |
|**400** | INVALID_REQUEST (malformed body) or INVALID_MAINTENANCE (field message) |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | Error, see &#x60;code&#x60; |  -  |
|**500** | Error, see &#x60;code&#x60; |  -  |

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
|**429** | TOO_MANY_REQUESTS, over a rate limit; try again after &#x60;Retry-After&#x60; seconds |  * Retry-After - Seconds until the next attempt may succeed <br>  |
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

# **logoutAll**
> AuthResponse logoutAll()

Bumps the token version, so every token of this account issued before (other browsers, other devices, this one too) answers 401. The response carries a fresh token, so this device stays signed in. 

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

const { status, data } = await apiInstance.logoutAll();
```

### Parameters
This endpoint does not have any parameters.


### Return type

**AuthResponse**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | Every other session is signed out; a fresh token for this device |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **publishChapters**
> Manuscript publishChapters(publishChaptersRequest)

Every chapter must be `approved` (409 CHAPTER_NOT_APPROVED, `field` = the chapter id; also for an unknown chapter). Before the novel is listed (`listedAt` absent), the request must include every one of the first 10 chapters in manuscript order that is not published yet, so that all of the first 10 are published afterwards (409 FIRST_CHAPTERS_TOGETHER, also when the novel has fewer than 10 chapters); on success the novel is listed (`listedAt` set, never unset afterwards). Each chapter becomes `published` with a published copy of its title and content that readers see. Not recorded in the change history. 

### Example

```typescript
import {
    DefaultApi,
    Configuration,
    PublishChaptersRequest
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)
let publishChaptersRequest: PublishChaptersRequest; //

const { status, data } = await apiInstance.publishChapters(
    novelId,
    publishChaptersRequest
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **publishChaptersRequest** | **PublishChaptersRequest**|  | |
| **novelId** | [**string**] |  | defaults to undefined|


### Return type

**Manuscript**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | Published; the manuscript |  -  |
|**400** | INVALID_REQUEST (no chapter ids, or one listed twice) |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | NOT_AUTHOR |  -  |
|**404** | NOVEL_NOT_FOUND |  -  |
|**409** | CHAPTER_NOT_APPROVED or FIRST_CHAPTERS_TOGETHER |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **putCover**
> Novel putCover()

Multipart field `file`. JPEG, PNG or WebP, detected from the content (not the file name), at most 2 MiB (413 COVER_TOO_LARGE) and at most 5000 pixels on each side (400 INVALID_COVER). Stored as uploaded. Covers are not part of the change history. 

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)
let file: File; // (default to undefined)

const { status, data } = await apiInstance.putCover(
    novelId,
    file
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **novelId** | [**string**] |  | defaults to undefined|
| **file** | [**File**] |  | defaults to undefined|


### Return type

**Novel**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: multipart/form-data
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | Stored; the novel with hasCover and coverUpdatedAt set |  -  |
|**400** | INVALID_REQUEST or INVALID_COVER |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | NOT_AUTHOR |  -  |
|**404** | NOVEL_NOT_FOUND |  -  |
|**413** | COVER_TOO_LARGE |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **putShelfNovel**
> ShelfItem putShelfNovel()

Idempotent: the body is the entry\'s state. `groupId` missing or empty means ungrouped. Only listed novels can be added (otherwise 404 NOVEL_NOT_FOUND, like getPublicNovel); one\'s own novels too. A novel already on the shelf can always be moved. Answers 201 when it was added, 200 when it was there already (moved or unchanged). 

### Example

```typescript
import {
    DefaultApi,
    Configuration,
    ShelfEntryRequest
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)
let shelfEntryRequest: ShelfEntryRequest; // (optional)

const { status, data } = await apiInstance.putShelfNovel(
    novelId,
    shelfEntryRequest
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **shelfEntryRequest** | **ShelfEntryRequest**|  | |
| **novelId** | [**string**] |  | defaults to undefined|


### Return type

**ShelfItem**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | Moved (or unchanged) |  -  |
|**201** | Added |  -  |
|**400** | INVALID_SHELF (field groupId, not one of the member\&#39;s groups) or INVALID_REQUEST |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**404** | NOVEL_NOT_FOUND |  -  |
|**409** | SHELF_LIMIT (at most 2000 novels on the shelf) |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **rateNovel**
> NovelRating rateNovel(ratingRequest)

Sets the signed-in member\'s star rating of a listed novel, replacing their earlier one. The novel\'s author cannot rate it (403 CANNOT_RATE_OWN_NOVEL); a member rates only a novel they have read at least one chapter of (403 RATING_NEEDS_READING). Answers the novel\'s rating as the member now sees it. See docs/ratings.md. 

### Example

```typescript
import {
    DefaultApi,
    Configuration,
    RatingRequest
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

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

# **recordAnalyticsBeacon**
> recordAnalyticsBeacon(analyticsBeacon)

The web app sends `view` on every route change and `ping` every minute while the page is visible. Only totals are kept (see docs/analytics.md). Platform staff and bots (by User-Agent) are accepted but not counted. 

### Example

```typescript
import {
    DefaultApi,
    Configuration,
    AnalyticsBeacon
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let analyticsBeacon: AnalyticsBeacon; //

const { status, data } = await apiInstance.recordAnalyticsBeacon(
    analyticsBeacon
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **analyticsBeacon** | **AnalyticsBeacon**|  | |


### Return type

void (empty response body)

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**204** | Counted (or ignored) |  -  |
|**400** | INVALID_REQUEST (unknown kind or page, a field too long) |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **recordChapterRead**
> recordChapterRead()

The reader page calls it once a chapter has been open for a moment. Only published chapters of listed novels count (otherwise 404, like getPublicChapter). Reading one\'s own novel is not recorded (204, nothing changes). The first read of a chapter adds its published word count to the reader\'s words read and to today\'s activity; a re-read only updates when it was read. Days are in the server\'s local time. A recorded read also earns level points (see getMyLevels). 

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)
let chapterId: string; // (default to undefined)

const { status, data } = await apiInstance.recordChapterRead(
    novelId,
    chapterId
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **novelId** | [**string**] |  | defaults to undefined|
| **chapterId** | [**string**] |  | defaults to undefined|


### Return type

void (empty response body)

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**204** | Recorded (or the reader\&#39;s own novel, not recorded) |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**404** | NOVEL_NOT_FOUND or CHAPTER_NOT_FOUND |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **refreshSession**
> AuthResponse refreshSession()

Trades the `artemis_refresh` cookie for a new session: new access, refresh and CSRF cookies (the refresh token rotates, so a session in use never runs out). Needs the `X-CSRF-Token` header of the same account. Works while the platform is locked for maintenance. 

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

const { status, data } = await apiInstance.refreshSession();
```

### Parameters
This endpoint does not have any parameters.


### Return type

**AuthResponse**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | Renewed |  -  |
|**401** | UNAUTHORIZED, no valid refresh token (missing, expired, or revoked by a password change, signing out of every device or the account being disabled); the cookies are deleted |  -  |
|**403** | CSRF_FAILED |  -  |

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
|**400** | INVALID_REQUEST, WEAK_PASSWORD or PASSWORD_TOO_LONG (field password), TERMS_NOT_ACCEPTED (acceptTerms is not true) |  -  |
|**409** | USERNAME_TAKEN (counted per client IP, see Rate limits) |  -  |
|**429** | TOO_MANY_REQUESTS, over a rate limit; try again after &#x60;Retry-After&#x60; seconds |  * Retry-After - Seconds until the next attempt may succeed <br>  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **removeShelfNovel**
> removeShelfNovel()


### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)

const { status, data } = await apiInstance.removeShelfNovel(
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

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**204** | Removed |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**404** | SHELF_ENTRY_NOT_FOUND |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **renameShelfGroup**
> ShelfGroup renameShelfGroup(shelfGroupRequest)


### Example

```typescript
import {
    DefaultApi,
    Configuration,
    ShelfGroupRequest
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let groupId: string; // (default to undefined)
let shelfGroupRequest: ShelfGroupRequest; //

const { status, data } = await apiInstance.renameShelfGroup(
    groupId,
    shelfGroupRequest
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **shelfGroupRequest** | **ShelfGroupRequest**|  | |
| **groupId** | [**string**] |  | defaults to undefined|


### Return type

**ShelfGroup**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**400** | INVALID_SHELF (field name) or INVALID_REQUEST |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**404** | SHELF_GROUP_NOT_FOUND |  -  |
|**409** | SHELF_GROUP_EXISTS |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **reorderManuscript**
> Manuscript reorderManuscript(manuscriptOrder)

The complete order: every volume of the novel exactly once, each with every chapter that should be in it, every chapter exactly once. A list that does not match the stored volumes and chapters (one added or removed meanwhile) is refused with 409 MANUSCRIPT_ORDER_MISMATCH; reload and try again. 

### Example

```typescript
import {
    DefaultApi,
    Configuration,
    ManuscriptOrder
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)
let manuscriptOrder: ManuscriptOrder; //

const { status, data } = await apiInstance.reorderManuscript(
    novelId,
    manuscriptOrder
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **manuscriptOrder** | **ManuscriptOrder**|  | |
| **novelId** | [**string**] |  | defaults to undefined|


### Return type

**Manuscript**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | The manuscript in its new order |  -  |
|**400** | INVALID_REQUEST |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | NOT_AUTHOR |  -  |
|**404** | NOVEL_NOT_FOUND |  -  |
|**409** | MANUSCRIPT_ORDER_MISMATCH |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **reorderShelfGroups**
> Array<ShelfGroup> reorderShelfGroups(shelfGroupOrder)

Every group of the member exactly once; otherwise (one added or removed meanwhile, unknown, twice) 409 SHELF_ORDER_MISMATCH and nothing changes.

### Example

```typescript
import {
    DefaultApi,
    Configuration,
    ShelfGroupOrder
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let shelfGroupOrder: ShelfGroupOrder; //

const { status, data } = await apiInstance.reorderShelfGroups(
    shelfGroupOrder
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **shelfGroupOrder** | **ShelfGroupOrder**|  | |


### Return type

**Array<ShelfGroup>**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | The groups in their new order |  -  |
|**400** | INVALID_REQUEST |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**409** | SHELF_ORDER_MISMATCH |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **restoreBackup**
> RestoreResponse restoreBackup()

Validates the whole backup first (format, version, sizes, unique usernames, at least one enabled manager) and then replaces all data in one transaction: on any error nothing changes. Accounts that are not in the backup are gone afterwards, so their tokens (possibly the caller\'s own) answer 401 from then on. The upload is limited to backend.backup.maxUploadSize (default 4 GiB); larger backups are restored with the command line (`artemis restore`, see docs/backup.md). 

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

[cookieAuth](../README.md#cookieAuth)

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
|**413** | BACKUP_TOO_LARGE (over backend.backup.maxUploadSize) |  -  |
|**500** | Error, see &#x60;code&#x60; |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **restoreRevision**
> RevisionSummary restoreRevision()

Later changes to the same item are replaced too. A note or character created by the revision is deleted, a deleted one is recreated with its id. An outline is restored without references to characters that no longer exist. Undoing the creation of a novel is refused (400 REVISION_NOT_RESTORABLE). A chapter gets back its title and content only, under the edit rules of updateChapter (pending: 409 CHAPTER_IN_REVIEW; approved / published: back to draft); its status is never restored, and a recreated chapter is a draft. The restore is recorded as a new revision (action `restore`, by the author) and clears the item\'s AI marks. 

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)
let revisionId: string; // (default to undefined)

const { status, data } = await apiInstance.restoreRevision(
    novelId,
    revisionId
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **novelId** | [**string**] |  | defaults to undefined|
| **revisionId** | [**string**] |  | defaults to undefined|


### Return type

**RevisionSummary**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | Restored; the new revision |  -  |
|**400** | REVISION_NOT_RESTORABLE, or a validation error of the restored item |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | NOT_AUTHOR |  -  |
|**404** | NOVEL_NOT_FOUND or REVISION_NOT_FOUND |  -  |
|**409** | CHAPTER_IN_REVIEW (a chapter revision while the chapter is pending) |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **reviewAiChanges**
> reviewAiChanges(aiReviewRequest)

Items the AI created or changed carry an AI mark (`aiPending`) until the author edits them or marks them seen here. Without a target every mark of the novel is cleared. For the outline, `targetId` is a node id. 

### Example

```typescript
import {
    DefaultApi,
    Configuration,
    AiReviewRequest
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)
let aiReviewRequest: AiReviewRequest; //

const { status, data } = await apiInstance.reviewAiChanges(
    novelId,
    aiReviewRequest
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **aiReviewRequest** | **AiReviewRequest**|  | |
| **novelId** | [**string**] |  | defaults to undefined|


### Return type

void (empty response body)

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**204** | Cleared |  -  |
|**400** | INVALID_REQUEST |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | NOT_AUTHOR |  -  |
|**404** | NOVEL_NOT_FOUND |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **saveReadingPosition**
> saveReadingPosition(readingPositionRequest)

The reader page saves the chapter that is open and how far down it the member is (`progress`, 0..1 of the chapter text, kept to 3 decimals) while reading and when leaving, so 繼續閱讀 can open it again there (see `resume` of getPublicNovel and `resumeChapterId` of the home page and the bookshelf). Only published chapters of listed novels (otherwise 404, like getPublicChapter). One\'s own novel is not saved (204, nothing changes). A position is not reading: it never counts in statistics, reader counts or levels. 

### Example

```typescript
import {
    DefaultApi,
    Configuration,
    ReadingPositionRequest
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)
let readingPositionRequest: ReadingPositionRequest; //

const { status, data } = await apiInstance.saveReadingPosition(
    novelId,
    readingPositionRequest
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **readingPositionRequest** | **ReadingPositionRequest**|  | |
| **novelId** | [**string**] |  | defaults to undefined|


### Return type

void (empty response body)

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**204** | Saved (or the member\&#39;s own novel, not saved) |  -  |
|**400** | INVALID_REQUEST (field chapterId or progress) |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**404** | NOVEL_NOT_FOUND or CHAPTER_NOT_FOUND |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **scheduleMaintenance**
> MaintenanceStatus scheduleMaintenance(scheduleMaintenanceRequest)

`startsAt` in the past or within 30 seconds locks the platform at once. While the lock is active (`locking` / `locked`) a schedule is refused with 409 MAINTENANCE_ACTIVE: unlock first. 

### Example

```typescript
import {
    DefaultApi,
    Configuration,
    ScheduleMaintenanceRequest
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let scheduleMaintenanceRequest: ScheduleMaintenanceRequest; //

const { status, data } = await apiInstance.scheduleMaintenance(
    scheduleMaintenanceRequest
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **scheduleMaintenanceRequest** | **ScheduleMaintenanceRequest**|  | |


### Return type

**MaintenanceStatus**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | The new status |  -  |
|**400** | INVALID_REQUEST (malformed body) or INVALID_MAINTENANCE (field startsAt or message) |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | Error, see &#x60;code&#x60; |  -  |
|**409** | MAINTENANCE_ACTIVE |  -  |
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

[cookieAuth](../README.md#cookieAuth)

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

[cookieAuth](../README.md#cookieAuth)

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

# **undoAiSession**
> UndoSessionResponse undoAiSession(undoSessionRequest)

A session is a run of AI revisions through one token with less than 30 minutes between them. Every item the session touched is put back to its state before the session (as restoreRevision does), characters first and the outline last. Items that cannot be restored are skipped. 

### Example

```typescript
import {
    DefaultApi,
    Configuration,
    UndoSessionRequest
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)
let undoSessionRequest: UndoSessionRequest; //

const { status, data } = await apiInstance.undoAiSession(
    novelId,
    undoSessionRequest
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **undoSessionRequest** | **UndoSessionRequest**|  | |
| **novelId** | [**string**] |  | defaults to undefined|


### Return type

**UndoSessionResponse**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | Undone |  -  |
|**400** | INVALID_REQUEST |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | NOT_AUTHOR |  -  |
|**404** | NOVEL_NOT_FOUND or REVISION_NOT_FOUND (no such session) |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **unrateNovel**
> NovelRating unrateNovel()

Removes the signed-in member\'s rating (none is fine) and answers the novel\'s rating.

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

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

# **updateChapter**
> Chapter updateChapter(chapterInput)

`version` must be the stored version (409 CHAPTER_CONFLICT otherwise, checked before validation); the saved chapter has version + 1. Same field rules as createChapter. Moving a chapter to another volume is done with reorderManuscript. The status is not part of the request (a sent `status` is ignored); the review workflow sets it. A pending chapter (in review) is locked: 409 CHAPTER_IN_REVIEW. Changing the title or content of an approved or published chapter sets it back to draft (a published chapter keeps its published copy, so readers still see the published version); a rejected chapter stays rejected. 

### Example

```typescript
import {
    DefaultApi,
    Configuration,
    ChapterInput
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)
let chapterId: string; // (default to undefined)
let chapterInput: ChapterInput; //

const { status, data } = await apiInstance.updateChapter(
    novelId,
    chapterId,
    chapterInput
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **chapterInput** | **ChapterInput**|  | |
| **novelId** | [**string**] |  | defaults to undefined|
| **chapterId** | [**string**] |  | defaults to undefined|


### Return type

**Chapter**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | Saved |  -  |
|**400** | INVALID_REQUEST or INVALID_CHAPTER |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | NOT_AUTHOR |  -  |
|**404** | NOVEL_NOT_FOUND or CHAPTER_NOT_FOUND |  -  |
|**409** | CHAPTER_CONFLICT, or CHAPTER_IN_REVIEW (the chapter is pending) |  -  |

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

[cookieAuth](../README.md#cookieAuth)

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

# **updateComment**
> Comment updateComment(commentUpdateRequest)

Only its writer (403 FORBIDDEN otherwise). A comment whose thread readers cannot see (any more), or of a disabled member, is 404 COMMENT_NOT_FOUND.

### Example

```typescript
import {
    DefaultApi,
    Configuration,
    CommentUpdateRequest
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let commentId: string; // (default to undefined)
let commentUpdateRequest: CommentUpdateRequest; //

const { status, data } = await apiInstance.updateComment(
    commentId,
    commentUpdateRequest
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **commentUpdateRequest** | **CommentUpdateRequest**|  | |
| **commentId** | [**string**] |  | defaults to undefined|


### Return type

**Comment**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**400** | INVALID_COMMENT (&#x60;field&#x60; content) |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | FORBIDDEN, not one\&#39;s own comment |  -  |
|**404** | COMMENT_NOT_FOUND |  -  |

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

[cookieAuth](../README.md#cookieAuth)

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

[cookieAuth](../README.md#cookieAuth)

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

[cookieAuth](../README.md#cookieAuth)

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

[cookieAuth](../README.md#cookieAuth)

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

[cookieAuth](../README.md#cookieAuth)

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

# **updateVolume**
> Volume updateVolume(volumeInput)


### Example

```typescript
import {
    DefaultApi,
    Configuration,
    VolumeInput
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)
let volumeId: string; // (default to undefined)
let volumeInput: VolumeInput; //

const { status, data } = await apiInstance.updateVolume(
    novelId,
    volumeId,
    volumeInput
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **volumeInput** | **VolumeInput**|  | |
| **novelId** | [**string**] |  | defaults to undefined|
| **volumeId** | [**string**] |  | defaults to undefined|


### Return type

**Volume**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**400** | INVALID_REQUEST or INVALID_VOLUME |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | NOT_AUTHOR |  -  |
|**404** | NOVEL_NOT_FOUND or VOLUME_NOT_FOUND |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **withdrawSubmission**
> Submission withdrawSubmission()

Items still pending become `withdrawn` and their chapters go back to the status they had before submitting (draft or rejected); the submission closes. Decided items keep their decision. 

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let novelId: string; // (default to undefined)
let submissionId: string; // (default to undefined)

const { status, data } = await apiInstance.withdrawSubmission(
    novelId,
    submissionId
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **novelId** | [**string**] |  | defaults to undefined|
| **submissionId** | [**string**] |  | defaults to undefined|


### Return type

**Submission**

### Authorization

[cookieAuth](../README.md#cookieAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | Withdrawn; the closed submission |  -  |
|**401** | Error, see &#x60;code&#x60; |  -  |
|**403** | NOT_AUTHOR |  -  |
|**404** | NOVEL_NOT_FOUND or SUBMISSION_NOT_FOUND |  -  |
|**409** | SUBMISSION_CLOSED |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

