// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package githubcomlightfldlightfieldgo

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"

	"github.com/Lightfld/lightfield-go/internal/apijson"
	"github.com/Lightfld/lightfield-go/internal/apiquery"
	shimjson "github.com/Lightfld/lightfield-go/internal/encoding/json"
	"github.com/Lightfld/lightfield-go/internal/requestconfig"
	"github.com/Lightfld/lightfield-go/option"
	"github.com/Lightfld/lightfield-go/packages/param"
	"github.com/Lightfld/lightfield-go/packages/respjson"
)

// Files are used to upload documents via presigned URLs. After uploading and
// completing a file, link it to resources through their own APIs (e.g. attach a
// transcript to a meeting). See
// <u>[File uploads](/using-the-api/file-uploads/)</u> for the full upload flow and
// supported purposes. For meeting transcript attachments, see
// <u>[Uploading meeting transcripts](/using-the-api/uploading-meeting-transcripts/)</u>.
// Not every retrievable file is listable: files uploaded through the app and
// synced chat attachments are fetchable by id (`GET /v1/files/{id}`,
// `GET /v1/files/{id}/url`, or a CRM record's `$files` relationship) but never
// appear in `GET /v1/files`.
//
// FileService contains methods and other services that help with interacting with
// the Lightfield API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewFileService] method instead.
type FileService struct {
	Options []option.RequestOption
}

// NewFileService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewFileService(opts ...option.RequestOption) (r FileService) {
	r = FileService{}
	r.Options = opts
	return
}

// Creates a new file upload session and returns an upload URL.
//
// After uploading the file bytes to `uploadUrl`, call
// `POST /v1/files/{id}/complete` to finalize the upload. Optionally pass `purpose`
// to validate MIME type and size constraints at creation time. See
// <u>[File uploads](/using-the-api/file-uploads/)</u> for the full upload flow,
// supported purposes, and size limits. If you are uploading a meeting transcript,
// see
// <u>[Uploading meeting transcripts](/using-the-api/uploading-meeting-transcripts/)</u>
// for the follow-up meeting attachment flow.
//
// **[Required scope](/using-the-api/scopes/):** `files:create`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *FileService) New(ctx context.Context, body FileNewParams, opts ...option.RequestOption) (res *FileCreateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/files"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieves a single file by its ID.
//
// This works for any file id you already hold, including ones returned in a CRM
// record's `$files` relationship — not only files created through
// `POST /v1/files`. See <u>[File uploads](/using-the-api/file-uploads/)</u> for
// which document classes are retrievable by id versus enumerable through
// `GET /v1/files`.
//
// Google Drive, OneDrive and SharePoint items add `source`, `kind`, `parentId`,
// `webUrl`, and `modifiedAt`. Those fields are null for every other file. A
// workspace API key receives not-found for a storage item id.
//
// **[Required scope](/using-the-api/scopes/):** `files:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Read
func (r *FileService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *FileRetrieveResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/files/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Returns a paginated list of files in your workspace. Results are sorted by when
// the record was created in Lightfield (`createdAt`), newest first. Use `offset`
// and `limit` to paginate through results. See
// <u>[List endpoints](/using-the-api/list-endpoints/)</u> for more information
// about pagination.
//
// Omits files uploaded through the app and synced chat attachments — both are
// still retrievable by id. See <u>[File uploads](/using-the-api/file-uploads/)</u>
// for which document classes are listable versus retrievable-only.
//
// Pass `recordId` to list that record’s Google Drive, OneDrive and SharePoint tree
// instead, folders included, ordered by kind, then title, then id. The tree is
// capped at 1000 rows and paged with `after` (the last id from the previous page),
// not `offset`. A cut-off tree sets `truncated` to true, and `totalCount` is then
// 1000 rather than the size of the tree. `after` must be an id from this tree.
// Pass `parentId` with `recordId` to list one folder’s children; that listing uses
// `offset`. `parentId` alone is rejected. Only a user can use these filters, and
// storage items stay out of the unfiltered list.
//
// **[Required scope](/using-the-api/scopes/):** `files:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Search
func (r *FileService) List(ctx context.Context, query FileListParams, opts ...option.RequestOption) (res *FileListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/files"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Cancels a pending upload by transitioning the file to `CANCELLED`. Only files in
// `PENDING` status can be cancelled. **[Required scope](/using-the-api/scopes/):**
// `files:create`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *FileService) Cancel(ctx context.Context, id string, body FileCancelParams, opts ...option.RequestOption) (res *FileCancelResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/files/%s/cancel", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Finalizes an upload after the file bytes have been uploaded.
//
// If an optional `md5` hex digest is provided, the server validates the checksum
// before marking the file as completed.
//
// A `filesystem` upload is copied to its `path` before it completes, and the
// response adds `entry`. If the copy is refused, the file stays `PENDING` so the
// call can be retried.
//
// **[Required scope](/using-the-api/scopes/):** `files:create`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *FileService) Complete(ctx context.Context, id string, body FileCompleteParams, opts ...option.RequestOption) (res *FileCompleteResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/files/%s/complete", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Copies a file from the caller’s connected Google Drive, OneDrive or SharePoint
// into a new file, without sending its bytes through the caller. Use it for files
// too large to download and re-upload, such as meeting recordings, up to 512 MB.
//
// The file is checked before the call returns: a folder returns `409` with code
// `file_is_folder`, a Google Drive file whose owner has turned off downloading
// returns `409` with code `file_not_downloadable` (OneDrive and SharePoint report
// a blocked download only during the copy, which then ends as `CANCELLED`), a link
// that is not a Google Drive, OneDrive or SharePoint file returns `409` with code
// `file_not_downloadable`, and a caller who has not connected that storage returns
// `409` with code `drive_not_connected`. A file whose MIME type or size does not
// fit `purpose` returns `400`. Google Docs, Sheets and Slides cannot be imported.
//
// The copy runs in the background. The response is the new file with status
// `PENDING`. Poll `GET /v1/files/{id}` until it is `COMPLETED`, then use its id
// like any uploaded file, for example as `mediaFileId` in
// `POST /v1/meetings/{id}/recordings`. A copy that fails ends as `CANCELLED` or
// `EXPIRED`; import the file again to retry. Imports read from the caller’s own
// storage connection, so a workspace API key or an automation run gets `403`.
//
// Supports idempotency via the `Idempotency-Key` header: within 72 hours, a repeat
// with the same key returns the same file while it is `PENDING` or `COMPLETED`,
// and a repeat sent while the first call is still running returns `409`.
//
// **[Required scope](/using-the-api/scopes/):** `files:create`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *FileService) NewFromStorage(ctx context.Context, body FileNewFromStorageParams, opts ...option.RequestOption) (res *FileCreateFromStorageResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/files/import"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Returns a temporary download URL for the file. Only available for files in
// `COMPLETED` status. Works for any retrievable file id, including files uploaded
// through the app.
//
// A Google Drive, OneDrive or SharePoint file returns a presigned S3 URL for a
// temporary copy of that file version. The storage is asked whether the caller can
// still open the file, and whether it allows them to download it, before the copy
// is served. A folder returns `409` with code `file_is_folder`. A file whose owner
// has turned off downloading, and a Google type that cannot be exported, return
// `409` with code `file_not_downloadable`. A caller who has not connected that
// storage returns `409` with code `drive_not_connected`. A file over 50 MB returns
// `400` with code `file_too_large`. A Drive provider failure returns `502` with
// code `drive_download_provider_unavailable`. Anyone who is not a user, including
// a workspace API key, receives not-found.
//
// Synced email attachments are fetched from the mail provider on first download.
// If the provider fails, the call returns `502` with code
// `mail_attachment_provider_unavailable`. Retry once at most, then skip the
// attachment: some attachments fail on every request. After repeated provider
// failures for one attachment, Lightfield stops asking the provider for it for up
// to an hour and returns the same error immediately.
//
// A file storage timeout returns `503` with error type `service_unavailable`.
//
// **[Required scope](/using-the-api/scopes/):** `files:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Read
func (r *FileService) URL(ctx context.Context, id string, opts ...option.RequestOption) (res *FileURLResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/files/%s/url", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

type FileCancelResponse struct {
	// Unique identifier for the file.
	ID string `json:"id" api:"required"`
	// When the file upload was completed.
	CompletedAt string `json:"completedAt" api:"required"`
	// When the file upload session was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// When the upload session expires. Null once completed, cancelled, or expired.
	ExpiresAt string `json:"expiresAt" api:"required"`
	// Original filename.
	Filename string `json:"filename" api:"required"`
	// Whether the item is a file or a folder. Null when the response was built without
	// that column.
	//
	// Any of "file", "folder".
	Kind FileCancelResponseKind `json:"kind" api:"required"`
	// MIME type of the file.
	MimeType string `json:"mimeType" api:"required"`
	// When the storage last modified this item. Null for a non-storage file, and for a
	// storage item whose modified time has not been stored.
	ModifiedAt string `json:"modifiedAt" api:"required"`
	// The storage folder this item sits in, or null for a top-level item or a
	// non-storage file.
	ParentID string `json:"parentId" api:"required"`
	// File size in bytes.
	SizeBytes int64 `json:"sizeBytes" api:"required"`
	// Where the file came from. `googleDrive` for a linked Google Drive item,
	// `microsoftDrive` for a linked OneDrive or SharePoint item. Null for every other
	// file.
	//
	// Any of "googleDrive", "microsoftDrive".
	Source FileCancelResponseSource `json:"source" api:"required"`
	// Current upload status of the file.
	//
	// Any of "PENDING", "COMPLETED", "CANCELLED", "EXPIRED".
	Status FileCancelResponseStatus `json:"status" api:"required"`
	// A link that opens this item in Google Drive, OneDrive or SharePoint. Null for a
	// non-storage file.
	WebURL string `json:"webUrl" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CompletedAt respjson.Field
		CreatedAt   respjson.Field
		ExpiresAt   respjson.Field
		Filename    respjson.Field
		Kind        respjson.Field
		MimeType    respjson.Field
		ModifiedAt  respjson.Field
		ParentID    respjson.Field
		SizeBytes   respjson.Field
		Source      respjson.Field
		Status      respjson.Field
		WebURL      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FileCancelResponse) RawJSON() string { return r.JSON.raw }
func (r *FileCancelResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether the item is a file or a folder. Null when the response was built without
// that column.
type FileCancelResponseKind string

const (
	FileCancelResponseKindFile   FileCancelResponseKind = "file"
	FileCancelResponseKindFolder FileCancelResponseKind = "folder"
)

// Where the file came from. `googleDrive` for a linked Google Drive item,
// `microsoftDrive` for a linked OneDrive or SharePoint item. Null for every other
// file.
type FileCancelResponseSource string

const (
	FileCancelResponseSourceGoogleDrive    FileCancelResponseSource = "googleDrive"
	FileCancelResponseSourceMicrosoftDrive FileCancelResponseSource = "microsoftDrive"
)

// Current upload status of the file.
type FileCancelResponseStatus string

const (
	FileCancelResponseStatusPending   FileCancelResponseStatus = "PENDING"
	FileCancelResponseStatusCompleted FileCancelResponseStatus = "COMPLETED"
	FileCancelResponseStatusCancelled FileCancelResponseStatus = "CANCELLED"
	FileCancelResponseStatusExpired   FileCancelResponseStatus = "EXPIRED"
)

type FileCompleteResponse struct {
	// Unique identifier for the file.
	ID string `json:"id" api:"required"`
	// When the file upload was completed.
	CompletedAt string `json:"completedAt" api:"required"`
	// When the file upload session was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// When the upload session expires. Null once completed, cancelled, or expired.
	ExpiresAt string `json:"expiresAt" api:"required"`
	// Original filename.
	Filename string `json:"filename" api:"required"`
	// Whether the item is a file or a folder. Null when the response was built without
	// that column.
	//
	// Any of "file", "folder".
	Kind FileCompleteResponseKind `json:"kind" api:"required"`
	// MIME type of the file.
	MimeType string `json:"mimeType" api:"required"`
	// When the storage last modified this item. Null for a non-storage file, and for a
	// storage item whose modified time has not been stored.
	ModifiedAt string `json:"modifiedAt" api:"required"`
	// The storage folder this item sits in, or null for a top-level item or a
	// non-storage file.
	ParentID string `json:"parentId" api:"required"`
	// File size in bytes.
	SizeBytes int64 `json:"sizeBytes" api:"required"`
	// Where the file came from. `googleDrive` for a linked Google Drive item,
	// `microsoftDrive` for a linked OneDrive or SharePoint item. Null for every other
	// file.
	//
	// Any of "googleDrive", "microsoftDrive".
	Source FileCompleteResponseSource `json:"source" api:"required"`
	// Current upload status of the file.
	//
	// Any of "PENDING", "COMPLETED", "CANCELLED", "EXPIRED".
	Status FileCompleteResponseStatus `json:"status" api:"required"`
	// A link that opens this item in Google Drive, OneDrive or SharePoint. Null for a
	// non-storage file.
	WebURL string `json:"webUrl" api:"required"`
	// Present for a `filesystem` upload completed by this call. A repeat call on a
	// completed upload omits it.
	Entry FileCompleteResponseEntry `json:"entry"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CompletedAt respjson.Field
		CreatedAt   respjson.Field
		ExpiresAt   respjson.Field
		Filename    respjson.Field
		Kind        respjson.Field
		MimeType    respjson.Field
		ModifiedAt  respjson.Field
		ParentID    respjson.Field
		SizeBytes   respjson.Field
		Source      respjson.Field
		Status      respjson.Field
		WebURL      respjson.Field
		Entry       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FileCompleteResponse) RawJSON() string { return r.JSON.raw }
func (r *FileCompleteResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether the item is a file or a folder. Null when the response was built without
// that column.
type FileCompleteResponseKind string

const (
	FileCompleteResponseKindFile   FileCompleteResponseKind = "file"
	FileCompleteResponseKindFolder FileCompleteResponseKind = "folder"
)

// Where the file came from. `googleDrive` for a linked Google Drive item,
// `microsoftDrive` for a linked OneDrive or SharePoint item. Null for every other
// file.
type FileCompleteResponseSource string

const (
	FileCompleteResponseSourceGoogleDrive    FileCompleteResponseSource = "googleDrive"
	FileCompleteResponseSourceMicrosoftDrive FileCompleteResponseSource = "microsoftDrive"
)

// Current upload status of the file.
type FileCompleteResponseStatus string

const (
	FileCompleteResponseStatusPending   FileCompleteResponseStatus = "PENDING"
	FileCompleteResponseStatusCompleted FileCompleteResponseStatus = "COMPLETED"
	FileCompleteResponseStatusCancelled FileCompleteResponseStatus = "CANCELLED"
	FileCompleteResponseStatusExpired   FileCompleteResponseStatus = "EXPIRED"
)

// Present for a `filesystem` upload completed by this call. A repeat call on a
// completed upload omits it.
type FileCompleteResponseEntry struct {
	// False when it replaced an existing file.
	Created bool `json:"created" api:"required"`
	// Where the file was written.
	Path string `json:"path" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Created     respjson.Field
		Path        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FileCompleteResponseEntry) RawJSON() string { return r.JSON.raw }
func (r *FileCompleteResponseEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FileCreateFromStorageResponse struct {
	// Unique identifier for the file.
	ID string `json:"id" api:"required"`
	// When the file upload was completed.
	CompletedAt string `json:"completedAt" api:"required"`
	// When the file upload session was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// When the upload session expires. Null once completed, cancelled, or expired.
	ExpiresAt string `json:"expiresAt" api:"required"`
	// Original filename.
	Filename string `json:"filename" api:"required"`
	// Whether the item is a file or a folder. Null when the response was built without
	// that column.
	//
	// Any of "file", "folder".
	Kind FileCreateFromStorageResponseKind `json:"kind" api:"required"`
	// MIME type of the file.
	MimeType string `json:"mimeType" api:"required"`
	// When the storage last modified this item. Null for a non-storage file, and for a
	// storage item whose modified time has not been stored.
	ModifiedAt string `json:"modifiedAt" api:"required"`
	// The storage folder this item sits in, or null for a top-level item or a
	// non-storage file.
	ParentID string `json:"parentId" api:"required"`
	// File size in bytes.
	SizeBytes int64 `json:"sizeBytes" api:"required"`
	// Where the file came from. `googleDrive` for a linked Google Drive item,
	// `microsoftDrive` for a linked OneDrive or SharePoint item. Null for every other
	// file.
	//
	// Any of "googleDrive", "microsoftDrive".
	Source FileCreateFromStorageResponseSource `json:"source" api:"required"`
	// Current upload status of the file.
	//
	// Any of "PENDING", "COMPLETED", "CANCELLED", "EXPIRED".
	Status FileCreateFromStorageResponseStatus `json:"status" api:"required"`
	// A link that opens this item in Google Drive, OneDrive or SharePoint. Null for a
	// non-storage file.
	WebURL string `json:"webUrl" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CompletedAt respjson.Field
		CreatedAt   respjson.Field
		ExpiresAt   respjson.Field
		Filename    respjson.Field
		Kind        respjson.Field
		MimeType    respjson.Field
		ModifiedAt  respjson.Field
		ParentID    respjson.Field
		SizeBytes   respjson.Field
		Source      respjson.Field
		Status      respjson.Field
		WebURL      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FileCreateFromStorageResponse) RawJSON() string { return r.JSON.raw }
func (r *FileCreateFromStorageResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether the item is a file or a folder. Null when the response was built without
// that column.
type FileCreateFromStorageResponseKind string

const (
	FileCreateFromStorageResponseKindFile   FileCreateFromStorageResponseKind = "file"
	FileCreateFromStorageResponseKindFolder FileCreateFromStorageResponseKind = "folder"
)

// Where the file came from. `googleDrive` for a linked Google Drive item,
// `microsoftDrive` for a linked OneDrive or SharePoint item. Null for every other
// file.
type FileCreateFromStorageResponseSource string

const (
	FileCreateFromStorageResponseSourceGoogleDrive    FileCreateFromStorageResponseSource = "googleDrive"
	FileCreateFromStorageResponseSourceMicrosoftDrive FileCreateFromStorageResponseSource = "microsoftDrive"
)

// Current upload status of the file.
type FileCreateFromStorageResponseStatus string

const (
	FileCreateFromStorageResponseStatusPending   FileCreateFromStorageResponseStatus = "PENDING"
	FileCreateFromStorageResponseStatusCompleted FileCreateFromStorageResponseStatus = "COMPLETED"
	FileCreateFromStorageResponseStatusCancelled FileCreateFromStorageResponseStatus = "CANCELLED"
	FileCreateFromStorageResponseStatusExpired   FileCreateFromStorageResponseStatus = "EXPIRED"
)

type FileCreateResponse struct {
	// Unique identifier for the file.
	ID string `json:"id" api:"required"`
	// When the file upload was completed.
	CompletedAt string `json:"completedAt" api:"required"`
	// When the file upload session was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// When the upload session expires. Null once completed, cancelled, or expired.
	ExpiresAt string `json:"expiresAt" api:"required"`
	// Original filename.
	Filename string `json:"filename" api:"required"`
	// Whether the item is a file or a folder. Null when the response was built without
	// that column.
	//
	// Any of "file", "folder".
	Kind FileCreateResponseKind `json:"kind" api:"required"`
	// MIME type of the file.
	MimeType string `json:"mimeType" api:"required"`
	// When the storage last modified this item. Null for a non-storage file, and for a
	// storage item whose modified time has not been stored.
	ModifiedAt string `json:"modifiedAt" api:"required"`
	// The storage folder this item sits in, or null for a top-level item or a
	// non-storage file.
	ParentID string `json:"parentId" api:"required"`
	// File size in bytes.
	SizeBytes int64 `json:"sizeBytes" api:"required"`
	// Where the file came from. `googleDrive` for a linked Google Drive item,
	// `microsoftDrive` for a linked OneDrive or SharePoint item. Null for every other
	// file.
	//
	// Any of "googleDrive", "microsoftDrive".
	Source FileCreateResponseSource `json:"source" api:"required"`
	// Current upload status of the file.
	//
	// Any of "PENDING", "COMPLETED", "CANCELLED", "EXPIRED".
	Status FileCreateResponseStatus `json:"status" api:"required"`
	// Headers to include in the upload request.
	UploadHeaders map[string]string `json:"uploadHeaders" api:"required"`
	// Upload URL. Upload the file bytes directly to this URL.
	UploadURL string `json:"uploadUrl" api:"required"`
	// A link that opens this item in Google Drive, OneDrive or SharePoint. Null for a
	// non-storage file.
	WebURL string `json:"webUrl" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID            respjson.Field
		CompletedAt   respjson.Field
		CreatedAt     respjson.Field
		ExpiresAt     respjson.Field
		Filename      respjson.Field
		Kind          respjson.Field
		MimeType      respjson.Field
		ModifiedAt    respjson.Field
		ParentID      respjson.Field
		SizeBytes     respjson.Field
		Source        respjson.Field
		Status        respjson.Field
		UploadHeaders respjson.Field
		UploadURL     respjson.Field
		WebURL        respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FileCreateResponse) RawJSON() string { return r.JSON.raw }
func (r *FileCreateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether the item is a file or a folder. Null when the response was built without
// that column.
type FileCreateResponseKind string

const (
	FileCreateResponseKindFile   FileCreateResponseKind = "file"
	FileCreateResponseKindFolder FileCreateResponseKind = "folder"
)

// Where the file came from. `googleDrive` for a linked Google Drive item,
// `microsoftDrive` for a linked OneDrive or SharePoint item. Null for every other
// file.
type FileCreateResponseSource string

const (
	FileCreateResponseSourceGoogleDrive    FileCreateResponseSource = "googleDrive"
	FileCreateResponseSourceMicrosoftDrive FileCreateResponseSource = "microsoftDrive"
)

// Current upload status of the file.
type FileCreateResponseStatus string

const (
	FileCreateResponseStatusPending   FileCreateResponseStatus = "PENDING"
	FileCreateResponseStatusCompleted FileCreateResponseStatus = "COMPLETED"
	FileCreateResponseStatusCancelled FileCreateResponseStatus = "CANCELLED"
	FileCreateResponseStatusExpired   FileCreateResponseStatus = "EXPIRED"
)

type FileListResponse struct {
	// Array of file objects for the current page.
	Data []FileListResponseData `json:"data" api:"required"`
	// The object type, always `"list"`.
	Object string `json:"object" api:"required"`
	// Total number of matching files.
	TotalCount int64 `json:"totalCount" api:"required"`
	// Present and true when a Drive tree was cut off at 1000 rows. `totalCount` is
	// then the cap, not the size of the tree.
	Truncated bool `json:"truncated"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Object      respjson.Field
		TotalCount  respjson.Field
		Truncated   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FileListResponse) RawJSON() string { return r.JSON.raw }
func (r *FileListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FileListResponseData struct {
	// Unique identifier for the file.
	ID string `json:"id" api:"required"`
	// When the file upload was completed.
	CompletedAt string `json:"completedAt" api:"required"`
	// When the file upload session was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// When the upload session expires. Null once completed, cancelled, or expired.
	ExpiresAt string `json:"expiresAt" api:"required"`
	// Original filename.
	Filename string `json:"filename" api:"required"`
	// Whether the item is a file or a folder. Null when the response was built without
	// that column.
	//
	// Any of "file", "folder".
	Kind string `json:"kind" api:"required"`
	// MIME type of the file.
	MimeType string `json:"mimeType" api:"required"`
	// When the storage last modified this item. Null for a non-storage file, and for a
	// storage item whose modified time has not been stored.
	ModifiedAt string `json:"modifiedAt" api:"required"`
	// The storage folder this item sits in, or null for a top-level item or a
	// non-storage file.
	ParentID string `json:"parentId" api:"required"`
	// File size in bytes.
	SizeBytes int64 `json:"sizeBytes" api:"required"`
	// Where the file came from. `googleDrive` for a linked Google Drive item,
	// `microsoftDrive` for a linked OneDrive or SharePoint item. Null for every other
	// file.
	//
	// Any of "googleDrive", "microsoftDrive".
	Source string `json:"source" api:"required"`
	// Current upload status of the file.
	//
	// Any of "PENDING", "COMPLETED", "CANCELLED", "EXPIRED".
	Status string `json:"status" api:"required"`
	// A link that opens this item in Google Drive, OneDrive or SharePoint. Null for a
	// non-storage file.
	WebURL string `json:"webUrl" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CompletedAt respjson.Field
		CreatedAt   respjson.Field
		ExpiresAt   respjson.Field
		Filename    respjson.Field
		Kind        respjson.Field
		MimeType    respjson.Field
		ModifiedAt  respjson.Field
		ParentID    respjson.Field
		SizeBytes   respjson.Field
		Source      respjson.Field
		Status      respjson.Field
		WebURL      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FileListResponseData) RawJSON() string { return r.JSON.raw }
func (r *FileListResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FileRetrieveResponse struct {
	// Unique identifier for the file.
	ID string `json:"id" api:"required"`
	// When the file upload was completed.
	CompletedAt string `json:"completedAt" api:"required"`
	// When the file upload session was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// When the upload session expires. Null once completed, cancelled, or expired.
	ExpiresAt string `json:"expiresAt" api:"required"`
	// Original filename.
	Filename string `json:"filename" api:"required"`
	// Whether the item is a file or a folder. Null when the response was built without
	// that column.
	//
	// Any of "file", "folder".
	Kind FileRetrieveResponseKind `json:"kind" api:"required"`
	// MIME type of the file.
	MimeType string `json:"mimeType" api:"required"`
	// When the storage last modified this item. Null for a non-storage file, and for a
	// storage item whose modified time has not been stored.
	ModifiedAt string `json:"modifiedAt" api:"required"`
	// The storage folder this item sits in, or null for a top-level item or a
	// non-storage file.
	ParentID string `json:"parentId" api:"required"`
	// File size in bytes.
	SizeBytes int64 `json:"sizeBytes" api:"required"`
	// Where the file came from. `googleDrive` for a linked Google Drive item,
	// `microsoftDrive` for a linked OneDrive or SharePoint item. Null for every other
	// file.
	//
	// Any of "googleDrive", "microsoftDrive".
	Source FileRetrieveResponseSource `json:"source" api:"required"`
	// Current upload status of the file.
	//
	// Any of "PENDING", "COMPLETED", "CANCELLED", "EXPIRED".
	Status FileRetrieveResponseStatus `json:"status" api:"required"`
	// A link that opens this item in Google Drive, OneDrive or SharePoint. Null for a
	// non-storage file.
	WebURL string `json:"webUrl" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CompletedAt respjson.Field
		CreatedAt   respjson.Field
		ExpiresAt   respjson.Field
		Filename    respjson.Field
		Kind        respjson.Field
		MimeType    respjson.Field
		ModifiedAt  respjson.Field
		ParentID    respjson.Field
		SizeBytes   respjson.Field
		Source      respjson.Field
		Status      respjson.Field
		WebURL      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FileRetrieveResponse) RawJSON() string { return r.JSON.raw }
func (r *FileRetrieveResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether the item is a file or a folder. Null when the response was built without
// that column.
type FileRetrieveResponseKind string

const (
	FileRetrieveResponseKindFile   FileRetrieveResponseKind = "file"
	FileRetrieveResponseKindFolder FileRetrieveResponseKind = "folder"
)

// Where the file came from. `googleDrive` for a linked Google Drive item,
// `microsoftDrive` for a linked OneDrive or SharePoint item. Null for every other
// file.
type FileRetrieveResponseSource string

const (
	FileRetrieveResponseSourceGoogleDrive    FileRetrieveResponseSource = "googleDrive"
	FileRetrieveResponseSourceMicrosoftDrive FileRetrieveResponseSource = "microsoftDrive"
)

// Current upload status of the file.
type FileRetrieveResponseStatus string

const (
	FileRetrieveResponseStatusPending   FileRetrieveResponseStatus = "PENDING"
	FileRetrieveResponseStatusCompleted FileRetrieveResponseStatus = "COMPLETED"
	FileRetrieveResponseStatusCancelled FileRetrieveResponseStatus = "CANCELLED"
	FileRetrieveResponseStatusExpired   FileRetrieveResponseStatus = "EXPIRED"
)

type FileURLResponse struct {
	// When the download URL expires.
	ExpiresAt string `json:"expiresAt" api:"required"`
	// Temporary download URL for the file.
	URL string `json:"url" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ExpiresAt   respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FileURLResponse) RawJSON() string { return r.JSON.raw }
func (r *FileURLResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FileNewParams struct {
	// Original filename.
	Filename string `json:"filename" api:"required"`
	// MIME type of the file. Must be allowed for the given purpose (if specified).
	MimeType string `json:"mimeType" api:"required"`
	// Expected file size in bytes. Maximum 512 MB.
	SizeBytes int64 `json:"sizeBytes" api:"required"`
	// Required with `purpose: "filesystem"`, and rejected with any other purpose: the
	// file path to write, such as `knowledge/workspace/sales/pricing.md` or
	// `skills/user/my-skill/SKILL.md`. Completing the upload replaces any file already
	// there, which also requires the `filesystem:update` scope. Requires the
	// `filesystem:create` scope.
	Path param.Opt[string] `json:"path,omitzero"`
	// Optional validation hint. When provided, the server enforces purpose-specific
	// MIME type and file size constraints. Use `meeting_transcript` for files that
	// will be attached to a meeting as its transcript. Use `meeting_recording` for the
	// audio or video of an uploaded meeting recording (MP4, WebM, QuickTime, MP3, M4A,
	// WAV or OGG). Use `knowledge_user` or `knowledge_workspace` to stage an upload
	// for the authenticated user or workspace. Completing the upload does not add it
	// to Knowledge; promote it separately through the agent or Knowledge workflow. Use
	// `contact_avatar` for an image that will be set as a contact photo through the
	// contact `$profilePhotoUrl` field. Use `filesystem` with `path` to place the file
	// in Knowledge or Skills when the upload completes; this needs an API key with the
	// `filesystem:create` scope selected, which a full-access key, sandbox session or
	// MCP session does not have. Only the API key that created the upload can complete
	// or read it, and file lists omit it. Not returned in responses.
	//
	// Any of "meeting_transcript", "meeting_recording", "knowledge_user",
	// "knowledge_workspace", "email_attachment", "contact_avatar", "filesystem".
	Purpose FileNewParamsPurpose `json:"purpose,omitzero"`
	paramObj
}

func (r FileNewParams) MarshalJSON() (data []byte, err error) {
	type shadow FileNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FileNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Optional validation hint. When provided, the server enforces purpose-specific
// MIME type and file size constraints. Use `meeting_transcript` for files that
// will be attached to a meeting as its transcript. Use `meeting_recording` for the
// audio or video of an uploaded meeting recording (MP4, WebM, QuickTime, MP3, M4A,
// WAV or OGG). Use `knowledge_user` or `knowledge_workspace` to stage an upload
// for the authenticated user or workspace. Completing the upload does not add it
// to Knowledge; promote it separately through the agent or Knowledge workflow. Use
// `contact_avatar` for an image that will be set as a contact photo through the
// contact `$profilePhotoUrl` field. Use `filesystem` with `path` to place the file
// in Knowledge or Skills when the upload completes; this needs an API key with the
// `filesystem:create` scope selected, which a full-access key, sandbox session or
// MCP session does not have. Only the API key that created the upload can complete
// or read it, and file lists omit it. Not returned in responses.
type FileNewParamsPurpose string

const (
	FileNewParamsPurposeMeetingTranscript  FileNewParamsPurpose = "meeting_transcript"
	FileNewParamsPurposeMeetingRecording   FileNewParamsPurpose = "meeting_recording"
	FileNewParamsPurposeKnowledgeUser      FileNewParamsPurpose = "knowledge_user"
	FileNewParamsPurposeKnowledgeWorkspace FileNewParamsPurpose = "knowledge_workspace"
	FileNewParamsPurposeEmailAttachment    FileNewParamsPurpose = "email_attachment"
	FileNewParamsPurposeContactAvatar      FileNewParamsPurpose = "contact_avatar"
	FileNewParamsPurposeFilesystem         FileNewParamsPurpose = "filesystem"
)

type FileListParams struct {
	// With `recordId` and no `parentId`, the file id of the last row on the previous
	// page. The next page is the rows after that id in kind, title, id order.
	After param.Opt[string] `query:"after,omitzero" json:"-"`
	// Maximum number of records to return. Defaults to 25, maximum 25.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Number of records to skip for pagination. Defaults to 0.
	Offset param.Opt[int64] `query:"offset,omitzero" json:"-"`
	// With `recordId`, the Drive folder whose children to list. Requires `recordId`.
	ParentID param.Opt[string] `query:"parentId,omitzero" json:"-"`
	// Public id of an account, contact, opportunity, or custom object (`acc_`, `con_`,
	// `opp_`, or `obj_`). When set, the list is that record’s Google Drive, OneDrive
	// and SharePoint tree instead of the workspace file list.
	RecordID param.Opt[string] `query:"recordId,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [FileListParams]'s query parameters as `url.Values`.
func (r FileListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type FileCancelParams struct {
	Body FileCancelParamsBody
	paramObj
}

func (r FileCancelParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.Body)
}
func (r *FileCancelParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FileCancelParamsBody struct {
	paramObj
}

func (r FileCancelParamsBody) MarshalJSON() (data []byte, err error) {
	type shadow FileCancelParamsBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FileCancelParamsBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FileCompleteParams struct {
	// Optional MD5 hex digest of the uploaded file for checksum verification.
	Md5 param.Opt[string] `json:"md5,omitzero"`
	paramObj
}

func (r FileCompleteParams) MarshalJSON() (data []byte, err error) {
	type shadow FileCompleteParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FileCompleteParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FileNewFromStorageParams struct {
	// What the file is for. `meeting_recording` for the audio or video of a meeting
	// recording (MP4, WebM, QuickTime, MP3, M4A, WAV or OGG). `meeting_transcript` for
	// a plain text or markdown transcript.
	//
	// Any of "meeting_recording", "meeting_transcript".
	Purpose FileNewFromStorageParamsPurpose `json:"purpose,omitzero" api:"required"`
	// Link to the file in Google Drive, OneDrive or SharePoint, as the storage shows
	// it or shares it.
	URL string `json:"url" api:"required"`
	paramObj
}

func (r FileNewFromStorageParams) MarshalJSON() (data []byte, err error) {
	type shadow FileNewFromStorageParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FileNewFromStorageParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// What the file is for. `meeting_recording` for the audio or video of a meeting
// recording (MP4, WebM, QuickTime, MP3, M4A, WAV or OGG). `meeting_transcript` for
// a plain text or markdown transcript.
type FileNewFromStorageParamsPurpose string

const (
	FileNewFromStorageParamsPurposeMeetingRecording  FileNewFromStorageParamsPurpose = "meeting_recording"
	FileNewFromStorageParamsPurposeMeetingTranscript FileNewFromStorageParamsPurpose = "meeting_transcript"
)
