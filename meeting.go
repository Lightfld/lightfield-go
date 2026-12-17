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
	"time"

	"github.com/Lightfld/lightfield-go/internal/apijson"
	"github.com/Lightfld/lightfield-go/internal/apiquery"
	shimjson "github.com/Lightfld/lightfield-go/internal/encoding/json"
	"github.com/Lightfld/lightfield-go/internal/requestconfig"
	"github.com/Lightfld/lightfield-go/option"
	"github.com/Lightfld/lightfield-go/packages/param"
	"github.com/Lightfld/lightfield-go/packages/respjson"
)

// Meetings represent synced or manually created interactions in Lightfield. Read
// responses are privacy-aware and may be redacted based on the caller. For
// transcript uploads and attachment flows, see
// <u>[Uploading meeting transcripts](/using-the-api/uploading-meeting-transcripts/)</u>.
//
// MeetingService contains methods and other services that help with interacting
// with the Lightfield API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewMeetingService] method instead.
type MeetingService struct {
	Options []option.RequestOption
}

// NewMeetingService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewMeetingService(opts ...option.RequestOption) (r MeetingService) {
	r = MeetingService{}
	r.Options = opts
	return
}

// Creates a new meeting record. This endpoint only supports creation of meetings
// in the past. The `$title`, `$startDate`, and `$endDate` fields are required.
// Only the `$transcript` relationship is writable on create; all other meeting
// relationships are system-managed. The `$account` and `$opportunity`
// relationships are read-only and are derived from the meeting's `$contact`
// attendees and the accounts/opportunities those contacts belong to. They are left
// out when `accessLevel` is `METADATA`, as in the Lightfield app. A custom
// object's `$obj-<type>-meeting` relationship, to the records those contacts are
// linked to through a relationship that forwards synced activity, is read-only and
// left out at `METADATA` in the same way. At `METADATA`, the response also names
// no attendee: `$title` is a neutral "Private meeting", and `$attendeeEmails`,
// `$organizerEmail`, `$manuallyAddedAttendeeEmails`,
// `$manuallyRemovedAttendeeEmails` and the `$contact` and `$member` relationships
// are left out. The response is privacy-aware and includes a read-only
// `accessLevel`. See
// <u>[Uploading meeting transcripts](/using-the-api/uploading-meeting-transcripts/)</u>
// for the full file upload and transcript attachment flow.
//
// Supports idempotency via the `Idempotency-Key` header.
//
// **[Required scope](/using-the-api/scopes/):** `meetings:create`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *MeetingService) New(ctx context.Context, body MeetingNewParams, opts ...option.RequestOption) (res *MeetingCreateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/meetings"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieves a single meeting by its ID. `$transcript` is the file ID of the
// canonical transcript. `$transcripts` lists the file ID of every transcript on
// the meeting. `$note` lists the note IDs attached to the meeting. The `$account`
// and `$opportunity` relationships are read-only and are derived from the
// meeting's `$contact` attendees and the accounts/opportunities those contacts
// belong to. They are left out when `accessLevel` is `METADATA`, as in the
// Lightfield app. A custom object's `$obj-<type>-meeting` relationship, to the
// records those contacts are linked to through a relationship that forwards synced
// activity, is read-only and left out at `METADATA` in the same way. At
// `METADATA`, the response also names no attendee: `$title` is a neutral "Private
// meeting", and `$attendeeEmails`, `$organizerEmail`,
// `$manuallyAddedAttendeeEmails`, `$manuallyRemovedAttendeeEmails` and the
// `$contact` and `$member` relationships are left out. Meeting fields and
// transcript visibility are redacted based on the caller-specific privacy
// resolution, and the response includes a read-only `accessLevel`.
//
// **[Required scope](/using-the-api/scopes/):** `meetings:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Read
func (r *MeetingService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *MeetingRetrieveResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/meetings/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Updates an existing meeting by ID. Only included fields and relationships are
// modified.
//
// Only `fields.$privacySetting`, `fields.$attendeeEmails`, `fields.$meetingPrep`,
// `fields.$postMeetingSummary`, `relationships.$transcript.replace` and
// `relationships.$transcript.remove` are writable. Prep and summary accept
// Markdown. Regeneration as new activity arrives replaces edits; null or an empty
// string clears the value until regeneration. `$attendeeEmails` replaces the full
// attendee list and only works on meetings that have ended. Adding an address on
// the workspace blocklist or a teammate's do-not-track list hides the meeting
// after the next sync, and only an admin can bring it back by removing the
// blocklist entry; the response lists manual changes in the read-only
// `$manuallyAddedAttendeeEmails` and `$manuallyRemovedAttendeeEmails`.
// `$transcript` is the file ID of the canonical transcript. `$transcripts` lists
// the file ID of every transcript on the meeting. Use `$transcript.replace` to
// make that file canonical. A file that is not already on the meeting is attached
// first. Use `$transcript.remove` with the file ID of an uploaded transcript to
// delete it, with its file and its summary; this cannot be undone. If it was the
// canonical transcript, the next transcript in `$transcripts` takes its place and
// the meeting summary is regenerated; if it was the last one, the meeting summary
// is cleared. Transcripts from a recorder or an integration such as Gong or
// Granola cannot be removed. Clearing `$transcript` is not supported. The
// `$account` and `$opportunity` relationships are read-only and are derived from
// the meeting's `$contact` attendees and the accounts/opportunities those contacts
// belong to. They are left out when `accessLevel` is `METADATA`, as in the
// Lightfield app. A custom object's `$obj-<type>-meeting` relationship, to the
// records those contacts are linked to through a relationship that forwards synced
// activity, is read-only and left out at `METADATA` in the same way. At
// `METADATA`, the response also names no attendee: `$title` is a neutral "Private
// meeting", and `$attendeeEmails`, `$organizerEmail`,
// `$manuallyAddedAttendeeEmails`, `$manuallyRemovedAttendeeEmails` and the
// `$contact` and `$member` relationships are left out. The response is
// privacy-aware and includes a read-only `accessLevel`. See
// <u>[Uploading meeting transcripts](/using-the-api/uploading-meeting-transcripts/)</u>
// for the full file upload and transcript attachment flow.
//
// Supports idempotency via the `Idempotency-Key` header.
//
// **[Required scope](/using-the-api/scopes/):** `meetings:update`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *MeetingService) Update(ctx context.Context, id string, body MeetingUpdateParams, opts ...option.RequestOption) (res *MeetingUpdateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/meetings/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Returns a paginated list of meetings. Results are sorted by when the record was
// created in Lightfield (`createdAt`), newest first. This is not the meeting start
// time. Use `offset` and `limit` to paginate through results. Each meeting is
// privacy-filtered per caller, includes a read-only `accessLevel`, and may redact
// transcript or content fields based on the caller-specific privacy resolution.
// The `$account` and `$opportunity` relationships are read-only and are derived
// from the meeting's `$contact` attendees and the accounts/opportunities those
// contacts belong to. They are left out when `accessLevel` is `METADATA`, as in
// the Lightfield app. A custom object's `$obj-<type>-meeting` relationship, to the
// records those contacts are linked to through a relationship that forwards synced
// activity, is read-only and left out at `METADATA` in the same way. At
// `METADATA`, the response also names no attendee: `$title` is a neutral "Private
// meeting", and `$attendeeEmails`, `$organizerEmail`,
// `$manuallyAddedAttendeeEmails`, `$manuallyRemovedAttendeeEmails` and the
// `$contact` and `$member` relationships are left out. A filter on
// `$attendeeEmails` matches only meetings the caller can read in full, so it never
// lists a `METADATA` meeting. As in the Lightfield app, a meeting is listed only
// when it is internal-only or linked to an account or an active contact; this
// applies to every caller, including admins and workspace API keys. Pass
// `status=trashed` to list meetings currently in the trash instead of live
// records. Listing trashed records additionally requires the `meetings:restore`
// scope. See <u>[List endpoints](/using-the-api/list-endpoints/)</u> for more
// information about pagination.
//
// **[Required scope](/using-the-api/scopes/):** `meetings:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Search
func (r *MeetingService) List(ctx context.Context, query MeetingListParams, opts ...option.RequestOption) (res *MeetingListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/meetings"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Moves a meeting to the trash. The meeting is soft-deleted and may be restored
// from the Lightfield UI. Only callers who can edit the meeting (meeting
// participants or workspace admins) may delete it. Calling delete on a meeting
// that is already trashed returns a 404.
//
// **[Required scope](/using-the-api/scopes/):** `meetings:delete`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *MeetingService) Delete(ctx context.Context, id string, body MeetingDeleteParams, opts ...option.RequestOption) (res *MeetingDeleteResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/meetings/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, body, &res, opts...)
	return res, err
}

// A recording is one session of the meeting: its transcript and, when there is
// one, its audio or video. Recordings come from the Lightfield notetaker, Gong,
// Granola, or an upload. Only uploaded recordings can be created or given media
// through the API. Creates an uploaded recording from files already uploaded
// through `POST /v1/files`: a transcript (purpose `meeting_transcript`, required)
// and optionally its audio or video (purpose `meeting_recording`). Both files
// attach in one write, so a failed request attaches neither. Media can also be
// added later by updating the recording. Sending a transcript file that is already
// on the meeting returns that recording. Only meeting participants and workspace
// owners may upload.
//
// Supports idempotency via the `Idempotency-Key` header.
//
// **[Required scope](/using-the-api/scopes/):** `meetings:update`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *MeetingService) NewRecording(ctx context.Context, id string, body MeetingNewRecordingParams, opts ...option.RequestOption) (res *MeetingCreateRecordingResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/meetings/%s/recordings", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Returns the schema for the field and relationship definitions available on
// meetings. Useful for understanding the shape of meeting data before creating or
// updating records. See
// <u>[Fields and relationships](/using-the-api/fields-and-relationships/)</u> for
// more details.
//
// **[Required scope](/using-the-api/scopes/):** `meetings:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Read
func (r *MeetingService) Definitions(ctx context.Context, query MeetingDefinitionsParams, opts ...option.RequestOption) (res *MeetingDefinitionsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/meetings/definitions"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// A recording is one session of the meeting: its transcript and, when there is
// one, its audio or video. Recordings come from the Lightfield notetaker, Gong,
// Granola, or an upload. Only uploaded recordings can be created or given media
// through the API. Returns every recording on the meeting without media URLs;
// retrieve a single recording for its media. Requires full access to the meeting;
// a caller who sees only its metadata gets a 403.
//
// **[Required scope](/using-the-api/scopes/):** `meetings:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Read
func (r *MeetingService) ListRecordings(ctx context.Context, id string, opts ...option.RequestOption) (res *MeetingListRecordingsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/meetings/%s/recordings", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Restores a trashed meeting, bringing it back to active. Find trashed meetings
// via `GET /v1/meetings?status=trashed`.
//
// Calling restore on a meeting that is not trashed is a no-op and returns the
// existing record.
//
// **[Required scope](/using-the-api/scopes/):** `meetings:restore`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *MeetingService) Restore(ctx context.Context, id string, body MeetingRestoreParams, opts ...option.RequestOption) (res *MeetingRestoreResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/meetings/%s/restore", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// A recording is one session of the meeting: its transcript and, when there is
// one, its audio or video. Recordings come from the Lightfield notetaker, Gong,
// Granola, or an upload. Only uploaded recordings can be created or given media
// through the API. Returns the recording with a short-lived `media.url` for its
// audio or video. For notetaker and Gong recordings the URL is fetched from the
// provider on each call. Requires full access to the meeting; a caller who sees
// only its metadata gets a 403.
//
// **[Required scope](/using-the-api/scopes/):** `meetings:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Read
func (r *MeetingService) GetRecording(ctx context.Context, recordingID string, query MeetingGetRecordingParams, opts ...option.RequestOption) (res *MeetingRetrieveRecordingResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if query.ID == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if recordingID == "" {
		err = errors.New("missing required recordingId parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/meetings/%s/recordings/%s", url.PathEscape(query.ID), url.PathEscape(recordingID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// A recording is one session of the meeting: its transcript and, when there is
// one, its audio or video. Recordings come from the Lightfield notetaker, Gong,
// Granola, or an upload. Only uploaded recordings can be created or given media
// through the API. Changes only what is sent. `isCanonical: true` makes the
// recording the meeting primary, for any provider. `mediaFileId` adds or replaces
// the audio or video of an uploaded recording; a replaced file is deleted.
// Notetaker, Gong and Granola recordings cannot be given media. Only meeting
// participants and workspace owners may update.
//
// Supports idempotency via the `Idempotency-Key` header.
//
// **[Required scope](/using-the-api/scopes/):** `meetings:update`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *MeetingService) UpdateRecording(ctx context.Context, recordingID string, params MeetingUpdateRecordingParams, opts ...option.RequestOption) (res *MeetingUpdateRecordingResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.ID == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if recordingID == "" {
		err = errors.New("missing required recordingId parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/meetings/%s/recordings/%s", url.PathEscape(params.ID), url.PathEscape(recordingID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

type MeetingCreateRecordingResponse struct {
	// Unique identifier of the recording.
	ID string `json:"id" api:"required"`
	// Whether this is the meeting's primary recording, the one summaries and
	// `$transcript` use.
	IsCanonical bool `json:"isCanonical" api:"required"`
	// Playable audio or video. Null when the recording has none, such as a Granola
	// note, a private Gong call, a failed notetaker recording or an upload without
	// media.
	Media MeetingCreateRecordingResponseMedia `json:"media" api:"required"`
	// Where the recording came from: `RECALL` (Lightfield notetaker), `GONG`,
	// `GRANOLA`, or `UPLOAD`.
	//
	// Any of "RECALL", "GONG", "GRANOLA", "UPLOAD".
	Provider MeetingCreateRecordingResponseProvider `json:"provider" api:"required"`
	// When the provider recorded it, in ISO 8601. Null if unknown.
	RecordedAt string `json:"recordedAt" api:"required"`
	// Display name of who recorded or uploaded it. Not a member reference.
	RecordedBy string `json:"recordedBy" api:"required"`
	// The transcript text file. Null for older notetaker recordings.
	Transcript MeetingCreateRecordingResponseTranscript `json:"transcript" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		IsCanonical respjson.Field
		Media       respjson.Field
		Provider    respjson.Field
		RecordedAt  respjson.Field
		RecordedBy  respjson.Field
		Transcript  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingCreateRecordingResponse) RawJSON() string { return r.JSON.raw }
func (r *MeetingCreateRecordingResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Playable audio or video. Null when the recording has none, such as a Granola
// note, a private Gong call, a failed notetaker recording or an upload without
// media.
type MeetingCreateRecordingResponseMedia struct {
	// MIME type of the media, when known.
	MimeType string `json:"mimeType" api:"required"`
	// Short-lived download URL for the audio or video. Anyone with the URL can
	// download it until it expires, so fetch it again when needed rather than storing
	// it.
	URL string `json:"url" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		MimeType    respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingCreateRecordingResponseMedia) RawJSON() string { return r.JSON.raw }
func (r *MeetingCreateRecordingResponseMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Where the recording came from: `RECALL` (Lightfield notetaker), `GONG`,
// `GRANOLA`, or `UPLOAD`.
type MeetingCreateRecordingResponseProvider string

const (
	MeetingCreateRecordingResponseProviderRecall  MeetingCreateRecordingResponseProvider = "RECALL"
	MeetingCreateRecordingResponseProviderGong    MeetingCreateRecordingResponseProvider = "GONG"
	MeetingCreateRecordingResponseProviderGranola MeetingCreateRecordingResponseProvider = "GRANOLA"
	MeetingCreateRecordingResponseProviderUpload  MeetingCreateRecordingResponseProvider = "UPLOAD"
)

// The transcript text file. Null for older notetaker recordings.
type MeetingCreateRecordingResponseTranscript struct {
	// File ID of the transcript. Read its text through `GET /v1/files/{id}/url`.
	FileID string `json:"fileId" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FileID      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingCreateRecordingResponseTranscript) RawJSON() string { return r.JSON.raw }
func (r *MeetingCreateRecordingResponseTranscript) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingCreateResponse struct {
	// Unique identifier for the entity.
	ID string `json:"id" api:"required"`
	// The caller's resolved access level for this meeting.
	//
	// Any of "FULL", "METADATA".
	AccessLevel MeetingCreateResponseAccessLevel `json:"accessLevel" api:"required"`
	// ISO 8601 timestamp of when the entity was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Map of field names to their typed values. System fields are prefixed with `$`
	// (e.g. `$name`, `$email`); custom attributes use their bare slug.
	Fields map[string]MeetingCreateResponseField `json:"fields" api:"required"`
	// URL to view the entity in the Lightfield web app, or null.
	HTTPLink string `json:"httpLink" api:"required"`
	// Always `meeting`.
	//
	// Any of "meeting".
	ObjectType MeetingCreateResponseObjectType `json:"objectType" api:"required"`
	// Map of relationship names to their associated entities. System relationships are
	// prefixed with `$` (e.g. `$owner`, `$contact`). A self-referential relationship
	// keeps its merged values and includes optional directional values. List filters
	// select the current record's role with `:asSource` or `:asDestination`, for
	// example `?parent:asSource[contains]=account_id`.
	Relationships map[string]MeetingCreateResponseRelationship `json:"relationships" api:"required"`
	// ISO 8601 timestamp of when the entity was last updated, or null.
	UpdatedAt string `json:"updatedAt" api:"required"`
	// External identifier for the entity, or null if unset.
	ExternalID string `json:"externalId" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID            respjson.Field
		AccessLevel   respjson.Field
		CreatedAt     respjson.Field
		Fields        respjson.Field
		HTTPLink      respjson.Field
		ObjectType    respjson.Field
		Relationships respjson.Field
		UpdatedAt     respjson.Field
		ExternalID    respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingCreateResponse) RawJSON() string { return r.JSON.raw }
func (r *MeetingCreateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The caller's resolved access level for this meeting.
type MeetingCreateResponseAccessLevel string

const (
	MeetingCreateResponseAccessLevelFull     MeetingCreateResponseAccessLevel = "FULL"
	MeetingCreateResponseAccessLevelMetadata MeetingCreateResponseAccessLevel = "METADATA"
)

type MeetingCreateResponseField struct {
	// The field value, or null if unset.
	Value MeetingCreateResponseFieldValueUnion `json:"value" api:"required"`
	// The data type of the field.
	//
	// Any of "ADDRESS", "CHECKBOX", "CURRENCY", "DATE", "DATETIME", "EMAIL",
	// "FULL_NAME", "MARKDOWN", "MULTI_SELECT", "NUMBER", "SINGLE_SELECT",
	// "SOCIAL_HANDLE", "TELEPHONE", "TEXT", "URL", "HTML".
	ValueType string `json:"valueType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Value       respjson.Field
		ValueType   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingCreateResponseField) RawJSON() string { return r.JSON.raw }
func (r *MeetingCreateResponseField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// MeetingCreateResponseFieldValueUnion contains all possible properties and values
// from [string], [float64], [bool], [[]string],
// [MeetingCreateResponseFieldValueAddress],
// [MeetingCreateResponseFieldValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type MeetingCreateResponseFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [MeetingCreateResponseFieldValueAddress].
	City string `json:"city"`
	// This field is from variant [MeetingCreateResponseFieldValueAddress].
	Country string `json:"country"`
	// This field is from variant [MeetingCreateResponseFieldValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [MeetingCreateResponseFieldValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [MeetingCreateResponseFieldValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [MeetingCreateResponseFieldValueAddress].
	State string `json:"state"`
	// This field is from variant [MeetingCreateResponseFieldValueAddress].
	Street string `json:"street"`
	// This field is from variant [MeetingCreateResponseFieldValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [MeetingCreateResponseFieldValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [MeetingCreateResponseFieldValueFullName].
	LastName string `json:"lastName"`
	JSON     struct {
		OfString      respjson.Field
		OfFloat       respjson.Field
		OfBool        respjson.Field
		OfStringArray respjson.Field
		City          respjson.Field
		Country       respjson.Field
		Latitude      respjson.Field
		Longitude     respjson.Field
		PostalCode    respjson.Field
		State         respjson.Field
		Street        respjson.Field
		Street2       respjson.Field
		FirstName     respjson.Field
		LastName      respjson.Field
		raw           string
	} `json:"-"`
}

func (u MeetingCreateResponseFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MeetingCreateResponseFieldValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MeetingCreateResponseFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MeetingCreateResponseFieldValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MeetingCreateResponseFieldValueUnion) AsAddress() (v MeetingCreateResponseFieldValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MeetingCreateResponseFieldValueUnion) AsFullName() (v MeetingCreateResponseFieldValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u MeetingCreateResponseFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *MeetingCreateResponseFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingCreateResponseFieldValueAddress struct {
	// City name.
	City string `json:"city" api:"nullable"`
	// 2-letter ISO 3166-1 alpha-2 country code.
	Country string `json:"country" api:"nullable"`
	// Latitude coordinate.
	Latitude float64 `json:"latitude" api:"nullable"`
	// Longitude coordinate.
	Longitude float64 `json:"longitude" api:"nullable"`
	// Postal or ZIP code.
	PostalCode string `json:"postalCode" api:"nullable"`
	// State or province.
	State string `json:"state" api:"nullable"`
	// Street address line 1.
	Street string `json:"street" api:"nullable"`
	// Street address line 2.
	Street2 string `json:"street2" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		City        respjson.Field
		Country     respjson.Field
		Latitude    respjson.Field
		Longitude   respjson.Field
		PostalCode  respjson.Field
		State       respjson.Field
		Street      respjson.Field
		Street2     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingCreateResponseFieldValueAddress) RawJSON() string { return r.JSON.raw }
func (r *MeetingCreateResponseFieldValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingCreateResponseFieldValueFullName struct {
	// The contact's first name.
	FirstName string `json:"firstName" api:"nullable"`
	// The contact's last name.
	LastName string `json:"lastName" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FirstName   respjson.Field
		LastName    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingCreateResponseFieldValueFullName) RawJSON() string { return r.JSON.raw }
func (r *MeetingCreateResponseFieldValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Always `meeting`.
type MeetingCreateResponseObjectType string

const (
	MeetingCreateResponseObjectTypeMeeting MeetingCreateResponseObjectType = "meeting"
)

type MeetingCreateResponseRelationship struct {
	// Whether the relationship is `has_one` or `has_many`.
	Cardinality string `json:"cardinality" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// IDs of the related entities.
	Values []string `json:"values" api:"required"`
	// Directional values for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions MeetingCreateResponseRelationshipDirections `json:"directions"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cardinality respjson.Field
		ObjectType  respjson.Field
		Values      respjson.Field
		Directions  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingCreateResponseRelationship) RawJSON() string { return r.JSON.raw }
func (r *MeetingCreateResponseRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional values for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type MeetingCreateResponseRelationshipDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination MeetingCreateResponseRelationshipDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource MeetingCreateResponseRelationshipDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingCreateResponseRelationshipDirections) RawJSON() string { return r.JSON.raw }
func (r *MeetingCreateResponseRelationshipDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type MeetingCreateResponseRelationshipDirectionsAsDestination struct {
	// Whether this endpoint direction is `HAS_ONE` or `HAS_MANY`.
	//
	// Any of "HAS_ONE", "HAS_MANY".
	Cardinality string `json:"cardinality" api:"required"`
	// IDs of the related entities in this direction.
	Values []string `json:"values" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cardinality respjson.Field
		Values      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingCreateResponseRelationshipDirectionsAsDestination) RawJSON() string { return r.JSON.raw }
func (r *MeetingCreateResponseRelationshipDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type MeetingCreateResponseRelationshipDirectionsAsSource struct {
	// Whether this endpoint direction is `HAS_ONE` or `HAS_MANY`.
	//
	// Any of "HAS_ONE", "HAS_MANY".
	Cardinality string `json:"cardinality" api:"required"`
	// IDs of the related entities in this direction.
	Values []string `json:"values" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cardinality respjson.Field
		Values      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingCreateResponseRelationshipDirectionsAsSource) RawJSON() string { return r.JSON.raw }
func (r *MeetingCreateResponseRelationshipDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingDefinitionsResponse struct {
	// Map of field keys to their definitions, including both system and custom fields.
	FieldDefinitions map[string]MeetingDefinitionsResponseFieldDefinition `json:"fieldDefinitions" api:"required"`
	// The object type these definitions belong to (e.g. `account`).
	ObjectType string `json:"objectType" api:"required"`
	// Map of relationship keys to their definitions. Self-referential relationships
	// include optional directional metadata on the bare definition.
	RelationshipDefinitions map[string]MeetingDefinitionsResponseRelationshipDefinition `json:"relationshipDefinitions" api:"required"`
	// Map of relationship group keys to their definitions. A group collects
	// relationships between the same two object types, such as the roles a contact can
	// hold on an opportunity. Relationships name their group with `groupKey`.
	RelationshipGroupDefinitions map[string]MeetingDefinitionsResponseRelationshipGroupDefinition `json:"relationshipGroupDefinitions" api:"required"`
	// Map of rule keys to the validation rules records of this object type must meet.
	// Required fields are listed as `required` on the field instead. Absent when
	// validation rules are not available for the object type.
	ValidationRules map[string]MeetingDefinitionsResponseValidationRule `json:"validationRules"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FieldDefinitions             respjson.Field
		ObjectType                   respjson.Field
		RelationshipDefinitions      respjson.Field
		RelationshipGroupDefinitions respjson.Field
		ValidationRules              respjson.Field
		ExtraFields                  map[string]respjson.Field
		raw                          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingDefinitionsResponse) RawJSON() string { return r.JSON.raw }
func (r *MeetingDefinitionsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingDefinitionsResponseFieldDefinition struct {
	// Whether the field definition is archived.
	Archived bool `json:"archived" api:"required"`
	// When the field definition was archived, or null if active.
	ArchivedAt time.Time `json:"archivedAt" api:"required" format:"date-time"`
	// Description of the field, or null.
	Description string `json:"description" api:"required"`
	// Human-readable display name of the field.
	Label string `json:"label" api:"required"`
	// Type-specific configuration (e.g. select options, currency code). A key the
	// field type does not support is absent; a supported key with nothing set is null.
	TypeConfiguration MeetingDefinitionsResponseFieldDefinitionTypeConfiguration `json:"typeConfiguration" api:"required"`
	// Data type of the field.
	//
	// Any of "ADDRESS", "CHECKBOX", "CURRENCY", "DATE", "DATETIME", "EMAIL",
	// "FULL_NAME", "MARKDOWN", "MULTI_SELECT", "NUMBER", "SINGLE_SELECT",
	// "SOCIAL_HANDLE", "TELEPHONE", "TEXT", "URL", "HTML".
	ValueType string `json:"valueType" api:"required"`
	// Unique identifier of the field definition.
	ID string `json:"id"`
	// Whether AI fills this field automatically (`ON`), only suggests values
	// (`SUGGEST`), or leaves it alone (`OFF`). Absent on built-in fields that have no
	// `id`.
	//
	// Any of "ON", "OFF", "SUGGEST".
	AIFillable string `json:"aiFillable"`
	// Instructions AI follows when filling this field, or null when none are set.
	// Absent on built-in fields that have no `id`.
	AIFillablePrompt string `json:"aiFillablePrompt" api:"nullable"`
	// Formula a calculated field evaluates, with fields and relationships referenced
	// by key. Null for fields that are not calculated. Absent on built-in fields that
	// have no `id`.
	Formula string `json:"formula" api:"nullable"`
	// `true` for fields that are not writable via the API (e.g. AI-generated
	// summaries, calculated fields). `false` or absent for writable fields.
	ReadOnly bool `json:"readOnly"`
	// Whether a record must have a value for this field to be created or saved. Absent
	// when validation rules are not available, and on calculated and built-in fields
	// that have no `id`.
	Required bool `json:"required"`
	// Whether values are entered (`MANUAL`) or calculated from a formula (`COMPUTED`).
	// Absent on built-in fields that have no `id`.
	//
	// Any of "MANUAL", "COMPUTED".
	ValueSource string `json:"valueSource"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Archived          respjson.Field
		ArchivedAt        respjson.Field
		Description       respjson.Field
		Label             respjson.Field
		TypeConfiguration respjson.Field
		ValueType         respjson.Field
		ID                respjson.Field
		AIFillable        respjson.Field
		AIFillablePrompt  respjson.Field
		Formula           respjson.Field
		ReadOnly          respjson.Field
		Required          respjson.Field
		ValueSource       respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingDefinitionsResponseFieldDefinition) RawJSON() string { return r.JSON.raw }
func (r *MeetingDefinitionsResponseFieldDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Type-specific configuration (e.g. select options, currency code). A key the
// field type does not support is absent; a supported key with nothing set is null.
type MeetingDefinitionsResponseFieldDefinitionTypeConfiguration struct {
	// ISO 4217 3-letter currency code. Present on `CURRENCY` fields, absent on every
	// other type.
	Currency string `json:"currency"`
	// Number of decimal places values carry, or null when none is set. Present on
	// `NUMBER` and `CURRENCY` fields, absent on every other type.
	DecimalPlaces int64 `json:"decimalPlaces" api:"nullable"`
	// Social platform associated with this handle field, or null when none is set.
	// Present on `SOCIAL_HANDLE` fields, absent on every other type.
	//
	// Any of "TWITTER", "LINKEDIN", "FACEBOOK", "INSTAGRAM".
	HandleService string `json:"handleService" api:"nullable"`
	// Whether this field accepts multiple values. Present on `EMAIL`, `TELEPHONE` and
	// `URL` fields, absent on every other type.
	MultipleValues bool `json:"multipleValues"`
	// Available options. Always present on `SINGLE_SELECT` and `MULTI_SELECT` fields,
	// as an empty list when there are none. Absent on every other type.
	Options []MeetingDefinitionsResponseFieldDefinitionTypeConfigurationOption `json:"options"`
	// For a dependent select, the field key whose selected option determines which of
	// this field's options apply. Absent for ordinary selects.
	ParentFieldKey string `json:"parentFieldKey"`
	// Whether values for this field must be unique, or null when not set. Present on
	// `EMAIL`, `TELEPHONE`, `URL` and `SOCIAL_HANDLE` fields, absent on every other
	// type.
	Unique bool `json:"unique" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Currency       respjson.Field
		DecimalPlaces  respjson.Field
		HandleService  respjson.Field
		MultipleValues respjson.Field
		Options        respjson.Field
		ParentFieldKey respjson.Field
		Unique         respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingDefinitionsResponseFieldDefinitionTypeConfiguration) RawJSON() string {
	return r.JSON.raw
}
func (r *MeetingDefinitionsResponseFieldDefinitionTypeConfiguration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingDefinitionsResponseFieldDefinitionTypeConfigurationOption struct {
	// Unique identifier of the select option.
	ID string `json:"id" api:"required"`
	// Human-readable display name of the option.
	Label string `json:"label" api:"required"`
	// Lifecycle group of the option, in-progress (`ACTIVE`) or done (`COMPLETED`),
	// `ACTIVE` when none was set. Absent on selects whose options are not grouped.
	//
	// Any of "ACTIVE", "COMPLETED".
	Category string `json:"category"`
	// Color the option is displayed in, `GRAY` when none was chosen. Absent on selects
	// whose options take no color.
	//
	// Any of "RED", "ORANGE", "YELLOW", "LIME", "GREEN", "BLUE", "INDIGO", "PURPLE",
	// "COPPER", "GRAY".
	Color string `json:"color"`
	// Description of the option, or null.
	Description string `json:"description" api:"nullable"`
	// Whether the pipeline's stages carry a `forecastPercentage`. Present only on
	// $pipeline.
	ForecastEnabled bool `json:"forecastEnabled"`
	// Forecast weighting of the option from 0 to 100, or null when none is set. Absent
	// on selects whose options take no forecast.
	ForecastPercentage float64 `json:"forecastPercentage" api:"nullable"`
	// Icon the option is displayed with, `BACKLOG` when none was chosen. Present only
	// on $stage.
	//
	// Any of "BACKLOG", "QUALIFICATION", "DISCOVERY", "ACTIVE", "NEGOTIATION",
	// "CLOSED_WON", "CLOSED_LOST".
	Icon string `json:"icon"`
	// For a dependent select, the ID of the option in the parent field named by
	// `typeConfiguration.parentFieldKey` that owns this option. Absent for ordinary
	// selects.
	ParentID string `json:"parentId"`
	// Key of the pipeline, unique on the object type. Pipelines provisioned by
	// Lightfield use a `$` prefix (e.g. `$default-pipeline`). Present only on
	// $pipeline.
	Slug string `json:"slug"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                 respjson.Field
		Label              respjson.Field
		Category           respjson.Field
		Color              respjson.Field
		Description        respjson.Field
		ForecastEnabled    respjson.Field
		ForecastPercentage respjson.Field
		Icon               respjson.Field
		ParentID           respjson.Field
		Slug               respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingDefinitionsResponseFieldDefinitionTypeConfigurationOption) RawJSON() string {
	return r.JSON.raw
}
func (r *MeetingDefinitionsResponseFieldDefinitionTypeConfigurationOption) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingDefinitionsResponseRelationshipDefinition struct {
	// Whether the relationship definition is archived.
	Archived bool `json:"archived" api:"required"`
	// When the relationship definition was archived, or null if active.
	ArchivedAt time.Time `json:"archivedAt" api:"required" format:"date-time"`
	// Whether this is a `has_one` or `has_many` relationship.
	//
	// Any of "HAS_ONE", "HAS_MANY".
	Cardinality string `json:"cardinality" api:"required"`
	// Description of the relationship, or null.
	Description string `json:"description" api:"required"`
	// Human-readable display name of the relationship, as it reads from this object
	// type.
	Label string `json:"label" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// Unique identifier of the relationship definition.
	ID string `json:"id"`
	// Directional metadata for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions MeetingDefinitionsResponseRelationshipDefinitionDirections `json:"directions"`
	// Whether synced emails and meetings of the linked contacts, or of the linked
	// accounts' contacts, also show on the custom object's records. Present only on a
	// relationship between a custom object type and `$contact` or `$account`.
	ForwardSyncedActivity bool `json:"forwardSyncedActivity"`
	// Key of the relationship group this relationship belongs to, as listed under
	// `relationshipGroupDefinitions`. Absent when the relationship is not in a group.
	GroupKey string `json:"groupKey"`
	// How the same relationship reads from the related object type.
	Inverse MeetingDefinitionsResponseRelationshipDefinitionInverse `json:"inverse"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Archived              respjson.Field
		ArchivedAt            respjson.Field
		Cardinality           respjson.Field
		Description           respjson.Field
		Label                 respjson.Field
		ObjectType            respjson.Field
		ID                    respjson.Field
		Directions            respjson.Field
		ForwardSyncedActivity respjson.Field
		GroupKey              respjson.Field
		Inverse               respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingDefinitionsResponseRelationshipDefinition) RawJSON() string { return r.JSON.raw }
func (r *MeetingDefinitionsResponseRelationshipDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional metadata for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type MeetingDefinitionsResponseRelationshipDefinitionDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination MeetingDefinitionsResponseRelationshipDefinitionDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource MeetingDefinitionsResponseRelationshipDefinitionDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingDefinitionsResponseRelationshipDefinitionDirections) RawJSON() string {
	return r.JSON.raw
}
func (r *MeetingDefinitionsResponseRelationshipDefinitionDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type MeetingDefinitionsResponseRelationshipDefinitionDirectionsAsDestination struct {
	// Whether this endpoint direction is `HAS_ONE` or `HAS_MANY`.
	//
	// Any of "HAS_ONE", "HAS_MANY".
	Cardinality string `json:"cardinality" api:"required"`
	// Human-readable display name for this endpoint direction.
	Label string `json:"label" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cardinality respjson.Field
		Label       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingDefinitionsResponseRelationshipDefinitionDirectionsAsDestination) RawJSON() string {
	return r.JSON.raw
}
func (r *MeetingDefinitionsResponseRelationshipDefinitionDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type MeetingDefinitionsResponseRelationshipDefinitionDirectionsAsSource struct {
	// Whether this endpoint direction is `HAS_ONE` or `HAS_MANY`.
	//
	// Any of "HAS_ONE", "HAS_MANY".
	Cardinality string `json:"cardinality" api:"required"`
	// Human-readable display name for this endpoint direction.
	Label string `json:"label" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cardinality respjson.Field
		Label       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingDefinitionsResponseRelationshipDefinitionDirectionsAsSource) RawJSON() string {
	return r.JSON.raw
}
func (r *MeetingDefinitionsResponseRelationshipDefinitionDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How the same relationship reads from the related object type.
type MeetingDefinitionsResponseRelationshipDefinitionInverse struct {
	// Whether this endpoint direction is `HAS_ONE` or `HAS_MANY`.
	//
	// Any of "HAS_ONE", "HAS_MANY".
	Cardinality string `json:"cardinality" api:"required"`
	// Human-readable display name for this endpoint direction.
	Label string `json:"label" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cardinality respjson.Field
		Label       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingDefinitionsResponseRelationshipDefinitionInverse) RawJSON() string { return r.JSON.raw }
func (r *MeetingDefinitionsResponseRelationshipDefinitionInverse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingDefinitionsResponseRelationshipGroupDefinition struct {
	// Unique identifier of the relationship group.
	ID string `json:"id" api:"required"`
	// Whether the relationship group is archived.
	Archived bool `json:"archived" api:"required"`
	// When the relationship group was archived, or null if active.
	ArchivedAt time.Time `json:"archivedAt" api:"required" format:"date-time"`
	// How the same group reads from the related object type.
	Inverse MeetingDefinitionsResponseRelationshipGroupDefinitionInverse `json:"inverse" api:"required"`
	// Human-readable display name of the group, as it reads from this object type.
	Label string `json:"label" api:"required"`
	// The type of the related object every relationship in the group points to.
	ObjectType string `json:"objectType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Archived    respjson.Field
		ArchivedAt  respjson.Field
		Inverse     respjson.Field
		Label       respjson.Field
		ObjectType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingDefinitionsResponseRelationshipGroupDefinition) RawJSON() string { return r.JSON.raw }
func (r *MeetingDefinitionsResponseRelationshipGroupDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How the same group reads from the related object type.
type MeetingDefinitionsResponseRelationshipGroupDefinitionInverse struct {
	// Human-readable display name of the group, as it reads from the related object
	// type.
	Label string `json:"label" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Label       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingDefinitionsResponseRelationshipGroupDefinitionInverse) RawJSON() string {
	return r.JSON.raw
}
func (r *MeetingDefinitionsResponseRelationshipGroupDefinitionInverse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingDefinitionsResponseValidationRule struct {
	// Name of the rule, shown when a write breaks it.
	Name string `json:"name" api:"required"`
	// What a record the rule applies to must meet.
	Require []MeetingDefinitionsResponseValidationRuleRequire `json:"require" api:"required"`
	// Formula deciding whether the rule applies to a record, with fields and
	// relationships referenced by key. It can't be `true`; to always require a field,
	// set `required` on the field.
	When string `json:"when" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		Require     respjson.Field
		When        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingDefinitionsResponseValidationRule) RawJSON() string { return r.JSON.raw }
func (r *MeetingDefinitionsResponseValidationRule) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingDefinitionsResponseValidationRuleRequire struct {
	// Identifier of the requirement.
	ID string `json:"id" api:"required"`
	// Formula a record the rule applies to must make true, with fields and
	// relationships referenced by key.
	Expression string `json:"expression" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Expression  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingDefinitionsResponseValidationRuleRequire) RawJSON() string { return r.JSON.raw }
func (r *MeetingDefinitionsResponseValidationRuleRequire) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingDeleteResponse struct {
	// Unique identifier for the entity.
	ID string `json:"id" api:"required"`
	// The caller's resolved access level for this meeting.
	//
	// Any of "FULL", "METADATA".
	AccessLevel MeetingDeleteResponseAccessLevel `json:"accessLevel" api:"required"`
	// ISO 8601 timestamp of when the entity was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Map of field names to their typed values. System fields are prefixed with `$`
	// (e.g. `$name`, `$email`); custom attributes use their bare slug.
	Fields map[string]MeetingDeleteResponseField `json:"fields" api:"required"`
	// URL to view the entity in the Lightfield web app, or null.
	HTTPLink string `json:"httpLink" api:"required"`
	// Always `meeting`.
	//
	// Any of "meeting".
	ObjectType MeetingDeleteResponseObjectType `json:"objectType" api:"required"`
	// Map of relationship names to their associated entities. System relationships are
	// prefixed with `$` (e.g. `$owner`, `$contact`). A self-referential relationship
	// keeps its merged values and includes optional directional values. List filters
	// select the current record's role with `:asSource` or `:asDestination`, for
	// example `?parent:asSource[contains]=account_id`.
	Relationships map[string]MeetingDeleteResponseRelationship `json:"relationships" api:"required"`
	// ISO 8601 timestamp of when the entity was last updated, or null.
	UpdatedAt string `json:"updatedAt" api:"required"`
	// External identifier for the entity, or null if unset.
	ExternalID string `json:"externalId" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID            respjson.Field
		AccessLevel   respjson.Field
		CreatedAt     respjson.Field
		Fields        respjson.Field
		HTTPLink      respjson.Field
		ObjectType    respjson.Field
		Relationships respjson.Field
		UpdatedAt     respjson.Field
		ExternalID    respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingDeleteResponse) RawJSON() string { return r.JSON.raw }
func (r *MeetingDeleteResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The caller's resolved access level for this meeting.
type MeetingDeleteResponseAccessLevel string

const (
	MeetingDeleteResponseAccessLevelFull     MeetingDeleteResponseAccessLevel = "FULL"
	MeetingDeleteResponseAccessLevelMetadata MeetingDeleteResponseAccessLevel = "METADATA"
)

type MeetingDeleteResponseField struct {
	// The field value, or null if unset.
	Value MeetingDeleteResponseFieldValueUnion `json:"value" api:"required"`
	// The data type of the field.
	//
	// Any of "ADDRESS", "CHECKBOX", "CURRENCY", "DATE", "DATETIME", "EMAIL",
	// "FULL_NAME", "MARKDOWN", "MULTI_SELECT", "NUMBER", "SINGLE_SELECT",
	// "SOCIAL_HANDLE", "TELEPHONE", "TEXT", "URL", "HTML".
	ValueType string `json:"valueType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Value       respjson.Field
		ValueType   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingDeleteResponseField) RawJSON() string { return r.JSON.raw }
func (r *MeetingDeleteResponseField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// MeetingDeleteResponseFieldValueUnion contains all possible properties and values
// from [string], [float64], [bool], [[]string],
// [MeetingDeleteResponseFieldValueAddress],
// [MeetingDeleteResponseFieldValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type MeetingDeleteResponseFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [MeetingDeleteResponseFieldValueAddress].
	City string `json:"city"`
	// This field is from variant [MeetingDeleteResponseFieldValueAddress].
	Country string `json:"country"`
	// This field is from variant [MeetingDeleteResponseFieldValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [MeetingDeleteResponseFieldValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [MeetingDeleteResponseFieldValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [MeetingDeleteResponseFieldValueAddress].
	State string `json:"state"`
	// This field is from variant [MeetingDeleteResponseFieldValueAddress].
	Street string `json:"street"`
	// This field is from variant [MeetingDeleteResponseFieldValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [MeetingDeleteResponseFieldValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [MeetingDeleteResponseFieldValueFullName].
	LastName string `json:"lastName"`
	JSON     struct {
		OfString      respjson.Field
		OfFloat       respjson.Field
		OfBool        respjson.Field
		OfStringArray respjson.Field
		City          respjson.Field
		Country       respjson.Field
		Latitude      respjson.Field
		Longitude     respjson.Field
		PostalCode    respjson.Field
		State         respjson.Field
		Street        respjson.Field
		Street2       respjson.Field
		FirstName     respjson.Field
		LastName      respjson.Field
		raw           string
	} `json:"-"`
}

func (u MeetingDeleteResponseFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MeetingDeleteResponseFieldValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MeetingDeleteResponseFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MeetingDeleteResponseFieldValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MeetingDeleteResponseFieldValueUnion) AsAddress() (v MeetingDeleteResponseFieldValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MeetingDeleteResponseFieldValueUnion) AsFullName() (v MeetingDeleteResponseFieldValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u MeetingDeleteResponseFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *MeetingDeleteResponseFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingDeleteResponseFieldValueAddress struct {
	// City name.
	City string `json:"city" api:"nullable"`
	// 2-letter ISO 3166-1 alpha-2 country code.
	Country string `json:"country" api:"nullable"`
	// Latitude coordinate.
	Latitude float64 `json:"latitude" api:"nullable"`
	// Longitude coordinate.
	Longitude float64 `json:"longitude" api:"nullable"`
	// Postal or ZIP code.
	PostalCode string `json:"postalCode" api:"nullable"`
	// State or province.
	State string `json:"state" api:"nullable"`
	// Street address line 1.
	Street string `json:"street" api:"nullable"`
	// Street address line 2.
	Street2 string `json:"street2" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		City        respjson.Field
		Country     respjson.Field
		Latitude    respjson.Field
		Longitude   respjson.Field
		PostalCode  respjson.Field
		State       respjson.Field
		Street      respjson.Field
		Street2     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingDeleteResponseFieldValueAddress) RawJSON() string { return r.JSON.raw }
func (r *MeetingDeleteResponseFieldValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingDeleteResponseFieldValueFullName struct {
	// The contact's first name.
	FirstName string `json:"firstName" api:"nullable"`
	// The contact's last name.
	LastName string `json:"lastName" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FirstName   respjson.Field
		LastName    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingDeleteResponseFieldValueFullName) RawJSON() string { return r.JSON.raw }
func (r *MeetingDeleteResponseFieldValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Always `meeting`.
type MeetingDeleteResponseObjectType string

const (
	MeetingDeleteResponseObjectTypeMeeting MeetingDeleteResponseObjectType = "meeting"
)

type MeetingDeleteResponseRelationship struct {
	// Whether the relationship is `has_one` or `has_many`.
	Cardinality string `json:"cardinality" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// IDs of the related entities.
	Values []string `json:"values" api:"required"`
	// Directional values for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions MeetingDeleteResponseRelationshipDirections `json:"directions"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cardinality respjson.Field
		ObjectType  respjson.Field
		Values      respjson.Field
		Directions  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingDeleteResponseRelationship) RawJSON() string { return r.JSON.raw }
func (r *MeetingDeleteResponseRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional values for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type MeetingDeleteResponseRelationshipDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination MeetingDeleteResponseRelationshipDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource MeetingDeleteResponseRelationshipDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingDeleteResponseRelationshipDirections) RawJSON() string { return r.JSON.raw }
func (r *MeetingDeleteResponseRelationshipDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type MeetingDeleteResponseRelationshipDirectionsAsDestination struct {
	// Whether this endpoint direction is `HAS_ONE` or `HAS_MANY`.
	//
	// Any of "HAS_ONE", "HAS_MANY".
	Cardinality string `json:"cardinality" api:"required"`
	// IDs of the related entities in this direction.
	Values []string `json:"values" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cardinality respjson.Field
		Values      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingDeleteResponseRelationshipDirectionsAsDestination) RawJSON() string { return r.JSON.raw }
func (r *MeetingDeleteResponseRelationshipDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type MeetingDeleteResponseRelationshipDirectionsAsSource struct {
	// Whether this endpoint direction is `HAS_ONE` or `HAS_MANY`.
	//
	// Any of "HAS_ONE", "HAS_MANY".
	Cardinality string `json:"cardinality" api:"required"`
	// IDs of the related entities in this direction.
	Values []string `json:"values" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cardinality respjson.Field
		Values      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingDeleteResponseRelationshipDirectionsAsSource) RawJSON() string { return r.JSON.raw }
func (r *MeetingDeleteResponseRelationshipDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingListRecordingsResponse struct {
	// Every recording on the meeting. Media is not included.
	Data []MeetingListRecordingsResponseData `json:"data" api:"required"`
	// Always `list`.
	Object string `json:"object" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Object      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingListRecordingsResponse) RawJSON() string { return r.JSON.raw }
func (r *MeetingListRecordingsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingListRecordingsResponseData struct {
	// Unique identifier of the recording.
	ID string `json:"id" api:"required"`
	// Whether this is the meeting's primary recording, the one summaries and
	// `$transcript` use.
	IsCanonical bool `json:"isCanonical" api:"required"`
	// Where the recording came from: `RECALL` (Lightfield notetaker), `GONG`,
	// `GRANOLA`, or `UPLOAD`.
	//
	// Any of "RECALL", "GONG", "GRANOLA", "UPLOAD".
	Provider string `json:"provider" api:"required"`
	// When the provider recorded it, in ISO 8601. Null if unknown.
	RecordedAt string `json:"recordedAt" api:"required"`
	// Display name of who recorded or uploaded it. Not a member reference.
	RecordedBy string `json:"recordedBy" api:"required"`
	// The transcript text file. Null for older notetaker recordings.
	Transcript MeetingListRecordingsResponseDataTranscript `json:"transcript" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		IsCanonical respjson.Field
		Provider    respjson.Field
		RecordedAt  respjson.Field
		RecordedBy  respjson.Field
		Transcript  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingListRecordingsResponseData) RawJSON() string { return r.JSON.raw }
func (r *MeetingListRecordingsResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The transcript text file. Null for older notetaker recordings.
type MeetingListRecordingsResponseDataTranscript struct {
	// File ID of the transcript. Read its text through `GET /v1/files/{id}/url`.
	FileID string `json:"fileId" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FileID      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingListRecordingsResponseDataTranscript) RawJSON() string { return r.JSON.raw }
func (r *MeetingListRecordingsResponseDataTranscript) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingListResponse struct {
	// Array of meeting objects for the current page.
	Data []MeetingListResponseData `json:"data" api:"required"`
	// The object type, always `"list"`.
	Object string `json:"object" api:"required"`
	// Total number of entities matching the query.
	TotalCount int64 `json:"totalCount" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Object      respjson.Field
		TotalCount  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingListResponse) RawJSON() string { return r.JSON.raw }
func (r *MeetingListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingListResponseData struct {
	// Unique identifier for the entity.
	ID string `json:"id" api:"required"`
	// The caller's resolved access level for this meeting.
	//
	// Any of "FULL", "METADATA".
	AccessLevel string `json:"accessLevel" api:"required"`
	// ISO 8601 timestamp of when the entity was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Map of field names to their typed values. System fields are prefixed with `$`
	// (e.g. `$name`, `$email`); custom attributes use their bare slug.
	Fields map[string]MeetingListResponseDataField `json:"fields" api:"required"`
	// URL to view the entity in the Lightfield web app, or null.
	HTTPLink string `json:"httpLink" api:"required"`
	// Always `meeting`.
	//
	// Any of "meeting".
	ObjectType string `json:"objectType" api:"required"`
	// Map of relationship names to their associated entities. System relationships are
	// prefixed with `$` (e.g. `$owner`, `$contact`). A self-referential relationship
	// keeps its merged values and includes optional directional values. List filters
	// select the current record's role with `:asSource` or `:asDestination`, for
	// example `?parent:asSource[contains]=account_id`.
	Relationships map[string]MeetingListResponseDataRelationship `json:"relationships" api:"required"`
	// ISO 8601 timestamp of when the entity was last updated, or null.
	UpdatedAt string `json:"updatedAt" api:"required"`
	// External identifier for the entity, or null if unset.
	ExternalID string `json:"externalId" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID            respjson.Field
		AccessLevel   respjson.Field
		CreatedAt     respjson.Field
		Fields        respjson.Field
		HTTPLink      respjson.Field
		ObjectType    respjson.Field
		Relationships respjson.Field
		UpdatedAt     respjson.Field
		ExternalID    respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingListResponseData) RawJSON() string { return r.JSON.raw }
func (r *MeetingListResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingListResponseDataField struct {
	// The field value, or null if unset.
	Value MeetingListResponseDataFieldValueUnion `json:"value" api:"required"`
	// The data type of the field.
	//
	// Any of "ADDRESS", "CHECKBOX", "CURRENCY", "DATE", "DATETIME", "EMAIL",
	// "FULL_NAME", "MARKDOWN", "MULTI_SELECT", "NUMBER", "SINGLE_SELECT",
	// "SOCIAL_HANDLE", "TELEPHONE", "TEXT", "URL", "HTML".
	ValueType string `json:"valueType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Value       respjson.Field
		ValueType   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingListResponseDataField) RawJSON() string { return r.JSON.raw }
func (r *MeetingListResponseDataField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// MeetingListResponseDataFieldValueUnion contains all possible properties and
// values from [string], [float64], [bool], [[]string],
// [MeetingListResponseDataFieldValueAddress],
// [MeetingListResponseDataFieldValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type MeetingListResponseDataFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [MeetingListResponseDataFieldValueAddress].
	City string `json:"city"`
	// This field is from variant [MeetingListResponseDataFieldValueAddress].
	Country string `json:"country"`
	// This field is from variant [MeetingListResponseDataFieldValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [MeetingListResponseDataFieldValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [MeetingListResponseDataFieldValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [MeetingListResponseDataFieldValueAddress].
	State string `json:"state"`
	// This field is from variant [MeetingListResponseDataFieldValueAddress].
	Street string `json:"street"`
	// This field is from variant [MeetingListResponseDataFieldValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [MeetingListResponseDataFieldValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [MeetingListResponseDataFieldValueFullName].
	LastName string `json:"lastName"`
	JSON     struct {
		OfString      respjson.Field
		OfFloat       respjson.Field
		OfBool        respjson.Field
		OfStringArray respjson.Field
		City          respjson.Field
		Country       respjson.Field
		Latitude      respjson.Field
		Longitude     respjson.Field
		PostalCode    respjson.Field
		State         respjson.Field
		Street        respjson.Field
		Street2       respjson.Field
		FirstName     respjson.Field
		LastName      respjson.Field
		raw           string
	} `json:"-"`
}

func (u MeetingListResponseDataFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MeetingListResponseDataFieldValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MeetingListResponseDataFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MeetingListResponseDataFieldValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MeetingListResponseDataFieldValueUnion) AsAddress() (v MeetingListResponseDataFieldValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MeetingListResponseDataFieldValueUnion) AsFullName() (v MeetingListResponseDataFieldValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u MeetingListResponseDataFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *MeetingListResponseDataFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingListResponseDataFieldValueAddress struct {
	// City name.
	City string `json:"city" api:"nullable"`
	// 2-letter ISO 3166-1 alpha-2 country code.
	Country string `json:"country" api:"nullable"`
	// Latitude coordinate.
	Latitude float64 `json:"latitude" api:"nullable"`
	// Longitude coordinate.
	Longitude float64 `json:"longitude" api:"nullable"`
	// Postal or ZIP code.
	PostalCode string `json:"postalCode" api:"nullable"`
	// State or province.
	State string `json:"state" api:"nullable"`
	// Street address line 1.
	Street string `json:"street" api:"nullable"`
	// Street address line 2.
	Street2 string `json:"street2" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		City        respjson.Field
		Country     respjson.Field
		Latitude    respjson.Field
		Longitude   respjson.Field
		PostalCode  respjson.Field
		State       respjson.Field
		Street      respjson.Field
		Street2     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingListResponseDataFieldValueAddress) RawJSON() string { return r.JSON.raw }
func (r *MeetingListResponseDataFieldValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingListResponseDataFieldValueFullName struct {
	// The contact's first name.
	FirstName string `json:"firstName" api:"nullable"`
	// The contact's last name.
	LastName string `json:"lastName" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FirstName   respjson.Field
		LastName    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingListResponseDataFieldValueFullName) RawJSON() string { return r.JSON.raw }
func (r *MeetingListResponseDataFieldValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingListResponseDataRelationship struct {
	// Whether the relationship is `has_one` or `has_many`.
	Cardinality string `json:"cardinality" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// IDs of the related entities.
	Values []string `json:"values" api:"required"`
	// Directional values for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions MeetingListResponseDataRelationshipDirections `json:"directions"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cardinality respjson.Field
		ObjectType  respjson.Field
		Values      respjson.Field
		Directions  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingListResponseDataRelationship) RawJSON() string { return r.JSON.raw }
func (r *MeetingListResponseDataRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional values for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type MeetingListResponseDataRelationshipDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination MeetingListResponseDataRelationshipDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource MeetingListResponseDataRelationshipDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingListResponseDataRelationshipDirections) RawJSON() string { return r.JSON.raw }
func (r *MeetingListResponseDataRelationshipDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type MeetingListResponseDataRelationshipDirectionsAsDestination struct {
	// Whether this endpoint direction is `HAS_ONE` or `HAS_MANY`.
	//
	// Any of "HAS_ONE", "HAS_MANY".
	Cardinality string `json:"cardinality" api:"required"`
	// IDs of the related entities in this direction.
	Values []string `json:"values" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cardinality respjson.Field
		Values      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingListResponseDataRelationshipDirectionsAsDestination) RawJSON() string {
	return r.JSON.raw
}
func (r *MeetingListResponseDataRelationshipDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type MeetingListResponseDataRelationshipDirectionsAsSource struct {
	// Whether this endpoint direction is `HAS_ONE` or `HAS_MANY`.
	//
	// Any of "HAS_ONE", "HAS_MANY".
	Cardinality string `json:"cardinality" api:"required"`
	// IDs of the related entities in this direction.
	Values []string `json:"values" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cardinality respjson.Field
		Values      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingListResponseDataRelationshipDirectionsAsSource) RawJSON() string { return r.JSON.raw }
func (r *MeetingListResponseDataRelationshipDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingRestoreResponse struct {
	// Unique identifier for the entity.
	ID string `json:"id" api:"required"`
	// The caller's resolved access level for this meeting.
	//
	// Any of "FULL", "METADATA".
	AccessLevel MeetingRestoreResponseAccessLevel `json:"accessLevel" api:"required"`
	// ISO 8601 timestamp of when the entity was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Map of field names to their typed values. System fields are prefixed with `$`
	// (e.g. `$name`, `$email`); custom attributes use their bare slug.
	Fields map[string]MeetingRestoreResponseField `json:"fields" api:"required"`
	// URL to view the entity in the Lightfield web app, or null.
	HTTPLink string `json:"httpLink" api:"required"`
	// Always `meeting`.
	//
	// Any of "meeting".
	ObjectType MeetingRestoreResponseObjectType `json:"objectType" api:"required"`
	// Map of relationship names to their associated entities. System relationships are
	// prefixed with `$` (e.g. `$owner`, `$contact`). A self-referential relationship
	// keeps its merged values and includes optional directional values. List filters
	// select the current record's role with `:asSource` or `:asDestination`, for
	// example `?parent:asSource[contains]=account_id`.
	Relationships map[string]MeetingRestoreResponseRelationship `json:"relationships" api:"required"`
	// ISO 8601 timestamp of when the entity was last updated, or null.
	UpdatedAt string `json:"updatedAt" api:"required"`
	// External identifier for the entity, or null if unset.
	ExternalID string `json:"externalId" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID            respjson.Field
		AccessLevel   respjson.Field
		CreatedAt     respjson.Field
		Fields        respjson.Field
		HTTPLink      respjson.Field
		ObjectType    respjson.Field
		Relationships respjson.Field
		UpdatedAt     respjson.Field
		ExternalID    respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingRestoreResponse) RawJSON() string { return r.JSON.raw }
func (r *MeetingRestoreResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The caller's resolved access level for this meeting.
type MeetingRestoreResponseAccessLevel string

const (
	MeetingRestoreResponseAccessLevelFull     MeetingRestoreResponseAccessLevel = "FULL"
	MeetingRestoreResponseAccessLevelMetadata MeetingRestoreResponseAccessLevel = "METADATA"
)

type MeetingRestoreResponseField struct {
	// The field value, or null if unset.
	Value MeetingRestoreResponseFieldValueUnion `json:"value" api:"required"`
	// The data type of the field.
	//
	// Any of "ADDRESS", "CHECKBOX", "CURRENCY", "DATE", "DATETIME", "EMAIL",
	// "FULL_NAME", "MARKDOWN", "MULTI_SELECT", "NUMBER", "SINGLE_SELECT",
	// "SOCIAL_HANDLE", "TELEPHONE", "TEXT", "URL", "HTML".
	ValueType string `json:"valueType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Value       respjson.Field
		ValueType   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingRestoreResponseField) RawJSON() string { return r.JSON.raw }
func (r *MeetingRestoreResponseField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// MeetingRestoreResponseFieldValueUnion contains all possible properties and
// values from [string], [float64], [bool], [[]string],
// [MeetingRestoreResponseFieldValueAddress],
// [MeetingRestoreResponseFieldValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type MeetingRestoreResponseFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [MeetingRestoreResponseFieldValueAddress].
	City string `json:"city"`
	// This field is from variant [MeetingRestoreResponseFieldValueAddress].
	Country string `json:"country"`
	// This field is from variant [MeetingRestoreResponseFieldValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [MeetingRestoreResponseFieldValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [MeetingRestoreResponseFieldValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [MeetingRestoreResponseFieldValueAddress].
	State string `json:"state"`
	// This field is from variant [MeetingRestoreResponseFieldValueAddress].
	Street string `json:"street"`
	// This field is from variant [MeetingRestoreResponseFieldValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [MeetingRestoreResponseFieldValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [MeetingRestoreResponseFieldValueFullName].
	LastName string `json:"lastName"`
	JSON     struct {
		OfString      respjson.Field
		OfFloat       respjson.Field
		OfBool        respjson.Field
		OfStringArray respjson.Field
		City          respjson.Field
		Country       respjson.Field
		Latitude      respjson.Field
		Longitude     respjson.Field
		PostalCode    respjson.Field
		State         respjson.Field
		Street        respjson.Field
		Street2       respjson.Field
		FirstName     respjson.Field
		LastName      respjson.Field
		raw           string
	} `json:"-"`
}

func (u MeetingRestoreResponseFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MeetingRestoreResponseFieldValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MeetingRestoreResponseFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MeetingRestoreResponseFieldValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MeetingRestoreResponseFieldValueUnion) AsAddress() (v MeetingRestoreResponseFieldValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MeetingRestoreResponseFieldValueUnion) AsFullName() (v MeetingRestoreResponseFieldValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u MeetingRestoreResponseFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *MeetingRestoreResponseFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingRestoreResponseFieldValueAddress struct {
	// City name.
	City string `json:"city" api:"nullable"`
	// 2-letter ISO 3166-1 alpha-2 country code.
	Country string `json:"country" api:"nullable"`
	// Latitude coordinate.
	Latitude float64 `json:"latitude" api:"nullable"`
	// Longitude coordinate.
	Longitude float64 `json:"longitude" api:"nullable"`
	// Postal or ZIP code.
	PostalCode string `json:"postalCode" api:"nullable"`
	// State or province.
	State string `json:"state" api:"nullable"`
	// Street address line 1.
	Street string `json:"street" api:"nullable"`
	// Street address line 2.
	Street2 string `json:"street2" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		City        respjson.Field
		Country     respjson.Field
		Latitude    respjson.Field
		Longitude   respjson.Field
		PostalCode  respjson.Field
		State       respjson.Field
		Street      respjson.Field
		Street2     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingRestoreResponseFieldValueAddress) RawJSON() string { return r.JSON.raw }
func (r *MeetingRestoreResponseFieldValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingRestoreResponseFieldValueFullName struct {
	// The contact's first name.
	FirstName string `json:"firstName" api:"nullable"`
	// The contact's last name.
	LastName string `json:"lastName" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FirstName   respjson.Field
		LastName    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingRestoreResponseFieldValueFullName) RawJSON() string { return r.JSON.raw }
func (r *MeetingRestoreResponseFieldValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Always `meeting`.
type MeetingRestoreResponseObjectType string

const (
	MeetingRestoreResponseObjectTypeMeeting MeetingRestoreResponseObjectType = "meeting"
)

type MeetingRestoreResponseRelationship struct {
	// Whether the relationship is `has_one` or `has_many`.
	Cardinality string `json:"cardinality" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// IDs of the related entities.
	Values []string `json:"values" api:"required"`
	// Directional values for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions MeetingRestoreResponseRelationshipDirections `json:"directions"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cardinality respjson.Field
		ObjectType  respjson.Field
		Values      respjson.Field
		Directions  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingRestoreResponseRelationship) RawJSON() string { return r.JSON.raw }
func (r *MeetingRestoreResponseRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional values for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type MeetingRestoreResponseRelationshipDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination MeetingRestoreResponseRelationshipDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource MeetingRestoreResponseRelationshipDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingRestoreResponseRelationshipDirections) RawJSON() string { return r.JSON.raw }
func (r *MeetingRestoreResponseRelationshipDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type MeetingRestoreResponseRelationshipDirectionsAsDestination struct {
	// Whether this endpoint direction is `HAS_ONE` or `HAS_MANY`.
	//
	// Any of "HAS_ONE", "HAS_MANY".
	Cardinality string `json:"cardinality" api:"required"`
	// IDs of the related entities in this direction.
	Values []string `json:"values" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cardinality respjson.Field
		Values      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingRestoreResponseRelationshipDirectionsAsDestination) RawJSON() string {
	return r.JSON.raw
}
func (r *MeetingRestoreResponseRelationshipDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type MeetingRestoreResponseRelationshipDirectionsAsSource struct {
	// Whether this endpoint direction is `HAS_ONE` or `HAS_MANY`.
	//
	// Any of "HAS_ONE", "HAS_MANY".
	Cardinality string `json:"cardinality" api:"required"`
	// IDs of the related entities in this direction.
	Values []string `json:"values" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cardinality respjson.Field
		Values      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingRestoreResponseRelationshipDirectionsAsSource) RawJSON() string { return r.JSON.raw }
func (r *MeetingRestoreResponseRelationshipDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingRetrieveRecordingResponse struct {
	// Unique identifier of the recording.
	ID string `json:"id" api:"required"`
	// Whether this is the meeting's primary recording, the one summaries and
	// `$transcript` use.
	IsCanonical bool `json:"isCanonical" api:"required"`
	// Playable audio or video. Null when the recording has none, such as a Granola
	// note, a private Gong call, a failed notetaker recording or an upload without
	// media.
	Media MeetingRetrieveRecordingResponseMedia `json:"media" api:"required"`
	// Where the recording came from: `RECALL` (Lightfield notetaker), `GONG`,
	// `GRANOLA`, or `UPLOAD`.
	//
	// Any of "RECALL", "GONG", "GRANOLA", "UPLOAD".
	Provider MeetingRetrieveRecordingResponseProvider `json:"provider" api:"required"`
	// When the provider recorded it, in ISO 8601. Null if unknown.
	RecordedAt string `json:"recordedAt" api:"required"`
	// Display name of who recorded or uploaded it. Not a member reference.
	RecordedBy string `json:"recordedBy" api:"required"`
	// The transcript text file. Null for older notetaker recordings.
	Transcript MeetingRetrieveRecordingResponseTranscript `json:"transcript" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		IsCanonical respjson.Field
		Media       respjson.Field
		Provider    respjson.Field
		RecordedAt  respjson.Field
		RecordedBy  respjson.Field
		Transcript  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingRetrieveRecordingResponse) RawJSON() string { return r.JSON.raw }
func (r *MeetingRetrieveRecordingResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Playable audio or video. Null when the recording has none, such as a Granola
// note, a private Gong call, a failed notetaker recording or an upload without
// media.
type MeetingRetrieveRecordingResponseMedia struct {
	// MIME type of the media, when known.
	MimeType string `json:"mimeType" api:"required"`
	// Short-lived download URL for the audio or video. Anyone with the URL can
	// download it until it expires, so fetch it again when needed rather than storing
	// it.
	URL string `json:"url" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		MimeType    respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingRetrieveRecordingResponseMedia) RawJSON() string { return r.JSON.raw }
func (r *MeetingRetrieveRecordingResponseMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Where the recording came from: `RECALL` (Lightfield notetaker), `GONG`,
// `GRANOLA`, or `UPLOAD`.
type MeetingRetrieveRecordingResponseProvider string

const (
	MeetingRetrieveRecordingResponseProviderRecall  MeetingRetrieveRecordingResponseProvider = "RECALL"
	MeetingRetrieveRecordingResponseProviderGong    MeetingRetrieveRecordingResponseProvider = "GONG"
	MeetingRetrieveRecordingResponseProviderGranola MeetingRetrieveRecordingResponseProvider = "GRANOLA"
	MeetingRetrieveRecordingResponseProviderUpload  MeetingRetrieveRecordingResponseProvider = "UPLOAD"
)

// The transcript text file. Null for older notetaker recordings.
type MeetingRetrieveRecordingResponseTranscript struct {
	// File ID of the transcript. Read its text through `GET /v1/files/{id}/url`.
	FileID string `json:"fileId" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FileID      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingRetrieveRecordingResponseTranscript) RawJSON() string { return r.JSON.raw }
func (r *MeetingRetrieveRecordingResponseTranscript) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingRetrieveResponse struct {
	// Unique identifier for the entity.
	ID string `json:"id" api:"required"`
	// The caller's resolved access level for this meeting.
	//
	// Any of "FULL", "METADATA".
	AccessLevel MeetingRetrieveResponseAccessLevel `json:"accessLevel" api:"required"`
	// ISO 8601 timestamp of when the entity was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Map of field names to their typed values. System fields are prefixed with `$`
	// (e.g. `$name`, `$email`); custom attributes use their bare slug.
	Fields map[string]MeetingRetrieveResponseField `json:"fields" api:"required"`
	// URL to view the entity in the Lightfield web app, or null.
	HTTPLink string `json:"httpLink" api:"required"`
	// Always `meeting`.
	//
	// Any of "meeting".
	ObjectType MeetingRetrieveResponseObjectType `json:"objectType" api:"required"`
	// Map of relationship names to their associated entities. System relationships are
	// prefixed with `$` (e.g. `$owner`, `$contact`). A self-referential relationship
	// keeps its merged values and includes optional directional values. List filters
	// select the current record's role with `:asSource` or `:asDestination`, for
	// example `?parent:asSource[contains]=account_id`.
	Relationships map[string]MeetingRetrieveResponseRelationship `json:"relationships" api:"required"`
	// ISO 8601 timestamp of when the entity was last updated, or null.
	UpdatedAt string `json:"updatedAt" api:"required"`
	// External identifier for the entity, or null if unset.
	ExternalID string `json:"externalId" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID            respjson.Field
		AccessLevel   respjson.Field
		CreatedAt     respjson.Field
		Fields        respjson.Field
		HTTPLink      respjson.Field
		ObjectType    respjson.Field
		Relationships respjson.Field
		UpdatedAt     respjson.Field
		ExternalID    respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingRetrieveResponse) RawJSON() string { return r.JSON.raw }
func (r *MeetingRetrieveResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The caller's resolved access level for this meeting.
type MeetingRetrieveResponseAccessLevel string

const (
	MeetingRetrieveResponseAccessLevelFull     MeetingRetrieveResponseAccessLevel = "FULL"
	MeetingRetrieveResponseAccessLevelMetadata MeetingRetrieveResponseAccessLevel = "METADATA"
)

type MeetingRetrieveResponseField struct {
	// The field value, or null if unset.
	Value MeetingRetrieveResponseFieldValueUnion `json:"value" api:"required"`
	// The data type of the field.
	//
	// Any of "ADDRESS", "CHECKBOX", "CURRENCY", "DATE", "DATETIME", "EMAIL",
	// "FULL_NAME", "MARKDOWN", "MULTI_SELECT", "NUMBER", "SINGLE_SELECT",
	// "SOCIAL_HANDLE", "TELEPHONE", "TEXT", "URL", "HTML".
	ValueType string `json:"valueType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Value       respjson.Field
		ValueType   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingRetrieveResponseField) RawJSON() string { return r.JSON.raw }
func (r *MeetingRetrieveResponseField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// MeetingRetrieveResponseFieldValueUnion contains all possible properties and
// values from [string], [float64], [bool], [[]string],
// [MeetingRetrieveResponseFieldValueAddress],
// [MeetingRetrieveResponseFieldValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type MeetingRetrieveResponseFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [MeetingRetrieveResponseFieldValueAddress].
	City string `json:"city"`
	// This field is from variant [MeetingRetrieveResponseFieldValueAddress].
	Country string `json:"country"`
	// This field is from variant [MeetingRetrieveResponseFieldValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [MeetingRetrieveResponseFieldValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [MeetingRetrieveResponseFieldValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [MeetingRetrieveResponseFieldValueAddress].
	State string `json:"state"`
	// This field is from variant [MeetingRetrieveResponseFieldValueAddress].
	Street string `json:"street"`
	// This field is from variant [MeetingRetrieveResponseFieldValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [MeetingRetrieveResponseFieldValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [MeetingRetrieveResponseFieldValueFullName].
	LastName string `json:"lastName"`
	JSON     struct {
		OfString      respjson.Field
		OfFloat       respjson.Field
		OfBool        respjson.Field
		OfStringArray respjson.Field
		City          respjson.Field
		Country       respjson.Field
		Latitude      respjson.Field
		Longitude     respjson.Field
		PostalCode    respjson.Field
		State         respjson.Field
		Street        respjson.Field
		Street2       respjson.Field
		FirstName     respjson.Field
		LastName      respjson.Field
		raw           string
	} `json:"-"`
}

func (u MeetingRetrieveResponseFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MeetingRetrieveResponseFieldValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MeetingRetrieveResponseFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MeetingRetrieveResponseFieldValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MeetingRetrieveResponseFieldValueUnion) AsAddress() (v MeetingRetrieveResponseFieldValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MeetingRetrieveResponseFieldValueUnion) AsFullName() (v MeetingRetrieveResponseFieldValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u MeetingRetrieveResponseFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *MeetingRetrieveResponseFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingRetrieveResponseFieldValueAddress struct {
	// City name.
	City string `json:"city" api:"nullable"`
	// 2-letter ISO 3166-1 alpha-2 country code.
	Country string `json:"country" api:"nullable"`
	// Latitude coordinate.
	Latitude float64 `json:"latitude" api:"nullable"`
	// Longitude coordinate.
	Longitude float64 `json:"longitude" api:"nullable"`
	// Postal or ZIP code.
	PostalCode string `json:"postalCode" api:"nullable"`
	// State or province.
	State string `json:"state" api:"nullable"`
	// Street address line 1.
	Street string `json:"street" api:"nullable"`
	// Street address line 2.
	Street2 string `json:"street2" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		City        respjson.Field
		Country     respjson.Field
		Latitude    respjson.Field
		Longitude   respjson.Field
		PostalCode  respjson.Field
		State       respjson.Field
		Street      respjson.Field
		Street2     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingRetrieveResponseFieldValueAddress) RawJSON() string { return r.JSON.raw }
func (r *MeetingRetrieveResponseFieldValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingRetrieveResponseFieldValueFullName struct {
	// The contact's first name.
	FirstName string `json:"firstName" api:"nullable"`
	// The contact's last name.
	LastName string `json:"lastName" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FirstName   respjson.Field
		LastName    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingRetrieveResponseFieldValueFullName) RawJSON() string { return r.JSON.raw }
func (r *MeetingRetrieveResponseFieldValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Always `meeting`.
type MeetingRetrieveResponseObjectType string

const (
	MeetingRetrieveResponseObjectTypeMeeting MeetingRetrieveResponseObjectType = "meeting"
)

type MeetingRetrieveResponseRelationship struct {
	// Whether the relationship is `has_one` or `has_many`.
	Cardinality string `json:"cardinality" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// IDs of the related entities.
	Values []string `json:"values" api:"required"`
	// Directional values for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions MeetingRetrieveResponseRelationshipDirections `json:"directions"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cardinality respjson.Field
		ObjectType  respjson.Field
		Values      respjson.Field
		Directions  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingRetrieveResponseRelationship) RawJSON() string { return r.JSON.raw }
func (r *MeetingRetrieveResponseRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional values for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type MeetingRetrieveResponseRelationshipDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination MeetingRetrieveResponseRelationshipDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource MeetingRetrieveResponseRelationshipDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingRetrieveResponseRelationshipDirections) RawJSON() string { return r.JSON.raw }
func (r *MeetingRetrieveResponseRelationshipDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type MeetingRetrieveResponseRelationshipDirectionsAsDestination struct {
	// Whether this endpoint direction is `HAS_ONE` or `HAS_MANY`.
	//
	// Any of "HAS_ONE", "HAS_MANY".
	Cardinality string `json:"cardinality" api:"required"`
	// IDs of the related entities in this direction.
	Values []string `json:"values" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cardinality respjson.Field
		Values      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingRetrieveResponseRelationshipDirectionsAsDestination) RawJSON() string {
	return r.JSON.raw
}
func (r *MeetingRetrieveResponseRelationshipDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type MeetingRetrieveResponseRelationshipDirectionsAsSource struct {
	// Whether this endpoint direction is `HAS_ONE` or `HAS_MANY`.
	//
	// Any of "HAS_ONE", "HAS_MANY".
	Cardinality string `json:"cardinality" api:"required"`
	// IDs of the related entities in this direction.
	Values []string `json:"values" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cardinality respjson.Field
		Values      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingRetrieveResponseRelationshipDirectionsAsSource) RawJSON() string { return r.JSON.raw }
func (r *MeetingRetrieveResponseRelationshipDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingUpdateRecordingResponse struct {
	// Unique identifier of the recording.
	ID string `json:"id" api:"required"`
	// Whether this is the meeting's primary recording, the one summaries and
	// `$transcript` use.
	IsCanonical bool `json:"isCanonical" api:"required"`
	// Playable audio or video. Null when the recording has none, such as a Granola
	// note, a private Gong call, a failed notetaker recording or an upload without
	// media.
	Media MeetingUpdateRecordingResponseMedia `json:"media" api:"required"`
	// Where the recording came from: `RECALL` (Lightfield notetaker), `GONG`,
	// `GRANOLA`, or `UPLOAD`.
	//
	// Any of "RECALL", "GONG", "GRANOLA", "UPLOAD".
	Provider MeetingUpdateRecordingResponseProvider `json:"provider" api:"required"`
	// When the provider recorded it, in ISO 8601. Null if unknown.
	RecordedAt string `json:"recordedAt" api:"required"`
	// Display name of who recorded or uploaded it. Not a member reference.
	RecordedBy string `json:"recordedBy" api:"required"`
	// The transcript text file. Null for older notetaker recordings.
	Transcript MeetingUpdateRecordingResponseTranscript `json:"transcript" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		IsCanonical respjson.Field
		Media       respjson.Field
		Provider    respjson.Field
		RecordedAt  respjson.Field
		RecordedBy  respjson.Field
		Transcript  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingUpdateRecordingResponse) RawJSON() string { return r.JSON.raw }
func (r *MeetingUpdateRecordingResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Playable audio or video. Null when the recording has none, such as a Granola
// note, a private Gong call, a failed notetaker recording or an upload without
// media.
type MeetingUpdateRecordingResponseMedia struct {
	// MIME type of the media, when known.
	MimeType string `json:"mimeType" api:"required"`
	// Short-lived download URL for the audio or video. Anyone with the URL can
	// download it until it expires, so fetch it again when needed rather than storing
	// it.
	URL string `json:"url" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		MimeType    respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingUpdateRecordingResponseMedia) RawJSON() string { return r.JSON.raw }
func (r *MeetingUpdateRecordingResponseMedia) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Where the recording came from: `RECALL` (Lightfield notetaker), `GONG`,
// `GRANOLA`, or `UPLOAD`.
type MeetingUpdateRecordingResponseProvider string

const (
	MeetingUpdateRecordingResponseProviderRecall  MeetingUpdateRecordingResponseProvider = "RECALL"
	MeetingUpdateRecordingResponseProviderGong    MeetingUpdateRecordingResponseProvider = "GONG"
	MeetingUpdateRecordingResponseProviderGranola MeetingUpdateRecordingResponseProvider = "GRANOLA"
	MeetingUpdateRecordingResponseProviderUpload  MeetingUpdateRecordingResponseProvider = "UPLOAD"
)

// The transcript text file. Null for older notetaker recordings.
type MeetingUpdateRecordingResponseTranscript struct {
	// File ID of the transcript. Read its text through `GET /v1/files/{id}/url`.
	FileID string `json:"fileId" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FileID      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingUpdateRecordingResponseTranscript) RawJSON() string { return r.JSON.raw }
func (r *MeetingUpdateRecordingResponseTranscript) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingUpdateResponse struct {
	// Unique identifier for the entity.
	ID string `json:"id" api:"required"`
	// The caller's resolved access level for this meeting.
	//
	// Any of "FULL", "METADATA".
	AccessLevel MeetingUpdateResponseAccessLevel `json:"accessLevel" api:"required"`
	// ISO 8601 timestamp of when the entity was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Map of field names to their typed values. System fields are prefixed with `$`
	// (e.g. `$name`, `$email`); custom attributes use their bare slug.
	Fields map[string]MeetingUpdateResponseField `json:"fields" api:"required"`
	// URL to view the entity in the Lightfield web app, or null.
	HTTPLink string `json:"httpLink" api:"required"`
	// Always `meeting`.
	//
	// Any of "meeting".
	ObjectType MeetingUpdateResponseObjectType `json:"objectType" api:"required"`
	// Map of relationship names to their associated entities. System relationships are
	// prefixed with `$` (e.g. `$owner`, `$contact`). A self-referential relationship
	// keeps its merged values and includes optional directional values. List filters
	// select the current record's role with `:asSource` or `:asDestination`, for
	// example `?parent:asSource[contains]=account_id`.
	Relationships map[string]MeetingUpdateResponseRelationship `json:"relationships" api:"required"`
	// ISO 8601 timestamp of when the entity was last updated, or null.
	UpdatedAt string `json:"updatedAt" api:"required"`
	// External identifier for the entity, or null if unset.
	ExternalID string `json:"externalId" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID            respjson.Field
		AccessLevel   respjson.Field
		CreatedAt     respjson.Field
		Fields        respjson.Field
		HTTPLink      respjson.Field
		ObjectType    respjson.Field
		Relationships respjson.Field
		UpdatedAt     respjson.Field
		ExternalID    respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *MeetingUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The caller's resolved access level for this meeting.
type MeetingUpdateResponseAccessLevel string

const (
	MeetingUpdateResponseAccessLevelFull     MeetingUpdateResponseAccessLevel = "FULL"
	MeetingUpdateResponseAccessLevelMetadata MeetingUpdateResponseAccessLevel = "METADATA"
)

type MeetingUpdateResponseField struct {
	// The field value, or null if unset.
	Value MeetingUpdateResponseFieldValueUnion `json:"value" api:"required"`
	// The data type of the field.
	//
	// Any of "ADDRESS", "CHECKBOX", "CURRENCY", "DATE", "DATETIME", "EMAIL",
	// "FULL_NAME", "MARKDOWN", "MULTI_SELECT", "NUMBER", "SINGLE_SELECT",
	// "SOCIAL_HANDLE", "TELEPHONE", "TEXT", "URL", "HTML".
	ValueType string `json:"valueType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Value       respjson.Field
		ValueType   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingUpdateResponseField) RawJSON() string { return r.JSON.raw }
func (r *MeetingUpdateResponseField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// MeetingUpdateResponseFieldValueUnion contains all possible properties and values
// from [string], [float64], [bool], [[]string],
// [MeetingUpdateResponseFieldValueAddress],
// [MeetingUpdateResponseFieldValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type MeetingUpdateResponseFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [MeetingUpdateResponseFieldValueAddress].
	City string `json:"city"`
	// This field is from variant [MeetingUpdateResponseFieldValueAddress].
	Country string `json:"country"`
	// This field is from variant [MeetingUpdateResponseFieldValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [MeetingUpdateResponseFieldValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [MeetingUpdateResponseFieldValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [MeetingUpdateResponseFieldValueAddress].
	State string `json:"state"`
	// This field is from variant [MeetingUpdateResponseFieldValueAddress].
	Street string `json:"street"`
	// This field is from variant [MeetingUpdateResponseFieldValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [MeetingUpdateResponseFieldValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [MeetingUpdateResponseFieldValueFullName].
	LastName string `json:"lastName"`
	JSON     struct {
		OfString      respjson.Field
		OfFloat       respjson.Field
		OfBool        respjson.Field
		OfStringArray respjson.Field
		City          respjson.Field
		Country       respjson.Field
		Latitude      respjson.Field
		Longitude     respjson.Field
		PostalCode    respjson.Field
		State         respjson.Field
		Street        respjson.Field
		Street2       respjson.Field
		FirstName     respjson.Field
		LastName      respjson.Field
		raw           string
	} `json:"-"`
}

func (u MeetingUpdateResponseFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MeetingUpdateResponseFieldValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MeetingUpdateResponseFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MeetingUpdateResponseFieldValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MeetingUpdateResponseFieldValueUnion) AsAddress() (v MeetingUpdateResponseFieldValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MeetingUpdateResponseFieldValueUnion) AsFullName() (v MeetingUpdateResponseFieldValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u MeetingUpdateResponseFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *MeetingUpdateResponseFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingUpdateResponseFieldValueAddress struct {
	// City name.
	City string `json:"city" api:"nullable"`
	// 2-letter ISO 3166-1 alpha-2 country code.
	Country string `json:"country" api:"nullable"`
	// Latitude coordinate.
	Latitude float64 `json:"latitude" api:"nullable"`
	// Longitude coordinate.
	Longitude float64 `json:"longitude" api:"nullable"`
	// Postal or ZIP code.
	PostalCode string `json:"postalCode" api:"nullable"`
	// State or province.
	State string `json:"state" api:"nullable"`
	// Street address line 1.
	Street string `json:"street" api:"nullable"`
	// Street address line 2.
	Street2 string `json:"street2" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		City        respjson.Field
		Country     respjson.Field
		Latitude    respjson.Field
		Longitude   respjson.Field
		PostalCode  respjson.Field
		State       respjson.Field
		Street      respjson.Field
		Street2     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingUpdateResponseFieldValueAddress) RawJSON() string { return r.JSON.raw }
func (r *MeetingUpdateResponseFieldValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingUpdateResponseFieldValueFullName struct {
	// The contact's first name.
	FirstName string `json:"firstName" api:"nullable"`
	// The contact's last name.
	LastName string `json:"lastName" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FirstName   respjson.Field
		LastName    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingUpdateResponseFieldValueFullName) RawJSON() string { return r.JSON.raw }
func (r *MeetingUpdateResponseFieldValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Always `meeting`.
type MeetingUpdateResponseObjectType string

const (
	MeetingUpdateResponseObjectTypeMeeting MeetingUpdateResponseObjectType = "meeting"
)

type MeetingUpdateResponseRelationship struct {
	// Whether the relationship is `has_one` or `has_many`.
	Cardinality string `json:"cardinality" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// IDs of the related entities.
	Values []string `json:"values" api:"required"`
	// Directional values for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions MeetingUpdateResponseRelationshipDirections `json:"directions"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cardinality respjson.Field
		ObjectType  respjson.Field
		Values      respjson.Field
		Directions  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingUpdateResponseRelationship) RawJSON() string { return r.JSON.raw }
func (r *MeetingUpdateResponseRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional values for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type MeetingUpdateResponseRelationshipDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination MeetingUpdateResponseRelationshipDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource MeetingUpdateResponseRelationshipDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingUpdateResponseRelationshipDirections) RawJSON() string { return r.JSON.raw }
func (r *MeetingUpdateResponseRelationshipDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type MeetingUpdateResponseRelationshipDirectionsAsDestination struct {
	// Whether this endpoint direction is `HAS_ONE` or `HAS_MANY`.
	//
	// Any of "HAS_ONE", "HAS_MANY".
	Cardinality string `json:"cardinality" api:"required"`
	// IDs of the related entities in this direction.
	Values []string `json:"values" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cardinality respjson.Field
		Values      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingUpdateResponseRelationshipDirectionsAsDestination) RawJSON() string { return r.JSON.raw }
func (r *MeetingUpdateResponseRelationshipDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type MeetingUpdateResponseRelationshipDirectionsAsSource struct {
	// Whether this endpoint direction is `HAS_ONE` or `HAS_MANY`.
	//
	// Any of "HAS_ONE", "HAS_MANY".
	Cardinality string `json:"cardinality" api:"required"`
	// IDs of the related entities in this direction.
	Values []string `json:"values" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cardinality respjson.Field
		Values      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingUpdateResponseRelationshipDirectionsAsSource) RawJSON() string { return r.JSON.raw }
func (r *MeetingUpdateResponseRelationshipDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingNewParams struct {
	// Field values for the new MANUAL meeting. System fields use a `$` prefix (for
	// example `$title`, `$startDate`, `$endDate`). Required: `$title`, `$startDate`,
	// and `$endDate`. `$organizerEmail` accepts a single email address when provided;
	// `$attendeeEmails` accepts an array of email addresses. See
	// <u>[Fields and relationships](/using-the-api/fields-and-relationships/)</u> for
	// value type details.
	Fields MeetingNewParamsFields `json:"fields,omitzero" api:"required"`
	// When true, the initial post-create meeting sync may auto-create account and
	// contact records for external attendees. The meeting is created either way, and
	// only the record types the caller may create are created. Accounts are created
	// from contacts: when contacts are restricted, an account is created only for an
	// attendee who already has one. When the caller's current permissions restrict
	// either type, the response carries the header
	// `Lightfield-Warning: auto_create_records.restricted; types=account,contact`,
	// listing the restricted types.
	AutoCreateRecords param.Opt[bool] `json:"autoCreateRecords,omitzero"`
	// Relationships to set on the new meeting. Only `$transcript` is writable on
	// create; all other meeting relationships are system-managed.
	Relationships MeetingNewParamsRelationships `json:"relationships,omitzero"`
	paramObj
}

func (r MeetingNewParams) MarshalJSON() (data []byte, err error) {
	type shadow MeetingNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MeetingNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Field values for the new MANUAL meeting. System fields use a `$` prefix (for
// example `$title`, `$startDate`, `$endDate`). Required: `$title`, `$startDate`,
// and `$endDate`. `$organizerEmail` accepts a single email address when provided;
// `$attendeeEmails` accepts an array of email addresses. See
// <u>[Fields and relationships](/using-the-api/fields-and-relationships/)</u> for
// value type details.
//
// The properties EndDate, StartDate, Title are required.
type MeetingNewParamsFields struct {
	// The end time of the meeting in ISO 8601 format. Must be in the past.
	EndDate string `json:"$endDate" api:"required"`
	// The start time of the meeting in ISO 8601 format. Must be in the past.
	StartDate string `json:"$startDate" api:"required"`
	// The title of the meeting.
	Title string `json:"$title" api:"required"`
	// A description of the meeting.
	Description param.Opt[string] `json:"$description,omitzero"`
	// The URL for the meeting.
	MeetingURL param.Opt[string] `json:"$meetingUrl,omitzero"`
	// The email address of the meeting organizer. This field accepts a single email
	// address.
	OrganizerEmail param.Opt[string] `json:"$organizerEmail,omitzero"`
	// The privacy setting for the meeting (`FULL` or `METADATA`).
	//
	// Any of "FULL", "METADATA".
	PrivacySetting string `json:"$privacySetting,omitzero"`
	// A list of attendee email addresses.
	AttendeeEmails []string `json:"$attendeeEmails,omitzero"`
	paramObj
}

func (r MeetingNewParamsFields) MarshalJSON() (data []byte, err error) {
	type shadow MeetingNewParamsFields
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MeetingNewParamsFields) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[MeetingNewParamsFields](
		"$privacySetting", "FULL", "METADATA",
	)
}

// Relationships to set on the new meeting. Only `$transcript` is writable on
// create; all other meeting relationships are system-managed.
type MeetingNewParamsRelationships struct {
	// The file ID to attach and set as the meeting canonical transcript.
	Transcript MeetingNewParamsRelationshipsTranscriptUnion `json:"$transcript,omitzero"`
	paramObj
}

func (r MeetingNewParamsRelationships) MarshalJSON() (data []byte, err error) {
	type shadow MeetingNewParamsRelationships
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MeetingNewParamsRelationships) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type MeetingNewParamsRelationshipsTranscriptUnion struct {
	OfString      param.Opt[string] `json:",omitzero,inline"`
	OfStringArray []string          `json:",omitzero,inline"`
	paramUnion
}

func (u MeetingNewParamsRelationshipsTranscriptUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString, u.OfStringArray)
}
func (u *MeetingNewParamsRelationshipsTranscriptUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

type MeetingUpdateParams struct {
	// Field values to update. Only `$privacySetting`, `$attendeeEmails`,
	// `$meetingPrep` and `$postMeetingSummary` are writable, and omitted fields are
	// left unchanged.
	Fields MeetingUpdateParamsFields `json:"fields,omitzero"`
	// Relationship operations to apply. Only `$transcript`, with exactly one of
	// `replace` or `remove`, is supported; clearing `$transcript` is not supported.
	Relationships MeetingUpdateParamsRelationships `json:"relationships,omitzero"`
	paramObj
}

func (r MeetingUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow MeetingUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MeetingUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Field values to update. Only `$privacySetting`, `$attendeeEmails`,
// `$meetingPrep` and `$postMeetingSummary` are writable, and omitted fields are
// left unchanged.
type MeetingUpdateParamsFields struct {
	// The meeting prep, as Markdown. Lightfield regenerates it as new activity
	// arrives, which replaces an edit; null or an empty string clears it until then.
	MeetingPrep param.Opt[string] `json:"$meetingPrep,omitzero"`
	// The meeting summary, as Markdown. Lightfield regenerates it as new activity
	// arrives, which replaces an edit; null or an empty string clears it until then.
	PostMeetingSummary param.Opt[string] `json:"$postMeetingSummary,omitzero"`
	// The privacy setting for the meeting.
	//
	// Any of "FULL", "METADATA".
	PrivacySetting string `json:"$privacySetting,omitzero"`
	// The full list of attendee email addresses, up to 500. Only meetings that have
	// ended can be edited.
	AttendeeEmails []string `json:"$attendeeEmails,omitzero"`
	paramObj
}

func (r MeetingUpdateParamsFields) MarshalJSON() (data []byte, err error) {
	type shadow MeetingUpdateParamsFields
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MeetingUpdateParamsFields) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[MeetingUpdateParamsFields](
		"$privacySetting", "FULL", "METADATA",
	)
}

// Relationship operations to apply. Only `$transcript`, with exactly one of
// `replace` or `remove`, is supported; clearing `$transcript` is not supported.
type MeetingUpdateParamsRelationships struct {
	Transcript MeetingUpdateParamsRelationshipsTranscript `json:"$transcript,omitzero"`
	paramObj
}

func (r MeetingUpdateParamsRelationships) MarshalJSON() (data []byte, err error) {
	type shadow MeetingUpdateParamsRelationships
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MeetingUpdateParamsRelationships) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingUpdateParamsRelationshipsTranscript struct {
	// The file ID of an uploaded transcript to delete from the meeting, with its file
	// and its transcript summary. Transcripts from a recorder or an integration such
	// as Gong or Granola cannot be removed.
	Remove param.Opt[string] `json:"remove,omitzero"`
	// The file ID to make the canonical transcript. A file that is not already a
	// transcript on the meeting is attached first.
	Replace param.Opt[string] `json:"replace,omitzero"`
	paramObj
}

func (r MeetingUpdateParamsRelationshipsTranscript) MarshalJSON() (data []byte, err error) {
	type shadow MeetingUpdateParamsRelationshipsTranscript
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MeetingUpdateParamsRelationshipsTranscript) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingListParams struct {
	// Maximum number of records to return. Defaults to 25, maximum 25.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Number of records to skip for pagination. Defaults to 0.
	Offset param.Opt[int64] `query:"offset,omitzero" json:"-"`
	// Which records to return by trash state. Defaults to "active". Use "trashed" to
	// list records currently in the trash; this additionally requires this resource's
	// `restore` scope.
	//
	// Any of "active", "trashed".
	Status MeetingListParamsStatus `query:"status,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [MeetingListParams]'s query parameters as `url.Values`.
func (r MeetingListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Which records to return by trash state. Defaults to "active". Use "trashed" to
// list records currently in the trash; this additionally requires this resource's
// `restore` scope.
type MeetingListParamsStatus string

const (
	MeetingListParamsStatusActive  MeetingListParamsStatus = "active"
	MeetingListParamsStatusTrashed MeetingListParamsStatus = "trashed"
)

type MeetingDeleteParams struct {
	Body MeetingDeleteParamsBody
	paramObj
}

func (r MeetingDeleteParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.Body)
}
func (r *MeetingDeleteParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingDeleteParamsBody struct {
	paramObj
}

func (r MeetingDeleteParamsBody) MarshalJSON() (data []byte, err error) {
	type shadow MeetingDeleteParamsBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MeetingDeleteParamsBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingNewRecordingParams struct {
	// File ID of a completed upload with purpose `meeting_transcript`.
	TranscriptFileID string `json:"transcriptFileId" api:"required"`
	// Pin this as the meeting's primary recording. Defaults to `true`. `false`
	// attaches it without pinning; on a meeting with no pinned recording, the primary
	// is chosen by source (notetaker, Gong, Granola, then uploads) and then recency,
	// so a newer upload can still become primary.
	IsCanonical param.Opt[bool] `json:"isCanonical,omitzero"`
	// File ID of a completed upload with purpose `meeting_recording`. Can also be
	// added later by updating the recording.
	MediaFileID param.Opt[string] `json:"mediaFileId,omitzero"`
	paramObj
}

func (r MeetingNewRecordingParams) MarshalJSON() (data []byte, err error) {
	type shadow MeetingNewRecordingParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MeetingNewRecordingParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingDefinitionsParams struct {
	// Include archived field and relationship definitions, and those of an archived
	// custom object type or whose other end is one. Defaults to false.
	IncludeArchived param.Opt[bool] `query:"includeArchived,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [MeetingDefinitionsParams]'s query parameters as
// `url.Values`.
func (r MeetingDefinitionsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type MeetingRestoreParams struct {
	Body MeetingRestoreParamsBody
	paramObj
}

func (r MeetingRestoreParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.Body)
}
func (r *MeetingRestoreParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingRestoreParamsBody struct {
	paramObj
}

func (r MeetingRestoreParamsBody) MarshalJSON() (data []byte, err error) {
	type shadow MeetingRestoreParamsBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MeetingRestoreParamsBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingGetRecordingParams struct {
	// Unique identifier of the meeting.
	ID string `path:"id" api:"required" json:"-"`
	paramObj
}

type MeetingUpdateRecordingParams struct {
	// Unique identifier of the meeting.
	ID string `path:"id" api:"required" json:"-"`
	// `true` pins this as the meeting's primary recording. Works for every provider,
	// but the recording needs a transcript file (`transcript` is not null). `false` is
	// rejected: to move the primary, set it on another recording.
	IsCanonical param.Opt[bool] `json:"isCanonical,omitzero"`
	// File ID of a completed upload with purpose `meeting_recording`. Adds or replaces
	// the media; a replaced file is deleted. Uploaded recordings only.
	MediaFileID param.Opt[string] `json:"mediaFileId,omitzero"`
	paramObj
}

func (r MeetingUpdateRecordingParams) MarshalJSON() (data []byte, err error) {
	type shadow MeetingUpdateRecordingParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MeetingUpdateRecordingParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
