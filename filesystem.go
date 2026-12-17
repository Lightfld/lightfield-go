// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package githubcomlightfldlightfieldgo

import (
	"context"
	"encoding/json"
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

// Knowledge and skills as one tree of fixed roots (`knowledge`, `skills`) and
// scopes (`workspace`, `user`, `system`), addressed by path. Upload with
// `POST /v1/files` and `purpose: "filesystem"`.
//
// FilesystemService contains methods and other services that help with interacting
// with the Lightfield API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewFilesystemService] method instead.
type FilesystemService struct {
	Options []option.RequestOption
}

// NewFilesystemService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewFilesystemService(opts ...option.RequestOption) (r FilesystemService) {
	r = FilesystemService{}
	r.Options = opts
	return
}

// A file returns its entry with a temporary download `url` and `expiresAt`. A
// folder lists its direct children, folders first, then by name; going deeper
// takes another request per folder. A path without a trailing `/` resolves to a
// file first, then a folder.
//
// **[Required scope](/using-the-api/scopes/):** `filesystem:read`
func (r *FilesystemService) Get(ctx context.Context, filesystemPath string, query FilesystemGetParams, opts ...option.RequestOption) (res *FilesystemRetrieveResponseUnion, err error) {
	opts = slices.Concat(r.Options, opts)
	if filesystemPath == "" {
		err = errors.New("missing required filesystemPath parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/filesystem/%s", url.PathEscape(filesystemPath))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Deletes the file, or the folder and everything below it. A folder path must end
// in `/`.
//
// **[Required scope](/using-the-api/scopes/):** `filesystem:delete`
func (r *FilesystemService) Delete(ctx context.Context, filesystemPath string, body FilesystemDeleteParams, opts ...option.RequestOption) (res *FilesystemDeleteResponseUnion, err error) {
	opts = slices.Concat(r.Options, opts)
	if filesystemPath == "" {
		err = errors.New("missing required filesystemPath parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/filesystem/%s", url.PathEscape(filesystemPath))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, body, &res, opts...)
	return res, err
}

// Lists the fixed roots, `knowledge/` and `skills/`.
//
// **[Required scope](/using-the-api/scopes/):** `filesystem:read`
func (r *FilesystemService) ListRoots(ctx context.Context, opts ...option.RequestOption) (res *FilesystemListRootsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/filesystem"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Moves the file or folder to `path`. A folder moves its whole subtree, and its
// path must end in `/`. Not atomic: each file is copied, then deleted, and files
// that failed are listed in `failed`. A destination file or folder that already
// exists returns `409`.
//
// **[Required scope](/using-the-api/scopes/):** `filesystem:update`
func (r *FilesystemService) Move(ctx context.Context, filesystemPath string, body FilesystemMoveParams, opts ...option.RequestOption) (res *FilesystemMoveResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if filesystemPath == "" {
		err = errors.New("missing required filesystemPath parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/filesystem/%s", url.PathEscape(filesystemPath))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// FilesystemDeleteResponseUnion contains all possible properties and values from
// [FilesystemDeleteResponseObject], [FilesystemDeleteResponseObject2].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type FilesystemDeleteResponseUnion struct {
	Kind string `json:"kind"`
	Path string `json:"path"`
	// This field is from variant [FilesystemDeleteResponseObject2].
	Deleted int64 `json:"deleted"`
	// This field is from variant [FilesystemDeleteResponseObject2].
	Failed []string `json:"failed"`
	JSON   struct {
		Kind    respjson.Field
		Path    respjson.Field
		Deleted respjson.Field
		Failed  respjson.Field
		raw     string
	} `json:"-"`
}

func (u FilesystemDeleteResponseUnion) AsFilesystemDeleteResponseObject() (v FilesystemDeleteResponseObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FilesystemDeleteResponseUnion) AsFilesystemDeleteResponseObject2() (v FilesystemDeleteResponseObject2) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u FilesystemDeleteResponseUnion) RawJSON() string { return u.JSON.raw }

func (r *FilesystemDeleteResponseUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FilesystemDeleteResponseObject struct {
	// Any of "file".
	Kind string `json:"kind" api:"required"`
	Path string `json:"path" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Kind        respjson.Field
		Path        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FilesystemDeleteResponseObject) RawJSON() string { return r.JSON.raw }
func (r *FilesystemDeleteResponseObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FilesystemDeleteResponseObject2 struct {
	// How many files were deleted.
	Deleted int64 `json:"deleted" api:"required"`
	// Paths that could not be deleted.
	Failed []string `json:"failed" api:"required"`
	// Any of "folder".
	Kind string `json:"kind" api:"required"`
	Path string `json:"path" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Deleted     respjson.Field
		Failed      respjson.Field
		Kind        respjson.Field
		Path        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FilesystemDeleteResponseObject2) RawJSON() string { return r.JSON.raw }
func (r *FilesystemDeleteResponseObject2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FilesystemListRootsResponse struct {
	Data []FilesystemListRootsResponseData `json:"data" api:"required"`
	// Pass as `cursor` for the next page. Null on the last page.
	NextCursor string `json:"nextCursor" api:"required"`
	// Any of "list".
	Object FilesystemListRootsResponseObject `json:"object" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		NextCursor  respjson.Field
		Object      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FilesystemListRootsResponse) RawJSON() string { return r.JSON.raw }
func (r *FilesystemListRootsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FilesystemListRootsResponseData struct {
	// Opaque; changes whenever the content changes. Null for a folder.
	Etag string `json:"etag" api:"required"`
	// Any of "file", "folder".
	Kind string `json:"kind" api:"required"`
	// When the file last changed. Null for a folder.
	ModifiedAt string `json:"modifiedAt" api:"required"`
	// Full path; a folder ends in `/`.
	Path string `json:"path" api:"required"`
	// Null for a folder.
	SizeBytes int64 `json:"sizeBytes" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Etag        respjson.Field
		Kind        respjson.Field
		ModifiedAt  respjson.Field
		Path        respjson.Field
		SizeBytes   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FilesystemListRootsResponseData) RawJSON() string { return r.JSON.raw }
func (r *FilesystemListRootsResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FilesystemListRootsResponseObject string

const (
	FilesystemListRootsResponseObjectList FilesystemListRootsResponseObject = "list"
)

type FilesystemMoveResponse struct {
	// Opaque; changes whenever the content changes. Null for a folder.
	Etag string `json:"etag" api:"required"`
	// Source paths that did not move.
	Failed []string `json:"failed" api:"required"`
	// Any of "file", "folder".
	Kind FilesystemMoveResponseKind `json:"kind" api:"required"`
	// When the file last changed. Null for a folder.
	ModifiedAt string `json:"modifiedAt" api:"required"`
	// Full path; a folder ends in `/`.
	Path string `json:"path" api:"required"`
	// Null for a folder.
	SizeBytes int64 `json:"sizeBytes" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Etag        respjson.Field
		Failed      respjson.Field
		Kind        respjson.Field
		ModifiedAt  respjson.Field
		Path        respjson.Field
		SizeBytes   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FilesystemMoveResponse) RawJSON() string { return r.JSON.raw }
func (r *FilesystemMoveResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FilesystemMoveResponseKind string

const (
	FilesystemMoveResponseKindFile   FilesystemMoveResponseKind = "file"
	FilesystemMoveResponseKindFolder FilesystemMoveResponseKind = "folder"
)

// FilesystemRetrieveResponseUnion contains all possible properties and values from
// [FilesystemRetrieveResponseObject], [FilesystemRetrieveResponseObject2].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type FilesystemRetrieveResponseUnion struct {
	// This field is from variant [FilesystemRetrieveResponseObject].
	Etag string `json:"etag"`
	// This field is from variant [FilesystemRetrieveResponseObject].
	ExpiresAt string `json:"expiresAt"`
	// This field is from variant [FilesystemRetrieveResponseObject].
	Kind string `json:"kind"`
	// This field is from variant [FilesystemRetrieveResponseObject].
	ModifiedAt string `json:"modifiedAt"`
	// This field is from variant [FilesystemRetrieveResponseObject].
	Path string `json:"path"`
	// This field is from variant [FilesystemRetrieveResponseObject].
	SizeBytes int64 `json:"sizeBytes"`
	// This field is from variant [FilesystemRetrieveResponseObject].
	URL string `json:"url"`
	// This field is from variant [FilesystemRetrieveResponseObject2].
	Data []FilesystemRetrieveResponseObject2Data `json:"data"`
	// This field is from variant [FilesystemRetrieveResponseObject2].
	NextCursor string `json:"nextCursor"`
	// This field is from variant [FilesystemRetrieveResponseObject2].
	Object string `json:"object"`
	JSON   struct {
		Etag       respjson.Field
		ExpiresAt  respjson.Field
		Kind       respjson.Field
		ModifiedAt respjson.Field
		Path       respjson.Field
		SizeBytes  respjson.Field
		URL        respjson.Field
		Data       respjson.Field
		NextCursor respjson.Field
		Object     respjson.Field
		raw        string
	} `json:"-"`
}

func (u FilesystemRetrieveResponseUnion) AsFilesystemRetrieveResponseObject() (v FilesystemRetrieveResponseObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FilesystemRetrieveResponseUnion) AsFilesystemRetrieveResponseObject2() (v FilesystemRetrieveResponseObject2) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u FilesystemRetrieveResponseUnion) RawJSON() string { return u.JSON.raw }

func (r *FilesystemRetrieveResponseUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FilesystemRetrieveResponseObject struct {
	// Opaque; changes whenever the content changes. Null for a folder.
	Etag string `json:"etag" api:"required"`
	// When the download URL expires.
	ExpiresAt string `json:"expiresAt" api:"required"`
	// Any of "file".
	Kind string `json:"kind" api:"required"`
	// When the file last changed. Null for a folder.
	ModifiedAt string `json:"modifiedAt" api:"required"`
	// Full path; a folder ends in `/`.
	Path string `json:"path" api:"required"`
	// Null for a folder.
	SizeBytes int64 `json:"sizeBytes" api:"required"`
	// Temporary download URL for the file.
	URL string `json:"url" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Etag        respjson.Field
		ExpiresAt   respjson.Field
		Kind        respjson.Field
		ModifiedAt  respjson.Field
		Path        respjson.Field
		SizeBytes   respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FilesystemRetrieveResponseObject) RawJSON() string { return r.JSON.raw }
func (r *FilesystemRetrieveResponseObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FilesystemRetrieveResponseObject2 struct {
	Data []FilesystemRetrieveResponseObject2Data `json:"data" api:"required"`
	// Pass as `cursor` for the next page. Null on the last page.
	NextCursor string `json:"nextCursor" api:"required"`
	// Any of "list".
	Object string `json:"object" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		NextCursor  respjson.Field
		Object      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FilesystemRetrieveResponseObject2) RawJSON() string { return r.JSON.raw }
func (r *FilesystemRetrieveResponseObject2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FilesystemRetrieveResponseObject2Data struct {
	// Opaque; changes whenever the content changes. Null for a folder.
	Etag string `json:"etag" api:"required"`
	// Any of "file", "folder".
	Kind string `json:"kind" api:"required"`
	// When the file last changed. Null for a folder.
	ModifiedAt string `json:"modifiedAt" api:"required"`
	// Full path; a folder ends in `/`.
	Path string `json:"path" api:"required"`
	// Null for a folder.
	SizeBytes int64 `json:"sizeBytes" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Etag        respjson.Field
		Kind        respjson.Field
		ModifiedAt  respjson.Field
		Path        respjson.Field
		SizeBytes   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FilesystemRetrieveResponseObject2Data) RawJSON() string { return r.JSON.raw }
func (r *FilesystemRetrieveResponseObject2Data) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FilesystemGetParams struct {
	// Folder listings only. `nextCursor` from the previous page.
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	// Folder listings only. Defaults to 100, maximum 1000.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [FilesystemGetParams]'s query parameters as `url.Values`.
func (r FilesystemGetParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type FilesystemDeleteParams struct {
	Body FilesystemDeleteParamsBody
	paramObj
}

func (r FilesystemDeleteParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.Body)
}
func (r *FilesystemDeleteParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FilesystemDeleteParamsBody struct {
	paramObj
}

func (r FilesystemDeleteParamsBody) MarshalJSON() (data []byte, err error) {
	type shadow FilesystemDeleteParamsBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FilesystemDeleteParamsBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FilesystemMoveParams struct {
	// The new path, such as `knowledge/workspace/2027/pricing.md`.
	Path string `json:"path" api:"required"`
	paramObj
}

func (r FilesystemMoveParams) MarshalJSON() (data []byte, err error) {
	type shadow FilesystemMoveParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FilesystemMoveParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
