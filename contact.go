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

// Contacts represent individual people in Lightfield. Contacts can be associated
// with one or more accounts.
//
// ContactService contains methods and other services that help with interacting
// with the Lightfield API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewContactService] method instead.
type ContactService struct {
	Options []option.RequestOption
}

// NewContactService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewContactService(opts ...option.RequestOption) (r ContactService) {
	r = ContactService{}
	r.Options = opts
	return
}

// Creates a new contact record.
//
// After creation, Lightfield automatically enriches the contact in the background
// unless `skipEnrichment` is true. Enrichment is a metered event, so when
// bulk-loading 50 or more records that do not require additional enrichment, we
// recommend setting `skipEnrichment` to true.
//
// Supports idempotency via the `Idempotency-Key` header.
//
// To avoid duplicates, we recommend a find-or-create pattern — use
// <u>[list filtering](/using-the-api/list-endpoints/#filtering)</u> to check if a
// record exists before creating.
//
// **[Required scope](/using-the-api/scopes/):** `contacts:create`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *ContactService) New(ctx context.Context, body ContactNewParams, opts ...option.RequestOption) (res *ContactCreateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/contacts"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieves a single contact by its ID. A record you may see by name only is
// returned as `{ id, restricted: { name, reason } }`, with no `fields` or
// `relationships`; check for `restricted` before reading them.
//
// **[Required scope](/using-the-api/scopes/):** `contacts:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Read
func (r *ContactService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *ContactRetrieveResponseUnion, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/contacts/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Updates an existing contact by ID. Only included fields and relationships are
// modified.
//
// Supports idempotency via the `Idempotency-Key` header.
//
// **[Required scope](/using-the-api/scopes/):** `contacts:update`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *ContactService) Update(ctx context.Context, id string, body ContactUpdateParams, opts ...option.RequestOption) (res *ContactUpdateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/contacts/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Returns a paginated list of contacts. Results are sorted by when the record was
// created in Lightfield (`createdAt`), newest first, unless you set `sort`; sort
// by `$updatedAt` to poll for changes. Filter with `field[operator]=value`
// parameters, which must all match, or with a JSON `filter` for `or` logic and
// nested groups. Use `fields` to return only the fields you need, which makes
// large pulls much smaller. Each page holds only the records you can currently
// read, so a page can contain fewer records than `limit`, or none, while more
// remain, and `totalCount` can include records you can no longer read. To read
// every record, keep advancing `offset` by `limit` until it reaches `totalCount`;
// do not stop at a short or empty page. Use `offset` and `limit` to paginate
// through results, and `$field` query parameters to filter. Pass `status=trashed`
// to list contacts currently in the trash instead of live records. Listing trashed
// records additionally requires the `contacts:restore` scope. See
// <u>[List endpoints](/using-the-api/list-endpoints/)</u> for more information
// about <u>[pagination](/using-the-api/list-endpoints/#pagination)</u> and
// <u>[filtering](/using-the-api/list-endpoints/#filtering)</u>.
//
// **[Required scope](/using-the-api/scopes/):** `contacts:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Search
func (r *ContactService) List(ctx context.Context, query ContactListParams, opts ...option.RequestOption) (res *ContactListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/contacts"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Moves a contact to the trash. The contact is soft-deleted and may be restored
// from the Lightfield UI.
//
// Calling delete on an already-trashed contact is a no-op and returns the existing
// record.
//
// **[Required scope](/using-the-api/scopes/):** `contacts:delete`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *ContactService) Delete(ctx context.Context, id string, body ContactDeleteParams, opts ...option.RequestOption) (res *ContactDeleteResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/contacts/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, body, &res, opts...)
	return res, err
}

// > [!WARNING] This endpoint is in Preview. Its parameters and response schemas
// > may change, including breaking changes, as we incorporate feedback.
//
// Creates a pipeline on the object type. Each stage receives a UUIDv4 unless the
// caller supplies its ID.
//
// A name, slug or stage ID that another pipeline on the object type has is refused
// with 409 and a `code` of `crm.pipeline.name_taken`, `crm.pipeline.slug_taken` or
// `crm.pipeline.stage_id_taken`. Stage IDs on an object type must also be distinct
// after ignoring case, hyphens, and underscores. A new collision with an existing
// stage returns 409 `crm.pipeline.stage_id_taken`; one between two new stages in
// the request returns 422. A stage ID that newly conflicts with another stage’s
// label, in either its stored or published spelling, is refused with 409
// `crm.pipeline.stage_id_taken`. A name or stage ID can be taken once the other
// pipeline gives it up, so the request can be sent again then. A workspace without
// multiple pipelines is refused with 403 `crm.pipeline.configuration_disabled`.
//
// Requires a workspace owner or admin.
//
// **[Required scopes](/using-the-api/scopes/):** `contacts:read` and
// `config:create`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *ContactService) NewPipeline(ctx context.Context, body ContactNewPipelineParams, opts ...option.RequestOption) (res *ContactCreatePipelineResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/contacts/pipelines"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Returns the schema for all field and relationship definitions available on
// contacts, including both system-defined and custom fields. Useful for
// understanding the shape of contact data before creating or updating records. See
// <u>[Fields and relationships](/using-the-api/fields-and-relationships/)</u> for
// more details.
//
// **[Required scope](/using-the-api/scopes/):** `contacts:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Read
func (r *ContactService) Definitions(ctx context.Context, query ContactDefinitionsParams, opts ...option.RequestOption) (res *ContactDefinitionsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/contacts/definitions"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// > [!WARNING] This endpoint is in Preview. Its parameters and response schemas
// > may change, including breaking changes, as we incorporate feedback.
//
// Deletes the pipeline and its stages, clearing the stage of every record in one.
// Automations and saved filters that reference it are left as they are. With
// `dryRun=true`, runs every check and returns the count without deleting anything.
// A workspace without multiple pipelines is refused with 403
// `crm.pipeline.configuration_disabled`.
//
// Requires a workspace owner or admin.
//
// **[Required scopes](/using-the-api/scopes/):** `contacts:read` and
// `config:delete`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *ContactService) DeletePipeline(ctx context.Context, id string, params ContactDeletePipelineParams, opts ...option.RequestOption) (res *ContactDeletePipelineResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/contacts/pipelines/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, params, &res, opts...)
	return res, err
}

// Returns the value-change history for a single field on a record, newest first.
// Consecutive identical values are collapsed. History is cursor-paginated: pass
// `nextCursor` from the previous response as `after` to page through older values.
// Only attribute-backed fields (custom attributes and attribute-backed system
// fields) have history — column-backed system fields return an error. A record you
// may see by name only has no visible history and returns 404, like a record that
// does not exist.
//
// **[Required scope](/using-the-api/scopes/):** `contacts:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Read
func (r *ContactService) FieldHistory(ctx context.Context, fieldKey string, params ContactFieldHistoryParams, opts ...option.RequestOption) (res *ContactFieldHistoryResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.ID == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if fieldKey == "" {
		err = errors.New("missing required fieldKey parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/contacts/%s/fields/%s/history", url.PathEscape(params.ID), url.PathEscape(fieldKey))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &res, opts...)
	return res, err
}

// Restores a trashed contact, bringing it back to active. Find trashed contacts
// via `GET /v1/contacts?status=trashed`.
//
// Calling restore on a contact that is not trashed is a no-op and returns the
// existing record.
//
// **[Required scope](/using-the-api/scopes/):** `contacts:restore`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *ContactService) Restore(ctx context.Context, id string, body ContactRestoreParams, opts ...option.RequestOption) (res *ContactRestoreResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/contacts/%s/restore", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// > [!WARNING] This endpoint is in Preview. Its parameters and response schemas
// > may change, including breaking changes, as we incorporate feedback.
//
// Requires a workspace owner or admin. Creates, changes, archives and restores
// definitions, keyed the way `GET` returns them. A key that names no definition
// creates one; a key that names one changes only the properties sent, and restores
// it first if it is archived. Sending the same request again changes nothing.
//
// Every definition is checked before any is written. If any check fails, nothing
// is changed and the response is 422, or 409 when a definition that already exists
// disagrees with the request, with every problem listed under `issues`. The writes
// themselves are independent: in the rare case one fails after the checks pass,
// the others are still written, and the response is 409 with the written
// definitions listed under `applied`. If another request is writing definitions at
// the same time, the response can be 429 with nothing changed; send the request
// again.
//
// Pipeline and stage fields cannot be changed through this endpoint. Labels are
// stored without leading or trailing whitespace. Labels, new keys and new option
// IDs can be at most 255 characters.
//
// Validation rules and `required` on fields are available only where `GET` lists
// them. A rule that uses a field created by the same request is checked only when
// it is saved, after that field is written.
//
// **[Required scopes](/using-the-api/scopes/):** `contacts:read`, plus
// `config:create` to create, `config:update` to change or restore, `config:delete`
// to archive or delete a rule
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *ContactService) UpdateDefinitions(ctx context.Context, body ContactUpdateDefinitionsParams, opts ...option.RequestOption) (res *ContactUpdateDefinitionsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/contacts/definitions"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// > [!WARNING] This endpoint is in Preview. Its parameters and response schemas
// > may change, including breaking changes, as we incorporate feedback.
//
// Changes only the properties sent. A stage entry without an ID creates a new
// stage on each request. Use the returned IDs on subsequent updates to keep those
// stages and their record assignments. If the list omits an existing stage, the
// update returns 409 `crm.pipeline.stage_removal_unconfirmed` and lists the stages
// it would delete. Repeat with `force=true` to confirm. With `dryRun=true`, runs
// every check and returns `{ affectedRecordCount }`, the records whose stage the
// update would clear, without changing anything. A dry run needs no `force`.
//
// A name, slug or stage ID that another pipeline on the object type has is refused
// with 409 and a `code` of `crm.pipeline.name_taken`, `crm.pipeline.slug_taken` or
// `crm.pipeline.stage_id_taken`. Stage IDs on an object type must also be distinct
// after ignoring case, hyphens, and underscores. A new collision with an existing
// stage returns 409 `crm.pipeline.stage_id_taken`; one between two new stages in
// the request returns 422. A stage ID that newly conflicts with another stage’s
// label, in either its stored or published spelling, is refused with 409
// `crm.pipeline.stage_id_taken`. A name or stage ID can be taken once the other
// pipeline gives it up, so the request can be sent again then. A workspace without
// multiple pipelines is refused with 403 `crm.pipeline.configuration_disabled`.
//
// Requires a workspace owner or admin.
//
// **[Required scopes](/using-the-api/scopes/):** `contacts:read` and
// `config:update`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *ContactService) UpdatePipeline(ctx context.Context, id string, params ContactUpdatePipelineParams, opts ...option.RequestOption) (res *ContactUpdatePipelineResponseUnion, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/contacts/pipelines/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

type ContactCreatePipelineResponse struct {
	// Unique identifier of the pipeline.
	ID string `json:"id" api:"required"`
	// Description of the pipeline, or null.
	Description string `json:"description" api:"required"`
	// Whether stages carry a `forecastPercentage`. Turning it off clears every stage
	// forecast.
	ForecastEnabled bool `json:"forecastEnabled" api:"required"`
	// Display name of the pipeline.
	Name string `json:"name" api:"required"`
	// Key derived from the name when the pipeline was created, unique on the object
	// type. Pipelines provisioned by Lightfield use a `$` prefix (e.g.
	// `$default-pipeline`).
	Slug string `json:"slug" api:"required"`
	// Stages in display order. Each `id` is the option ID records hold in `$stage`.
	Stages []ContactCreatePipelineResponseStage `json:"stages" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID              respjson.Field
		Description     respjson.Field
		ForecastEnabled respjson.Field
		Name            respjson.Field
		Slug            respjson.Field
		Stages          respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContactCreatePipelineResponse) RawJSON() string { return r.JSON.raw }
func (r *ContactCreatePipelineResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactCreatePipelineResponseStage struct {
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
	// Forecast weighting of the option from 0 to 100, or null when none is set. Absent
	// on selects whose options take no forecast.
	ForecastPercentage float64 `json:"forecastPercentage" api:"nullable"`
	// Icon the option is displayed with, `BACKLOG` when none was chosen. Present only
	// on $stage.
	//
	// Any of "BACKLOG", "QUALIFICATION", "DISCOVERY", "ACTIVE", "NEGOTIATION",
	// "CLOSED_WON", "CLOSED_LOST".
	Icon string `json:"icon"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                 respjson.Field
		Label              respjson.Field
		Category           respjson.Field
		Color              respjson.Field
		Description        respjson.Field
		ForecastPercentage respjson.Field
		Icon               respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContactCreatePipelineResponseStage) RawJSON() string { return r.JSON.raw }
func (r *ContactCreatePipelineResponseStage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactCreateResponse struct {
	// Unique identifier for the entity.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp of when the entity was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Map of field names to their typed values. System fields are prefixed with `$`
	// (e.g. `$name`, `$email`); custom attributes use their bare slug.
	Fields map[string]ContactCreateResponseField `json:"fields" api:"required"`
	// URL to view the entity in the Lightfield web app, or null.
	HTTPLink string `json:"httpLink" api:"required"`
	// Map of relationship names to their associated entities. System relationships are
	// prefixed with `$` (e.g. `$owner`, `$contact`). A self-referential relationship
	// keeps its merged values and includes optional directional values. List filters
	// select the current record's role with `:asSource` or `:asDestination`, for
	// example `?parent:asSource[contains]=account_id`.
	Relationships map[string]ContactCreateResponseRelationship `json:"relationships" api:"required"`
	// ISO 8601 timestamp of when the entity was last updated, or null.
	UpdatedAt string `json:"updatedAt" api:"required"`
	// External identifier for the entity, or null if unset.
	ExternalID string `json:"externalId" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID            respjson.Field
		CreatedAt     respjson.Field
		Fields        respjson.Field
		HTTPLink      respjson.Field
		Relationships respjson.Field
		UpdatedAt     respjson.Field
		ExternalID    respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContactCreateResponse) RawJSON() string { return r.JSON.raw }
func (r *ContactCreateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactCreateResponseField struct {
	// The field value, or null if unset.
	Value ContactCreateResponseFieldValueUnion `json:"value" api:"required"`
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
func (r ContactCreateResponseField) RawJSON() string { return r.JSON.raw }
func (r *ContactCreateResponseField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ContactCreateResponseFieldValueUnion contains all possible properties and values
// from [string], [float64], [bool], [[]string],
// [ContactCreateResponseFieldValueAddress],
// [ContactCreateResponseFieldValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type ContactCreateResponseFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [ContactCreateResponseFieldValueAddress].
	City string `json:"city"`
	// This field is from variant [ContactCreateResponseFieldValueAddress].
	Country string `json:"country"`
	// This field is from variant [ContactCreateResponseFieldValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [ContactCreateResponseFieldValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [ContactCreateResponseFieldValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [ContactCreateResponseFieldValueAddress].
	State string `json:"state"`
	// This field is from variant [ContactCreateResponseFieldValueAddress].
	Street string `json:"street"`
	// This field is from variant [ContactCreateResponseFieldValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [ContactCreateResponseFieldValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [ContactCreateResponseFieldValueFullName].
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

func (u ContactCreateResponseFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactCreateResponseFieldValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactCreateResponseFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactCreateResponseFieldValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactCreateResponseFieldValueUnion) AsAddress() (v ContactCreateResponseFieldValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactCreateResponseFieldValueUnion) AsFullName() (v ContactCreateResponseFieldValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u ContactCreateResponseFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *ContactCreateResponseFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactCreateResponseFieldValueAddress struct {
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
func (r ContactCreateResponseFieldValueAddress) RawJSON() string { return r.JSON.raw }
func (r *ContactCreateResponseFieldValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactCreateResponseFieldValueFullName struct {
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
func (r ContactCreateResponseFieldValueFullName) RawJSON() string { return r.JSON.raw }
func (r *ContactCreateResponseFieldValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactCreateResponseRelationship struct {
	// Whether the relationship is `has_one` or `has_many`.
	Cardinality string `json:"cardinality" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// IDs of the related entities.
	Values []string `json:"values" api:"required"`
	// Directional values for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions ContactCreateResponseRelationshipDirections `json:"directions"`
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
func (r ContactCreateResponseRelationship) RawJSON() string { return r.JSON.raw }
func (r *ContactCreateResponseRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional values for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type ContactCreateResponseRelationshipDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination ContactCreateResponseRelationshipDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource ContactCreateResponseRelationshipDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContactCreateResponseRelationshipDirections) RawJSON() string { return r.JSON.raw }
func (r *ContactCreateResponseRelationshipDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type ContactCreateResponseRelationshipDirectionsAsDestination struct {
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
func (r ContactCreateResponseRelationshipDirectionsAsDestination) RawJSON() string { return r.JSON.raw }
func (r *ContactCreateResponseRelationshipDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type ContactCreateResponseRelationshipDirectionsAsSource struct {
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
func (r ContactCreateResponseRelationshipDirectionsAsSource) RawJSON() string { return r.JSON.raw }
func (r *ContactCreateResponseRelationshipDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactDefinitionsResponse struct {
	// Map of field keys to their definitions, including both system and custom fields.
	FieldDefinitions map[string]ContactDefinitionsResponseFieldDefinition `json:"fieldDefinitions" api:"required"`
	// The object type these definitions belong to (e.g. `account`).
	ObjectType string `json:"objectType" api:"required"`
	// Map of relationship keys to their definitions. Self-referential relationships
	// include optional directional metadata on the bare definition.
	RelationshipDefinitions map[string]ContactDefinitionsResponseRelationshipDefinition `json:"relationshipDefinitions" api:"required"`
	// Map of relationship group keys to their definitions. A group collects
	// relationships between the same two object types, such as the roles a contact can
	// hold on an opportunity. Relationships name their group with `groupKey`.
	RelationshipGroupDefinitions map[string]ContactDefinitionsResponseRelationshipGroupDefinition `json:"relationshipGroupDefinitions" api:"required"`
	// Map of rule keys to the validation rules records of this object type must meet.
	// Required fields are listed as `required` on the field instead. Absent when
	// validation rules are not available for the object type.
	ValidationRules map[string]ContactDefinitionsResponseValidationRule `json:"validationRules"`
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
func (r ContactDefinitionsResponse) RawJSON() string { return r.JSON.raw }
func (r *ContactDefinitionsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactDefinitionsResponseFieldDefinition struct {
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
	TypeConfiguration ContactDefinitionsResponseFieldDefinitionTypeConfiguration `json:"typeConfiguration" api:"required"`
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
func (r ContactDefinitionsResponseFieldDefinition) RawJSON() string { return r.JSON.raw }
func (r *ContactDefinitionsResponseFieldDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Type-specific configuration (e.g. select options, currency code). A key the
// field type does not support is absent; a supported key with nothing set is null.
type ContactDefinitionsResponseFieldDefinitionTypeConfiguration struct {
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
	Options []ContactDefinitionsResponseFieldDefinitionTypeConfigurationOption `json:"options"`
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
func (r ContactDefinitionsResponseFieldDefinitionTypeConfiguration) RawJSON() string {
	return r.JSON.raw
}
func (r *ContactDefinitionsResponseFieldDefinitionTypeConfiguration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactDefinitionsResponseFieldDefinitionTypeConfigurationOption struct {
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
func (r ContactDefinitionsResponseFieldDefinitionTypeConfigurationOption) RawJSON() string {
	return r.JSON.raw
}
func (r *ContactDefinitionsResponseFieldDefinitionTypeConfigurationOption) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactDefinitionsResponseRelationshipDefinition struct {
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
	Directions ContactDefinitionsResponseRelationshipDefinitionDirections `json:"directions"`
	// Whether synced emails and meetings of the linked contacts, or of the linked
	// accounts' contacts, also show on the custom object's records. Present only on a
	// relationship between a custom object type and `$contact` or `$account`.
	ForwardSyncedActivity bool `json:"forwardSyncedActivity"`
	// Key of the relationship group this relationship belongs to, as listed under
	// `relationshipGroupDefinitions`. Absent when the relationship is not in a group.
	GroupKey string `json:"groupKey"`
	// How the same relationship reads from the related object type.
	Inverse ContactDefinitionsResponseRelationshipDefinitionInverse `json:"inverse"`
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
func (r ContactDefinitionsResponseRelationshipDefinition) RawJSON() string { return r.JSON.raw }
func (r *ContactDefinitionsResponseRelationshipDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional metadata for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type ContactDefinitionsResponseRelationshipDefinitionDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination ContactDefinitionsResponseRelationshipDefinitionDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource ContactDefinitionsResponseRelationshipDefinitionDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContactDefinitionsResponseRelationshipDefinitionDirections) RawJSON() string {
	return r.JSON.raw
}
func (r *ContactDefinitionsResponseRelationshipDefinitionDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type ContactDefinitionsResponseRelationshipDefinitionDirectionsAsDestination struct {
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
func (r ContactDefinitionsResponseRelationshipDefinitionDirectionsAsDestination) RawJSON() string {
	return r.JSON.raw
}
func (r *ContactDefinitionsResponseRelationshipDefinitionDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type ContactDefinitionsResponseRelationshipDefinitionDirectionsAsSource struct {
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
func (r ContactDefinitionsResponseRelationshipDefinitionDirectionsAsSource) RawJSON() string {
	return r.JSON.raw
}
func (r *ContactDefinitionsResponseRelationshipDefinitionDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How the same relationship reads from the related object type.
type ContactDefinitionsResponseRelationshipDefinitionInverse struct {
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
func (r ContactDefinitionsResponseRelationshipDefinitionInverse) RawJSON() string { return r.JSON.raw }
func (r *ContactDefinitionsResponseRelationshipDefinitionInverse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactDefinitionsResponseRelationshipGroupDefinition struct {
	// Unique identifier of the relationship group.
	ID string `json:"id" api:"required"`
	// Whether the relationship group is archived.
	Archived bool `json:"archived" api:"required"`
	// When the relationship group was archived, or null if active.
	ArchivedAt time.Time `json:"archivedAt" api:"required" format:"date-time"`
	// How the same group reads from the related object type.
	Inverse ContactDefinitionsResponseRelationshipGroupDefinitionInverse `json:"inverse" api:"required"`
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
func (r ContactDefinitionsResponseRelationshipGroupDefinition) RawJSON() string { return r.JSON.raw }
func (r *ContactDefinitionsResponseRelationshipGroupDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How the same group reads from the related object type.
type ContactDefinitionsResponseRelationshipGroupDefinitionInverse struct {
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
func (r ContactDefinitionsResponseRelationshipGroupDefinitionInverse) RawJSON() string {
	return r.JSON.raw
}
func (r *ContactDefinitionsResponseRelationshipGroupDefinitionInverse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactDefinitionsResponseValidationRule struct {
	// Name of the rule, shown when a write breaks it.
	Name string `json:"name" api:"required"`
	// What a record the rule applies to must meet.
	Require []ContactDefinitionsResponseValidationRuleRequire `json:"require" api:"required"`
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
func (r ContactDefinitionsResponseValidationRule) RawJSON() string { return r.JSON.raw }
func (r *ContactDefinitionsResponseValidationRule) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactDefinitionsResponseValidationRuleRequire struct {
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
func (r ContactDefinitionsResponseValidationRuleRequire) RawJSON() string { return r.JSON.raw }
func (r *ContactDefinitionsResponseValidationRuleRequire) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactDeletePipelineResponse struct {
	// Number of records whose stage is, or would be, cleared.
	AffectedRecordCount int64 `json:"affectedRecordCount" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AffectedRecordCount respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContactDeletePipelineResponse) RawJSON() string { return r.JSON.raw }
func (r *ContactDeletePipelineResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactDeleteResponse struct {
	// Unique identifier for the entity.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp of when the entity was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Map of field names to their typed values. System fields are prefixed with `$`
	// (e.g. `$name`, `$email`); custom attributes use their bare slug.
	Fields map[string]ContactDeleteResponseField `json:"fields" api:"required"`
	// URL to view the entity in the Lightfield web app, or null.
	HTTPLink string `json:"httpLink" api:"required"`
	// Map of relationship names to their associated entities. System relationships are
	// prefixed with `$` (e.g. `$owner`, `$contact`). A self-referential relationship
	// keeps its merged values and includes optional directional values. List filters
	// select the current record's role with `:asSource` or `:asDestination`, for
	// example `?parent:asSource[contains]=account_id`.
	Relationships map[string]ContactDeleteResponseRelationship `json:"relationships" api:"required"`
	// ISO 8601 timestamp of when the entity was last updated, or null.
	UpdatedAt string `json:"updatedAt" api:"required"`
	// External identifier for the entity, or null if unset.
	ExternalID string `json:"externalId" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID            respjson.Field
		CreatedAt     respjson.Field
		Fields        respjson.Field
		HTTPLink      respjson.Field
		Relationships respjson.Field
		UpdatedAt     respjson.Field
		ExternalID    respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContactDeleteResponse) RawJSON() string { return r.JSON.raw }
func (r *ContactDeleteResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactDeleteResponseField struct {
	// The field value, or null if unset.
	Value ContactDeleteResponseFieldValueUnion `json:"value" api:"required"`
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
func (r ContactDeleteResponseField) RawJSON() string { return r.JSON.raw }
func (r *ContactDeleteResponseField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ContactDeleteResponseFieldValueUnion contains all possible properties and values
// from [string], [float64], [bool], [[]string],
// [ContactDeleteResponseFieldValueAddress],
// [ContactDeleteResponseFieldValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type ContactDeleteResponseFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [ContactDeleteResponseFieldValueAddress].
	City string `json:"city"`
	// This field is from variant [ContactDeleteResponseFieldValueAddress].
	Country string `json:"country"`
	// This field is from variant [ContactDeleteResponseFieldValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [ContactDeleteResponseFieldValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [ContactDeleteResponseFieldValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [ContactDeleteResponseFieldValueAddress].
	State string `json:"state"`
	// This field is from variant [ContactDeleteResponseFieldValueAddress].
	Street string `json:"street"`
	// This field is from variant [ContactDeleteResponseFieldValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [ContactDeleteResponseFieldValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [ContactDeleteResponseFieldValueFullName].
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

func (u ContactDeleteResponseFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactDeleteResponseFieldValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactDeleteResponseFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactDeleteResponseFieldValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactDeleteResponseFieldValueUnion) AsAddress() (v ContactDeleteResponseFieldValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactDeleteResponseFieldValueUnion) AsFullName() (v ContactDeleteResponseFieldValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u ContactDeleteResponseFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *ContactDeleteResponseFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactDeleteResponseFieldValueAddress struct {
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
func (r ContactDeleteResponseFieldValueAddress) RawJSON() string { return r.JSON.raw }
func (r *ContactDeleteResponseFieldValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactDeleteResponseFieldValueFullName struct {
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
func (r ContactDeleteResponseFieldValueFullName) RawJSON() string { return r.JSON.raw }
func (r *ContactDeleteResponseFieldValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactDeleteResponseRelationship struct {
	// Whether the relationship is `has_one` or `has_many`.
	Cardinality string `json:"cardinality" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// IDs of the related entities.
	Values []string `json:"values" api:"required"`
	// Directional values for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions ContactDeleteResponseRelationshipDirections `json:"directions"`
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
func (r ContactDeleteResponseRelationship) RawJSON() string { return r.JSON.raw }
func (r *ContactDeleteResponseRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional values for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type ContactDeleteResponseRelationshipDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination ContactDeleteResponseRelationshipDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource ContactDeleteResponseRelationshipDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContactDeleteResponseRelationshipDirections) RawJSON() string { return r.JSON.raw }
func (r *ContactDeleteResponseRelationshipDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type ContactDeleteResponseRelationshipDirectionsAsDestination struct {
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
func (r ContactDeleteResponseRelationshipDirectionsAsDestination) RawJSON() string { return r.JSON.raw }
func (r *ContactDeleteResponseRelationshipDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type ContactDeleteResponseRelationshipDirectionsAsSource struct {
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
func (r ContactDeleteResponseRelationshipDirectionsAsSource) RawJSON() string { return r.JSON.raw }
func (r *ContactDeleteResponseRelationshipDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactFieldHistoryResponse struct {
	// Recorded values for the field, newest first.
	Data []ContactFieldHistoryResponseData `json:"data" api:"required"`
	// Whether more history exists beyond this page.
	HasMore bool `json:"hasMore" api:"required"`
	// Cursor to pass as `after` to fetch the next page, or null when there are no more
	// entries.
	NextCursor string `json:"nextCursor" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		HasMore     respjson.Field
		NextCursor  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContactFieldHistoryResponse) RawJSON() string { return r.JSON.raw }
func (r *ContactFieldHistoryResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A single recorded version of a field value.
type ContactFieldHistoryResponseData struct {
	// Who chose this value, or null when unknown, as for values recorded before actors
	// were. For staff and API keys, `principalId` is null and `id` names only the kind
	// and delegation; the audit log has the full actor.
	Actor ContactFieldHistoryResponseDataActor `json:"actor" api:"required"`
	// Human-readable rendering of the value (e.g. a select option label), suitable for
	// display.
	DisplayValue string `json:"displayValue" api:"required"`
	// True for the record’s original value. Only set when the full history fits in the
	// response (never on a truncated/paginated page).
	IsCreate bool `json:"isCreate" api:"required"`
	// ISO 8601 timestamp of when this value was recorded.
	RecordedAt string `json:"recordedAt" api:"required"`
	// The field value, or null if unset.
	Value ContactFieldHistoryResponseDataValueUnion `json:"value" api:"required"`
	// The data type of the field.
	//
	// Any of "ADDRESS", "CHECKBOX", "CURRENCY", "DATE", "DATETIME", "EMAIL",
	// "FULL_NAME", "MARKDOWN", "MULTI_SELECT", "NUMBER", "SINGLE_SELECT",
	// "SOCIAL_HANDLE", "TELEPHONE", "TEXT", "URL", "HTML".
	ValueType string `json:"valueType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Actor        respjson.Field
		DisplayValue respjson.Field
		IsCreate     respjson.Field
		RecordedAt   respjson.Field
		Value        respjson.Field
		ValueType    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContactFieldHistoryResponseData) RawJSON() string { return r.JSON.raw }
func (r *ContactFieldHistoryResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who chose this value, or null when unknown, as for values recorded before actors
// were. For staff and API keys, `principalId` is null and `id` names only the kind
// and delegation; the audit log has the full actor.
type ContactFieldHistoryResponseDataActor struct {
	// Stable identifier of who made the change.
	ID string `json:"id" api:"required"`
	// The member whose authority was used, or null.
	Delegation ContactFieldHistoryResponseDataActorDelegation `json:"delegation" api:"required"`
	// What made the change: `user`, `staff`, `agent`, `app`, `apiKey`, `automation`,
	// `system` or `unverified`.
	Kind string `json:"kind" api:"required"`
	// Who acted, within `kind`: a user (`usr_`) or automation (`aut_`) id, or an app
	// id; for an agent, its name such as `chat`; for the system, the reason such as
	// `EMAIL_SYNC`. Null when unverified, and for staff and API keys.
	PrincipalID string `json:"principalId" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Delegation  respjson.Field
		Kind        respjson.Field
		PrincipalID respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContactFieldHistoryResponseDataActor) RawJSON() string { return r.JSON.raw }
func (r *ContactFieldHistoryResponseDataActor) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The member whose authority was used, or null.
type ContactFieldHistoryResponseDataActorDelegation struct {
	// `for` when an agent, app, API key or automation acted for the member; `as` when
	// someone impersonated them.
	//
	// Any of "for", "as".
	Mode string `json:"mode" api:"required"`
	// The member's user id, prefixed `usr_`.
	UserID string `json:"userId" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Mode        respjson.Field
		UserID      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContactFieldHistoryResponseDataActorDelegation) RawJSON() string { return r.JSON.raw }
func (r *ContactFieldHistoryResponseDataActorDelegation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ContactFieldHistoryResponseDataValueUnion contains all possible properties and
// values from [string], [float64], [bool], [[]string],
// [ContactFieldHistoryResponseDataValueAddress],
// [ContactFieldHistoryResponseDataValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type ContactFieldHistoryResponseDataValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [ContactFieldHistoryResponseDataValueAddress].
	City string `json:"city"`
	// This field is from variant [ContactFieldHistoryResponseDataValueAddress].
	Country string `json:"country"`
	// This field is from variant [ContactFieldHistoryResponseDataValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [ContactFieldHistoryResponseDataValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [ContactFieldHistoryResponseDataValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [ContactFieldHistoryResponseDataValueAddress].
	State string `json:"state"`
	// This field is from variant [ContactFieldHistoryResponseDataValueAddress].
	Street string `json:"street"`
	// This field is from variant [ContactFieldHistoryResponseDataValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [ContactFieldHistoryResponseDataValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [ContactFieldHistoryResponseDataValueFullName].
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

func (u ContactFieldHistoryResponseDataValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactFieldHistoryResponseDataValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactFieldHistoryResponseDataValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactFieldHistoryResponseDataValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactFieldHistoryResponseDataValueUnion) AsAddress() (v ContactFieldHistoryResponseDataValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactFieldHistoryResponseDataValueUnion) AsFullName() (v ContactFieldHistoryResponseDataValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u ContactFieldHistoryResponseDataValueUnion) RawJSON() string { return u.JSON.raw }

func (r *ContactFieldHistoryResponseDataValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactFieldHistoryResponseDataValueAddress struct {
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
func (r ContactFieldHistoryResponseDataValueAddress) RawJSON() string { return r.JSON.raw }
func (r *ContactFieldHistoryResponseDataValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactFieldHistoryResponseDataValueFullName struct {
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
func (r ContactFieldHistoryResponseDataValueFullName) RawJSON() string { return r.JSON.raw }
func (r *ContactFieldHistoryResponseDataValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactListResponse struct {
	// Array of entity objects for the current page.
	Data []ContactListResponseData `json:"data" api:"required"`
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
func (r ContactListResponse) RawJSON() string { return r.JSON.raw }
func (r *ContactListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactListResponseData struct {
	// Unique identifier for the entity.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp of when the entity was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Map of field names to their typed values. System fields are prefixed with `$`
	// (e.g. `$name`, `$email`); custom attributes use their bare slug.
	Fields map[string]ContactListResponseDataField `json:"fields" api:"required"`
	// URL to view the entity in the Lightfield web app, or null.
	HTTPLink string `json:"httpLink" api:"required"`
	// Map of relationship names to their associated entities. System relationships are
	// prefixed with `$` (e.g. `$owner`, `$contact`). A self-referential relationship
	// keeps its merged values and includes optional directional values. List filters
	// select the current record's role with `:asSource` or `:asDestination`, for
	// example `?parent:asSource[contains]=account_id`.
	Relationships map[string]ContactListResponseDataRelationship `json:"relationships" api:"required"`
	// ISO 8601 timestamp of when the entity was last updated, or null.
	UpdatedAt string `json:"updatedAt" api:"required"`
	// External identifier for the entity, or null if unset.
	ExternalID string `json:"externalId" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID            respjson.Field
		CreatedAt     respjson.Field
		Fields        respjson.Field
		HTTPLink      respjson.Field
		Relationships respjson.Field
		UpdatedAt     respjson.Field
		ExternalID    respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContactListResponseData) RawJSON() string { return r.JSON.raw }
func (r *ContactListResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactListResponseDataField struct {
	// The field value, or null if unset.
	Value ContactListResponseDataFieldValueUnion `json:"value" api:"required"`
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
func (r ContactListResponseDataField) RawJSON() string { return r.JSON.raw }
func (r *ContactListResponseDataField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ContactListResponseDataFieldValueUnion contains all possible properties and
// values from [string], [float64], [bool], [[]string],
// [ContactListResponseDataFieldValueAddress],
// [ContactListResponseDataFieldValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type ContactListResponseDataFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [ContactListResponseDataFieldValueAddress].
	City string `json:"city"`
	// This field is from variant [ContactListResponseDataFieldValueAddress].
	Country string `json:"country"`
	// This field is from variant [ContactListResponseDataFieldValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [ContactListResponseDataFieldValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [ContactListResponseDataFieldValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [ContactListResponseDataFieldValueAddress].
	State string `json:"state"`
	// This field is from variant [ContactListResponseDataFieldValueAddress].
	Street string `json:"street"`
	// This field is from variant [ContactListResponseDataFieldValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [ContactListResponseDataFieldValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [ContactListResponseDataFieldValueFullName].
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

func (u ContactListResponseDataFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactListResponseDataFieldValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactListResponseDataFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactListResponseDataFieldValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactListResponseDataFieldValueUnion) AsAddress() (v ContactListResponseDataFieldValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactListResponseDataFieldValueUnion) AsFullName() (v ContactListResponseDataFieldValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u ContactListResponseDataFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *ContactListResponseDataFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactListResponseDataFieldValueAddress struct {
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
func (r ContactListResponseDataFieldValueAddress) RawJSON() string { return r.JSON.raw }
func (r *ContactListResponseDataFieldValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactListResponseDataFieldValueFullName struct {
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
func (r ContactListResponseDataFieldValueFullName) RawJSON() string { return r.JSON.raw }
func (r *ContactListResponseDataFieldValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactListResponseDataRelationship struct {
	// Whether the relationship is `has_one` or `has_many`.
	Cardinality string `json:"cardinality" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// IDs of the related entities.
	Values []string `json:"values" api:"required"`
	// Directional values for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions ContactListResponseDataRelationshipDirections `json:"directions"`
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
func (r ContactListResponseDataRelationship) RawJSON() string { return r.JSON.raw }
func (r *ContactListResponseDataRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional values for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type ContactListResponseDataRelationshipDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination ContactListResponseDataRelationshipDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource ContactListResponseDataRelationshipDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContactListResponseDataRelationshipDirections) RawJSON() string { return r.JSON.raw }
func (r *ContactListResponseDataRelationshipDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type ContactListResponseDataRelationshipDirectionsAsDestination struct {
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
func (r ContactListResponseDataRelationshipDirectionsAsDestination) RawJSON() string {
	return r.JSON.raw
}
func (r *ContactListResponseDataRelationshipDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type ContactListResponseDataRelationshipDirectionsAsSource struct {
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
func (r ContactListResponseDataRelationshipDirectionsAsSource) RawJSON() string { return r.JSON.raw }
func (r *ContactListResponseDataRelationshipDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactRestoreResponse struct {
	// Unique identifier for the entity.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp of when the entity was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Map of field names to their typed values. System fields are prefixed with `$`
	// (e.g. `$name`, `$email`); custom attributes use their bare slug.
	Fields map[string]ContactRestoreResponseField `json:"fields" api:"required"`
	// URL to view the entity in the Lightfield web app, or null.
	HTTPLink string `json:"httpLink" api:"required"`
	// Map of relationship names to their associated entities. System relationships are
	// prefixed with `$` (e.g. `$owner`, `$contact`). A self-referential relationship
	// keeps its merged values and includes optional directional values. List filters
	// select the current record's role with `:asSource` or `:asDestination`, for
	// example `?parent:asSource[contains]=account_id`.
	Relationships map[string]ContactRestoreResponseRelationship `json:"relationships" api:"required"`
	// ISO 8601 timestamp of when the entity was last updated, or null.
	UpdatedAt string `json:"updatedAt" api:"required"`
	// External identifier for the entity, or null if unset.
	ExternalID string `json:"externalId" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID            respjson.Field
		CreatedAt     respjson.Field
		Fields        respjson.Field
		HTTPLink      respjson.Field
		Relationships respjson.Field
		UpdatedAt     respjson.Field
		ExternalID    respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContactRestoreResponse) RawJSON() string { return r.JSON.raw }
func (r *ContactRestoreResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactRestoreResponseField struct {
	// The field value, or null if unset.
	Value ContactRestoreResponseFieldValueUnion `json:"value" api:"required"`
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
func (r ContactRestoreResponseField) RawJSON() string { return r.JSON.raw }
func (r *ContactRestoreResponseField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ContactRestoreResponseFieldValueUnion contains all possible properties and
// values from [string], [float64], [bool], [[]string],
// [ContactRestoreResponseFieldValueAddress],
// [ContactRestoreResponseFieldValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type ContactRestoreResponseFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [ContactRestoreResponseFieldValueAddress].
	City string `json:"city"`
	// This field is from variant [ContactRestoreResponseFieldValueAddress].
	Country string `json:"country"`
	// This field is from variant [ContactRestoreResponseFieldValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [ContactRestoreResponseFieldValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [ContactRestoreResponseFieldValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [ContactRestoreResponseFieldValueAddress].
	State string `json:"state"`
	// This field is from variant [ContactRestoreResponseFieldValueAddress].
	Street string `json:"street"`
	// This field is from variant [ContactRestoreResponseFieldValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [ContactRestoreResponseFieldValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [ContactRestoreResponseFieldValueFullName].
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

func (u ContactRestoreResponseFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactRestoreResponseFieldValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactRestoreResponseFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactRestoreResponseFieldValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactRestoreResponseFieldValueUnion) AsAddress() (v ContactRestoreResponseFieldValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactRestoreResponseFieldValueUnion) AsFullName() (v ContactRestoreResponseFieldValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u ContactRestoreResponseFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *ContactRestoreResponseFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactRestoreResponseFieldValueAddress struct {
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
func (r ContactRestoreResponseFieldValueAddress) RawJSON() string { return r.JSON.raw }
func (r *ContactRestoreResponseFieldValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactRestoreResponseFieldValueFullName struct {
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
func (r ContactRestoreResponseFieldValueFullName) RawJSON() string { return r.JSON.raw }
func (r *ContactRestoreResponseFieldValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactRestoreResponseRelationship struct {
	// Whether the relationship is `has_one` or `has_many`.
	Cardinality string `json:"cardinality" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// IDs of the related entities.
	Values []string `json:"values" api:"required"`
	// Directional values for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions ContactRestoreResponseRelationshipDirections `json:"directions"`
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
func (r ContactRestoreResponseRelationship) RawJSON() string { return r.JSON.raw }
func (r *ContactRestoreResponseRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional values for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type ContactRestoreResponseRelationshipDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination ContactRestoreResponseRelationshipDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource ContactRestoreResponseRelationshipDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContactRestoreResponseRelationshipDirections) RawJSON() string { return r.JSON.raw }
func (r *ContactRestoreResponseRelationshipDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type ContactRestoreResponseRelationshipDirectionsAsDestination struct {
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
func (r ContactRestoreResponseRelationshipDirectionsAsDestination) RawJSON() string {
	return r.JSON.raw
}
func (r *ContactRestoreResponseRelationshipDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type ContactRestoreResponseRelationshipDirectionsAsSource struct {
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
func (r ContactRestoreResponseRelationshipDirectionsAsSource) RawJSON() string { return r.JSON.raw }
func (r *ContactRestoreResponseRelationshipDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ContactRetrieveResponseUnion contains all possible properties and values from
// [ContactRetrieveResponseEntity], [ContactRetrieveResponseRestricted].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type ContactRetrieveResponseUnion struct {
	ID string `json:"id"`
	// This field is from variant [ContactRetrieveResponseEntity].
	CreatedAt string `json:"createdAt"`
	// This field is from variant [ContactRetrieveResponseEntity].
	Fields map[string]ContactRetrieveResponseEntityField `json:"fields"`
	// This field is from variant [ContactRetrieveResponseEntity].
	HTTPLink string `json:"httpLink"`
	// This field is from variant [ContactRetrieveResponseEntity].
	Relationships map[string]ContactRetrieveResponseEntityRelationship `json:"relationships"`
	// This field is from variant [ContactRetrieveResponseEntity].
	UpdatedAt string `json:"updatedAt"`
	// This field is from variant [ContactRetrieveResponseEntity].
	ExternalID string `json:"externalId"`
	// This field is from variant [ContactRetrieveResponseRestricted].
	Restricted ContactRetrieveResponseRestrictedRestricted `json:"restricted"`
	JSON       struct {
		ID            respjson.Field
		CreatedAt     respjson.Field
		Fields        respjson.Field
		HTTPLink      respjson.Field
		Relationships respjson.Field
		UpdatedAt     respjson.Field
		ExternalID    respjson.Field
		Restricted    respjson.Field
		raw           string
	} `json:"-"`
}

func (u ContactRetrieveResponseUnion) AsEntity() (v ContactRetrieveResponseEntity) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactRetrieveResponseUnion) AsRestricted() (v ContactRetrieveResponseRestricted) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u ContactRetrieveResponseUnion) RawJSON() string { return u.JSON.raw }

func (r *ContactRetrieveResponseUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactRetrieveResponseEntity struct {
	// Unique identifier for the entity.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp of when the entity was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Map of field names to their typed values. System fields are prefixed with `$`
	// (e.g. `$name`, `$email`); custom attributes use their bare slug.
	Fields map[string]ContactRetrieveResponseEntityField `json:"fields" api:"required"`
	// URL to view the entity in the Lightfield web app, or null.
	HTTPLink string `json:"httpLink" api:"required"`
	// Map of relationship names to their associated entities. System relationships are
	// prefixed with `$` (e.g. `$owner`, `$contact`). A self-referential relationship
	// keeps its merged values and includes optional directional values. List filters
	// select the current record's role with `:asSource` or `:asDestination`, for
	// example `?parent:asSource[contains]=account_id`.
	Relationships map[string]ContactRetrieveResponseEntityRelationship `json:"relationships" api:"required"`
	// ISO 8601 timestamp of when the entity was last updated, or null.
	UpdatedAt string `json:"updatedAt" api:"required"`
	// External identifier for the entity, or null if unset.
	ExternalID string `json:"externalId" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID            respjson.Field
		CreatedAt     respjson.Field
		Fields        respjson.Field
		HTTPLink      respjson.Field
		Relationships respjson.Field
		UpdatedAt     respjson.Field
		ExternalID    respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContactRetrieveResponseEntity) RawJSON() string { return r.JSON.raw }
func (r *ContactRetrieveResponseEntity) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactRetrieveResponseEntityField struct {
	// The field value, or null if unset.
	Value ContactRetrieveResponseEntityFieldValueUnion `json:"value" api:"required"`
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
func (r ContactRetrieveResponseEntityField) RawJSON() string { return r.JSON.raw }
func (r *ContactRetrieveResponseEntityField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ContactRetrieveResponseEntityFieldValueUnion contains all possible properties
// and values from [string], [float64], [bool], [[]string],
// [ContactRetrieveResponseEntityFieldValueAddress],
// [ContactRetrieveResponseEntityFieldValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type ContactRetrieveResponseEntityFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [ContactRetrieveResponseEntityFieldValueAddress].
	City string `json:"city"`
	// This field is from variant [ContactRetrieveResponseEntityFieldValueAddress].
	Country string `json:"country"`
	// This field is from variant [ContactRetrieveResponseEntityFieldValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [ContactRetrieveResponseEntityFieldValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [ContactRetrieveResponseEntityFieldValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [ContactRetrieveResponseEntityFieldValueAddress].
	State string `json:"state"`
	// This field is from variant [ContactRetrieveResponseEntityFieldValueAddress].
	Street string `json:"street"`
	// This field is from variant [ContactRetrieveResponseEntityFieldValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [ContactRetrieveResponseEntityFieldValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [ContactRetrieveResponseEntityFieldValueFullName].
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

func (u ContactRetrieveResponseEntityFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactRetrieveResponseEntityFieldValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactRetrieveResponseEntityFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactRetrieveResponseEntityFieldValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactRetrieveResponseEntityFieldValueUnion) AsAddress() (v ContactRetrieveResponseEntityFieldValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactRetrieveResponseEntityFieldValueUnion) AsFullName() (v ContactRetrieveResponseEntityFieldValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u ContactRetrieveResponseEntityFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *ContactRetrieveResponseEntityFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactRetrieveResponseEntityFieldValueAddress struct {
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
func (r ContactRetrieveResponseEntityFieldValueAddress) RawJSON() string { return r.JSON.raw }
func (r *ContactRetrieveResponseEntityFieldValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactRetrieveResponseEntityFieldValueFullName struct {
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
func (r ContactRetrieveResponseEntityFieldValueFullName) RawJSON() string { return r.JSON.raw }
func (r *ContactRetrieveResponseEntityFieldValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactRetrieveResponseEntityRelationship struct {
	// Whether the relationship is `has_one` or `has_many`.
	Cardinality string `json:"cardinality" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// IDs of the related entities.
	Values []string `json:"values" api:"required"`
	// Directional values for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions ContactRetrieveResponseEntityRelationshipDirections `json:"directions"`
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
func (r ContactRetrieveResponseEntityRelationship) RawJSON() string { return r.JSON.raw }
func (r *ContactRetrieveResponseEntityRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional values for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type ContactRetrieveResponseEntityRelationshipDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination ContactRetrieveResponseEntityRelationshipDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource ContactRetrieveResponseEntityRelationshipDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContactRetrieveResponseEntityRelationshipDirections) RawJSON() string { return r.JSON.raw }
func (r *ContactRetrieveResponseEntityRelationshipDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type ContactRetrieveResponseEntityRelationshipDirectionsAsDestination struct {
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
func (r ContactRetrieveResponseEntityRelationshipDirectionsAsDestination) RawJSON() string {
	return r.JSON.raw
}
func (r *ContactRetrieveResponseEntityRelationshipDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type ContactRetrieveResponseEntityRelationshipDirectionsAsSource struct {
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
func (r ContactRetrieveResponseEntityRelationshipDirectionsAsSource) RawJSON() string {
	return r.JSON.raw
}
func (r *ContactRetrieveResponseEntityRelationshipDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactRetrieveResponseRestricted struct {
	// Unique identifier for the record, the same ID a full response carries.
	ID string `json:"id" api:"required"`
	// Present only on a record the caller may know exists but not read. Check for it
	// before reading `fields` or `relationships`, which a restricted record does not
	// carry.
	Restricted ContactRetrieveResponseRestrictedRestricted `json:"restricted" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Restricted  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContactRetrieveResponseRestricted) RawJSON() string { return r.JSON.raw }
func (r *ContactRetrieveResponseRestricted) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Present only on a record the caller may know exists but not read. Check for it
// before reading `fields` or `relationships`, which a restricted record does not
// carry.
type ContactRetrieveResponseRestrictedRestricted struct {
	// A label for the record's type, such as "Restricted opportunity". Never the
	// record's name.
	Name string `json:"name" api:"required"`
	// Why the record is restricted.
	//
	// Any of "NO_ACCESS", "INHERITED".
	Reason string `json:"reason" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		Reason      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContactRetrieveResponseRestrictedRestricted) RawJSON() string { return r.JSON.raw }
func (r *ContactRetrieveResponseRestrictedRestricted) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactUpdateDefinitionsResponse struct {
	// Map of field keys to their definitions, including both system and custom fields.
	FieldDefinitions map[string]ContactUpdateDefinitionsResponseFieldDefinition `json:"fieldDefinitions" api:"required"`
	// The object type these definitions belong to (e.g. `account`).
	ObjectType string `json:"objectType" api:"required"`
	// Map of relationship keys to their definitions. Self-referential relationships
	// include optional directional metadata on the bare definition.
	RelationshipDefinitions map[string]ContactUpdateDefinitionsResponseRelationshipDefinition `json:"relationshipDefinitions" api:"required"`
	// Map of relationship group keys to their definitions. A group collects
	// relationships between the same two object types, such as the roles a contact can
	// hold on an opportunity. Relationships name their group with `groupKey`.
	RelationshipGroupDefinitions map[string]ContactUpdateDefinitionsResponseRelationshipGroupDefinition `json:"relationshipGroupDefinitions" api:"required"`
	// Map of rule keys to the validation rules records of this object type must meet.
	// Required fields are listed as `required` on the field instead. Absent when
	// validation rules are not available for the object type.
	ValidationRules map[string]ContactUpdateDefinitionsResponseValidationRule `json:"validationRules"`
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
func (r ContactUpdateDefinitionsResponse) RawJSON() string { return r.JSON.raw }
func (r *ContactUpdateDefinitionsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactUpdateDefinitionsResponseFieldDefinition struct {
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
	TypeConfiguration ContactUpdateDefinitionsResponseFieldDefinitionTypeConfiguration `json:"typeConfiguration" api:"required"`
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
func (r ContactUpdateDefinitionsResponseFieldDefinition) RawJSON() string { return r.JSON.raw }
func (r *ContactUpdateDefinitionsResponseFieldDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Type-specific configuration (e.g. select options, currency code). A key the
// field type does not support is absent; a supported key with nothing set is null.
type ContactUpdateDefinitionsResponseFieldDefinitionTypeConfiguration struct {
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
	Options []ContactUpdateDefinitionsResponseFieldDefinitionTypeConfigurationOption `json:"options"`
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
func (r ContactUpdateDefinitionsResponseFieldDefinitionTypeConfiguration) RawJSON() string {
	return r.JSON.raw
}
func (r *ContactUpdateDefinitionsResponseFieldDefinitionTypeConfiguration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactUpdateDefinitionsResponseFieldDefinitionTypeConfigurationOption struct {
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
func (r ContactUpdateDefinitionsResponseFieldDefinitionTypeConfigurationOption) RawJSON() string {
	return r.JSON.raw
}
func (r *ContactUpdateDefinitionsResponseFieldDefinitionTypeConfigurationOption) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactUpdateDefinitionsResponseRelationshipDefinition struct {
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
	Directions ContactUpdateDefinitionsResponseRelationshipDefinitionDirections `json:"directions"`
	// Whether synced emails and meetings of the linked contacts, or of the linked
	// accounts' contacts, also show on the custom object's records. Present only on a
	// relationship between a custom object type and `$contact` or `$account`.
	ForwardSyncedActivity bool `json:"forwardSyncedActivity"`
	// Key of the relationship group this relationship belongs to, as listed under
	// `relationshipGroupDefinitions`. Absent when the relationship is not in a group.
	GroupKey string `json:"groupKey"`
	// How the same relationship reads from the related object type.
	Inverse ContactUpdateDefinitionsResponseRelationshipDefinitionInverse `json:"inverse"`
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
func (r ContactUpdateDefinitionsResponseRelationshipDefinition) RawJSON() string { return r.JSON.raw }
func (r *ContactUpdateDefinitionsResponseRelationshipDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional metadata for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type ContactUpdateDefinitionsResponseRelationshipDefinitionDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination ContactUpdateDefinitionsResponseRelationshipDefinitionDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource ContactUpdateDefinitionsResponseRelationshipDefinitionDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContactUpdateDefinitionsResponseRelationshipDefinitionDirections) RawJSON() string {
	return r.JSON.raw
}
func (r *ContactUpdateDefinitionsResponseRelationshipDefinitionDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type ContactUpdateDefinitionsResponseRelationshipDefinitionDirectionsAsDestination struct {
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
func (r ContactUpdateDefinitionsResponseRelationshipDefinitionDirectionsAsDestination) RawJSON() string {
	return r.JSON.raw
}
func (r *ContactUpdateDefinitionsResponseRelationshipDefinitionDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type ContactUpdateDefinitionsResponseRelationshipDefinitionDirectionsAsSource struct {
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
func (r ContactUpdateDefinitionsResponseRelationshipDefinitionDirectionsAsSource) RawJSON() string {
	return r.JSON.raw
}
func (r *ContactUpdateDefinitionsResponseRelationshipDefinitionDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How the same relationship reads from the related object type.
type ContactUpdateDefinitionsResponseRelationshipDefinitionInverse struct {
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
func (r ContactUpdateDefinitionsResponseRelationshipDefinitionInverse) RawJSON() string {
	return r.JSON.raw
}
func (r *ContactUpdateDefinitionsResponseRelationshipDefinitionInverse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactUpdateDefinitionsResponseRelationshipGroupDefinition struct {
	// Unique identifier of the relationship group.
	ID string `json:"id" api:"required"`
	// Whether the relationship group is archived.
	Archived bool `json:"archived" api:"required"`
	// When the relationship group was archived, or null if active.
	ArchivedAt time.Time `json:"archivedAt" api:"required" format:"date-time"`
	// How the same group reads from the related object type.
	Inverse ContactUpdateDefinitionsResponseRelationshipGroupDefinitionInverse `json:"inverse" api:"required"`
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
func (r ContactUpdateDefinitionsResponseRelationshipGroupDefinition) RawJSON() string {
	return r.JSON.raw
}
func (r *ContactUpdateDefinitionsResponseRelationshipGroupDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How the same group reads from the related object type.
type ContactUpdateDefinitionsResponseRelationshipGroupDefinitionInverse struct {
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
func (r ContactUpdateDefinitionsResponseRelationshipGroupDefinitionInverse) RawJSON() string {
	return r.JSON.raw
}
func (r *ContactUpdateDefinitionsResponseRelationshipGroupDefinitionInverse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactUpdateDefinitionsResponseValidationRule struct {
	// Name of the rule, shown when a write breaks it.
	Name string `json:"name" api:"required"`
	// What a record the rule applies to must meet.
	Require []ContactUpdateDefinitionsResponseValidationRuleRequire `json:"require" api:"required"`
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
func (r ContactUpdateDefinitionsResponseValidationRule) RawJSON() string { return r.JSON.raw }
func (r *ContactUpdateDefinitionsResponseValidationRule) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactUpdateDefinitionsResponseValidationRuleRequire struct {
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
func (r ContactUpdateDefinitionsResponseValidationRuleRequire) RawJSON() string { return r.JSON.raw }
func (r *ContactUpdateDefinitionsResponseValidationRuleRequire) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ContactUpdatePipelineResponseUnion contains all possible properties and values
// from [ContactUpdatePipelineResponseObject],
// [ContactUpdatePipelineResponseAffectedRecordCount].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type ContactUpdatePipelineResponseUnion struct {
	// This field is from variant [ContactUpdatePipelineResponseObject].
	ID string `json:"id"`
	// This field is from variant [ContactUpdatePipelineResponseObject].
	Description string `json:"description"`
	// This field is from variant [ContactUpdatePipelineResponseObject].
	ForecastEnabled bool `json:"forecastEnabled"`
	// This field is from variant [ContactUpdatePipelineResponseObject].
	Name string `json:"name"`
	// This field is from variant [ContactUpdatePipelineResponseObject].
	Slug string `json:"slug"`
	// This field is from variant [ContactUpdatePipelineResponseObject].
	Stages []ContactUpdatePipelineResponseObjectStage `json:"stages"`
	// This field is from variant [ContactUpdatePipelineResponseAffectedRecordCount].
	AffectedRecordCount int64 `json:"affectedRecordCount"`
	JSON                struct {
		ID                  respjson.Field
		Description         respjson.Field
		ForecastEnabled     respjson.Field
		Name                respjson.Field
		Slug                respjson.Field
		Stages              respjson.Field
		AffectedRecordCount respjson.Field
		raw                 string
	} `json:"-"`
}

func (u ContactUpdatePipelineResponseUnion) AsContactUpdatePipelineResponseObject() (v ContactUpdatePipelineResponseObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactUpdatePipelineResponseUnion) AsContactUpdatePipelineResponseAffectedRecordCount() (v ContactUpdatePipelineResponseAffectedRecordCount) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u ContactUpdatePipelineResponseUnion) RawJSON() string { return u.JSON.raw }

func (r *ContactUpdatePipelineResponseUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactUpdatePipelineResponseObject struct {
	// Unique identifier of the pipeline.
	ID string `json:"id" api:"required"`
	// Description of the pipeline, or null.
	Description string `json:"description" api:"required"`
	// Whether stages carry a `forecastPercentage`. Turning it off clears every stage
	// forecast.
	ForecastEnabled bool `json:"forecastEnabled" api:"required"`
	// Display name of the pipeline.
	Name string `json:"name" api:"required"`
	// Key derived from the name when the pipeline was created, unique on the object
	// type. Pipelines provisioned by Lightfield use a `$` prefix (e.g.
	// `$default-pipeline`).
	Slug string `json:"slug" api:"required"`
	// Stages in display order. Each `id` is the option ID records hold in `$stage`.
	Stages []ContactUpdatePipelineResponseObjectStage `json:"stages" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID              respjson.Field
		Description     respjson.Field
		ForecastEnabled respjson.Field
		Name            respjson.Field
		Slug            respjson.Field
		Stages          respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContactUpdatePipelineResponseObject) RawJSON() string { return r.JSON.raw }
func (r *ContactUpdatePipelineResponseObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactUpdatePipelineResponseObjectStage struct {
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
	// Forecast weighting of the option from 0 to 100, or null when none is set. Absent
	// on selects whose options take no forecast.
	ForecastPercentage float64 `json:"forecastPercentage" api:"nullable"`
	// Icon the option is displayed with, `BACKLOG` when none was chosen. Present only
	// on $stage.
	//
	// Any of "BACKLOG", "QUALIFICATION", "DISCOVERY", "ACTIVE", "NEGOTIATION",
	// "CLOSED_WON", "CLOSED_LOST".
	Icon string `json:"icon"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                 respjson.Field
		Label              respjson.Field
		Category           respjson.Field
		Color              respjson.Field
		Description        respjson.Field
		ForecastPercentage respjson.Field
		Icon               respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContactUpdatePipelineResponseObjectStage) RawJSON() string { return r.JSON.raw }
func (r *ContactUpdatePipelineResponseObjectStage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactUpdatePipelineResponseAffectedRecordCount struct {
	// Number of records whose stage is, or would be, cleared.
	AffectedRecordCount int64 `json:"affectedRecordCount" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AffectedRecordCount respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContactUpdatePipelineResponseAffectedRecordCount) RawJSON() string { return r.JSON.raw }
func (r *ContactUpdatePipelineResponseAffectedRecordCount) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactUpdateResponse struct {
	// Unique identifier for the entity.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp of when the entity was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Map of field names to their typed values. System fields are prefixed with `$`
	// (e.g. `$name`, `$email`); custom attributes use their bare slug.
	Fields map[string]ContactUpdateResponseField `json:"fields" api:"required"`
	// URL to view the entity in the Lightfield web app, or null.
	HTTPLink string `json:"httpLink" api:"required"`
	// Map of relationship names to their associated entities. System relationships are
	// prefixed with `$` (e.g. `$owner`, `$contact`). A self-referential relationship
	// keeps its merged values and includes optional directional values. List filters
	// select the current record's role with `:asSource` or `:asDestination`, for
	// example `?parent:asSource[contains]=account_id`.
	Relationships map[string]ContactUpdateResponseRelationship `json:"relationships" api:"required"`
	// ISO 8601 timestamp of when the entity was last updated, or null.
	UpdatedAt string `json:"updatedAt" api:"required"`
	// External identifier for the entity, or null if unset.
	ExternalID string `json:"externalId" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID            respjson.Field
		CreatedAt     respjson.Field
		Fields        respjson.Field
		HTTPLink      respjson.Field
		Relationships respjson.Field
		UpdatedAt     respjson.Field
		ExternalID    respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContactUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *ContactUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactUpdateResponseField struct {
	// The field value, or null if unset.
	Value ContactUpdateResponseFieldValueUnion `json:"value" api:"required"`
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
func (r ContactUpdateResponseField) RawJSON() string { return r.JSON.raw }
func (r *ContactUpdateResponseField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ContactUpdateResponseFieldValueUnion contains all possible properties and values
// from [string], [float64], [bool], [[]string],
// [ContactUpdateResponseFieldValueAddress],
// [ContactUpdateResponseFieldValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type ContactUpdateResponseFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [ContactUpdateResponseFieldValueAddress].
	City string `json:"city"`
	// This field is from variant [ContactUpdateResponseFieldValueAddress].
	Country string `json:"country"`
	// This field is from variant [ContactUpdateResponseFieldValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [ContactUpdateResponseFieldValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [ContactUpdateResponseFieldValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [ContactUpdateResponseFieldValueAddress].
	State string `json:"state"`
	// This field is from variant [ContactUpdateResponseFieldValueAddress].
	Street string `json:"street"`
	// This field is from variant [ContactUpdateResponseFieldValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [ContactUpdateResponseFieldValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [ContactUpdateResponseFieldValueFullName].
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

func (u ContactUpdateResponseFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactUpdateResponseFieldValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactUpdateResponseFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactUpdateResponseFieldValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactUpdateResponseFieldValueUnion) AsAddress() (v ContactUpdateResponseFieldValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ContactUpdateResponseFieldValueUnion) AsFullName() (v ContactUpdateResponseFieldValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u ContactUpdateResponseFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *ContactUpdateResponseFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactUpdateResponseFieldValueAddress struct {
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
func (r ContactUpdateResponseFieldValueAddress) RawJSON() string { return r.JSON.raw }
func (r *ContactUpdateResponseFieldValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactUpdateResponseFieldValueFullName struct {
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
func (r ContactUpdateResponseFieldValueFullName) RawJSON() string { return r.JSON.raw }
func (r *ContactUpdateResponseFieldValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactUpdateResponseRelationship struct {
	// Whether the relationship is `has_one` or `has_many`.
	Cardinality string `json:"cardinality" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// IDs of the related entities.
	Values []string `json:"values" api:"required"`
	// Directional values for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions ContactUpdateResponseRelationshipDirections `json:"directions"`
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
func (r ContactUpdateResponseRelationship) RawJSON() string { return r.JSON.raw }
func (r *ContactUpdateResponseRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional values for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type ContactUpdateResponseRelationshipDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination ContactUpdateResponseRelationshipDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource ContactUpdateResponseRelationshipDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ContactUpdateResponseRelationshipDirections) RawJSON() string { return r.JSON.raw }
func (r *ContactUpdateResponseRelationshipDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type ContactUpdateResponseRelationshipDirectionsAsDestination struct {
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
func (r ContactUpdateResponseRelationshipDirectionsAsDestination) RawJSON() string { return r.JSON.raw }
func (r *ContactUpdateResponseRelationshipDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type ContactUpdateResponseRelationshipDirectionsAsSource struct {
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
func (r ContactUpdateResponseRelationshipDirectionsAsSource) RawJSON() string { return r.JSON.raw }
func (r *ContactUpdateResponseRelationshipDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactNewParams struct {
	// Field values for the new contact. System fields use a `$` prefix (e.g. `$email`,
	// `$name`); custom attributes use their bare slug. Note: `$name` is an object
	// `{ firstName, lastName }`, not a plain string. `$email` and `$phone` are lists
	// of strings, even for one value: `["jane@acme.com"]`, not `"jane@acme.com"`. Call
	// the <u>[definitions endpoint](/api/resources/contact/methods/definitions)</u> to
	// discover available fields and their types. See
	// <u>[Fields and relationships](/using-the-api/fields-and-relationships/)</u> for
	// value type details.
	//
	// Read definitions for the object type’s configured `$pipeline` and `$stage`
	// fields and options. See
	// <u>[Pipelines and stages](/using-the-api/fields-and-relationships/#pipelines-and-stages)</u>
	// for write rules.
	Fields map[string]ContactNewParamsFieldUnion `json:"fields,omitzero" api:"required"`
	// Skip background enrichment for this contact creation. Defaults to false.
	// Enrichment is a metered event, so when bulk-loading 50 or more records that do
	// not require additional enrichment, we recommend `true`.
	SkipEnrichment param.Opt[bool] `json:"skipEnrichment,omitzero"`
	// Relationships to set on the new contact. System relationships use a `$` prefix
	// (e.g. `$account`); custom relationships use their bare slug. Each value is a
	// single entity ID or an array of IDs. Call the
	// <u>[definitions endpoint](/api/resources/contact/methods/definitions)</u> to
	// list available relationship keys.
	Relationships map[string]ContactNewParamsRelationshipUnion `json:"relationships,omitzero"`
	paramObj
}

func (r ContactNewParams) MarshalJSON() (data []byte, err error) {
	type shadow ContactNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ContactNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ContactNewParamsFieldUnion struct {
	OfString      param.Opt[string]              `json:",omitzero,inline"`
	OfFloat       param.Opt[float64]             `json:",omitzero,inline"`
	OfBool        param.Opt[bool]                `json:",omitzero,inline"`
	OfStringArray []string                       `json:",omitzero,inline"`
	OfAddress     *ContactNewParamsFieldAddress  `json:",omitzero,inline"`
	OfFullName    *ContactNewParamsFieldFullName `json:",omitzero,inline"`
	paramUnion
}

func (u ContactNewParamsFieldUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString,
		u.OfFloat,
		u.OfBool,
		u.OfStringArray,
		u.OfAddress,
		u.OfFullName)
}
func (u *ContactNewParamsFieldUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

type ContactNewParamsFieldAddress struct {
	// City name.
	City param.Opt[string] `json:"city,omitzero"`
	// 2-letter ISO 3166-1 alpha-2 country code.
	Country param.Opt[string] `json:"country,omitzero"`
	// Latitude coordinate.
	Latitude param.Opt[float64] `json:"latitude,omitzero"`
	// Longitude coordinate.
	Longitude param.Opt[float64] `json:"longitude,omitzero"`
	// Postal or ZIP code.
	PostalCode param.Opt[string] `json:"postalCode,omitzero"`
	// State or province.
	State param.Opt[string] `json:"state,omitzero"`
	// Street address line 1.
	Street param.Opt[string] `json:"street,omitzero"`
	// Street address line 2.
	Street2 param.Opt[string] `json:"street2,omitzero"`
	paramObj
}

func (r ContactNewParamsFieldAddress) MarshalJSON() (data []byte, err error) {
	type shadow ContactNewParamsFieldAddress
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ContactNewParamsFieldAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactNewParamsFieldFullName struct {
	// The contact's first name.
	FirstName param.Opt[string] `json:"firstName,omitzero"`
	// The contact's last name.
	LastName param.Opt[string] `json:"lastName,omitzero"`
	paramObj
}

func (r ContactNewParamsFieldFullName) MarshalJSON() (data []byte, err error) {
	type shadow ContactNewParamsFieldFullName
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ContactNewParamsFieldFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ContactNewParamsRelationshipUnion struct {
	OfString      param.Opt[string] `json:",omitzero,inline"`
	OfStringArray []string          `json:",omitzero,inline"`
	paramUnion
}

func (u ContactNewParamsRelationshipUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString, u.OfStringArray)
}
func (u *ContactNewParamsRelationshipUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

type ContactUpdateParams struct {
	// Field values to update — only provided fields are modified; omitted fields are
	// left unchanged. System fields use a `$` prefix (e.g. `$email`); custom
	// attributes use their bare slug. Note: `$name` is an object
	// `{ firstName, lastName }`, not a plain string. `$email` and `$phone` are lists
	// of strings, even for one value: `["jane@acme.com"]`, not `"jane@acme.com"`. Call
	// the <u>[definitions endpoint](/api/resources/contact/methods/definitions)</u>
	// for available fields and types. See
	// <u>[Fields and relationships](/using-the-api/fields-and-relationships/)</u> for
	// value type details.
	//
	// Read definitions for the object type’s configured `$pipeline` and `$stage`
	// fields and options. See
	// <u>[Pipelines and stages](/using-the-api/fields-and-relationships/#pipelines-and-stages)</u>
	// for write rules.
	Fields map[string]ContactUpdateParamsFieldUnion `json:"fields,omitzero"`
	// Relationship operations to apply. System relationships use a `$` prefix (e.g.
	// `$account`). Each value is an operation object with `add`, `remove`, or
	// `replace`.
	Relationships map[string]ContactUpdateParamsRelationship `json:"relationships,omitzero"`
	paramObj
}

func (r ContactUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow ContactUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ContactUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ContactUpdateParamsFieldUnion struct {
	OfString      param.Opt[string]                 `json:",omitzero,inline"`
	OfFloat       param.Opt[float64]                `json:",omitzero,inline"`
	OfBool        param.Opt[bool]                   `json:",omitzero,inline"`
	OfStringArray []string                          `json:",omitzero,inline"`
	OfAddress     *ContactUpdateParamsFieldAddress  `json:",omitzero,inline"`
	OfFullName    *ContactUpdateParamsFieldFullName `json:",omitzero,inline"`
	paramUnion
}

func (u ContactUpdateParamsFieldUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString,
		u.OfFloat,
		u.OfBool,
		u.OfStringArray,
		u.OfAddress,
		u.OfFullName)
}
func (u *ContactUpdateParamsFieldUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

type ContactUpdateParamsFieldAddress struct {
	// City name.
	City param.Opt[string] `json:"city,omitzero"`
	// 2-letter ISO 3166-1 alpha-2 country code.
	Country param.Opt[string] `json:"country,omitzero"`
	// Latitude coordinate.
	Latitude param.Opt[float64] `json:"latitude,omitzero"`
	// Longitude coordinate.
	Longitude param.Opt[float64] `json:"longitude,omitzero"`
	// Postal or ZIP code.
	PostalCode param.Opt[string] `json:"postalCode,omitzero"`
	// State or province.
	State param.Opt[string] `json:"state,omitzero"`
	// Street address line 1.
	Street param.Opt[string] `json:"street,omitzero"`
	// Street address line 2.
	Street2 param.Opt[string] `json:"street2,omitzero"`
	paramObj
}

func (r ContactUpdateParamsFieldAddress) MarshalJSON() (data []byte, err error) {
	type shadow ContactUpdateParamsFieldAddress
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ContactUpdateParamsFieldAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactUpdateParamsFieldFullName struct {
	// The contact's first name.
	FirstName param.Opt[string] `json:"firstName,omitzero"`
	// The contact's last name.
	LastName param.Opt[string] `json:"lastName,omitzero"`
	paramObj
}

func (r ContactUpdateParamsFieldFullName) MarshalJSON() (data []byte, err error) {
	type shadow ContactUpdateParamsFieldFullName
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ContactUpdateParamsFieldFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An operation to modify a relationship. Provide one of `add`, `remove`, or
// `replace`.
type ContactUpdateParamsRelationship struct {
	// The entity ID to set as the relationship replacement, or null to clear supported
	// relationships.
	Replace param.Opt[string] `json:"replace,omitzero"`
	// Entity ID(s) to add to the relationship.
	Add ContactUpdateParamsRelationshipAddUnion `json:"add,omitzero"`
	// Entity ID(s) to remove from the relationship.
	Remove ContactUpdateParamsRelationshipRemoveUnion `json:"remove,omitzero"`
	paramObj
}

func (r ContactUpdateParamsRelationship) MarshalJSON() (data []byte, err error) {
	type shadow ContactUpdateParamsRelationship
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ContactUpdateParamsRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ContactUpdateParamsRelationshipAddUnion struct {
	OfString      param.Opt[string] `json:",omitzero,inline"`
	OfStringArray []string          `json:",omitzero,inline"`
	paramUnion
}

func (u ContactUpdateParamsRelationshipAddUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString, u.OfStringArray)
}
func (u *ContactUpdateParamsRelationshipAddUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ContactUpdateParamsRelationshipRemoveUnion struct {
	OfString      param.Opt[string] `json:",omitzero,inline"`
	OfStringArray []string          `json:",omitzero,inline"`
	paramUnion
}

func (u ContactUpdateParamsRelationshipRemoveUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString, u.OfStringArray)
}
func (u *ContactUpdateParamsRelationshipRemoveUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

type ContactListParams struct {
	// Comma-separated field and relationship keys to return, keyed as in the record
	// (`$name,$stage,region`). Each record then holds only these in `fields` and
	// `relationships`; `id`, timestamps and `httpLink` are always returned. Omit to
	// return every field. Selecting fewer fields makes large pulls much smaller.
	Fields param.Opt[string] `query:"fields,omitzero" json:"-"`
	// A JSON filter tree, for `or` logic or nested groups: one condition
	// `{"field": "$stage", "operator": "equal", "value": "Proposal"}`, or an `and` /
	// `or` group whose items are conditions or one more level of groups, e.g.
	// `{"or": [{"field": "$stage", "value": "Proposal"}, {"field": "$stage", "value": "Negotiation"}]}`.
	// `operator` defaults to `equal`, or `contains` for a field that holds several
	// values; prefix it with `-` to negate. At most 25 conditions. URL-encode the
	// JSON. It is ANDed with any `field[operator]=value` parameters.
	Filter param.Opt[string] `query:"filter,omitzero" json:"-"`
	// Maximum number of records to return. Defaults to 25, maximum 25.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Number of records to skip for pagination. Defaults to 0.
	Offset param.Opt[int64] `query:"offset,omitzero" json:"-"`
	// Result order: `$createdAt` or `$updatedAt`, oldest first, or prefixed with `-`
	// for newest first. Defaults to `-$createdAt`. Use `$updatedAt` to process changes
	// oldest first.
	//
	// Any of "$createdAt", "-$createdAt", "$updatedAt", "-$updatedAt".
	Sort ContactListParamsSort `query:"sort,omitzero" json:"-"`
	// Which records to return by trash state. Defaults to "active". Use "trashed" to
	// list records currently in the trash; this additionally requires this resource's
	// `restore` scope.
	//
	// Any of "active", "trashed".
	Status ContactListParamsStatus `query:"status,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [ContactListParams]'s query parameters as `url.Values`.
func (r ContactListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Result order: `$createdAt` or `$updatedAt`, oldest first, or prefixed with `-`
// for newest first. Defaults to `-$createdAt`. Use `$updatedAt` to process changes
// oldest first.
type ContactListParamsSort string

const (
	ContactListParamsSortCreatedAt      ContactListParamsSort = "$createdAt"
	ContactListParamsSortMinusCreatedAt ContactListParamsSort = "-$createdAt"
	ContactListParamsSortUpdatedAt      ContactListParamsSort = "$updatedAt"
	ContactListParamsSortMinusUpdatedAt ContactListParamsSort = "-$updatedAt"
)

// Which records to return by trash state. Defaults to "active". Use "trashed" to
// list records currently in the trash; this additionally requires this resource's
// `restore` scope.
type ContactListParamsStatus string

const (
	ContactListParamsStatusActive  ContactListParamsStatus = "active"
	ContactListParamsStatusTrashed ContactListParamsStatus = "trashed"
)

type ContactDeleteParams struct {
	Body ContactDeleteParamsBody
	paramObj
}

func (r ContactDeleteParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.Body)
}
func (r *ContactDeleteParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactDeleteParamsBody struct {
	paramObj
}

func (r ContactDeleteParamsBody) MarshalJSON() (data []byte, err error) {
	type shadow ContactDeleteParamsBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ContactDeleteParamsBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactNewPipelineParams struct {
	// Display name of the pipeline, unique among pipelines on the object type.
	Name string `json:"name" api:"required"`
	// Description of the pipeline. Send null to clear it; an empty or whitespace-only
	// string returns 422.
	Description param.Opt[string] `json:"description,omitzero"`
	// Whether stages carry a forecast. Defaults to false.
	ForecastEnabled param.Opt[bool] `json:"forecastEnabled,omitzero"`
	// Key of the pipeline, fixed once created. A slug another pipeline on the object
	// type already has is refused with 409 `crm.pipeline.slug_taken`, so a create sent
	// again after a lost response is recognized. Derived from `name` when left out.
	Slug param.Opt[string] `json:"slug,omitzero"`
	// Stages in display order. Defaults to none.
	Stages []ContactNewPipelineParamsStage `json:"stages,omitzero"`
	paramObj
}

func (r ContactNewPipelineParams) MarshalJSON() (data []byte, err error) {
	type shadow ContactNewPipelineParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ContactNewPipelineParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Category, Color, Icon, Label are required.
type ContactNewPipelineParamsStage struct {
	// Lifecycle group of the stage, in-progress (`ACTIVE`) or done (`COMPLETED`).
	//
	// Any of "ACTIVE", "COMPLETED".
	Category string `json:"category,omitzero" api:"required"`
	// Color the stage is displayed in.
	//
	// Any of "RED", "ORANGE", "YELLOW", "LIME", "GREEN", "BLUE", "INDIGO", "PURPLE",
	// "COPPER", "GRAY".
	Color string `json:"color,omitzero" api:"required"`
	// Icon the stage is displayed with.
	//
	// Any of "BACKLOG", "QUALIFICATION", "DISCOVERY", "ACTIVE", "NEGOTIATION",
	// "CLOSED_WON", "CLOSED_LOST".
	Icon string `json:"icon,omitzero" api:"required"`
	// Display name of the stage.
	Label string `json:"label" api:"required"`
	// Description of the stage. Null clears it.
	Description param.Opt[string] `json:"description,omitzero"`
	// Forecast weighting from 0 to 100. Only allowed when `forecastEnabled`. Null
	// clears it.
	ForecastPercentage param.Opt[float64] `json:"forecastPercentage,omitzero"`
	// Omit the ID to create a new stage with a random UUIDv4. To keep or edit a stage,
	// send its published ID. A caller-chosen ID starts with `opt_` followed by either
	// a UUID in any letter case or groups of lowercase letters and digits separated by
	// single hyphens or underscores. The ID must be unique on the object type,
	// ignoring case, hyphens, and underscores.
	ID param.Opt[string] `json:"id,omitzero"`
	paramObj
}

func (r ContactNewPipelineParamsStage) MarshalJSON() (data []byte, err error) {
	type shadow ContactNewPipelineParamsStage
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ContactNewPipelineParamsStage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[ContactNewPipelineParamsStage](
		"category", "ACTIVE", "COMPLETED",
	)
	apijson.RegisterFieldValidator[ContactNewPipelineParamsStage](
		"color", "RED", "ORANGE", "YELLOW", "LIME", "GREEN", "BLUE", "INDIGO", "PURPLE", "COPPER", "GRAY",
	)
	apijson.RegisterFieldValidator[ContactNewPipelineParamsStage](
		"icon", "BACKLOG", "QUALIFICATION", "DISCOVERY", "ACTIVE", "NEGOTIATION", "CLOSED_WON", "CLOSED_LOST",
	)
}

type ContactDefinitionsParams struct {
	// Include archived field and relationship definitions, and those of an archived
	// custom object type or whose other end is one. Defaults to false.
	IncludeArchived param.Opt[bool] `query:"includeArchived,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [ContactDefinitionsParams]'s query parameters as
// `url.Values`.
func (r ContactDefinitionsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type ContactDeletePipelineParams struct {
	// Check the request and count the records it would clear, without changing
	// anything. Defaults to false.
	DryRun param.Opt[bool] `query:"dryRun,omitzero" json:"-"`
	Body   ContactDeletePipelineParamsBody
	paramObj
}

func (r ContactDeletePipelineParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.Body)
}
func (r *ContactDeletePipelineParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// URLQuery serializes [ContactDeletePipelineParams]'s query parameters as
// `url.Values`.
func (r ContactDeletePipelineParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type ContactDeletePipelineParamsBody struct {
	paramObj
}

func (r ContactDeletePipelineParamsBody) MarshalJSON() (data []byte, err error) {
	type shadow ContactDeletePipelineParamsBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ContactDeletePipelineParamsBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactFieldHistoryParams struct {
	// Unique identifier of the record.
	ID string `path:"id" api:"required" json:"-"`
	// Cursor from a previous response’s `nextCursor` to fetch the next page.
	After param.Opt[string] `query:"after,omitzero" json:"-"`
	// Maximum number of history entries to return. Defaults to 20, maximum 100.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [ContactFieldHistoryParams]'s query parameters as
// `url.Values`.
func (r ContactFieldHistoryParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type ContactRestoreParams struct {
	Body ContactRestoreParamsBody
	paramObj
}

func (r ContactRestoreParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.Body)
}
func (r *ContactRestoreParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactRestoreParamsBody struct {
	paramObj
}

func (r ContactRestoreParamsBody) MarshalJSON() (data []byte, err error) {
	type shadow ContactRestoreParamsBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ContactRestoreParamsBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactUpdateDefinitionsParams struct {
	// Field definitions to create or change, keyed by field key. A key that names no
	// field creates one with that key, and needs `label` and `valueType`. `filter`,
	// `fields` and `sort` can't be new keys, since list endpoints use them as query
	// params. A key that names a field changes only the properties sent. `archived`
	// archives or restores it. At most 10 definitions per request.
	FieldDefinitions map[string]ContactUpdateDefinitionsParamsFieldDefinition `json:"fieldDefinitions,omitzero"`
	// Relationship definitions to create or change, keyed by relationship key.
	// Creating one needs `label`, `cardinality`, `objectType` and
	// `inverse.cardinality`.
	RelationshipDefinitions map[string]ContactUpdateDefinitionsParamsRelationshipDefinition `json:"relationshipDefinitions,omitzero"`
	// Relationship group definitions to create or change, keyed by group key. Creating
	// one needs `label` and `objectType`. Groups are written before relationships, so
	// a relationship in the same request can name a new group.
	RelationshipGroupDefinitions map[string]ContactUpdateDefinitionsParamsRelationshipGroupDefinition `json:"relationshipGroupDefinitions,omitzero"`
	// Validation rules to create, replace or delete, keyed by rule key. A key that
	// names no rule creates one. A rule sent replaces the stored one whole; null
	// deletes it. Rules not sent are kept. Required fields are set with `required` on
	// the field instead. All rule and `required` changes in a request are saved
	// together, after the field and relationship writes, so a rule can use a field the
	// same request creates.
	ValidationRules map[string]ContactUpdateDefinitionsParamsValidationRule `json:"validationRules,omitzero"`
	paramObj
}

func (r ContactUpdateDefinitionsParams) MarshalJSON() (data []byte, err error) {
	type shadow ContactUpdateDefinitionsParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ContactUpdateDefinitionsParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactUpdateDefinitionsParamsFieldDefinition struct {
	// Instructions AI follows when filling this field, or null when none are set.
	// Absent on built-in fields that have no `id`.
	AIFillablePrompt param.Opt[string] `json:"aiFillablePrompt,omitzero"`
	// Description of the field, or null.
	Description param.Opt[string] `json:"description,omitzero"`
	// Formula a calculated field evaluates, with fields and relationships referenced
	// by key. Null for fields that are not calculated. Absent on built-in fields that
	// have no `id`.
	Formula param.Opt[string] `json:"formula,omitzero"`
	// Whether the field definition is archived.
	Archived param.Opt[bool] `json:"archived,omitzero"`
	// Human-readable display name of the field.
	Label param.Opt[string] `json:"label,omitzero"`
	// Whether a record must have a value for this field to be created or saved. Absent
	// when validation rules are not available, and on calculated and built-in fields
	// that have no `id`.
	Required param.Opt[bool] `json:"required,omitzero"`
	// Whether AI fills this field automatically (`ON`), only suggests values
	// (`SUGGEST`), or leaves it alone (`OFF`). Absent on built-in fields that have no
	// `id`.
	//
	// Any of "ON", "OFF", "SUGGEST".
	AIFillable        string                                                         `json:"aiFillable,omitzero"`
	TypeConfiguration ContactUpdateDefinitionsParamsFieldDefinitionTypeConfiguration `json:"typeConfiguration,omitzero"`
	// Data type of the field.
	//
	// Any of "ADDRESS", "CHECKBOX", "CURRENCY", "DATE", "DATETIME", "EMAIL",
	// "FULL_NAME", "MARKDOWN", "MULTI_SELECT", "NUMBER", "SINGLE_SELECT",
	// "SOCIAL_HANDLE", "TELEPHONE", "TEXT", "URL", "HTML".
	ValueType string `json:"valueType,omitzero"`
	paramObj
}

func (r ContactUpdateDefinitionsParamsFieldDefinition) MarshalJSON() (data []byte, err error) {
	type shadow ContactUpdateDefinitionsParamsFieldDefinition
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ContactUpdateDefinitionsParamsFieldDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[ContactUpdateDefinitionsParamsFieldDefinition](
		"aiFillable", "ON", "OFF", "SUGGEST",
	)
	apijson.RegisterFieldValidator[ContactUpdateDefinitionsParamsFieldDefinition](
		"valueType", "ADDRESS", "CHECKBOX", "CURRENCY", "DATE", "DATETIME", "EMAIL", "FULL_NAME", "MARKDOWN", "MULTI_SELECT", "NUMBER", "SINGLE_SELECT", "SOCIAL_HANDLE", "TELEPHONE", "TEXT", "URL", "HTML",
	)
}

type ContactUpdateDefinitionsParamsFieldDefinitionTypeConfiguration struct {
	// Number of decimal places values carry, or null when none is set. Present on
	// `NUMBER` and `CURRENCY` fields, absent on every other type.
	DecimalPlaces param.Opt[int64] `json:"decimalPlaces,omitzero"`
	// ISO 4217 3-letter currency code. Present on `CURRENCY` fields, absent on every
	// other type.
	Currency param.Opt[string] `json:"currency,omitzero"`
	// Whether this field accepts multiple values. Present on `EMAIL`, `TELEPHONE` and
	// `URL` fields, absent on every other type.
	MultipleValues param.Opt[bool] `json:"multipleValues,omitzero"`
	// For a dependent select, the field key whose selected option determines which of
	// this field's options apply. Absent for ordinary selects.
	ParentFieldKey param.Opt[string] `json:"parentFieldKey,omitzero"`
	// Social platform associated with this handle field, or null when none is set.
	// Present on `SOCIAL_HANDLE` fields, absent on every other type.
	//
	// Any of "TWITTER", "LINKEDIN", "FACEBOOK", "INSTAGRAM".
	HandleService string `json:"handleService,omitzero"`
	// The full option list of a `SINGLE_SELECT` or `MULTI_SELECT` field, matched to
	// the options the field has by `id`. An `id` the field does not have creates an
	// option with that `id`, which must be `opt_` followed by lowercase letters and
	// digits separated by single hyphens or underscores. A new option cannot take the
	// label of an existing one unless the same request relabels that one. A
	// `description` sent as null is cleared; a property left out is kept. Options left
	// out are removed. `SINGLE_SELECT` options are displayed in the order sent.
	Options []ContactUpdateDefinitionsParamsFieldDefinitionTypeConfigurationOption `json:"options,omitzero"`
	paramObj
}

func (r ContactUpdateDefinitionsParamsFieldDefinitionTypeConfiguration) MarshalJSON() (data []byte, err error) {
	type shadow ContactUpdateDefinitionsParamsFieldDefinitionTypeConfiguration
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ContactUpdateDefinitionsParamsFieldDefinitionTypeConfiguration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[ContactUpdateDefinitionsParamsFieldDefinitionTypeConfiguration](
		"handleService", "TWITTER", "LINKEDIN", "FACEBOOK", "INSTAGRAM",
	)
}

// The properties ID, Label are required.
type ContactUpdateDefinitionsParamsFieldDefinitionTypeConfigurationOption struct {
	// Unique identifier of the select option.
	ID string `json:"id" api:"required"`
	// Human-readable display name of the option.
	Label string `json:"label" api:"required"`
	// Description of the option, or null.
	Description param.Opt[string] `json:"description,omitzero"`
	// Color the option is displayed in, `GRAY` when none was chosen. Absent on selects
	// whose options take no color.
	//
	// Any of "RED", "ORANGE", "YELLOW", "LIME", "GREEN", "BLUE", "INDIGO", "PURPLE",
	// "COPPER", "GRAY".
	Color string `json:"color,omitzero"`
	paramObj
}

func (r ContactUpdateDefinitionsParamsFieldDefinitionTypeConfigurationOption) MarshalJSON() (data []byte, err error) {
	type shadow ContactUpdateDefinitionsParamsFieldDefinitionTypeConfigurationOption
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ContactUpdateDefinitionsParamsFieldDefinitionTypeConfigurationOption) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[ContactUpdateDefinitionsParamsFieldDefinitionTypeConfigurationOption](
		"color", "RED", "ORANGE", "YELLOW", "LIME", "GREEN", "BLUE", "INDIGO", "PURPLE", "COPPER", "GRAY",
	)
}

type ContactUpdateDefinitionsParamsRelationshipDefinition struct {
	// Description of the relationship, or null.
	Description param.Opt[string] `json:"description,omitzero"`
	// Key of the relationship group to create this relationship in: one that exists,
	// or one created by the same request. Fixed once the relationship exists.
	GroupKey param.Opt[string] `json:"groupKey,omitzero"`
	// Whether the relationship definition is archived.
	Archived param.Opt[bool] `json:"archived,omitzero"`
	// Whether synced emails and meetings of the linked contacts, or of the linked
	// accounts' contacts, also show on the custom object's records. Only for a
	// relationship between a custom object type and `$contact` or `$account`; leaving
	// it out keeps the current setting, which is off for a new relationship.
	ForwardSyncedActivity param.Opt[bool] `json:"forwardSyncedActivity,omitzero"`
	// Human-readable display name of the relationship, as it reads from this object
	// type.
	Label param.Opt[string] `json:"label,omitzero"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType param.Opt[string] `json:"objectType,omitzero"`
	// Whether this is a `has_one` or `has_many` relationship.
	//
	// Any of "HAS_ONE", "HAS_MANY".
	Cardinality string                                                      `json:"cardinality,omitzero"`
	Inverse     ContactUpdateDefinitionsParamsRelationshipDefinitionInverse `json:"inverse,omitzero"`
	paramObj
}

func (r ContactUpdateDefinitionsParamsRelationshipDefinition) MarshalJSON() (data []byte, err error) {
	type shadow ContactUpdateDefinitionsParamsRelationshipDefinition
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ContactUpdateDefinitionsParamsRelationshipDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[ContactUpdateDefinitionsParamsRelationshipDefinition](
		"cardinality", "HAS_ONE", "HAS_MANY",
	)
}

type ContactUpdateDefinitionsParamsRelationshipDefinitionInverse struct {
	// Display name of the relationship as it reads from the related object type.
	// Defaults to `label`.
	Label param.Opt[string] `json:"label,omitzero"`
	// Whether the related object type reads this relationship as `HAS_ONE` or
	// `HAS_MANY`. Required to create a relationship.
	//
	// Any of "HAS_ONE", "HAS_MANY".
	Cardinality string `json:"cardinality,omitzero"`
	paramObj
}

func (r ContactUpdateDefinitionsParamsRelationshipDefinitionInverse) MarshalJSON() (data []byte, err error) {
	type shadow ContactUpdateDefinitionsParamsRelationshipDefinitionInverse
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ContactUpdateDefinitionsParamsRelationshipDefinitionInverse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[ContactUpdateDefinitionsParamsRelationshipDefinitionInverse](
		"cardinality", "HAS_ONE", "HAS_MANY",
	)
}

type ContactUpdateDefinitionsParamsRelationshipGroupDefinition struct {
	// Whether the relationship group is archived.
	Archived param.Opt[bool] `json:"archived,omitzero"`
	// Human-readable display name of the group, as it reads from this object type.
	Label param.Opt[string] `json:"label,omitzero"`
	// The type of the related object every relationship in the group points to.
	ObjectType param.Opt[string]                                                `json:"objectType,omitzero"`
	Inverse    ContactUpdateDefinitionsParamsRelationshipGroupDefinitionInverse `json:"inverse,omitzero"`
	paramObj
}

func (r ContactUpdateDefinitionsParamsRelationshipGroupDefinition) MarshalJSON() (data []byte, err error) {
	type shadow ContactUpdateDefinitionsParamsRelationshipGroupDefinition
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ContactUpdateDefinitionsParamsRelationshipGroupDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactUpdateDefinitionsParamsRelationshipGroupDefinitionInverse struct {
	// Display name of the group as it reads from the related object type. Defaults to
	// `label`.
	Label param.Opt[string] `json:"label,omitzero"`
	paramObj
}

func (r ContactUpdateDefinitionsParamsRelationshipGroupDefinitionInverse) MarshalJSON() (data []byte, err error) {
	type shadow ContactUpdateDefinitionsParamsRelationshipGroupDefinitionInverse
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ContactUpdateDefinitionsParamsRelationshipGroupDefinitionInverse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Name, Require, When are required.
type ContactUpdateDefinitionsParamsValidationRule struct {
	// Name of the rule, shown when a write breaks it.
	Name string `json:"name" api:"required"`
	// What a record the rule applies to must meet. A requirement sent without an `id`
	// is given one.
	Require []ContactUpdateDefinitionsParamsValidationRuleRequire `json:"require,omitzero" api:"required"`
	// Formula deciding whether the rule applies to a record, with fields and
	// relationships referenced by key. It can't be `true`; to always require a field,
	// set `required` on the field.
	When string `json:"when" api:"required"`
	paramObj
}

func (r ContactUpdateDefinitionsParamsValidationRule) MarshalJSON() (data []byte, err error) {
	type shadow ContactUpdateDefinitionsParamsValidationRule
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ContactUpdateDefinitionsParamsValidationRule) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Expression is required.
type ContactUpdateDefinitionsParamsValidationRuleRequire struct {
	// Formula a record the rule applies to must make true, with fields and
	// relationships referenced by key.
	Expression string `json:"expression" api:"required"`
	// Identifier of the requirement.
	ID param.Opt[string] `json:"id,omitzero"`
	paramObj
}

func (r ContactUpdateDefinitionsParamsValidationRuleRequire) MarshalJSON() (data []byte, err error) {
	type shadow ContactUpdateDefinitionsParamsValidationRuleRequire
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ContactUpdateDefinitionsParamsValidationRuleRequire) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ContactUpdatePipelineParams struct {
	// Description of the pipeline. Send null to clear it; an empty or whitespace-only
	// string returns 422.
	Description param.Opt[string] `json:"description,omitzero"`
	// Check the request and count the records it would clear, without changing
	// anything. Defaults to false.
	DryRun param.Opt[bool] `query:"dryRun,omitzero" json:"-"`
	// Confirm deletion of existing stages omitted from the stage list. Not needed with
	// `dryRun=true`.
	Force param.Opt[bool] `query:"force,omitzero" json:"-"`
	// Whether stages carry a forecast. Turning it off clears every stage forecast.
	ForecastEnabled param.Opt[bool]   `json:"forecastEnabled,omitzero"`
	Name            param.Opt[string] `json:"name,omitzero"`
	// The full stage list, in display order. Stages are matched by `id`. Omitted
	// properties on a retained stage are preserved. Omitting an existing stage
	// requires `force=true` to delete it and clear it from records.
	Stages []ContactUpdatePipelineParamsStage `json:"stages,omitzero"`
	paramObj
}

func (r ContactUpdatePipelineParams) MarshalJSON() (data []byte, err error) {
	type shadow ContactUpdatePipelineParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ContactUpdatePipelineParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// URLQuery serializes [ContactUpdatePipelineParams]'s query parameters as
// `url.Values`.
func (r ContactUpdatePipelineParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type ContactUpdatePipelineParamsStage struct {
	// Description of the stage. Null clears it.
	Description param.Opt[string] `json:"description,omitzero"`
	// Forecast weighting from 0 to 100. Only allowed when `forecastEnabled`. Null
	// clears it.
	ForecastPercentage param.Opt[float64] `json:"forecastPercentage,omitzero"`
	// Omit the ID to create a new stage with a random UUIDv4. To keep or edit a stage,
	// send its published ID. A caller-chosen ID starts with `opt_` followed by either
	// a UUID in any letter case or groups of lowercase letters and digits separated by
	// single hyphens or underscores. The ID must be unique on the object type,
	// ignoring case, hyphens, and underscores.
	ID param.Opt[string] `json:"id,omitzero"`
	// Display name of the stage.
	Label param.Opt[string] `json:"label,omitzero"`
	// Lifecycle group of the stage, in-progress (`ACTIVE`) or done (`COMPLETED`).
	//
	// Any of "ACTIVE", "COMPLETED".
	Category string `json:"category,omitzero"`
	// Color the stage is displayed in.
	//
	// Any of "RED", "ORANGE", "YELLOW", "LIME", "GREEN", "BLUE", "INDIGO", "PURPLE",
	// "COPPER", "GRAY".
	Color string `json:"color,omitzero"`
	// Icon the stage is displayed with.
	//
	// Any of "BACKLOG", "QUALIFICATION", "DISCOVERY", "ACTIVE", "NEGOTIATION",
	// "CLOSED_WON", "CLOSED_LOST".
	Icon string `json:"icon,omitzero"`
	paramObj
}

func (r ContactUpdatePipelineParamsStage) MarshalJSON() (data []byte, err error) {
	type shadow ContactUpdatePipelineParamsStage
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ContactUpdatePipelineParamsStage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[ContactUpdatePipelineParamsStage](
		"category", "ACTIVE", "COMPLETED",
	)
	apijson.RegisterFieldValidator[ContactUpdatePipelineParamsStage](
		"color", "RED", "ORANGE", "YELLOW", "LIME", "GREEN", "BLUE", "INDIGO", "PURPLE", "COPPER", "GRAY",
	)
	apijson.RegisterFieldValidator[ContactUpdatePipelineParamsStage](
		"icon", "BACKLOG", "QUALIFICATION", "DISCOVERY", "ACTIVE", "NEGOTIATION", "CLOSED_WON", "CLOSED_LOST",
	)
}
