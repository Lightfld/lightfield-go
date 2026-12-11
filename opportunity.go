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

// Opportunities represent potential deals or sales in Lightfield. Each opportunity
// belongs to an account and can have tasks and notes associated with it.
//
// OpportunityService contains methods and other services that help with
// interacting with the Lightfield API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewOpportunityService] method instead.
type OpportunityService struct {
	Options []option.RequestOption
}

// NewOpportunityService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewOpportunityService(opts ...option.RequestOption) (r OpportunityService) {
	r = OpportunityService{}
	r.Options = opts
	return
}

// Creates a new opportunity record. The `$name` field and the `$account`
// relationship are required.
//
// After creation, Lightfield automatically generates an opportunity summary in the
// background. The `$opportunityStatus` field is read-only and cannot be set via
// the API. The `$task`, `$note`, and `$meeting` relationships are also read-only —
// manage them via the `$opportunity` relationship on the task, the
// `$account`/`$opportunity` note relationships, or via the meeting's `$contact`
// attendees that belong to this opportunity's account.
//
// Supports idempotency via the `Idempotency-Key` header.
//
// To avoid duplicates, we recommend a find-or-create pattern — use
// <u>[list filtering](/using-the-api/list-endpoints/#filtering)</u> to check if a
// record exists before creating.
//
// **[Required scope](/using-the-api/scopes/):** `opportunities:create`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *OpportunityService) New(ctx context.Context, body OpportunityNewParams, opts ...option.RequestOption) (res *OpportunityCreateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/opportunities"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieves a single opportunity by its ID. A record you may see by name only is
// returned as `{ id, restricted: { name, reason } }`, with no `fields` or
// `relationships`; check for `restricted` before reading them.
//
// **[Required scope](/using-the-api/scopes/):** `opportunities:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Read
func (r *OpportunityService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *OpportunityRetrieveResponseUnion, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/opportunities/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Updates an existing opportunity by ID. Only included fields and relationships
// are modified.
//
// The `$opportunityStatus` field is read-only and cannot be updated. The `$task`,
// `$note`, and `$meeting` relationships are also read-only — manage them via the
// `$opportunity` relationship on the task, the `$account`/`$opportunity` note
// relationships, or via the meeting's `$contact` attendees that belong to this
// opportunity's account.
//
// Supports idempotency via the `Idempotency-Key` header.
//
// **[Required scope](/using-the-api/scopes/):** `opportunities:update`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *OpportunityService) Update(ctx context.Context, id string, body OpportunityUpdateParams, opts ...option.RequestOption) (res *OpportunityUpdateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/opportunities/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Returns a paginated list of opportunities. Results are sorted by when the record
// was created in Lightfield (`createdAt`), newest first, unless you set `sort`;
// sort by `$updatedAt` to poll for changes. Filter with `field[operator]=value`
// parameters, which must all match, or with a JSON `filter` for `or` logic and
// nested groups. Use `fields` to return only the fields you need, which makes
// large pulls much smaller. Each page holds only the records you can currently
// read, so a page can contain fewer records than `limit`, or none, while more
// remain, and `totalCount` can include records you can no longer read. To read
// every record, keep advancing `offset` by `limit` until it reaches `totalCount`;
// do not stop at a short or empty page. Use `offset` and `limit` to paginate
// through results, and `$field` query parameters to filter. To list the
// opportunities on a given account, filter by the `$account` relationship — e.g.
// `?$account=acc_123` (`?$account[-equal]=acc_123` excludes them instead).
//
// Pass `status=trashed` to list opportunities currently in the trash instead of
// live records. Listing trashed records additionally requires the
// `opportunities:restore` scope. See
// <u>[List endpoints](/using-the-api/list-endpoints/)</u> for more information
// about <u>[pagination](/using-the-api/list-endpoints/#pagination)</u> and
// <u>[filtering](/using-the-api/list-endpoints/#filtering)</u>.
//
// **[Required scope](/using-the-api/scopes/):** `opportunities:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Search
func (r *OpportunityService) List(ctx context.Context, query OpportunityListParams, opts ...option.RequestOption) (res *OpportunityListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/opportunities"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Moves an opportunity to the trash. The opportunity is soft-deleted and may be
// restored from the Lightfield UI. Associated tasks, notes, and meetings are not
// deleted.
//
// Calling delete on an already-trashed opportunity is a no-op and returns the
// existing record.
//
// **[Required scope](/using-the-api/scopes/):** `opportunities:delete`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *OpportunityService) Delete(ctx context.Context, id string, body OpportunityDeleteParams, opts ...option.RequestOption) (res *OpportunityDeleteResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/opportunities/%s", url.PathEscape(id))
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
// **[Required scopes](/using-the-api/scopes/):** `opportunities:read` and
// `config:create`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *OpportunityService) NewPipeline(ctx context.Context, body OpportunityNewPipelineParams, opts ...option.RequestOption) (res *OpportunityCreatePipelineResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/opportunities/pipelines"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Returns the schema for all field and relationship definitions available on
// opportunities, including both system-defined and custom fields. Useful for
// understanding the shape of opportunity data before creating or updating records.
// See <u>[Fields and relationships](/using-the-api/fields-and-relationships/)</u>
// for more details.
//
// **[Required scope](/using-the-api/scopes/):** `opportunities:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Read
func (r *OpportunityService) Definitions(ctx context.Context, query OpportunityDefinitionsParams, opts ...option.RequestOption) (res *OpportunityDefinitionsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/opportunities/definitions"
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
// **[Required scopes](/using-the-api/scopes/):** `opportunities:read` and
// `config:delete`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *OpportunityService) DeletePipeline(ctx context.Context, id string, params OpportunityDeletePipelineParams, opts ...option.RequestOption) (res *OpportunityDeletePipelineResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/opportunities/pipelines/%s", url.PathEscape(id))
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
// **[Required scope](/using-the-api/scopes/):** `opportunities:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Read
func (r *OpportunityService) FieldHistory(ctx context.Context, fieldKey string, params OpportunityFieldHistoryParams, opts ...option.RequestOption) (res *OpportunityFieldHistoryResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.ID == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if fieldKey == "" {
		err = errors.New("missing required fieldKey parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/opportunities/%s/fields/%s/history", url.PathEscape(params.ID), url.PathEscape(fieldKey))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &res, opts...)
	return res, err
}

// Restores a trashed opportunity, bringing it back to active. Find trashed
// opportunities via `GET /v1/opportunities?status=trashed`.
//
// Calling restore on an opportunity that is not trashed is a no-op and returns the
// existing record.
//
// **[Required scope](/using-the-api/scopes/):** `opportunities:restore`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *OpportunityService) Restore(ctx context.Context, id string, body OpportunityRestoreParams, opts ...option.RequestOption) (res *OpportunityRestoreResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/opportunities/%s/restore", url.PathEscape(id))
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
// **[Required scopes](/using-the-api/scopes/):** `opportunities:read`, plus
// `config:create` to create, `config:update` to change or restore, `config:delete`
// to archive or delete a rule
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *OpportunityService) UpdateDefinitions(ctx context.Context, body OpportunityUpdateDefinitionsParams, opts ...option.RequestOption) (res *OpportunityUpdateDefinitionsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/opportunities/definitions"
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
// **[Required scopes](/using-the-api/scopes/):** `opportunities:read` and
// `config:update`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *OpportunityService) UpdatePipeline(ctx context.Context, id string, params OpportunityUpdatePipelineParams, opts ...option.RequestOption) (res *OpportunityUpdatePipelineResponseUnion, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/opportunities/pipelines/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

type OpportunityCreatePipelineResponse struct {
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
	Stages []OpportunityCreatePipelineResponseStage `json:"stages" api:"required"`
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
func (r OpportunityCreatePipelineResponse) RawJSON() string { return r.JSON.raw }
func (r *OpportunityCreatePipelineResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityCreatePipelineResponseStage struct {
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
func (r OpportunityCreatePipelineResponseStage) RawJSON() string { return r.JSON.raw }
func (r *OpportunityCreatePipelineResponseStage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityCreateResponse struct {
	// Unique identifier for the entity.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp of when the entity was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Map of field names to their typed values. System fields are prefixed with `$`
	// (e.g. `$name`, `$email`); custom attributes use their bare slug.
	Fields map[string]OpportunityCreateResponseField `json:"fields" api:"required"`
	// URL to view the entity in the Lightfield web app, or null.
	HTTPLink string `json:"httpLink" api:"required"`
	// Map of relationship names to their associated entities. System relationships are
	// prefixed with `$` (e.g. `$owner`, `$contact`). A self-referential relationship
	// keeps its merged values and includes optional directional values. List filters
	// select the current record's role with `:asSource` or `:asDestination`, for
	// example `?parent:asSource[contains]=account_id`.
	Relationships map[string]OpportunityCreateResponseRelationship `json:"relationships" api:"required"`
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
func (r OpportunityCreateResponse) RawJSON() string { return r.JSON.raw }
func (r *OpportunityCreateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityCreateResponseField struct {
	// The field value, or null if unset.
	Value OpportunityCreateResponseFieldValueUnion `json:"value" api:"required"`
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
func (r OpportunityCreateResponseField) RawJSON() string { return r.JSON.raw }
func (r *OpportunityCreateResponseField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// OpportunityCreateResponseFieldValueUnion contains all possible properties and
// values from [string], [float64], [bool], [[]string],
// [OpportunityCreateResponseFieldValueAddress],
// [OpportunityCreateResponseFieldValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type OpportunityCreateResponseFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [OpportunityCreateResponseFieldValueAddress].
	City string `json:"city"`
	// This field is from variant [OpportunityCreateResponseFieldValueAddress].
	Country string `json:"country"`
	// This field is from variant [OpportunityCreateResponseFieldValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [OpportunityCreateResponseFieldValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [OpportunityCreateResponseFieldValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [OpportunityCreateResponseFieldValueAddress].
	State string `json:"state"`
	// This field is from variant [OpportunityCreateResponseFieldValueAddress].
	Street string `json:"street"`
	// This field is from variant [OpportunityCreateResponseFieldValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [OpportunityCreateResponseFieldValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [OpportunityCreateResponseFieldValueFullName].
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

func (u OpportunityCreateResponseFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityCreateResponseFieldValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityCreateResponseFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityCreateResponseFieldValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityCreateResponseFieldValueUnion) AsAddress() (v OpportunityCreateResponseFieldValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityCreateResponseFieldValueUnion) AsFullName() (v OpportunityCreateResponseFieldValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u OpportunityCreateResponseFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *OpportunityCreateResponseFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityCreateResponseFieldValueAddress struct {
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
func (r OpportunityCreateResponseFieldValueAddress) RawJSON() string { return r.JSON.raw }
func (r *OpportunityCreateResponseFieldValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityCreateResponseFieldValueFullName struct {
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
func (r OpportunityCreateResponseFieldValueFullName) RawJSON() string { return r.JSON.raw }
func (r *OpportunityCreateResponseFieldValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityCreateResponseRelationship struct {
	// Whether the relationship is `has_one` or `has_many`.
	Cardinality string `json:"cardinality" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// IDs of the related entities.
	Values []string `json:"values" api:"required"`
	// Directional values for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions OpportunityCreateResponseRelationshipDirections `json:"directions"`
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
func (r OpportunityCreateResponseRelationship) RawJSON() string { return r.JSON.raw }
func (r *OpportunityCreateResponseRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional values for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type OpportunityCreateResponseRelationshipDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination OpportunityCreateResponseRelationshipDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource OpportunityCreateResponseRelationshipDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OpportunityCreateResponseRelationshipDirections) RawJSON() string { return r.JSON.raw }
func (r *OpportunityCreateResponseRelationshipDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type OpportunityCreateResponseRelationshipDirectionsAsDestination struct {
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
func (r OpportunityCreateResponseRelationshipDirectionsAsDestination) RawJSON() string {
	return r.JSON.raw
}
func (r *OpportunityCreateResponseRelationshipDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type OpportunityCreateResponseRelationshipDirectionsAsSource struct {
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
func (r OpportunityCreateResponseRelationshipDirectionsAsSource) RawJSON() string { return r.JSON.raw }
func (r *OpportunityCreateResponseRelationshipDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityDefinitionsResponse struct {
	// Map of field keys to their definitions, including both system and custom fields.
	FieldDefinitions map[string]OpportunityDefinitionsResponseFieldDefinition `json:"fieldDefinitions" api:"required"`
	// The object type these definitions belong to (e.g. `account`).
	ObjectType string `json:"objectType" api:"required"`
	// Map of relationship keys to their definitions. Self-referential relationships
	// include optional directional metadata on the bare definition.
	RelationshipDefinitions map[string]OpportunityDefinitionsResponseRelationshipDefinition `json:"relationshipDefinitions" api:"required"`
	// Map of relationship group keys to their definitions. A group collects
	// relationships between the same two object types, such as the roles a contact can
	// hold on an opportunity. Relationships name their group with `groupKey`.
	RelationshipGroupDefinitions map[string]OpportunityDefinitionsResponseRelationshipGroupDefinition `json:"relationshipGroupDefinitions" api:"required"`
	// Map of rule keys to the validation rules records of this object type must meet.
	// Required fields are listed as `required` on the field instead. Absent when
	// validation rules are not available for the object type.
	ValidationRules map[string]OpportunityDefinitionsResponseValidationRule `json:"validationRules"`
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
func (r OpportunityDefinitionsResponse) RawJSON() string { return r.JSON.raw }
func (r *OpportunityDefinitionsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityDefinitionsResponseFieldDefinition struct {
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
	TypeConfiguration OpportunityDefinitionsResponseFieldDefinitionTypeConfiguration `json:"typeConfiguration" api:"required"`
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
func (r OpportunityDefinitionsResponseFieldDefinition) RawJSON() string { return r.JSON.raw }
func (r *OpportunityDefinitionsResponseFieldDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Type-specific configuration (e.g. select options, currency code). A key the
// field type does not support is absent; a supported key with nothing set is null.
type OpportunityDefinitionsResponseFieldDefinitionTypeConfiguration struct {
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
	Options []OpportunityDefinitionsResponseFieldDefinitionTypeConfigurationOption `json:"options"`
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
func (r OpportunityDefinitionsResponseFieldDefinitionTypeConfiguration) RawJSON() string {
	return r.JSON.raw
}
func (r *OpportunityDefinitionsResponseFieldDefinitionTypeConfiguration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityDefinitionsResponseFieldDefinitionTypeConfigurationOption struct {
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
func (r OpportunityDefinitionsResponseFieldDefinitionTypeConfigurationOption) RawJSON() string {
	return r.JSON.raw
}
func (r *OpportunityDefinitionsResponseFieldDefinitionTypeConfigurationOption) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityDefinitionsResponseRelationshipDefinition struct {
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
	Directions OpportunityDefinitionsResponseRelationshipDefinitionDirections `json:"directions"`
	// Whether synced emails and meetings of the linked contacts, or of the linked
	// accounts' contacts, also show on the custom object's records. Present only on a
	// relationship between a custom object type and `$contact` or `$account`.
	ForwardSyncedActivity bool `json:"forwardSyncedActivity"`
	// Key of the relationship group this relationship belongs to, as listed under
	// `relationshipGroupDefinitions`. Absent when the relationship is not in a group.
	GroupKey string `json:"groupKey"`
	// How the same relationship reads from the related object type.
	Inverse OpportunityDefinitionsResponseRelationshipDefinitionInverse `json:"inverse"`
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
func (r OpportunityDefinitionsResponseRelationshipDefinition) RawJSON() string { return r.JSON.raw }
func (r *OpportunityDefinitionsResponseRelationshipDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional metadata for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type OpportunityDefinitionsResponseRelationshipDefinitionDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination OpportunityDefinitionsResponseRelationshipDefinitionDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource OpportunityDefinitionsResponseRelationshipDefinitionDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OpportunityDefinitionsResponseRelationshipDefinitionDirections) RawJSON() string {
	return r.JSON.raw
}
func (r *OpportunityDefinitionsResponseRelationshipDefinitionDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type OpportunityDefinitionsResponseRelationshipDefinitionDirectionsAsDestination struct {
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
func (r OpportunityDefinitionsResponseRelationshipDefinitionDirectionsAsDestination) RawJSON() string {
	return r.JSON.raw
}
func (r *OpportunityDefinitionsResponseRelationshipDefinitionDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type OpportunityDefinitionsResponseRelationshipDefinitionDirectionsAsSource struct {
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
func (r OpportunityDefinitionsResponseRelationshipDefinitionDirectionsAsSource) RawJSON() string {
	return r.JSON.raw
}
func (r *OpportunityDefinitionsResponseRelationshipDefinitionDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How the same relationship reads from the related object type.
type OpportunityDefinitionsResponseRelationshipDefinitionInverse struct {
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
func (r OpportunityDefinitionsResponseRelationshipDefinitionInverse) RawJSON() string {
	return r.JSON.raw
}
func (r *OpportunityDefinitionsResponseRelationshipDefinitionInverse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityDefinitionsResponseRelationshipGroupDefinition struct {
	// Unique identifier of the relationship group.
	ID string `json:"id" api:"required"`
	// Whether the relationship group is archived.
	Archived bool `json:"archived" api:"required"`
	// When the relationship group was archived, or null if active.
	ArchivedAt time.Time `json:"archivedAt" api:"required" format:"date-time"`
	// How the same group reads from the related object type.
	Inverse OpportunityDefinitionsResponseRelationshipGroupDefinitionInverse `json:"inverse" api:"required"`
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
func (r OpportunityDefinitionsResponseRelationshipGroupDefinition) RawJSON() string {
	return r.JSON.raw
}
func (r *OpportunityDefinitionsResponseRelationshipGroupDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How the same group reads from the related object type.
type OpportunityDefinitionsResponseRelationshipGroupDefinitionInverse struct {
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
func (r OpportunityDefinitionsResponseRelationshipGroupDefinitionInverse) RawJSON() string {
	return r.JSON.raw
}
func (r *OpportunityDefinitionsResponseRelationshipGroupDefinitionInverse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityDefinitionsResponseValidationRule struct {
	// Name of the rule, shown when a write breaks it.
	Name string `json:"name" api:"required"`
	// What a record the rule applies to must meet.
	Require []OpportunityDefinitionsResponseValidationRuleRequire `json:"require" api:"required"`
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
func (r OpportunityDefinitionsResponseValidationRule) RawJSON() string { return r.JSON.raw }
func (r *OpportunityDefinitionsResponseValidationRule) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityDefinitionsResponseValidationRuleRequire struct {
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
func (r OpportunityDefinitionsResponseValidationRuleRequire) RawJSON() string { return r.JSON.raw }
func (r *OpportunityDefinitionsResponseValidationRuleRequire) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityDeletePipelineResponse struct {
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
func (r OpportunityDeletePipelineResponse) RawJSON() string { return r.JSON.raw }
func (r *OpportunityDeletePipelineResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityDeleteResponse struct {
	// Unique identifier for the entity.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp of when the entity was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Map of field names to their typed values. System fields are prefixed with `$`
	// (e.g. `$name`, `$email`); custom attributes use their bare slug.
	Fields map[string]OpportunityDeleteResponseField `json:"fields" api:"required"`
	// URL to view the entity in the Lightfield web app, or null.
	HTTPLink string `json:"httpLink" api:"required"`
	// Map of relationship names to their associated entities. System relationships are
	// prefixed with `$` (e.g. `$owner`, `$contact`). A self-referential relationship
	// keeps its merged values and includes optional directional values. List filters
	// select the current record's role with `:asSource` or `:asDestination`, for
	// example `?parent:asSource[contains]=account_id`.
	Relationships map[string]OpportunityDeleteResponseRelationship `json:"relationships" api:"required"`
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
func (r OpportunityDeleteResponse) RawJSON() string { return r.JSON.raw }
func (r *OpportunityDeleteResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityDeleteResponseField struct {
	// The field value, or null if unset.
	Value OpportunityDeleteResponseFieldValueUnion `json:"value" api:"required"`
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
func (r OpportunityDeleteResponseField) RawJSON() string { return r.JSON.raw }
func (r *OpportunityDeleteResponseField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// OpportunityDeleteResponseFieldValueUnion contains all possible properties and
// values from [string], [float64], [bool], [[]string],
// [OpportunityDeleteResponseFieldValueAddress],
// [OpportunityDeleteResponseFieldValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type OpportunityDeleteResponseFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [OpportunityDeleteResponseFieldValueAddress].
	City string `json:"city"`
	// This field is from variant [OpportunityDeleteResponseFieldValueAddress].
	Country string `json:"country"`
	// This field is from variant [OpportunityDeleteResponseFieldValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [OpportunityDeleteResponseFieldValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [OpportunityDeleteResponseFieldValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [OpportunityDeleteResponseFieldValueAddress].
	State string `json:"state"`
	// This field is from variant [OpportunityDeleteResponseFieldValueAddress].
	Street string `json:"street"`
	// This field is from variant [OpportunityDeleteResponseFieldValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [OpportunityDeleteResponseFieldValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [OpportunityDeleteResponseFieldValueFullName].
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

func (u OpportunityDeleteResponseFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityDeleteResponseFieldValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityDeleteResponseFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityDeleteResponseFieldValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityDeleteResponseFieldValueUnion) AsAddress() (v OpportunityDeleteResponseFieldValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityDeleteResponseFieldValueUnion) AsFullName() (v OpportunityDeleteResponseFieldValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u OpportunityDeleteResponseFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *OpportunityDeleteResponseFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityDeleteResponseFieldValueAddress struct {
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
func (r OpportunityDeleteResponseFieldValueAddress) RawJSON() string { return r.JSON.raw }
func (r *OpportunityDeleteResponseFieldValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityDeleteResponseFieldValueFullName struct {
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
func (r OpportunityDeleteResponseFieldValueFullName) RawJSON() string { return r.JSON.raw }
func (r *OpportunityDeleteResponseFieldValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityDeleteResponseRelationship struct {
	// Whether the relationship is `has_one` or `has_many`.
	Cardinality string `json:"cardinality" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// IDs of the related entities.
	Values []string `json:"values" api:"required"`
	// Directional values for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions OpportunityDeleteResponseRelationshipDirections `json:"directions"`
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
func (r OpportunityDeleteResponseRelationship) RawJSON() string { return r.JSON.raw }
func (r *OpportunityDeleteResponseRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional values for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type OpportunityDeleteResponseRelationshipDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination OpportunityDeleteResponseRelationshipDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource OpportunityDeleteResponseRelationshipDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OpportunityDeleteResponseRelationshipDirections) RawJSON() string { return r.JSON.raw }
func (r *OpportunityDeleteResponseRelationshipDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type OpportunityDeleteResponseRelationshipDirectionsAsDestination struct {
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
func (r OpportunityDeleteResponseRelationshipDirectionsAsDestination) RawJSON() string {
	return r.JSON.raw
}
func (r *OpportunityDeleteResponseRelationshipDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type OpportunityDeleteResponseRelationshipDirectionsAsSource struct {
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
func (r OpportunityDeleteResponseRelationshipDirectionsAsSource) RawJSON() string { return r.JSON.raw }
func (r *OpportunityDeleteResponseRelationshipDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityFieldHistoryResponse struct {
	// Recorded values for the field, newest first.
	Data []OpportunityFieldHistoryResponseData `json:"data" api:"required"`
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
func (r OpportunityFieldHistoryResponse) RawJSON() string { return r.JSON.raw }
func (r *OpportunityFieldHistoryResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A single recorded version of a field value.
type OpportunityFieldHistoryResponseData struct {
	// Who chose this value, or null when unknown, as for values recorded before actors
	// were. For staff and API keys, `principalId` is null and `id` names only the kind
	// and delegation; the audit log has the full actor.
	Actor OpportunityFieldHistoryResponseDataActor `json:"actor" api:"required"`
	// Human-readable rendering of the value (e.g. a select option label), suitable for
	// display.
	DisplayValue string `json:"displayValue" api:"required"`
	// True for the record’s original value. Only set when the full history fits in the
	// response (never on a truncated/paginated page).
	IsCreate bool `json:"isCreate" api:"required"`
	// ISO 8601 timestamp of when this value was recorded.
	RecordedAt string `json:"recordedAt" api:"required"`
	// The field value, or null if unset.
	Value OpportunityFieldHistoryResponseDataValueUnion `json:"value" api:"required"`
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
func (r OpportunityFieldHistoryResponseData) RawJSON() string { return r.JSON.raw }
func (r *OpportunityFieldHistoryResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who chose this value, or null when unknown, as for values recorded before actors
// were. For staff and API keys, `principalId` is null and `id` names only the kind
// and delegation; the audit log has the full actor.
type OpportunityFieldHistoryResponseDataActor struct {
	// Stable identifier of who made the change.
	ID string `json:"id" api:"required"`
	// The member whose authority was used, or null.
	Delegation OpportunityFieldHistoryResponseDataActorDelegation `json:"delegation" api:"required"`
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
func (r OpportunityFieldHistoryResponseDataActor) RawJSON() string { return r.JSON.raw }
func (r *OpportunityFieldHistoryResponseDataActor) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The member whose authority was used, or null.
type OpportunityFieldHistoryResponseDataActorDelegation struct {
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
func (r OpportunityFieldHistoryResponseDataActorDelegation) RawJSON() string { return r.JSON.raw }
func (r *OpportunityFieldHistoryResponseDataActorDelegation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// OpportunityFieldHistoryResponseDataValueUnion contains all possible properties
// and values from [string], [float64], [bool], [[]string],
// [OpportunityFieldHistoryResponseDataValueAddress],
// [OpportunityFieldHistoryResponseDataValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type OpportunityFieldHistoryResponseDataValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [OpportunityFieldHistoryResponseDataValueAddress].
	City string `json:"city"`
	// This field is from variant [OpportunityFieldHistoryResponseDataValueAddress].
	Country string `json:"country"`
	// This field is from variant [OpportunityFieldHistoryResponseDataValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [OpportunityFieldHistoryResponseDataValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [OpportunityFieldHistoryResponseDataValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [OpportunityFieldHistoryResponseDataValueAddress].
	State string `json:"state"`
	// This field is from variant [OpportunityFieldHistoryResponseDataValueAddress].
	Street string `json:"street"`
	// This field is from variant [OpportunityFieldHistoryResponseDataValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [OpportunityFieldHistoryResponseDataValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [OpportunityFieldHistoryResponseDataValueFullName].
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

func (u OpportunityFieldHistoryResponseDataValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityFieldHistoryResponseDataValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityFieldHistoryResponseDataValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityFieldHistoryResponseDataValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityFieldHistoryResponseDataValueUnion) AsAddress() (v OpportunityFieldHistoryResponseDataValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityFieldHistoryResponseDataValueUnion) AsFullName() (v OpportunityFieldHistoryResponseDataValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u OpportunityFieldHistoryResponseDataValueUnion) RawJSON() string { return u.JSON.raw }

func (r *OpportunityFieldHistoryResponseDataValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityFieldHistoryResponseDataValueAddress struct {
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
func (r OpportunityFieldHistoryResponseDataValueAddress) RawJSON() string { return r.JSON.raw }
func (r *OpportunityFieldHistoryResponseDataValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityFieldHistoryResponseDataValueFullName struct {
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
func (r OpportunityFieldHistoryResponseDataValueFullName) RawJSON() string { return r.JSON.raw }
func (r *OpportunityFieldHistoryResponseDataValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityListResponse struct {
	// Array of entity objects for the current page.
	Data []OpportunityListResponseData `json:"data" api:"required"`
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
func (r OpportunityListResponse) RawJSON() string { return r.JSON.raw }
func (r *OpportunityListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityListResponseData struct {
	// Unique identifier for the entity.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp of when the entity was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Map of field names to their typed values. System fields are prefixed with `$`
	// (e.g. `$name`, `$email`); custom attributes use their bare slug.
	Fields map[string]OpportunityListResponseDataField `json:"fields" api:"required"`
	// URL to view the entity in the Lightfield web app, or null.
	HTTPLink string `json:"httpLink" api:"required"`
	// Map of relationship names to their associated entities. System relationships are
	// prefixed with `$` (e.g. `$owner`, `$contact`). A self-referential relationship
	// keeps its merged values and includes optional directional values. List filters
	// select the current record's role with `:asSource` or `:asDestination`, for
	// example `?parent:asSource[contains]=account_id`.
	Relationships map[string]OpportunityListResponseDataRelationship `json:"relationships" api:"required"`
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
func (r OpportunityListResponseData) RawJSON() string { return r.JSON.raw }
func (r *OpportunityListResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityListResponseDataField struct {
	// The field value, or null if unset.
	Value OpportunityListResponseDataFieldValueUnion `json:"value" api:"required"`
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
func (r OpportunityListResponseDataField) RawJSON() string { return r.JSON.raw }
func (r *OpportunityListResponseDataField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// OpportunityListResponseDataFieldValueUnion contains all possible properties and
// values from [string], [float64], [bool], [[]string],
// [OpportunityListResponseDataFieldValueAddress],
// [OpportunityListResponseDataFieldValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type OpportunityListResponseDataFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [OpportunityListResponseDataFieldValueAddress].
	City string `json:"city"`
	// This field is from variant [OpportunityListResponseDataFieldValueAddress].
	Country string `json:"country"`
	// This field is from variant [OpportunityListResponseDataFieldValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [OpportunityListResponseDataFieldValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [OpportunityListResponseDataFieldValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [OpportunityListResponseDataFieldValueAddress].
	State string `json:"state"`
	// This field is from variant [OpportunityListResponseDataFieldValueAddress].
	Street string `json:"street"`
	// This field is from variant [OpportunityListResponseDataFieldValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [OpportunityListResponseDataFieldValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [OpportunityListResponseDataFieldValueFullName].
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

func (u OpportunityListResponseDataFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityListResponseDataFieldValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityListResponseDataFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityListResponseDataFieldValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityListResponseDataFieldValueUnion) AsAddress() (v OpportunityListResponseDataFieldValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityListResponseDataFieldValueUnion) AsFullName() (v OpportunityListResponseDataFieldValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u OpportunityListResponseDataFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *OpportunityListResponseDataFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityListResponseDataFieldValueAddress struct {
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
func (r OpportunityListResponseDataFieldValueAddress) RawJSON() string { return r.JSON.raw }
func (r *OpportunityListResponseDataFieldValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityListResponseDataFieldValueFullName struct {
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
func (r OpportunityListResponseDataFieldValueFullName) RawJSON() string { return r.JSON.raw }
func (r *OpportunityListResponseDataFieldValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityListResponseDataRelationship struct {
	// Whether the relationship is `has_one` or `has_many`.
	Cardinality string `json:"cardinality" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// IDs of the related entities.
	Values []string `json:"values" api:"required"`
	// Directional values for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions OpportunityListResponseDataRelationshipDirections `json:"directions"`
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
func (r OpportunityListResponseDataRelationship) RawJSON() string { return r.JSON.raw }
func (r *OpportunityListResponseDataRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional values for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type OpportunityListResponseDataRelationshipDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination OpportunityListResponseDataRelationshipDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource OpportunityListResponseDataRelationshipDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OpportunityListResponseDataRelationshipDirections) RawJSON() string { return r.JSON.raw }
func (r *OpportunityListResponseDataRelationshipDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type OpportunityListResponseDataRelationshipDirectionsAsDestination struct {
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
func (r OpportunityListResponseDataRelationshipDirectionsAsDestination) RawJSON() string {
	return r.JSON.raw
}
func (r *OpportunityListResponseDataRelationshipDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type OpportunityListResponseDataRelationshipDirectionsAsSource struct {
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
func (r OpportunityListResponseDataRelationshipDirectionsAsSource) RawJSON() string {
	return r.JSON.raw
}
func (r *OpportunityListResponseDataRelationshipDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityRestoreResponse struct {
	// Unique identifier for the entity.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp of when the entity was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Map of field names to their typed values. System fields are prefixed with `$`
	// (e.g. `$name`, `$email`); custom attributes use their bare slug.
	Fields map[string]OpportunityRestoreResponseField `json:"fields" api:"required"`
	// URL to view the entity in the Lightfield web app, or null.
	HTTPLink string `json:"httpLink" api:"required"`
	// Map of relationship names to their associated entities. System relationships are
	// prefixed with `$` (e.g. `$owner`, `$contact`). A self-referential relationship
	// keeps its merged values and includes optional directional values. List filters
	// select the current record's role with `:asSource` or `:asDestination`, for
	// example `?parent:asSource[contains]=account_id`.
	Relationships map[string]OpportunityRestoreResponseRelationship `json:"relationships" api:"required"`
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
func (r OpportunityRestoreResponse) RawJSON() string { return r.JSON.raw }
func (r *OpportunityRestoreResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityRestoreResponseField struct {
	// The field value, or null if unset.
	Value OpportunityRestoreResponseFieldValueUnion `json:"value" api:"required"`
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
func (r OpportunityRestoreResponseField) RawJSON() string { return r.JSON.raw }
func (r *OpportunityRestoreResponseField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// OpportunityRestoreResponseFieldValueUnion contains all possible properties and
// values from [string], [float64], [bool], [[]string],
// [OpportunityRestoreResponseFieldValueAddress],
// [OpportunityRestoreResponseFieldValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type OpportunityRestoreResponseFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [OpportunityRestoreResponseFieldValueAddress].
	City string `json:"city"`
	// This field is from variant [OpportunityRestoreResponseFieldValueAddress].
	Country string `json:"country"`
	// This field is from variant [OpportunityRestoreResponseFieldValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [OpportunityRestoreResponseFieldValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [OpportunityRestoreResponseFieldValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [OpportunityRestoreResponseFieldValueAddress].
	State string `json:"state"`
	// This field is from variant [OpportunityRestoreResponseFieldValueAddress].
	Street string `json:"street"`
	// This field is from variant [OpportunityRestoreResponseFieldValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [OpportunityRestoreResponseFieldValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [OpportunityRestoreResponseFieldValueFullName].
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

func (u OpportunityRestoreResponseFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityRestoreResponseFieldValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityRestoreResponseFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityRestoreResponseFieldValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityRestoreResponseFieldValueUnion) AsAddress() (v OpportunityRestoreResponseFieldValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityRestoreResponseFieldValueUnion) AsFullName() (v OpportunityRestoreResponseFieldValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u OpportunityRestoreResponseFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *OpportunityRestoreResponseFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityRestoreResponseFieldValueAddress struct {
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
func (r OpportunityRestoreResponseFieldValueAddress) RawJSON() string { return r.JSON.raw }
func (r *OpportunityRestoreResponseFieldValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityRestoreResponseFieldValueFullName struct {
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
func (r OpportunityRestoreResponseFieldValueFullName) RawJSON() string { return r.JSON.raw }
func (r *OpportunityRestoreResponseFieldValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityRestoreResponseRelationship struct {
	// Whether the relationship is `has_one` or `has_many`.
	Cardinality string `json:"cardinality" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// IDs of the related entities.
	Values []string `json:"values" api:"required"`
	// Directional values for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions OpportunityRestoreResponseRelationshipDirections `json:"directions"`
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
func (r OpportunityRestoreResponseRelationship) RawJSON() string { return r.JSON.raw }
func (r *OpportunityRestoreResponseRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional values for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type OpportunityRestoreResponseRelationshipDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination OpportunityRestoreResponseRelationshipDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource OpportunityRestoreResponseRelationshipDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OpportunityRestoreResponseRelationshipDirections) RawJSON() string { return r.JSON.raw }
func (r *OpportunityRestoreResponseRelationshipDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type OpportunityRestoreResponseRelationshipDirectionsAsDestination struct {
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
func (r OpportunityRestoreResponseRelationshipDirectionsAsDestination) RawJSON() string {
	return r.JSON.raw
}
func (r *OpportunityRestoreResponseRelationshipDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type OpportunityRestoreResponseRelationshipDirectionsAsSource struct {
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
func (r OpportunityRestoreResponseRelationshipDirectionsAsSource) RawJSON() string { return r.JSON.raw }
func (r *OpportunityRestoreResponseRelationshipDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// OpportunityRetrieveResponseUnion contains all possible properties and values
// from [OpportunityRetrieveResponseEntity],
// [OpportunityRetrieveResponseRestricted].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type OpportunityRetrieveResponseUnion struct {
	ID string `json:"id"`
	// This field is from variant [OpportunityRetrieveResponseEntity].
	CreatedAt string `json:"createdAt"`
	// This field is from variant [OpportunityRetrieveResponseEntity].
	Fields map[string]OpportunityRetrieveResponseEntityField `json:"fields"`
	// This field is from variant [OpportunityRetrieveResponseEntity].
	HTTPLink string `json:"httpLink"`
	// This field is from variant [OpportunityRetrieveResponseEntity].
	Relationships map[string]OpportunityRetrieveResponseEntityRelationship `json:"relationships"`
	// This field is from variant [OpportunityRetrieveResponseEntity].
	UpdatedAt string `json:"updatedAt"`
	// This field is from variant [OpportunityRetrieveResponseEntity].
	ExternalID string `json:"externalId"`
	// This field is from variant [OpportunityRetrieveResponseRestricted].
	Restricted OpportunityRetrieveResponseRestrictedRestricted `json:"restricted"`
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

func (u OpportunityRetrieveResponseUnion) AsEntity() (v OpportunityRetrieveResponseEntity) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityRetrieveResponseUnion) AsRestricted() (v OpportunityRetrieveResponseRestricted) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u OpportunityRetrieveResponseUnion) RawJSON() string { return u.JSON.raw }

func (r *OpportunityRetrieveResponseUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityRetrieveResponseEntity struct {
	// Unique identifier for the entity.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp of when the entity was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Map of field names to their typed values. System fields are prefixed with `$`
	// (e.g. `$name`, `$email`); custom attributes use their bare slug.
	Fields map[string]OpportunityRetrieveResponseEntityField `json:"fields" api:"required"`
	// URL to view the entity in the Lightfield web app, or null.
	HTTPLink string `json:"httpLink" api:"required"`
	// Map of relationship names to their associated entities. System relationships are
	// prefixed with `$` (e.g. `$owner`, `$contact`). A self-referential relationship
	// keeps its merged values and includes optional directional values. List filters
	// select the current record's role with `:asSource` or `:asDestination`, for
	// example `?parent:asSource[contains]=account_id`.
	Relationships map[string]OpportunityRetrieveResponseEntityRelationship `json:"relationships" api:"required"`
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
func (r OpportunityRetrieveResponseEntity) RawJSON() string { return r.JSON.raw }
func (r *OpportunityRetrieveResponseEntity) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityRetrieveResponseEntityField struct {
	// The field value, or null if unset.
	Value OpportunityRetrieveResponseEntityFieldValueUnion `json:"value" api:"required"`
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
func (r OpportunityRetrieveResponseEntityField) RawJSON() string { return r.JSON.raw }
func (r *OpportunityRetrieveResponseEntityField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// OpportunityRetrieveResponseEntityFieldValueUnion contains all possible
// properties and values from [string], [float64], [bool], [[]string],
// [OpportunityRetrieveResponseEntityFieldValueAddress],
// [OpportunityRetrieveResponseEntityFieldValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type OpportunityRetrieveResponseEntityFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [OpportunityRetrieveResponseEntityFieldValueAddress].
	City string `json:"city"`
	// This field is from variant [OpportunityRetrieveResponseEntityFieldValueAddress].
	Country string `json:"country"`
	// This field is from variant [OpportunityRetrieveResponseEntityFieldValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [OpportunityRetrieveResponseEntityFieldValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [OpportunityRetrieveResponseEntityFieldValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [OpportunityRetrieveResponseEntityFieldValueAddress].
	State string `json:"state"`
	// This field is from variant [OpportunityRetrieveResponseEntityFieldValueAddress].
	Street string `json:"street"`
	// This field is from variant [OpportunityRetrieveResponseEntityFieldValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant
	// [OpportunityRetrieveResponseEntityFieldValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant
	// [OpportunityRetrieveResponseEntityFieldValueFullName].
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

func (u OpportunityRetrieveResponseEntityFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityRetrieveResponseEntityFieldValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityRetrieveResponseEntityFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityRetrieveResponseEntityFieldValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityRetrieveResponseEntityFieldValueUnion) AsAddress() (v OpportunityRetrieveResponseEntityFieldValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityRetrieveResponseEntityFieldValueUnion) AsFullName() (v OpportunityRetrieveResponseEntityFieldValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u OpportunityRetrieveResponseEntityFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *OpportunityRetrieveResponseEntityFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityRetrieveResponseEntityFieldValueAddress struct {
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
func (r OpportunityRetrieveResponseEntityFieldValueAddress) RawJSON() string { return r.JSON.raw }
func (r *OpportunityRetrieveResponseEntityFieldValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityRetrieveResponseEntityFieldValueFullName struct {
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
func (r OpportunityRetrieveResponseEntityFieldValueFullName) RawJSON() string { return r.JSON.raw }
func (r *OpportunityRetrieveResponseEntityFieldValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityRetrieveResponseEntityRelationship struct {
	// Whether the relationship is `has_one` or `has_many`.
	Cardinality string `json:"cardinality" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// IDs of the related entities.
	Values []string `json:"values" api:"required"`
	// Directional values for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions OpportunityRetrieveResponseEntityRelationshipDirections `json:"directions"`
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
func (r OpportunityRetrieveResponseEntityRelationship) RawJSON() string { return r.JSON.raw }
func (r *OpportunityRetrieveResponseEntityRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional values for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type OpportunityRetrieveResponseEntityRelationshipDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination OpportunityRetrieveResponseEntityRelationshipDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource OpportunityRetrieveResponseEntityRelationshipDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OpportunityRetrieveResponseEntityRelationshipDirections) RawJSON() string { return r.JSON.raw }
func (r *OpportunityRetrieveResponseEntityRelationshipDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type OpportunityRetrieveResponseEntityRelationshipDirectionsAsDestination struct {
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
func (r OpportunityRetrieveResponseEntityRelationshipDirectionsAsDestination) RawJSON() string {
	return r.JSON.raw
}
func (r *OpportunityRetrieveResponseEntityRelationshipDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type OpportunityRetrieveResponseEntityRelationshipDirectionsAsSource struct {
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
func (r OpportunityRetrieveResponseEntityRelationshipDirectionsAsSource) RawJSON() string {
	return r.JSON.raw
}
func (r *OpportunityRetrieveResponseEntityRelationshipDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityRetrieveResponseRestricted struct {
	// Unique identifier for the record, the same ID a full response carries.
	ID string `json:"id" api:"required"`
	// Present only on a record the caller may know exists but not read. Check for it
	// before reading `fields` or `relationships`, which a restricted record does not
	// carry.
	Restricted OpportunityRetrieveResponseRestrictedRestricted `json:"restricted" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Restricted  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OpportunityRetrieveResponseRestricted) RawJSON() string { return r.JSON.raw }
func (r *OpportunityRetrieveResponseRestricted) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Present only on a record the caller may know exists but not read. Check for it
// before reading `fields` or `relationships`, which a restricted record does not
// carry.
type OpportunityRetrieveResponseRestrictedRestricted struct {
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
func (r OpportunityRetrieveResponseRestrictedRestricted) RawJSON() string { return r.JSON.raw }
func (r *OpportunityRetrieveResponseRestrictedRestricted) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityUpdateDefinitionsResponse struct {
	// Map of field keys to their definitions, including both system and custom fields.
	FieldDefinitions map[string]OpportunityUpdateDefinitionsResponseFieldDefinition `json:"fieldDefinitions" api:"required"`
	// The object type these definitions belong to (e.g. `account`).
	ObjectType string `json:"objectType" api:"required"`
	// Map of relationship keys to their definitions. Self-referential relationships
	// include optional directional metadata on the bare definition.
	RelationshipDefinitions map[string]OpportunityUpdateDefinitionsResponseRelationshipDefinition `json:"relationshipDefinitions" api:"required"`
	// Map of relationship group keys to their definitions. A group collects
	// relationships between the same two object types, such as the roles a contact can
	// hold on an opportunity. Relationships name their group with `groupKey`.
	RelationshipGroupDefinitions map[string]OpportunityUpdateDefinitionsResponseRelationshipGroupDefinition `json:"relationshipGroupDefinitions" api:"required"`
	// Map of rule keys to the validation rules records of this object type must meet.
	// Required fields are listed as `required` on the field instead. Absent when
	// validation rules are not available for the object type.
	ValidationRules map[string]OpportunityUpdateDefinitionsResponseValidationRule `json:"validationRules"`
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
func (r OpportunityUpdateDefinitionsResponse) RawJSON() string { return r.JSON.raw }
func (r *OpportunityUpdateDefinitionsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityUpdateDefinitionsResponseFieldDefinition struct {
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
	TypeConfiguration OpportunityUpdateDefinitionsResponseFieldDefinitionTypeConfiguration `json:"typeConfiguration" api:"required"`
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
func (r OpportunityUpdateDefinitionsResponseFieldDefinition) RawJSON() string { return r.JSON.raw }
func (r *OpportunityUpdateDefinitionsResponseFieldDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Type-specific configuration (e.g. select options, currency code). A key the
// field type does not support is absent; a supported key with nothing set is null.
type OpportunityUpdateDefinitionsResponseFieldDefinitionTypeConfiguration struct {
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
	Options []OpportunityUpdateDefinitionsResponseFieldDefinitionTypeConfigurationOption `json:"options"`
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
func (r OpportunityUpdateDefinitionsResponseFieldDefinitionTypeConfiguration) RawJSON() string {
	return r.JSON.raw
}
func (r *OpportunityUpdateDefinitionsResponseFieldDefinitionTypeConfiguration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityUpdateDefinitionsResponseFieldDefinitionTypeConfigurationOption struct {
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
func (r OpportunityUpdateDefinitionsResponseFieldDefinitionTypeConfigurationOption) RawJSON() string {
	return r.JSON.raw
}
func (r *OpportunityUpdateDefinitionsResponseFieldDefinitionTypeConfigurationOption) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityUpdateDefinitionsResponseRelationshipDefinition struct {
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
	Directions OpportunityUpdateDefinitionsResponseRelationshipDefinitionDirections `json:"directions"`
	// Whether synced emails and meetings of the linked contacts, or of the linked
	// accounts' contacts, also show on the custom object's records. Present only on a
	// relationship between a custom object type and `$contact` or `$account`.
	ForwardSyncedActivity bool `json:"forwardSyncedActivity"`
	// Key of the relationship group this relationship belongs to, as listed under
	// `relationshipGroupDefinitions`. Absent when the relationship is not in a group.
	GroupKey string `json:"groupKey"`
	// How the same relationship reads from the related object type.
	Inverse OpportunityUpdateDefinitionsResponseRelationshipDefinitionInverse `json:"inverse"`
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
func (r OpportunityUpdateDefinitionsResponseRelationshipDefinition) RawJSON() string {
	return r.JSON.raw
}
func (r *OpportunityUpdateDefinitionsResponseRelationshipDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional metadata for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type OpportunityUpdateDefinitionsResponseRelationshipDefinitionDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination OpportunityUpdateDefinitionsResponseRelationshipDefinitionDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource OpportunityUpdateDefinitionsResponseRelationshipDefinitionDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OpportunityUpdateDefinitionsResponseRelationshipDefinitionDirections) RawJSON() string {
	return r.JSON.raw
}
func (r *OpportunityUpdateDefinitionsResponseRelationshipDefinitionDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type OpportunityUpdateDefinitionsResponseRelationshipDefinitionDirectionsAsDestination struct {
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
func (r OpportunityUpdateDefinitionsResponseRelationshipDefinitionDirectionsAsDestination) RawJSON() string {
	return r.JSON.raw
}
func (r *OpportunityUpdateDefinitionsResponseRelationshipDefinitionDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type OpportunityUpdateDefinitionsResponseRelationshipDefinitionDirectionsAsSource struct {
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
func (r OpportunityUpdateDefinitionsResponseRelationshipDefinitionDirectionsAsSource) RawJSON() string {
	return r.JSON.raw
}
func (r *OpportunityUpdateDefinitionsResponseRelationshipDefinitionDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How the same relationship reads from the related object type.
type OpportunityUpdateDefinitionsResponseRelationshipDefinitionInverse struct {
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
func (r OpportunityUpdateDefinitionsResponseRelationshipDefinitionInverse) RawJSON() string {
	return r.JSON.raw
}
func (r *OpportunityUpdateDefinitionsResponseRelationshipDefinitionInverse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityUpdateDefinitionsResponseRelationshipGroupDefinition struct {
	// Unique identifier of the relationship group.
	ID string `json:"id" api:"required"`
	// Whether the relationship group is archived.
	Archived bool `json:"archived" api:"required"`
	// When the relationship group was archived, or null if active.
	ArchivedAt time.Time `json:"archivedAt" api:"required" format:"date-time"`
	// How the same group reads from the related object type.
	Inverse OpportunityUpdateDefinitionsResponseRelationshipGroupDefinitionInverse `json:"inverse" api:"required"`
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
func (r OpportunityUpdateDefinitionsResponseRelationshipGroupDefinition) RawJSON() string {
	return r.JSON.raw
}
func (r *OpportunityUpdateDefinitionsResponseRelationshipGroupDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How the same group reads from the related object type.
type OpportunityUpdateDefinitionsResponseRelationshipGroupDefinitionInverse struct {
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
func (r OpportunityUpdateDefinitionsResponseRelationshipGroupDefinitionInverse) RawJSON() string {
	return r.JSON.raw
}
func (r *OpportunityUpdateDefinitionsResponseRelationshipGroupDefinitionInverse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityUpdateDefinitionsResponseValidationRule struct {
	// Name of the rule, shown when a write breaks it.
	Name string `json:"name" api:"required"`
	// What a record the rule applies to must meet.
	Require []OpportunityUpdateDefinitionsResponseValidationRuleRequire `json:"require" api:"required"`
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
func (r OpportunityUpdateDefinitionsResponseValidationRule) RawJSON() string { return r.JSON.raw }
func (r *OpportunityUpdateDefinitionsResponseValidationRule) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityUpdateDefinitionsResponseValidationRuleRequire struct {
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
func (r OpportunityUpdateDefinitionsResponseValidationRuleRequire) RawJSON() string {
	return r.JSON.raw
}
func (r *OpportunityUpdateDefinitionsResponseValidationRuleRequire) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// OpportunityUpdatePipelineResponseUnion contains all possible properties and
// values from [OpportunityUpdatePipelineResponseObject],
// [OpportunityUpdatePipelineResponseAffectedRecordCount].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type OpportunityUpdatePipelineResponseUnion struct {
	// This field is from variant [OpportunityUpdatePipelineResponseObject].
	ID string `json:"id"`
	// This field is from variant [OpportunityUpdatePipelineResponseObject].
	Description string `json:"description"`
	// This field is from variant [OpportunityUpdatePipelineResponseObject].
	ForecastEnabled bool `json:"forecastEnabled"`
	// This field is from variant [OpportunityUpdatePipelineResponseObject].
	Name string `json:"name"`
	// This field is from variant [OpportunityUpdatePipelineResponseObject].
	Slug string `json:"slug"`
	// This field is from variant [OpportunityUpdatePipelineResponseObject].
	Stages []OpportunityUpdatePipelineResponseObjectStage `json:"stages"`
	// This field is from variant
	// [OpportunityUpdatePipelineResponseAffectedRecordCount].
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

func (u OpportunityUpdatePipelineResponseUnion) AsOpportunityUpdatePipelineResponseObject() (v OpportunityUpdatePipelineResponseObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityUpdatePipelineResponseUnion) AsOpportunityUpdatePipelineResponseAffectedRecordCount() (v OpportunityUpdatePipelineResponseAffectedRecordCount) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u OpportunityUpdatePipelineResponseUnion) RawJSON() string { return u.JSON.raw }

func (r *OpportunityUpdatePipelineResponseUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityUpdatePipelineResponseObject struct {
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
	Stages []OpportunityUpdatePipelineResponseObjectStage `json:"stages" api:"required"`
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
func (r OpportunityUpdatePipelineResponseObject) RawJSON() string { return r.JSON.raw }
func (r *OpportunityUpdatePipelineResponseObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityUpdatePipelineResponseObjectStage struct {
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
func (r OpportunityUpdatePipelineResponseObjectStage) RawJSON() string { return r.JSON.raw }
func (r *OpportunityUpdatePipelineResponseObjectStage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityUpdatePipelineResponseAffectedRecordCount struct {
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
func (r OpportunityUpdatePipelineResponseAffectedRecordCount) RawJSON() string { return r.JSON.raw }
func (r *OpportunityUpdatePipelineResponseAffectedRecordCount) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityUpdateResponse struct {
	// Unique identifier for the entity.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp of when the entity was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Map of field names to their typed values. System fields are prefixed with `$`
	// (e.g. `$name`, `$email`); custom attributes use their bare slug.
	Fields map[string]OpportunityUpdateResponseField `json:"fields" api:"required"`
	// URL to view the entity in the Lightfield web app, or null.
	HTTPLink string `json:"httpLink" api:"required"`
	// Map of relationship names to their associated entities. System relationships are
	// prefixed with `$` (e.g. `$owner`, `$contact`). A self-referential relationship
	// keeps its merged values and includes optional directional values. List filters
	// select the current record's role with `:asSource` or `:asDestination`, for
	// example `?parent:asSource[contains]=account_id`.
	Relationships map[string]OpportunityUpdateResponseRelationship `json:"relationships" api:"required"`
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
func (r OpportunityUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *OpportunityUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityUpdateResponseField struct {
	// The field value, or null if unset.
	Value OpportunityUpdateResponseFieldValueUnion `json:"value" api:"required"`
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
func (r OpportunityUpdateResponseField) RawJSON() string { return r.JSON.raw }
func (r *OpportunityUpdateResponseField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// OpportunityUpdateResponseFieldValueUnion contains all possible properties and
// values from [string], [float64], [bool], [[]string],
// [OpportunityUpdateResponseFieldValueAddress],
// [OpportunityUpdateResponseFieldValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type OpportunityUpdateResponseFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [OpportunityUpdateResponseFieldValueAddress].
	City string `json:"city"`
	// This field is from variant [OpportunityUpdateResponseFieldValueAddress].
	Country string `json:"country"`
	// This field is from variant [OpportunityUpdateResponseFieldValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [OpportunityUpdateResponseFieldValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [OpportunityUpdateResponseFieldValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [OpportunityUpdateResponseFieldValueAddress].
	State string `json:"state"`
	// This field is from variant [OpportunityUpdateResponseFieldValueAddress].
	Street string `json:"street"`
	// This field is from variant [OpportunityUpdateResponseFieldValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [OpportunityUpdateResponseFieldValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [OpportunityUpdateResponseFieldValueFullName].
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

func (u OpportunityUpdateResponseFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityUpdateResponseFieldValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityUpdateResponseFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityUpdateResponseFieldValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityUpdateResponseFieldValueUnion) AsAddress() (v OpportunityUpdateResponseFieldValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OpportunityUpdateResponseFieldValueUnion) AsFullName() (v OpportunityUpdateResponseFieldValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u OpportunityUpdateResponseFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *OpportunityUpdateResponseFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityUpdateResponseFieldValueAddress struct {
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
func (r OpportunityUpdateResponseFieldValueAddress) RawJSON() string { return r.JSON.raw }
func (r *OpportunityUpdateResponseFieldValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityUpdateResponseFieldValueFullName struct {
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
func (r OpportunityUpdateResponseFieldValueFullName) RawJSON() string { return r.JSON.raw }
func (r *OpportunityUpdateResponseFieldValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityUpdateResponseRelationship struct {
	// Whether the relationship is `has_one` or `has_many`.
	Cardinality string `json:"cardinality" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// IDs of the related entities.
	Values []string `json:"values" api:"required"`
	// Directional values for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions OpportunityUpdateResponseRelationshipDirections `json:"directions"`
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
func (r OpportunityUpdateResponseRelationship) RawJSON() string { return r.JSON.raw }
func (r *OpportunityUpdateResponseRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional values for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type OpportunityUpdateResponseRelationshipDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination OpportunityUpdateResponseRelationshipDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource OpportunityUpdateResponseRelationshipDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OpportunityUpdateResponseRelationshipDirections) RawJSON() string { return r.JSON.raw }
func (r *OpportunityUpdateResponseRelationshipDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type OpportunityUpdateResponseRelationshipDirectionsAsDestination struct {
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
func (r OpportunityUpdateResponseRelationshipDirectionsAsDestination) RawJSON() string {
	return r.JSON.raw
}
func (r *OpportunityUpdateResponseRelationshipDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type OpportunityUpdateResponseRelationshipDirectionsAsSource struct {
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
func (r OpportunityUpdateResponseRelationshipDirectionsAsSource) RawJSON() string { return r.JSON.raw }
func (r *OpportunityUpdateResponseRelationshipDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityNewParams struct {
	// Field values for the new opportunity. System fields use a `$` prefix (e.g.
	// `$name`, `$stage`); custom attributes use their bare slug. Required: `$name`
	// (string). `$stage` accepts an option ID or label when provided. Fields of type
	// `SINGLE_SELECT` or `MULTI_SELECT` accept either an option ID or label from the
	// field's `typeConfiguration.options` — call the
	// <u>[definitions endpoint](/api/resources/opportunity/methods/definitions)</u> to
	// discover available fields and options. See
	// <u>[Fields and relationships](/using-the-api/fields-and-relationships/)</u> for
	// value type details.
	//
	// Read definitions for the object type’s configured `$pipeline` and `$stage`
	// fields and options. See
	// <u>[Pipelines and stages](/using-the-api/fields-and-relationships/#pipelines-and-stages)</u>
	// for write rules.
	Fields map[string]OpportunityNewParamsFieldUnion `json:"fields,omitzero" api:"required"`
	// Relationships to set on the new opportunity. System relationships use a `$`
	// prefix (e.g. `$account`, `$owner`); custom relationships use their bare slug.
	// `$account` is required. Each value is a single entity ID or an array of IDs.
	// Call the
	// <u>[definitions endpoint](/api/resources/opportunity/methods/definitions)</u> to
	// list available relationship keys.
	Relationships map[string]OpportunityNewParamsRelationshipUnion `json:"relationships,omitzero" api:"required"`
	paramObj
}

func (r OpportunityNewParams) MarshalJSON() (data []byte, err error) {
	type shadow OpportunityNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OpportunityNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type OpportunityNewParamsFieldUnion struct {
	OfString      param.Opt[string]                  `json:",omitzero,inline"`
	OfFloat       param.Opt[float64]                 `json:",omitzero,inline"`
	OfBool        param.Opt[bool]                    `json:",omitzero,inline"`
	OfStringArray []string                           `json:",omitzero,inline"`
	OfAddress     *OpportunityNewParamsFieldAddress  `json:",omitzero,inline"`
	OfFullName    *OpportunityNewParamsFieldFullName `json:",omitzero,inline"`
	paramUnion
}

func (u OpportunityNewParamsFieldUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString,
		u.OfFloat,
		u.OfBool,
		u.OfStringArray,
		u.OfAddress,
		u.OfFullName)
}
func (u *OpportunityNewParamsFieldUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

type OpportunityNewParamsFieldAddress struct {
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

func (r OpportunityNewParamsFieldAddress) MarshalJSON() (data []byte, err error) {
	type shadow OpportunityNewParamsFieldAddress
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OpportunityNewParamsFieldAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityNewParamsFieldFullName struct {
	// The contact's first name.
	FirstName param.Opt[string] `json:"firstName,omitzero"`
	// The contact's last name.
	LastName param.Opt[string] `json:"lastName,omitzero"`
	paramObj
}

func (r OpportunityNewParamsFieldFullName) MarshalJSON() (data []byte, err error) {
	type shadow OpportunityNewParamsFieldFullName
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OpportunityNewParamsFieldFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type OpportunityNewParamsRelationshipUnion struct {
	OfString      param.Opt[string] `json:",omitzero,inline"`
	OfStringArray []string          `json:",omitzero,inline"`
	paramUnion
}

func (u OpportunityNewParamsRelationshipUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString, u.OfStringArray)
}
func (u *OpportunityNewParamsRelationshipUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

type OpportunityUpdateParams struct {
	// Field values to update — only provided fields are modified; omitted fields are
	// left unchanged. System fields use a `$` prefix (e.g. `$name`, `$stage`); custom
	// attributes use their bare slug. `SINGLE_SELECT` and `MULTI_SELECT` fields accept
	// an option ID or label — call the
	// <u>[definitions endpoint](/api/resources/opportunity/methods/definitions)</u>
	// for available options. See
	// <u>[Fields and relationships](/using-the-api/fields-and-relationships/)</u> for
	// value type details.
	//
	// Read definitions for the object type’s configured `$pipeline` and `$stage`
	// fields and options. See
	// <u>[Pipelines and stages](/using-the-api/fields-and-relationships/#pipelines-and-stages)</u>
	// for write rules.
	Fields map[string]OpportunityUpdateParamsFieldUnion `json:"fields,omitzero"`
	// Relationship operations to apply. System relationships use a `$` prefix (e.g.
	// `$owner`, `$champion`). Each value is an operation object with `add`, `remove`,
	// or `replace`.
	Relationships map[string]OpportunityUpdateParamsRelationship `json:"relationships,omitzero"`
	paramObj
}

func (r OpportunityUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow OpportunityUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OpportunityUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type OpportunityUpdateParamsFieldUnion struct {
	OfString      param.Opt[string]                     `json:",omitzero,inline"`
	OfFloat       param.Opt[float64]                    `json:",omitzero,inline"`
	OfBool        param.Opt[bool]                       `json:",omitzero,inline"`
	OfStringArray []string                              `json:",omitzero,inline"`
	OfAddress     *OpportunityUpdateParamsFieldAddress  `json:",omitzero,inline"`
	OfFullName    *OpportunityUpdateParamsFieldFullName `json:",omitzero,inline"`
	paramUnion
}

func (u OpportunityUpdateParamsFieldUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString,
		u.OfFloat,
		u.OfBool,
		u.OfStringArray,
		u.OfAddress,
		u.OfFullName)
}
func (u *OpportunityUpdateParamsFieldUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

type OpportunityUpdateParamsFieldAddress struct {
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

func (r OpportunityUpdateParamsFieldAddress) MarshalJSON() (data []byte, err error) {
	type shadow OpportunityUpdateParamsFieldAddress
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OpportunityUpdateParamsFieldAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityUpdateParamsFieldFullName struct {
	// The contact's first name.
	FirstName param.Opt[string] `json:"firstName,omitzero"`
	// The contact's last name.
	LastName param.Opt[string] `json:"lastName,omitzero"`
	paramObj
}

func (r OpportunityUpdateParamsFieldFullName) MarshalJSON() (data []byte, err error) {
	type shadow OpportunityUpdateParamsFieldFullName
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OpportunityUpdateParamsFieldFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An operation to modify a relationship. Provide one of `add`, `remove`, or
// `replace`.
type OpportunityUpdateParamsRelationship struct {
	// The entity ID to set as the relationship replacement, or null to clear supported
	// relationships.
	Replace param.Opt[string] `json:"replace,omitzero"`
	// Entity ID(s) to add to the relationship.
	Add OpportunityUpdateParamsRelationshipAddUnion `json:"add,omitzero"`
	// Entity ID(s) to remove from the relationship.
	Remove OpportunityUpdateParamsRelationshipRemoveUnion `json:"remove,omitzero"`
	paramObj
}

func (r OpportunityUpdateParamsRelationship) MarshalJSON() (data []byte, err error) {
	type shadow OpportunityUpdateParamsRelationship
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OpportunityUpdateParamsRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type OpportunityUpdateParamsRelationshipAddUnion struct {
	OfString      param.Opt[string] `json:",omitzero,inline"`
	OfStringArray []string          `json:",omitzero,inline"`
	paramUnion
}

func (u OpportunityUpdateParamsRelationshipAddUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString, u.OfStringArray)
}
func (u *OpportunityUpdateParamsRelationshipAddUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type OpportunityUpdateParamsRelationshipRemoveUnion struct {
	OfString      param.Opt[string] `json:",omitzero,inline"`
	OfStringArray []string          `json:",omitzero,inline"`
	paramUnion
}

func (u OpportunityUpdateParamsRelationshipRemoveUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString, u.OfStringArray)
}
func (u *OpportunityUpdateParamsRelationshipRemoveUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

type OpportunityListParams struct {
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
	Sort OpportunityListParamsSort `query:"sort,omitzero" json:"-"`
	// Which records to return by trash state. Defaults to "active". Use "trashed" to
	// list records currently in the trash; this additionally requires this resource's
	// `restore` scope.
	//
	// Any of "active", "trashed".
	Status OpportunityListParamsStatus `query:"status,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [OpportunityListParams]'s query parameters as `url.Values`.
func (r OpportunityListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Result order: `$createdAt` or `$updatedAt`, oldest first, or prefixed with `-`
// for newest first. Defaults to `-$createdAt`. Use `$updatedAt` to process changes
// oldest first.
type OpportunityListParamsSort string

const (
	OpportunityListParamsSortCreatedAt      OpportunityListParamsSort = "$createdAt"
	OpportunityListParamsSortMinusCreatedAt OpportunityListParamsSort = "-$createdAt"
	OpportunityListParamsSortUpdatedAt      OpportunityListParamsSort = "$updatedAt"
	OpportunityListParamsSortMinusUpdatedAt OpportunityListParamsSort = "-$updatedAt"
)

// Which records to return by trash state. Defaults to "active". Use "trashed" to
// list records currently in the trash; this additionally requires this resource's
// `restore` scope.
type OpportunityListParamsStatus string

const (
	OpportunityListParamsStatusActive  OpportunityListParamsStatus = "active"
	OpportunityListParamsStatusTrashed OpportunityListParamsStatus = "trashed"
)

type OpportunityDeleteParams struct {
	Body OpportunityDeleteParamsBody
	paramObj
}

func (r OpportunityDeleteParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.Body)
}
func (r *OpportunityDeleteParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityDeleteParamsBody struct {
	paramObj
}

func (r OpportunityDeleteParamsBody) MarshalJSON() (data []byte, err error) {
	type shadow OpportunityDeleteParamsBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OpportunityDeleteParamsBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityNewPipelineParams struct {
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
	Stages []OpportunityNewPipelineParamsStage `json:"stages,omitzero"`
	paramObj
}

func (r OpportunityNewPipelineParams) MarshalJSON() (data []byte, err error) {
	type shadow OpportunityNewPipelineParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OpportunityNewPipelineParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Category, Color, Icon, Label are required.
type OpportunityNewPipelineParamsStage struct {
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

func (r OpportunityNewPipelineParamsStage) MarshalJSON() (data []byte, err error) {
	type shadow OpportunityNewPipelineParamsStage
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OpportunityNewPipelineParamsStage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[OpportunityNewPipelineParamsStage](
		"category", "ACTIVE", "COMPLETED",
	)
	apijson.RegisterFieldValidator[OpportunityNewPipelineParamsStage](
		"color", "RED", "ORANGE", "YELLOW", "LIME", "GREEN", "BLUE", "INDIGO", "PURPLE", "COPPER", "GRAY",
	)
	apijson.RegisterFieldValidator[OpportunityNewPipelineParamsStage](
		"icon", "BACKLOG", "QUALIFICATION", "DISCOVERY", "ACTIVE", "NEGOTIATION", "CLOSED_WON", "CLOSED_LOST",
	)
}

type OpportunityDefinitionsParams struct {
	// Include archived field and relationship definitions, and those of an archived
	// custom object type or whose other end is one. Defaults to false.
	IncludeArchived param.Opt[bool] `query:"includeArchived,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [OpportunityDefinitionsParams]'s query parameters as
// `url.Values`.
func (r OpportunityDefinitionsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type OpportunityDeletePipelineParams struct {
	// Check the request and count the records it would clear, without changing
	// anything. Defaults to false.
	DryRun param.Opt[bool] `query:"dryRun,omitzero" json:"-"`
	Body   OpportunityDeletePipelineParamsBody
	paramObj
}

func (r OpportunityDeletePipelineParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.Body)
}
func (r *OpportunityDeletePipelineParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// URLQuery serializes [OpportunityDeletePipelineParams]'s query parameters as
// `url.Values`.
func (r OpportunityDeletePipelineParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type OpportunityDeletePipelineParamsBody struct {
	paramObj
}

func (r OpportunityDeletePipelineParamsBody) MarshalJSON() (data []byte, err error) {
	type shadow OpportunityDeletePipelineParamsBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OpportunityDeletePipelineParamsBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityFieldHistoryParams struct {
	// Unique identifier of the record.
	ID string `path:"id" api:"required" json:"-"`
	// Cursor from a previous response’s `nextCursor` to fetch the next page.
	After param.Opt[string] `query:"after,omitzero" json:"-"`
	// Maximum number of history entries to return. Defaults to 20, maximum 100.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [OpportunityFieldHistoryParams]'s query parameters as
// `url.Values`.
func (r OpportunityFieldHistoryParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type OpportunityRestoreParams struct {
	Body OpportunityRestoreParamsBody
	paramObj
}

func (r OpportunityRestoreParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.Body)
}
func (r *OpportunityRestoreParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityRestoreParamsBody struct {
	paramObj
}

func (r OpportunityRestoreParamsBody) MarshalJSON() (data []byte, err error) {
	type shadow OpportunityRestoreParamsBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OpportunityRestoreParamsBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityUpdateDefinitionsParams struct {
	// Field definitions to create or change, keyed by field key. A key that names no
	// field creates one with that key, and needs `label` and `valueType`. `filter`,
	// `fields` and `sort` can't be new keys, since list endpoints use them as query
	// params. A key that names a field changes only the properties sent. `archived`
	// archives or restores it. At most 10 definitions per request.
	FieldDefinitions map[string]OpportunityUpdateDefinitionsParamsFieldDefinition `json:"fieldDefinitions,omitzero"`
	// Relationship definitions to create or change, keyed by relationship key.
	// Creating one needs `label`, `cardinality`, `objectType` and
	// `inverse.cardinality`.
	RelationshipDefinitions map[string]OpportunityUpdateDefinitionsParamsRelationshipDefinition `json:"relationshipDefinitions,omitzero"`
	// Relationship group definitions to create or change, keyed by group key. Creating
	// one needs `label` and `objectType`. Groups are written before relationships, so
	// a relationship in the same request can name a new group.
	RelationshipGroupDefinitions map[string]OpportunityUpdateDefinitionsParamsRelationshipGroupDefinition `json:"relationshipGroupDefinitions,omitzero"`
	// Validation rules to create, replace or delete, keyed by rule key. A key that
	// names no rule creates one. A rule sent replaces the stored one whole; null
	// deletes it. Rules not sent are kept. Required fields are set with `required` on
	// the field instead. All rule and `required` changes in a request are saved
	// together, after the field and relationship writes, so a rule can use a field the
	// same request creates.
	ValidationRules map[string]OpportunityUpdateDefinitionsParamsValidationRule `json:"validationRules,omitzero"`
	paramObj
}

func (r OpportunityUpdateDefinitionsParams) MarshalJSON() (data []byte, err error) {
	type shadow OpportunityUpdateDefinitionsParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OpportunityUpdateDefinitionsParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityUpdateDefinitionsParamsFieldDefinition struct {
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
	AIFillable        string                                                             `json:"aiFillable,omitzero"`
	TypeConfiguration OpportunityUpdateDefinitionsParamsFieldDefinitionTypeConfiguration `json:"typeConfiguration,omitzero"`
	// Data type of the field.
	//
	// Any of "ADDRESS", "CHECKBOX", "CURRENCY", "DATE", "DATETIME", "EMAIL",
	// "FULL_NAME", "MARKDOWN", "MULTI_SELECT", "NUMBER", "SINGLE_SELECT",
	// "SOCIAL_HANDLE", "TELEPHONE", "TEXT", "URL", "HTML".
	ValueType string `json:"valueType,omitzero"`
	paramObj
}

func (r OpportunityUpdateDefinitionsParamsFieldDefinition) MarshalJSON() (data []byte, err error) {
	type shadow OpportunityUpdateDefinitionsParamsFieldDefinition
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OpportunityUpdateDefinitionsParamsFieldDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[OpportunityUpdateDefinitionsParamsFieldDefinition](
		"aiFillable", "ON", "OFF", "SUGGEST",
	)
	apijson.RegisterFieldValidator[OpportunityUpdateDefinitionsParamsFieldDefinition](
		"valueType", "ADDRESS", "CHECKBOX", "CURRENCY", "DATE", "DATETIME", "EMAIL", "FULL_NAME", "MARKDOWN", "MULTI_SELECT", "NUMBER", "SINGLE_SELECT", "SOCIAL_HANDLE", "TELEPHONE", "TEXT", "URL", "HTML",
	)
}

type OpportunityUpdateDefinitionsParamsFieldDefinitionTypeConfiguration struct {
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
	Options []OpportunityUpdateDefinitionsParamsFieldDefinitionTypeConfigurationOption `json:"options,omitzero"`
	paramObj
}

func (r OpportunityUpdateDefinitionsParamsFieldDefinitionTypeConfiguration) MarshalJSON() (data []byte, err error) {
	type shadow OpportunityUpdateDefinitionsParamsFieldDefinitionTypeConfiguration
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OpportunityUpdateDefinitionsParamsFieldDefinitionTypeConfiguration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[OpportunityUpdateDefinitionsParamsFieldDefinitionTypeConfiguration](
		"handleService", "TWITTER", "LINKEDIN", "FACEBOOK", "INSTAGRAM",
	)
}

// The properties ID, Label are required.
type OpportunityUpdateDefinitionsParamsFieldDefinitionTypeConfigurationOption struct {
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

func (r OpportunityUpdateDefinitionsParamsFieldDefinitionTypeConfigurationOption) MarshalJSON() (data []byte, err error) {
	type shadow OpportunityUpdateDefinitionsParamsFieldDefinitionTypeConfigurationOption
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OpportunityUpdateDefinitionsParamsFieldDefinitionTypeConfigurationOption) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[OpportunityUpdateDefinitionsParamsFieldDefinitionTypeConfigurationOption](
		"color", "RED", "ORANGE", "YELLOW", "LIME", "GREEN", "BLUE", "INDIGO", "PURPLE", "COPPER", "GRAY",
	)
}

type OpportunityUpdateDefinitionsParamsRelationshipDefinition struct {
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
	Cardinality string                                                          `json:"cardinality,omitzero"`
	Inverse     OpportunityUpdateDefinitionsParamsRelationshipDefinitionInverse `json:"inverse,omitzero"`
	paramObj
}

func (r OpportunityUpdateDefinitionsParamsRelationshipDefinition) MarshalJSON() (data []byte, err error) {
	type shadow OpportunityUpdateDefinitionsParamsRelationshipDefinition
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OpportunityUpdateDefinitionsParamsRelationshipDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[OpportunityUpdateDefinitionsParamsRelationshipDefinition](
		"cardinality", "HAS_ONE", "HAS_MANY",
	)
}

type OpportunityUpdateDefinitionsParamsRelationshipDefinitionInverse struct {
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

func (r OpportunityUpdateDefinitionsParamsRelationshipDefinitionInverse) MarshalJSON() (data []byte, err error) {
	type shadow OpportunityUpdateDefinitionsParamsRelationshipDefinitionInverse
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OpportunityUpdateDefinitionsParamsRelationshipDefinitionInverse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[OpportunityUpdateDefinitionsParamsRelationshipDefinitionInverse](
		"cardinality", "HAS_ONE", "HAS_MANY",
	)
}

type OpportunityUpdateDefinitionsParamsRelationshipGroupDefinition struct {
	// Whether the relationship group is archived.
	Archived param.Opt[bool] `json:"archived,omitzero"`
	// Human-readable display name of the group, as it reads from this object type.
	Label param.Opt[string] `json:"label,omitzero"`
	// The type of the related object every relationship in the group points to.
	ObjectType param.Opt[string]                                                    `json:"objectType,omitzero"`
	Inverse    OpportunityUpdateDefinitionsParamsRelationshipGroupDefinitionInverse `json:"inverse,omitzero"`
	paramObj
}

func (r OpportunityUpdateDefinitionsParamsRelationshipGroupDefinition) MarshalJSON() (data []byte, err error) {
	type shadow OpportunityUpdateDefinitionsParamsRelationshipGroupDefinition
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OpportunityUpdateDefinitionsParamsRelationshipGroupDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityUpdateDefinitionsParamsRelationshipGroupDefinitionInverse struct {
	// Display name of the group as it reads from the related object type. Defaults to
	// `label`.
	Label param.Opt[string] `json:"label,omitzero"`
	paramObj
}

func (r OpportunityUpdateDefinitionsParamsRelationshipGroupDefinitionInverse) MarshalJSON() (data []byte, err error) {
	type shadow OpportunityUpdateDefinitionsParamsRelationshipGroupDefinitionInverse
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OpportunityUpdateDefinitionsParamsRelationshipGroupDefinitionInverse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Name, Require, When are required.
type OpportunityUpdateDefinitionsParamsValidationRule struct {
	// Name of the rule, shown when a write breaks it.
	Name string `json:"name" api:"required"`
	// What a record the rule applies to must meet. A requirement sent without an `id`
	// is given one.
	Require []OpportunityUpdateDefinitionsParamsValidationRuleRequire `json:"require,omitzero" api:"required"`
	// Formula deciding whether the rule applies to a record, with fields and
	// relationships referenced by key. It can't be `true`; to always require a field,
	// set `required` on the field.
	When string `json:"when" api:"required"`
	paramObj
}

func (r OpportunityUpdateDefinitionsParamsValidationRule) MarshalJSON() (data []byte, err error) {
	type shadow OpportunityUpdateDefinitionsParamsValidationRule
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OpportunityUpdateDefinitionsParamsValidationRule) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Expression is required.
type OpportunityUpdateDefinitionsParamsValidationRuleRequire struct {
	// Formula a record the rule applies to must make true, with fields and
	// relationships referenced by key.
	Expression string `json:"expression" api:"required"`
	// Identifier of the requirement.
	ID param.Opt[string] `json:"id,omitzero"`
	paramObj
}

func (r OpportunityUpdateDefinitionsParamsValidationRuleRequire) MarshalJSON() (data []byte, err error) {
	type shadow OpportunityUpdateDefinitionsParamsValidationRuleRequire
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OpportunityUpdateDefinitionsParamsValidationRuleRequire) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OpportunityUpdatePipelineParams struct {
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
	Stages []OpportunityUpdatePipelineParamsStage `json:"stages,omitzero"`
	paramObj
}

func (r OpportunityUpdatePipelineParams) MarshalJSON() (data []byte, err error) {
	type shadow OpportunityUpdatePipelineParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OpportunityUpdatePipelineParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// URLQuery serializes [OpportunityUpdatePipelineParams]'s query parameters as
// `url.Values`.
func (r OpportunityUpdatePipelineParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type OpportunityUpdatePipelineParamsStage struct {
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

func (r OpportunityUpdatePipelineParamsStage) MarshalJSON() (data []byte, err error) {
	type shadow OpportunityUpdatePipelineParamsStage
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OpportunityUpdatePipelineParamsStage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[OpportunityUpdatePipelineParamsStage](
		"category", "ACTIVE", "COMPLETED",
	)
	apijson.RegisterFieldValidator[OpportunityUpdatePipelineParamsStage](
		"color", "RED", "ORANGE", "YELLOW", "LIME", "GREEN", "BLUE", "INDIGO", "PURPLE", "COPPER", "GRAY",
	)
	apijson.RegisterFieldValidator[OpportunityUpdatePipelineParamsStage](
		"icon", "BACKLOG", "QUALIFICATION", "DISCOVERY", "ACTIVE", "NEGOTIATION", "CLOSED_WON", "CLOSED_LOST",
	)
}
