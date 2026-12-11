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

// Accounts represent companies or organizations in Lightfield. Each account can
// have contacts, opportunities, tasks, and notes associated with it.
//
// AccountService contains methods and other services that help with interacting
// with the Lightfield API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAccountService] method instead.
type AccountService struct {
	Options []option.RequestOption
}

// NewAccountService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewAccountService(opts ...option.RequestOption) (r AccountService) {
	r = AccountService{}
	r.Options = opts
	return
}

// Creates a new account record. The `$name` field is required.
//
// Lightfield automatically enriches the account in the background unless
// `skipEnrichment` is true; a `$website` improves the match. Enrichment is a
// metered event, so when bulk-loading 50 or more records that do not require
// additional enrichment, we recommend setting `skipEnrichment` to true. The
// `$howTheyMakeMoney` and `$accountStatus` fields are read-only and cannot be set
// via the API. The `$opportunity`, `$task`, `$note`, and `$meeting` relationships
// are also read-only — manage them via the `$account` relationship on the
// opportunity or task, the `$account`/`$opportunity` note relationships, or via
// the meeting's `$contact` attendees that belong to this account.
//
// Supports idempotency via the `Idempotency-Key` header.
//
// To avoid duplicates, we recommend a find-or-create pattern — use
// <u>[list filtering](/using-the-api/list-endpoints/#filtering)</u> to check if a
// record exists before creating.
//
// **[Required scope](/using-the-api/scopes/):** `accounts:create`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *AccountService) New(ctx context.Context, body AccountNewParams, opts ...option.RequestOption) (res *AccountCreateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/accounts"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieves a single account by its ID. A record you may see by name only is
// returned as `{ id, restricted: { name, reason } }`, with no `fields` or
// `relationships`; check for `restricted` before reading them.
//
// **[Required scope](/using-the-api/scopes/):** `accounts:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Read
func (r *AccountService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *AccountRetrieveResponseUnion, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/accounts/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Updates an existing account by ID. Only included fields and relationships are
// modified.
//
// The `$howTheyMakeMoney` and `$accountStatus` fields are read-only and cannot be
// updated. The `$opportunity`, `$task`, `$note`, and `$meeting` relationships are
// also read-only — manage them via the `$account` relationship on the opportunity
// or task, the `$account`/`$opportunity` note relationships, or via the meeting's
// `$contact` attendees that belong to this account.
//
// Supports idempotency via the `Idempotency-Key` header.
//
// **[Required scope](/using-the-api/scopes/):** `accounts:update`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *AccountService) Update(ctx context.Context, id string, body AccountUpdateParams, opts ...option.RequestOption) (res *AccountUpdateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/accounts/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Returns a paginated list of accounts. Results are sorted by when the record was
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
// to list accounts currently in the trash instead of live records. Listing trashed
// records additionally requires the `accounts:restore` scope. See
// <u>[List endpoints](/using-the-api/list-endpoints/)</u> for more information
// about <u>[pagination](/using-the-api/list-endpoints/#pagination)</u> and
// <u>[filtering](/using-the-api/list-endpoints/#filtering)</u>.
//
// **[Required scope](/using-the-api/scopes/):** `accounts:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Search
func (r *AccountService) List(ctx context.Context, query AccountListParams, opts ...option.RequestOption) (res *AccountListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/accounts"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Moves an account to the trash. The account is soft-deleted and may be restored
// from the Lightfield UI. Associated contacts, tasks, and notes are not deleted;
// manage their lifecycle via their own endpoints.
//
// Calling delete on an already-trashed account is a no-op and returns the existing
// record.
//
// **[Required scope](/using-the-api/scopes/):** `accounts:delete`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *AccountService) Delete(ctx context.Context, id string, body AccountDeleteParams, opts ...option.RequestOption) (res *AccountDeleteResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/accounts/%s", url.PathEscape(id))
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
// **[Required scopes](/using-the-api/scopes/):** `accounts:read` and
// `config:create`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *AccountService) NewPipeline(ctx context.Context, body AccountNewPipelineParams, opts ...option.RequestOption) (res *AccountCreatePipelineResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/accounts/pipelines"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Returns the schema for all field and relationship definitions available on
// accounts, including both system-defined and custom fields. Useful for
// understanding the shape of account data before creating or updating records. See
// <u>[Fields and relationships](/using-the-api/fields-and-relationships/)</u> for
// more details.
//
// **[Required scope](/using-the-api/scopes/):** `accounts:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Read
func (r *AccountService) Definitions(ctx context.Context, query AccountDefinitionsParams, opts ...option.RequestOption) (res *AccountDefinitionsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/accounts/definitions"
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
// **[Required scopes](/using-the-api/scopes/):** `accounts:read` and
// `config:delete`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *AccountService) DeletePipeline(ctx context.Context, id string, params AccountDeletePipelineParams, opts ...option.RequestOption) (res *AccountDeletePipelineResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/accounts/pipelines/%s", url.PathEscape(id))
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
// **[Required scope](/using-the-api/scopes/):** `accounts:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Read
func (r *AccountService) FieldHistory(ctx context.Context, fieldKey string, params AccountFieldHistoryParams, opts ...option.RequestOption) (res *AccountFieldHistoryResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.ID == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if fieldKey == "" {
		err = errors.New("missing required fieldKey parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/accounts/%s/fields/%s/history", url.PathEscape(params.ID), url.PathEscape(fieldKey))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &res, opts...)
	return res, err
}

// Restores a trashed account, bringing it back to active. Find trashed accounts
// via `GET /v1/accounts?status=trashed`.
//
// Calling restore on an account that is not trashed is a no-op and returns the
// existing record.
//
// **[Required scope](/using-the-api/scopes/):** `accounts:restore`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *AccountService) Restore(ctx context.Context, id string, body AccountRestoreParams, opts ...option.RequestOption) (res *AccountRestoreResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/accounts/%s/restore", url.PathEscape(id))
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
// **[Required scopes](/using-the-api/scopes/):** `accounts:read`, plus
// `config:create` to create, `config:update` to change or restore, `config:delete`
// to archive or delete a rule
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *AccountService) UpdateDefinitions(ctx context.Context, body AccountUpdateDefinitionsParams, opts ...option.RequestOption) (res *AccountUpdateDefinitionsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/accounts/definitions"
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
// **[Required scopes](/using-the-api/scopes/):** `accounts:read` and
// `config:update`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *AccountService) UpdatePipeline(ctx context.Context, id string, params AccountUpdatePipelineParams, opts ...option.RequestOption) (res *AccountUpdatePipelineResponseUnion, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/accounts/pipelines/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

type AccountCreatePipelineResponse struct {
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
	Stages []AccountCreatePipelineResponseStage `json:"stages" api:"required"`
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
func (r AccountCreatePipelineResponse) RawJSON() string { return r.JSON.raw }
func (r *AccountCreatePipelineResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountCreatePipelineResponseStage struct {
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
func (r AccountCreatePipelineResponseStage) RawJSON() string { return r.JSON.raw }
func (r *AccountCreatePipelineResponseStage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountCreateResponse struct {
	// Unique identifier for the entity.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp of when the entity was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Map of field names to their typed values. System fields are prefixed with `$`
	// (e.g. `$name`, `$email`); custom attributes use their bare slug.
	Fields map[string]AccountCreateResponseField `json:"fields" api:"required"`
	// URL to view the entity in the Lightfield web app, or null.
	HTTPLink string `json:"httpLink" api:"required"`
	// Map of relationship names to their associated entities. System relationships are
	// prefixed with `$` (e.g. `$owner`, `$contact`). A self-referential relationship
	// keeps its merged values and includes optional directional values. List filters
	// select the current record's role with `:asSource` or `:asDestination`, for
	// example `?parent:asSource[contains]=account_id`.
	Relationships map[string]AccountCreateResponseRelationship `json:"relationships" api:"required"`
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
func (r AccountCreateResponse) RawJSON() string { return r.JSON.raw }
func (r *AccountCreateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountCreateResponseField struct {
	// The field value, or null if unset.
	Value AccountCreateResponseFieldValueUnion `json:"value" api:"required"`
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
func (r AccountCreateResponseField) RawJSON() string { return r.JSON.raw }
func (r *AccountCreateResponseField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AccountCreateResponseFieldValueUnion contains all possible properties and values
// from [string], [float64], [bool], [[]string],
// [AccountCreateResponseFieldValueAddress],
// [AccountCreateResponseFieldValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type AccountCreateResponseFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [AccountCreateResponseFieldValueAddress].
	City string `json:"city"`
	// This field is from variant [AccountCreateResponseFieldValueAddress].
	Country string `json:"country"`
	// This field is from variant [AccountCreateResponseFieldValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [AccountCreateResponseFieldValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [AccountCreateResponseFieldValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [AccountCreateResponseFieldValueAddress].
	State string `json:"state"`
	// This field is from variant [AccountCreateResponseFieldValueAddress].
	Street string `json:"street"`
	// This field is from variant [AccountCreateResponseFieldValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [AccountCreateResponseFieldValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [AccountCreateResponseFieldValueFullName].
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

func (u AccountCreateResponseFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountCreateResponseFieldValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountCreateResponseFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountCreateResponseFieldValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountCreateResponseFieldValueUnion) AsAddress() (v AccountCreateResponseFieldValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountCreateResponseFieldValueUnion) AsFullName() (v AccountCreateResponseFieldValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AccountCreateResponseFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *AccountCreateResponseFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountCreateResponseFieldValueAddress struct {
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
func (r AccountCreateResponseFieldValueAddress) RawJSON() string { return r.JSON.raw }
func (r *AccountCreateResponseFieldValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountCreateResponseFieldValueFullName struct {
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
func (r AccountCreateResponseFieldValueFullName) RawJSON() string { return r.JSON.raw }
func (r *AccountCreateResponseFieldValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountCreateResponseRelationship struct {
	// Whether the relationship is `has_one` or `has_many`.
	Cardinality string `json:"cardinality" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// IDs of the related entities.
	Values []string `json:"values" api:"required"`
	// Directional values for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions AccountCreateResponseRelationshipDirections `json:"directions"`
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
func (r AccountCreateResponseRelationship) RawJSON() string { return r.JSON.raw }
func (r *AccountCreateResponseRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional values for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type AccountCreateResponseRelationshipDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination AccountCreateResponseRelationshipDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource AccountCreateResponseRelationshipDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AccountCreateResponseRelationshipDirections) RawJSON() string { return r.JSON.raw }
func (r *AccountCreateResponseRelationshipDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type AccountCreateResponseRelationshipDirectionsAsDestination struct {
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
func (r AccountCreateResponseRelationshipDirectionsAsDestination) RawJSON() string { return r.JSON.raw }
func (r *AccountCreateResponseRelationshipDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type AccountCreateResponseRelationshipDirectionsAsSource struct {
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
func (r AccountCreateResponseRelationshipDirectionsAsSource) RawJSON() string { return r.JSON.raw }
func (r *AccountCreateResponseRelationshipDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountDefinitionsResponse struct {
	// Map of field keys to their definitions, including both system and custom fields.
	FieldDefinitions map[string]AccountDefinitionsResponseFieldDefinition `json:"fieldDefinitions" api:"required"`
	// The object type these definitions belong to (e.g. `account`).
	ObjectType string `json:"objectType" api:"required"`
	// Map of relationship keys to their definitions. Self-referential relationships
	// include optional directional metadata on the bare definition.
	RelationshipDefinitions map[string]AccountDefinitionsResponseRelationshipDefinition `json:"relationshipDefinitions" api:"required"`
	// Map of relationship group keys to their definitions. A group collects
	// relationships between the same two object types, such as the roles a contact can
	// hold on an opportunity. Relationships name their group with `groupKey`.
	RelationshipGroupDefinitions map[string]AccountDefinitionsResponseRelationshipGroupDefinition `json:"relationshipGroupDefinitions" api:"required"`
	// Map of rule keys to the validation rules records of this object type must meet.
	// Required fields are listed as `required` on the field instead. Absent when
	// validation rules are not available for the object type.
	ValidationRules map[string]AccountDefinitionsResponseValidationRule `json:"validationRules"`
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
func (r AccountDefinitionsResponse) RawJSON() string { return r.JSON.raw }
func (r *AccountDefinitionsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountDefinitionsResponseFieldDefinition struct {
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
	TypeConfiguration AccountDefinitionsResponseFieldDefinitionTypeConfiguration `json:"typeConfiguration" api:"required"`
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
func (r AccountDefinitionsResponseFieldDefinition) RawJSON() string { return r.JSON.raw }
func (r *AccountDefinitionsResponseFieldDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Type-specific configuration (e.g. select options, currency code). A key the
// field type does not support is absent; a supported key with nothing set is null.
type AccountDefinitionsResponseFieldDefinitionTypeConfiguration struct {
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
	Options []AccountDefinitionsResponseFieldDefinitionTypeConfigurationOption `json:"options"`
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
func (r AccountDefinitionsResponseFieldDefinitionTypeConfiguration) RawJSON() string {
	return r.JSON.raw
}
func (r *AccountDefinitionsResponseFieldDefinitionTypeConfiguration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountDefinitionsResponseFieldDefinitionTypeConfigurationOption struct {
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
func (r AccountDefinitionsResponseFieldDefinitionTypeConfigurationOption) RawJSON() string {
	return r.JSON.raw
}
func (r *AccountDefinitionsResponseFieldDefinitionTypeConfigurationOption) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountDefinitionsResponseRelationshipDefinition struct {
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
	Directions AccountDefinitionsResponseRelationshipDefinitionDirections `json:"directions"`
	// Whether synced emails and meetings of the linked contacts, or of the linked
	// accounts' contacts, also show on the custom object's records. Present only on a
	// relationship between a custom object type and `$contact` or `$account`.
	ForwardSyncedActivity bool `json:"forwardSyncedActivity"`
	// Key of the relationship group this relationship belongs to, as listed under
	// `relationshipGroupDefinitions`. Absent when the relationship is not in a group.
	GroupKey string `json:"groupKey"`
	// How the same relationship reads from the related object type.
	Inverse AccountDefinitionsResponseRelationshipDefinitionInverse `json:"inverse"`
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
func (r AccountDefinitionsResponseRelationshipDefinition) RawJSON() string { return r.JSON.raw }
func (r *AccountDefinitionsResponseRelationshipDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional metadata for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type AccountDefinitionsResponseRelationshipDefinitionDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination AccountDefinitionsResponseRelationshipDefinitionDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource AccountDefinitionsResponseRelationshipDefinitionDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AccountDefinitionsResponseRelationshipDefinitionDirections) RawJSON() string {
	return r.JSON.raw
}
func (r *AccountDefinitionsResponseRelationshipDefinitionDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type AccountDefinitionsResponseRelationshipDefinitionDirectionsAsDestination struct {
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
func (r AccountDefinitionsResponseRelationshipDefinitionDirectionsAsDestination) RawJSON() string {
	return r.JSON.raw
}
func (r *AccountDefinitionsResponseRelationshipDefinitionDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type AccountDefinitionsResponseRelationshipDefinitionDirectionsAsSource struct {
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
func (r AccountDefinitionsResponseRelationshipDefinitionDirectionsAsSource) RawJSON() string {
	return r.JSON.raw
}
func (r *AccountDefinitionsResponseRelationshipDefinitionDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How the same relationship reads from the related object type.
type AccountDefinitionsResponseRelationshipDefinitionInverse struct {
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
func (r AccountDefinitionsResponseRelationshipDefinitionInverse) RawJSON() string { return r.JSON.raw }
func (r *AccountDefinitionsResponseRelationshipDefinitionInverse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountDefinitionsResponseRelationshipGroupDefinition struct {
	// Unique identifier of the relationship group.
	ID string `json:"id" api:"required"`
	// Whether the relationship group is archived.
	Archived bool `json:"archived" api:"required"`
	// When the relationship group was archived, or null if active.
	ArchivedAt time.Time `json:"archivedAt" api:"required" format:"date-time"`
	// How the same group reads from the related object type.
	Inverse AccountDefinitionsResponseRelationshipGroupDefinitionInverse `json:"inverse" api:"required"`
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
func (r AccountDefinitionsResponseRelationshipGroupDefinition) RawJSON() string { return r.JSON.raw }
func (r *AccountDefinitionsResponseRelationshipGroupDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How the same group reads from the related object type.
type AccountDefinitionsResponseRelationshipGroupDefinitionInverse struct {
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
func (r AccountDefinitionsResponseRelationshipGroupDefinitionInverse) RawJSON() string {
	return r.JSON.raw
}
func (r *AccountDefinitionsResponseRelationshipGroupDefinitionInverse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountDefinitionsResponseValidationRule struct {
	// Name of the rule, shown when a write breaks it.
	Name string `json:"name" api:"required"`
	// What a record the rule applies to must meet.
	Require []AccountDefinitionsResponseValidationRuleRequire `json:"require" api:"required"`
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
func (r AccountDefinitionsResponseValidationRule) RawJSON() string { return r.JSON.raw }
func (r *AccountDefinitionsResponseValidationRule) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountDefinitionsResponseValidationRuleRequire struct {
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
func (r AccountDefinitionsResponseValidationRuleRequire) RawJSON() string { return r.JSON.raw }
func (r *AccountDefinitionsResponseValidationRuleRequire) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountDeletePipelineResponse struct {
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
func (r AccountDeletePipelineResponse) RawJSON() string { return r.JSON.raw }
func (r *AccountDeletePipelineResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountDeleteResponse struct {
	// Unique identifier for the entity.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp of when the entity was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Map of field names to their typed values. System fields are prefixed with `$`
	// (e.g. `$name`, `$email`); custom attributes use their bare slug.
	Fields map[string]AccountDeleteResponseField `json:"fields" api:"required"`
	// URL to view the entity in the Lightfield web app, or null.
	HTTPLink string `json:"httpLink" api:"required"`
	// Map of relationship names to their associated entities. System relationships are
	// prefixed with `$` (e.g. `$owner`, `$contact`). A self-referential relationship
	// keeps its merged values and includes optional directional values. List filters
	// select the current record's role with `:asSource` or `:asDestination`, for
	// example `?parent:asSource[contains]=account_id`.
	Relationships map[string]AccountDeleteResponseRelationship `json:"relationships" api:"required"`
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
func (r AccountDeleteResponse) RawJSON() string { return r.JSON.raw }
func (r *AccountDeleteResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountDeleteResponseField struct {
	// The field value, or null if unset.
	Value AccountDeleteResponseFieldValueUnion `json:"value" api:"required"`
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
func (r AccountDeleteResponseField) RawJSON() string { return r.JSON.raw }
func (r *AccountDeleteResponseField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AccountDeleteResponseFieldValueUnion contains all possible properties and values
// from [string], [float64], [bool], [[]string],
// [AccountDeleteResponseFieldValueAddress],
// [AccountDeleteResponseFieldValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type AccountDeleteResponseFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [AccountDeleteResponseFieldValueAddress].
	City string `json:"city"`
	// This field is from variant [AccountDeleteResponseFieldValueAddress].
	Country string `json:"country"`
	// This field is from variant [AccountDeleteResponseFieldValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [AccountDeleteResponseFieldValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [AccountDeleteResponseFieldValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [AccountDeleteResponseFieldValueAddress].
	State string `json:"state"`
	// This field is from variant [AccountDeleteResponseFieldValueAddress].
	Street string `json:"street"`
	// This field is from variant [AccountDeleteResponseFieldValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [AccountDeleteResponseFieldValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [AccountDeleteResponseFieldValueFullName].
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

func (u AccountDeleteResponseFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountDeleteResponseFieldValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountDeleteResponseFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountDeleteResponseFieldValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountDeleteResponseFieldValueUnion) AsAddress() (v AccountDeleteResponseFieldValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountDeleteResponseFieldValueUnion) AsFullName() (v AccountDeleteResponseFieldValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AccountDeleteResponseFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *AccountDeleteResponseFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountDeleteResponseFieldValueAddress struct {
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
func (r AccountDeleteResponseFieldValueAddress) RawJSON() string { return r.JSON.raw }
func (r *AccountDeleteResponseFieldValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountDeleteResponseFieldValueFullName struct {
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
func (r AccountDeleteResponseFieldValueFullName) RawJSON() string { return r.JSON.raw }
func (r *AccountDeleteResponseFieldValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountDeleteResponseRelationship struct {
	// Whether the relationship is `has_one` or `has_many`.
	Cardinality string `json:"cardinality" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// IDs of the related entities.
	Values []string `json:"values" api:"required"`
	// Directional values for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions AccountDeleteResponseRelationshipDirections `json:"directions"`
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
func (r AccountDeleteResponseRelationship) RawJSON() string { return r.JSON.raw }
func (r *AccountDeleteResponseRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional values for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type AccountDeleteResponseRelationshipDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination AccountDeleteResponseRelationshipDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource AccountDeleteResponseRelationshipDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AccountDeleteResponseRelationshipDirections) RawJSON() string { return r.JSON.raw }
func (r *AccountDeleteResponseRelationshipDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type AccountDeleteResponseRelationshipDirectionsAsDestination struct {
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
func (r AccountDeleteResponseRelationshipDirectionsAsDestination) RawJSON() string { return r.JSON.raw }
func (r *AccountDeleteResponseRelationshipDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type AccountDeleteResponseRelationshipDirectionsAsSource struct {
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
func (r AccountDeleteResponseRelationshipDirectionsAsSource) RawJSON() string { return r.JSON.raw }
func (r *AccountDeleteResponseRelationshipDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountFieldHistoryResponse struct {
	// Recorded values for the field, newest first.
	Data []AccountFieldHistoryResponseData `json:"data" api:"required"`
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
func (r AccountFieldHistoryResponse) RawJSON() string { return r.JSON.raw }
func (r *AccountFieldHistoryResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A single recorded version of a field value.
type AccountFieldHistoryResponseData struct {
	// Who chose this value, or null when unknown, as for values recorded before actors
	// were. For staff and API keys, `principalId` is null and `id` names only the kind
	// and delegation; the audit log has the full actor.
	Actor AccountFieldHistoryResponseDataActor `json:"actor" api:"required"`
	// Human-readable rendering of the value (e.g. a select option label), suitable for
	// display.
	DisplayValue string `json:"displayValue" api:"required"`
	// True for the record’s original value. Only set when the full history fits in the
	// response (never on a truncated/paginated page).
	IsCreate bool `json:"isCreate" api:"required"`
	// ISO 8601 timestamp of when this value was recorded.
	RecordedAt string `json:"recordedAt" api:"required"`
	// The field value, or null if unset.
	Value AccountFieldHistoryResponseDataValueUnion `json:"value" api:"required"`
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
func (r AccountFieldHistoryResponseData) RawJSON() string { return r.JSON.raw }
func (r *AccountFieldHistoryResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who chose this value, or null when unknown, as for values recorded before actors
// were. For staff and API keys, `principalId` is null and `id` names only the kind
// and delegation; the audit log has the full actor.
type AccountFieldHistoryResponseDataActor struct {
	// Stable identifier of who made the change.
	ID string `json:"id" api:"required"`
	// The member whose authority was used, or null.
	Delegation AccountFieldHistoryResponseDataActorDelegation `json:"delegation" api:"required"`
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
func (r AccountFieldHistoryResponseDataActor) RawJSON() string { return r.JSON.raw }
func (r *AccountFieldHistoryResponseDataActor) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The member whose authority was used, or null.
type AccountFieldHistoryResponseDataActorDelegation struct {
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
func (r AccountFieldHistoryResponseDataActorDelegation) RawJSON() string { return r.JSON.raw }
func (r *AccountFieldHistoryResponseDataActorDelegation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AccountFieldHistoryResponseDataValueUnion contains all possible properties and
// values from [string], [float64], [bool], [[]string],
// [AccountFieldHistoryResponseDataValueAddress],
// [AccountFieldHistoryResponseDataValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type AccountFieldHistoryResponseDataValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [AccountFieldHistoryResponseDataValueAddress].
	City string `json:"city"`
	// This field is from variant [AccountFieldHistoryResponseDataValueAddress].
	Country string `json:"country"`
	// This field is from variant [AccountFieldHistoryResponseDataValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [AccountFieldHistoryResponseDataValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [AccountFieldHistoryResponseDataValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [AccountFieldHistoryResponseDataValueAddress].
	State string `json:"state"`
	// This field is from variant [AccountFieldHistoryResponseDataValueAddress].
	Street string `json:"street"`
	// This field is from variant [AccountFieldHistoryResponseDataValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [AccountFieldHistoryResponseDataValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [AccountFieldHistoryResponseDataValueFullName].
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

func (u AccountFieldHistoryResponseDataValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountFieldHistoryResponseDataValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountFieldHistoryResponseDataValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountFieldHistoryResponseDataValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountFieldHistoryResponseDataValueUnion) AsAddress() (v AccountFieldHistoryResponseDataValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountFieldHistoryResponseDataValueUnion) AsFullName() (v AccountFieldHistoryResponseDataValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AccountFieldHistoryResponseDataValueUnion) RawJSON() string { return u.JSON.raw }

func (r *AccountFieldHistoryResponseDataValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountFieldHistoryResponseDataValueAddress struct {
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
func (r AccountFieldHistoryResponseDataValueAddress) RawJSON() string { return r.JSON.raw }
func (r *AccountFieldHistoryResponseDataValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountFieldHistoryResponseDataValueFullName struct {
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
func (r AccountFieldHistoryResponseDataValueFullName) RawJSON() string { return r.JSON.raw }
func (r *AccountFieldHistoryResponseDataValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountListResponse struct {
	// Array of entity objects for the current page.
	Data []AccountListResponseData `json:"data" api:"required"`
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
func (r AccountListResponse) RawJSON() string { return r.JSON.raw }
func (r *AccountListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountListResponseData struct {
	// Unique identifier for the entity.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp of when the entity was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Map of field names to their typed values. System fields are prefixed with `$`
	// (e.g. `$name`, `$email`); custom attributes use their bare slug.
	Fields map[string]AccountListResponseDataField `json:"fields" api:"required"`
	// URL to view the entity in the Lightfield web app, or null.
	HTTPLink string `json:"httpLink" api:"required"`
	// Map of relationship names to their associated entities. System relationships are
	// prefixed with `$` (e.g. `$owner`, `$contact`). A self-referential relationship
	// keeps its merged values and includes optional directional values. List filters
	// select the current record's role with `:asSource` or `:asDestination`, for
	// example `?parent:asSource[contains]=account_id`.
	Relationships map[string]AccountListResponseDataRelationship `json:"relationships" api:"required"`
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
func (r AccountListResponseData) RawJSON() string { return r.JSON.raw }
func (r *AccountListResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountListResponseDataField struct {
	// The field value, or null if unset.
	Value AccountListResponseDataFieldValueUnion `json:"value" api:"required"`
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
func (r AccountListResponseDataField) RawJSON() string { return r.JSON.raw }
func (r *AccountListResponseDataField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AccountListResponseDataFieldValueUnion contains all possible properties and
// values from [string], [float64], [bool], [[]string],
// [AccountListResponseDataFieldValueAddress],
// [AccountListResponseDataFieldValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type AccountListResponseDataFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [AccountListResponseDataFieldValueAddress].
	City string `json:"city"`
	// This field is from variant [AccountListResponseDataFieldValueAddress].
	Country string `json:"country"`
	// This field is from variant [AccountListResponseDataFieldValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [AccountListResponseDataFieldValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [AccountListResponseDataFieldValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [AccountListResponseDataFieldValueAddress].
	State string `json:"state"`
	// This field is from variant [AccountListResponseDataFieldValueAddress].
	Street string `json:"street"`
	// This field is from variant [AccountListResponseDataFieldValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [AccountListResponseDataFieldValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [AccountListResponseDataFieldValueFullName].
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

func (u AccountListResponseDataFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountListResponseDataFieldValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountListResponseDataFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountListResponseDataFieldValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountListResponseDataFieldValueUnion) AsAddress() (v AccountListResponseDataFieldValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountListResponseDataFieldValueUnion) AsFullName() (v AccountListResponseDataFieldValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AccountListResponseDataFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *AccountListResponseDataFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountListResponseDataFieldValueAddress struct {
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
func (r AccountListResponseDataFieldValueAddress) RawJSON() string { return r.JSON.raw }
func (r *AccountListResponseDataFieldValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountListResponseDataFieldValueFullName struct {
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
func (r AccountListResponseDataFieldValueFullName) RawJSON() string { return r.JSON.raw }
func (r *AccountListResponseDataFieldValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountListResponseDataRelationship struct {
	// Whether the relationship is `has_one` or `has_many`.
	Cardinality string `json:"cardinality" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// IDs of the related entities.
	Values []string `json:"values" api:"required"`
	// Directional values for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions AccountListResponseDataRelationshipDirections `json:"directions"`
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
func (r AccountListResponseDataRelationship) RawJSON() string { return r.JSON.raw }
func (r *AccountListResponseDataRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional values for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type AccountListResponseDataRelationshipDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination AccountListResponseDataRelationshipDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource AccountListResponseDataRelationshipDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AccountListResponseDataRelationshipDirections) RawJSON() string { return r.JSON.raw }
func (r *AccountListResponseDataRelationshipDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type AccountListResponseDataRelationshipDirectionsAsDestination struct {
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
func (r AccountListResponseDataRelationshipDirectionsAsDestination) RawJSON() string {
	return r.JSON.raw
}
func (r *AccountListResponseDataRelationshipDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type AccountListResponseDataRelationshipDirectionsAsSource struct {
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
func (r AccountListResponseDataRelationshipDirectionsAsSource) RawJSON() string { return r.JSON.raw }
func (r *AccountListResponseDataRelationshipDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountRestoreResponse struct {
	// Unique identifier for the entity.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp of when the entity was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Map of field names to their typed values. System fields are prefixed with `$`
	// (e.g. `$name`, `$email`); custom attributes use their bare slug.
	Fields map[string]AccountRestoreResponseField `json:"fields" api:"required"`
	// URL to view the entity in the Lightfield web app, or null.
	HTTPLink string `json:"httpLink" api:"required"`
	// Map of relationship names to their associated entities. System relationships are
	// prefixed with `$` (e.g. `$owner`, `$contact`). A self-referential relationship
	// keeps its merged values and includes optional directional values. List filters
	// select the current record's role with `:asSource` or `:asDestination`, for
	// example `?parent:asSource[contains]=account_id`.
	Relationships map[string]AccountRestoreResponseRelationship `json:"relationships" api:"required"`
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
func (r AccountRestoreResponse) RawJSON() string { return r.JSON.raw }
func (r *AccountRestoreResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountRestoreResponseField struct {
	// The field value, or null if unset.
	Value AccountRestoreResponseFieldValueUnion `json:"value" api:"required"`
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
func (r AccountRestoreResponseField) RawJSON() string { return r.JSON.raw }
func (r *AccountRestoreResponseField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AccountRestoreResponseFieldValueUnion contains all possible properties and
// values from [string], [float64], [bool], [[]string],
// [AccountRestoreResponseFieldValueAddress],
// [AccountRestoreResponseFieldValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type AccountRestoreResponseFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [AccountRestoreResponseFieldValueAddress].
	City string `json:"city"`
	// This field is from variant [AccountRestoreResponseFieldValueAddress].
	Country string `json:"country"`
	// This field is from variant [AccountRestoreResponseFieldValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [AccountRestoreResponseFieldValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [AccountRestoreResponseFieldValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [AccountRestoreResponseFieldValueAddress].
	State string `json:"state"`
	// This field is from variant [AccountRestoreResponseFieldValueAddress].
	Street string `json:"street"`
	// This field is from variant [AccountRestoreResponseFieldValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [AccountRestoreResponseFieldValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [AccountRestoreResponseFieldValueFullName].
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

func (u AccountRestoreResponseFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountRestoreResponseFieldValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountRestoreResponseFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountRestoreResponseFieldValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountRestoreResponseFieldValueUnion) AsAddress() (v AccountRestoreResponseFieldValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountRestoreResponseFieldValueUnion) AsFullName() (v AccountRestoreResponseFieldValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AccountRestoreResponseFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *AccountRestoreResponseFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountRestoreResponseFieldValueAddress struct {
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
func (r AccountRestoreResponseFieldValueAddress) RawJSON() string { return r.JSON.raw }
func (r *AccountRestoreResponseFieldValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountRestoreResponseFieldValueFullName struct {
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
func (r AccountRestoreResponseFieldValueFullName) RawJSON() string { return r.JSON.raw }
func (r *AccountRestoreResponseFieldValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountRestoreResponseRelationship struct {
	// Whether the relationship is `has_one` or `has_many`.
	Cardinality string `json:"cardinality" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// IDs of the related entities.
	Values []string `json:"values" api:"required"`
	// Directional values for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions AccountRestoreResponseRelationshipDirections `json:"directions"`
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
func (r AccountRestoreResponseRelationship) RawJSON() string { return r.JSON.raw }
func (r *AccountRestoreResponseRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional values for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type AccountRestoreResponseRelationshipDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination AccountRestoreResponseRelationshipDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource AccountRestoreResponseRelationshipDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AccountRestoreResponseRelationshipDirections) RawJSON() string { return r.JSON.raw }
func (r *AccountRestoreResponseRelationshipDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type AccountRestoreResponseRelationshipDirectionsAsDestination struct {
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
func (r AccountRestoreResponseRelationshipDirectionsAsDestination) RawJSON() string {
	return r.JSON.raw
}
func (r *AccountRestoreResponseRelationshipDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type AccountRestoreResponseRelationshipDirectionsAsSource struct {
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
func (r AccountRestoreResponseRelationshipDirectionsAsSource) RawJSON() string { return r.JSON.raw }
func (r *AccountRestoreResponseRelationshipDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AccountRetrieveResponseUnion contains all possible properties and values from
// [AccountRetrieveResponseEntity], [AccountRetrieveResponseRestricted].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type AccountRetrieveResponseUnion struct {
	ID string `json:"id"`
	// This field is from variant [AccountRetrieveResponseEntity].
	CreatedAt string `json:"createdAt"`
	// This field is from variant [AccountRetrieveResponseEntity].
	Fields map[string]AccountRetrieveResponseEntityField `json:"fields"`
	// This field is from variant [AccountRetrieveResponseEntity].
	HTTPLink string `json:"httpLink"`
	// This field is from variant [AccountRetrieveResponseEntity].
	Relationships map[string]AccountRetrieveResponseEntityRelationship `json:"relationships"`
	// This field is from variant [AccountRetrieveResponseEntity].
	UpdatedAt string `json:"updatedAt"`
	// This field is from variant [AccountRetrieveResponseEntity].
	ExternalID string `json:"externalId"`
	// This field is from variant [AccountRetrieveResponseRestricted].
	Restricted AccountRetrieveResponseRestrictedRestricted `json:"restricted"`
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

func (u AccountRetrieveResponseUnion) AsEntity() (v AccountRetrieveResponseEntity) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountRetrieveResponseUnion) AsRestricted() (v AccountRetrieveResponseRestricted) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AccountRetrieveResponseUnion) RawJSON() string { return u.JSON.raw }

func (r *AccountRetrieveResponseUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountRetrieveResponseEntity struct {
	// Unique identifier for the entity.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp of when the entity was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Map of field names to their typed values. System fields are prefixed with `$`
	// (e.g. `$name`, `$email`); custom attributes use their bare slug.
	Fields map[string]AccountRetrieveResponseEntityField `json:"fields" api:"required"`
	// URL to view the entity in the Lightfield web app, or null.
	HTTPLink string `json:"httpLink" api:"required"`
	// Map of relationship names to their associated entities. System relationships are
	// prefixed with `$` (e.g. `$owner`, `$contact`). A self-referential relationship
	// keeps its merged values and includes optional directional values. List filters
	// select the current record's role with `:asSource` or `:asDestination`, for
	// example `?parent:asSource[contains]=account_id`.
	Relationships map[string]AccountRetrieveResponseEntityRelationship `json:"relationships" api:"required"`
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
func (r AccountRetrieveResponseEntity) RawJSON() string { return r.JSON.raw }
func (r *AccountRetrieveResponseEntity) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountRetrieveResponseEntityField struct {
	// The field value, or null if unset.
	Value AccountRetrieveResponseEntityFieldValueUnion `json:"value" api:"required"`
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
func (r AccountRetrieveResponseEntityField) RawJSON() string { return r.JSON.raw }
func (r *AccountRetrieveResponseEntityField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AccountRetrieveResponseEntityFieldValueUnion contains all possible properties
// and values from [string], [float64], [bool], [[]string],
// [AccountRetrieveResponseEntityFieldValueAddress],
// [AccountRetrieveResponseEntityFieldValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type AccountRetrieveResponseEntityFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [AccountRetrieveResponseEntityFieldValueAddress].
	City string `json:"city"`
	// This field is from variant [AccountRetrieveResponseEntityFieldValueAddress].
	Country string `json:"country"`
	// This field is from variant [AccountRetrieveResponseEntityFieldValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [AccountRetrieveResponseEntityFieldValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [AccountRetrieveResponseEntityFieldValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [AccountRetrieveResponseEntityFieldValueAddress].
	State string `json:"state"`
	// This field is from variant [AccountRetrieveResponseEntityFieldValueAddress].
	Street string `json:"street"`
	// This field is from variant [AccountRetrieveResponseEntityFieldValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [AccountRetrieveResponseEntityFieldValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [AccountRetrieveResponseEntityFieldValueFullName].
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

func (u AccountRetrieveResponseEntityFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountRetrieveResponseEntityFieldValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountRetrieveResponseEntityFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountRetrieveResponseEntityFieldValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountRetrieveResponseEntityFieldValueUnion) AsAddress() (v AccountRetrieveResponseEntityFieldValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountRetrieveResponseEntityFieldValueUnion) AsFullName() (v AccountRetrieveResponseEntityFieldValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AccountRetrieveResponseEntityFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *AccountRetrieveResponseEntityFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountRetrieveResponseEntityFieldValueAddress struct {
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
func (r AccountRetrieveResponseEntityFieldValueAddress) RawJSON() string { return r.JSON.raw }
func (r *AccountRetrieveResponseEntityFieldValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountRetrieveResponseEntityFieldValueFullName struct {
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
func (r AccountRetrieveResponseEntityFieldValueFullName) RawJSON() string { return r.JSON.raw }
func (r *AccountRetrieveResponseEntityFieldValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountRetrieveResponseEntityRelationship struct {
	// Whether the relationship is `has_one` or `has_many`.
	Cardinality string `json:"cardinality" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// IDs of the related entities.
	Values []string `json:"values" api:"required"`
	// Directional values for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions AccountRetrieveResponseEntityRelationshipDirections `json:"directions"`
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
func (r AccountRetrieveResponseEntityRelationship) RawJSON() string { return r.JSON.raw }
func (r *AccountRetrieveResponseEntityRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional values for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type AccountRetrieveResponseEntityRelationshipDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination AccountRetrieveResponseEntityRelationshipDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource AccountRetrieveResponseEntityRelationshipDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AccountRetrieveResponseEntityRelationshipDirections) RawJSON() string { return r.JSON.raw }
func (r *AccountRetrieveResponseEntityRelationshipDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type AccountRetrieveResponseEntityRelationshipDirectionsAsDestination struct {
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
func (r AccountRetrieveResponseEntityRelationshipDirectionsAsDestination) RawJSON() string {
	return r.JSON.raw
}
func (r *AccountRetrieveResponseEntityRelationshipDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type AccountRetrieveResponseEntityRelationshipDirectionsAsSource struct {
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
func (r AccountRetrieveResponseEntityRelationshipDirectionsAsSource) RawJSON() string {
	return r.JSON.raw
}
func (r *AccountRetrieveResponseEntityRelationshipDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountRetrieveResponseRestricted struct {
	// Unique identifier for the record, the same ID a full response carries.
	ID string `json:"id" api:"required"`
	// Present only on a record the caller may know exists but not read. Check for it
	// before reading `fields` or `relationships`, which a restricted record does not
	// carry.
	Restricted AccountRetrieveResponseRestrictedRestricted `json:"restricted" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Restricted  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AccountRetrieveResponseRestricted) RawJSON() string { return r.JSON.raw }
func (r *AccountRetrieveResponseRestricted) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Present only on a record the caller may know exists but not read. Check for it
// before reading `fields` or `relationships`, which a restricted record does not
// carry.
type AccountRetrieveResponseRestrictedRestricted struct {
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
func (r AccountRetrieveResponseRestrictedRestricted) RawJSON() string { return r.JSON.raw }
func (r *AccountRetrieveResponseRestrictedRestricted) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountUpdateDefinitionsResponse struct {
	// Map of field keys to their definitions, including both system and custom fields.
	FieldDefinitions map[string]AccountUpdateDefinitionsResponseFieldDefinition `json:"fieldDefinitions" api:"required"`
	// The object type these definitions belong to (e.g. `account`).
	ObjectType string `json:"objectType" api:"required"`
	// Map of relationship keys to their definitions. Self-referential relationships
	// include optional directional metadata on the bare definition.
	RelationshipDefinitions map[string]AccountUpdateDefinitionsResponseRelationshipDefinition `json:"relationshipDefinitions" api:"required"`
	// Map of relationship group keys to their definitions. A group collects
	// relationships between the same two object types, such as the roles a contact can
	// hold on an opportunity. Relationships name their group with `groupKey`.
	RelationshipGroupDefinitions map[string]AccountUpdateDefinitionsResponseRelationshipGroupDefinition `json:"relationshipGroupDefinitions" api:"required"`
	// Map of rule keys to the validation rules records of this object type must meet.
	// Required fields are listed as `required` on the field instead. Absent when
	// validation rules are not available for the object type.
	ValidationRules map[string]AccountUpdateDefinitionsResponseValidationRule `json:"validationRules"`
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
func (r AccountUpdateDefinitionsResponse) RawJSON() string { return r.JSON.raw }
func (r *AccountUpdateDefinitionsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountUpdateDefinitionsResponseFieldDefinition struct {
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
	TypeConfiguration AccountUpdateDefinitionsResponseFieldDefinitionTypeConfiguration `json:"typeConfiguration" api:"required"`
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
func (r AccountUpdateDefinitionsResponseFieldDefinition) RawJSON() string { return r.JSON.raw }
func (r *AccountUpdateDefinitionsResponseFieldDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Type-specific configuration (e.g. select options, currency code). A key the
// field type does not support is absent; a supported key with nothing set is null.
type AccountUpdateDefinitionsResponseFieldDefinitionTypeConfiguration struct {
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
	Options []AccountUpdateDefinitionsResponseFieldDefinitionTypeConfigurationOption `json:"options"`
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
func (r AccountUpdateDefinitionsResponseFieldDefinitionTypeConfiguration) RawJSON() string {
	return r.JSON.raw
}
func (r *AccountUpdateDefinitionsResponseFieldDefinitionTypeConfiguration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountUpdateDefinitionsResponseFieldDefinitionTypeConfigurationOption struct {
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
func (r AccountUpdateDefinitionsResponseFieldDefinitionTypeConfigurationOption) RawJSON() string {
	return r.JSON.raw
}
func (r *AccountUpdateDefinitionsResponseFieldDefinitionTypeConfigurationOption) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountUpdateDefinitionsResponseRelationshipDefinition struct {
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
	Directions AccountUpdateDefinitionsResponseRelationshipDefinitionDirections `json:"directions"`
	// Whether synced emails and meetings of the linked contacts, or of the linked
	// accounts' contacts, also show on the custom object's records. Present only on a
	// relationship between a custom object type and `$contact` or `$account`.
	ForwardSyncedActivity bool `json:"forwardSyncedActivity"`
	// Key of the relationship group this relationship belongs to, as listed under
	// `relationshipGroupDefinitions`. Absent when the relationship is not in a group.
	GroupKey string `json:"groupKey"`
	// How the same relationship reads from the related object type.
	Inverse AccountUpdateDefinitionsResponseRelationshipDefinitionInverse `json:"inverse"`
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
func (r AccountUpdateDefinitionsResponseRelationshipDefinition) RawJSON() string { return r.JSON.raw }
func (r *AccountUpdateDefinitionsResponseRelationshipDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional metadata for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type AccountUpdateDefinitionsResponseRelationshipDefinitionDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination AccountUpdateDefinitionsResponseRelationshipDefinitionDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource AccountUpdateDefinitionsResponseRelationshipDefinitionDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AccountUpdateDefinitionsResponseRelationshipDefinitionDirections) RawJSON() string {
	return r.JSON.raw
}
func (r *AccountUpdateDefinitionsResponseRelationshipDefinitionDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type AccountUpdateDefinitionsResponseRelationshipDefinitionDirectionsAsDestination struct {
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
func (r AccountUpdateDefinitionsResponseRelationshipDefinitionDirectionsAsDestination) RawJSON() string {
	return r.JSON.raw
}
func (r *AccountUpdateDefinitionsResponseRelationshipDefinitionDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type AccountUpdateDefinitionsResponseRelationshipDefinitionDirectionsAsSource struct {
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
func (r AccountUpdateDefinitionsResponseRelationshipDefinitionDirectionsAsSource) RawJSON() string {
	return r.JSON.raw
}
func (r *AccountUpdateDefinitionsResponseRelationshipDefinitionDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How the same relationship reads from the related object type.
type AccountUpdateDefinitionsResponseRelationshipDefinitionInverse struct {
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
func (r AccountUpdateDefinitionsResponseRelationshipDefinitionInverse) RawJSON() string {
	return r.JSON.raw
}
func (r *AccountUpdateDefinitionsResponseRelationshipDefinitionInverse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountUpdateDefinitionsResponseRelationshipGroupDefinition struct {
	// Unique identifier of the relationship group.
	ID string `json:"id" api:"required"`
	// Whether the relationship group is archived.
	Archived bool `json:"archived" api:"required"`
	// When the relationship group was archived, or null if active.
	ArchivedAt time.Time `json:"archivedAt" api:"required" format:"date-time"`
	// How the same group reads from the related object type.
	Inverse AccountUpdateDefinitionsResponseRelationshipGroupDefinitionInverse `json:"inverse" api:"required"`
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
func (r AccountUpdateDefinitionsResponseRelationshipGroupDefinition) RawJSON() string {
	return r.JSON.raw
}
func (r *AccountUpdateDefinitionsResponseRelationshipGroupDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How the same group reads from the related object type.
type AccountUpdateDefinitionsResponseRelationshipGroupDefinitionInverse struct {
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
func (r AccountUpdateDefinitionsResponseRelationshipGroupDefinitionInverse) RawJSON() string {
	return r.JSON.raw
}
func (r *AccountUpdateDefinitionsResponseRelationshipGroupDefinitionInverse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountUpdateDefinitionsResponseValidationRule struct {
	// Name of the rule, shown when a write breaks it.
	Name string `json:"name" api:"required"`
	// What a record the rule applies to must meet.
	Require []AccountUpdateDefinitionsResponseValidationRuleRequire `json:"require" api:"required"`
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
func (r AccountUpdateDefinitionsResponseValidationRule) RawJSON() string { return r.JSON.raw }
func (r *AccountUpdateDefinitionsResponseValidationRule) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountUpdateDefinitionsResponseValidationRuleRequire struct {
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
func (r AccountUpdateDefinitionsResponseValidationRuleRequire) RawJSON() string { return r.JSON.raw }
func (r *AccountUpdateDefinitionsResponseValidationRuleRequire) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AccountUpdatePipelineResponseUnion contains all possible properties and values
// from [AccountUpdatePipelineResponseObject],
// [AccountUpdatePipelineResponseAffectedRecordCount].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type AccountUpdatePipelineResponseUnion struct {
	// This field is from variant [AccountUpdatePipelineResponseObject].
	ID string `json:"id"`
	// This field is from variant [AccountUpdatePipelineResponseObject].
	Description string `json:"description"`
	// This field is from variant [AccountUpdatePipelineResponseObject].
	ForecastEnabled bool `json:"forecastEnabled"`
	// This field is from variant [AccountUpdatePipelineResponseObject].
	Name string `json:"name"`
	// This field is from variant [AccountUpdatePipelineResponseObject].
	Slug string `json:"slug"`
	// This field is from variant [AccountUpdatePipelineResponseObject].
	Stages []AccountUpdatePipelineResponseObjectStage `json:"stages"`
	// This field is from variant [AccountUpdatePipelineResponseAffectedRecordCount].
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

func (u AccountUpdatePipelineResponseUnion) AsAccountUpdatePipelineResponseObject() (v AccountUpdatePipelineResponseObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountUpdatePipelineResponseUnion) AsAccountUpdatePipelineResponseAffectedRecordCount() (v AccountUpdatePipelineResponseAffectedRecordCount) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AccountUpdatePipelineResponseUnion) RawJSON() string { return u.JSON.raw }

func (r *AccountUpdatePipelineResponseUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountUpdatePipelineResponseObject struct {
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
	Stages []AccountUpdatePipelineResponseObjectStage `json:"stages" api:"required"`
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
func (r AccountUpdatePipelineResponseObject) RawJSON() string { return r.JSON.raw }
func (r *AccountUpdatePipelineResponseObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountUpdatePipelineResponseObjectStage struct {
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
func (r AccountUpdatePipelineResponseObjectStage) RawJSON() string { return r.JSON.raw }
func (r *AccountUpdatePipelineResponseObjectStage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountUpdatePipelineResponseAffectedRecordCount struct {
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
func (r AccountUpdatePipelineResponseAffectedRecordCount) RawJSON() string { return r.JSON.raw }
func (r *AccountUpdatePipelineResponseAffectedRecordCount) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountUpdateResponse struct {
	// Unique identifier for the entity.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp of when the entity was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Map of field names to their typed values. System fields are prefixed with `$`
	// (e.g. `$name`, `$email`); custom attributes use their bare slug.
	Fields map[string]AccountUpdateResponseField `json:"fields" api:"required"`
	// URL to view the entity in the Lightfield web app, or null.
	HTTPLink string `json:"httpLink" api:"required"`
	// Map of relationship names to their associated entities. System relationships are
	// prefixed with `$` (e.g. `$owner`, `$contact`). A self-referential relationship
	// keeps its merged values and includes optional directional values. List filters
	// select the current record's role with `:asSource` or `:asDestination`, for
	// example `?parent:asSource[contains]=account_id`.
	Relationships map[string]AccountUpdateResponseRelationship `json:"relationships" api:"required"`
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
func (r AccountUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *AccountUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountUpdateResponseField struct {
	// The field value, or null if unset.
	Value AccountUpdateResponseFieldValueUnion `json:"value" api:"required"`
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
func (r AccountUpdateResponseField) RawJSON() string { return r.JSON.raw }
func (r *AccountUpdateResponseField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AccountUpdateResponseFieldValueUnion contains all possible properties and values
// from [string], [float64], [bool], [[]string],
// [AccountUpdateResponseFieldValueAddress],
// [AccountUpdateResponseFieldValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type AccountUpdateResponseFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [AccountUpdateResponseFieldValueAddress].
	City string `json:"city"`
	// This field is from variant [AccountUpdateResponseFieldValueAddress].
	Country string `json:"country"`
	// This field is from variant [AccountUpdateResponseFieldValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [AccountUpdateResponseFieldValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [AccountUpdateResponseFieldValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [AccountUpdateResponseFieldValueAddress].
	State string `json:"state"`
	// This field is from variant [AccountUpdateResponseFieldValueAddress].
	Street string `json:"street"`
	// This field is from variant [AccountUpdateResponseFieldValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [AccountUpdateResponseFieldValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [AccountUpdateResponseFieldValueFullName].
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

func (u AccountUpdateResponseFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountUpdateResponseFieldValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountUpdateResponseFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountUpdateResponseFieldValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountUpdateResponseFieldValueUnion) AsAddress() (v AccountUpdateResponseFieldValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AccountUpdateResponseFieldValueUnion) AsFullName() (v AccountUpdateResponseFieldValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AccountUpdateResponseFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *AccountUpdateResponseFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountUpdateResponseFieldValueAddress struct {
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
func (r AccountUpdateResponseFieldValueAddress) RawJSON() string { return r.JSON.raw }
func (r *AccountUpdateResponseFieldValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountUpdateResponseFieldValueFullName struct {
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
func (r AccountUpdateResponseFieldValueFullName) RawJSON() string { return r.JSON.raw }
func (r *AccountUpdateResponseFieldValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountUpdateResponseRelationship struct {
	// Whether the relationship is `has_one` or `has_many`.
	Cardinality string `json:"cardinality" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// IDs of the related entities.
	Values []string `json:"values" api:"required"`
	// Directional values for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions AccountUpdateResponseRelationshipDirections `json:"directions"`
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
func (r AccountUpdateResponseRelationship) RawJSON() string { return r.JSON.raw }
func (r *AccountUpdateResponseRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional values for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type AccountUpdateResponseRelationshipDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination AccountUpdateResponseRelationshipDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource AccountUpdateResponseRelationshipDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AccountUpdateResponseRelationshipDirections) RawJSON() string { return r.JSON.raw }
func (r *AccountUpdateResponseRelationshipDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type AccountUpdateResponseRelationshipDirectionsAsDestination struct {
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
func (r AccountUpdateResponseRelationshipDirectionsAsDestination) RawJSON() string { return r.JSON.raw }
func (r *AccountUpdateResponseRelationshipDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type AccountUpdateResponseRelationshipDirectionsAsSource struct {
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
func (r AccountUpdateResponseRelationshipDirectionsAsSource) RawJSON() string { return r.JSON.raw }
func (r *AccountUpdateResponseRelationshipDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountNewParams struct {
	// Field values for the new account. System fields use a `$` prefix (e.g. `$name`,
	// `$website`); custom attributes use their bare slug (e.g. `tier`, `renewalDate`).
	// Required: `$name` (string). `$website` and `$industry` take a list of strings,
	// even for one value: URLs for `$website` (`["https://acme.com"]`, not
	// `"https://acme.com"`), option IDs or labels for `$industry`. `$primaryAddress`
	// is an object `{ street, city, state, postalCode, country, … }`, not a plain
	// string. Fields of type `SINGLE_SELECT` or `MULTI_SELECT` accept either an option
	// ID or label from the field's `typeConfiguration.options` — call the
	// <u>[definitions endpoint](/api/resources/account/methods/definitions)</u> to
	// discover available fields and options. See
	// <u>[Fields and relationships](/using-the-api/fields-and-relationships/)</u> for
	// value type details.
	//
	// Read definitions for the object type’s configured `$pipeline` and `$stage`
	// fields and options. See
	// <u>[Pipelines and stages](/using-the-api/fields-and-relationships/#pipelines-and-stages)</u>
	// for write rules.
	Fields map[string]AccountNewParamsFieldUnion `json:"fields,omitzero" api:"required"`
	// Skip background data enrichment and the AI account summary generated at
	// creation. Linking contacts to the account still refreshes its summary. Defaults
	// to false. Enrichment is a metered event, so when bulk-loading 50 or more records
	// that do not require additional enrichment, we recommend `true`.
	SkipEnrichment param.Opt[bool] `json:"skipEnrichment,omitzero"`
	// Relationships to set on the new account. System relationships use a `$` prefix
	// (e.g. `$owner`, `$contact`); custom relationships use their bare slug. Each
	// value is a single entity ID or an array of IDs. Call the
	// <u>[definitions endpoint](/api/resources/account/methods/definitions)</u> to
	// list available relationship keys.
	Relationships map[string]AccountNewParamsRelationshipUnion `json:"relationships,omitzero"`
	paramObj
}

func (r AccountNewParams) MarshalJSON() (data []byte, err error) {
	type shadow AccountNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AccountNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AccountNewParamsFieldUnion struct {
	OfString      param.Opt[string]              `json:",omitzero,inline"`
	OfFloat       param.Opt[float64]             `json:",omitzero,inline"`
	OfBool        param.Opt[bool]                `json:",omitzero,inline"`
	OfStringArray []string                       `json:",omitzero,inline"`
	OfAddress     *AccountNewParamsFieldAddress  `json:",omitzero,inline"`
	OfFullName    *AccountNewParamsFieldFullName `json:",omitzero,inline"`
	paramUnion
}

func (u AccountNewParamsFieldUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString,
		u.OfFloat,
		u.OfBool,
		u.OfStringArray,
		u.OfAddress,
		u.OfFullName)
}
func (u *AccountNewParamsFieldUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

type AccountNewParamsFieldAddress struct {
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

func (r AccountNewParamsFieldAddress) MarshalJSON() (data []byte, err error) {
	type shadow AccountNewParamsFieldAddress
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AccountNewParamsFieldAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountNewParamsFieldFullName struct {
	// The contact's first name.
	FirstName param.Opt[string] `json:"firstName,omitzero"`
	// The contact's last name.
	LastName param.Opt[string] `json:"lastName,omitzero"`
	paramObj
}

func (r AccountNewParamsFieldFullName) MarshalJSON() (data []byte, err error) {
	type shadow AccountNewParamsFieldFullName
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AccountNewParamsFieldFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AccountNewParamsRelationshipUnion struct {
	OfString      param.Opt[string] `json:",omitzero,inline"`
	OfStringArray []string          `json:",omitzero,inline"`
	paramUnion
}

func (u AccountNewParamsRelationshipUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString, u.OfStringArray)
}
func (u *AccountNewParamsRelationshipUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

type AccountUpdateParams struct {
	// Field values to update — only provided fields are modified; omitted fields are
	// left unchanged. System fields use a `$` prefix (e.g. `$name`); custom attributes
	// use their bare slug. `$website` and `$industry` take a list of strings, even for
	// one value: URLs for `$website` (`["https://acme.com"]`, not
	// `"https://acme.com"`), option IDs or labels for `$industry`. `$primaryAddress`
	// is an object `{ street, city, state, postalCode, country, … }`, not a plain
	// string. `SINGLE_SELECT` and `MULTI_SELECT` fields accept an option ID or label —
	// call the
	// <u>[definitions endpoint](/api/resources/account/methods/definitions)</u> for
	// available options. See
	// <u>[Fields and relationships](/using-the-api/fields-and-relationships/)</u> for
	// value type details.
	//
	// Read definitions for the object type’s configured `$pipeline` and `$stage`
	// fields and options. See
	// <u>[Pipelines and stages](/using-the-api/fields-and-relationships/#pipelines-and-stages)</u>
	// for write rules.
	Fields map[string]AccountUpdateParamsFieldUnion `json:"fields,omitzero"`
	// Relationship operations to apply. System relationships use a `$` prefix (e.g.
	// `$owner`, `$contact`). Each value is an operation object with `add`, `remove`,
	// or `replace`.
	Relationships map[string]AccountUpdateParamsRelationship `json:"relationships,omitzero"`
	paramObj
}

func (r AccountUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow AccountUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AccountUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AccountUpdateParamsFieldUnion struct {
	OfString      param.Opt[string]                 `json:",omitzero,inline"`
	OfFloat       param.Opt[float64]                `json:",omitzero,inline"`
	OfBool        param.Opt[bool]                   `json:",omitzero,inline"`
	OfStringArray []string                          `json:",omitzero,inline"`
	OfAddress     *AccountUpdateParamsFieldAddress  `json:",omitzero,inline"`
	OfFullName    *AccountUpdateParamsFieldFullName `json:",omitzero,inline"`
	paramUnion
}

func (u AccountUpdateParamsFieldUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString,
		u.OfFloat,
		u.OfBool,
		u.OfStringArray,
		u.OfAddress,
		u.OfFullName)
}
func (u *AccountUpdateParamsFieldUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

type AccountUpdateParamsFieldAddress struct {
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

func (r AccountUpdateParamsFieldAddress) MarshalJSON() (data []byte, err error) {
	type shadow AccountUpdateParamsFieldAddress
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AccountUpdateParamsFieldAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountUpdateParamsFieldFullName struct {
	// The contact's first name.
	FirstName param.Opt[string] `json:"firstName,omitzero"`
	// The contact's last name.
	LastName param.Opt[string] `json:"lastName,omitzero"`
	paramObj
}

func (r AccountUpdateParamsFieldFullName) MarshalJSON() (data []byte, err error) {
	type shadow AccountUpdateParamsFieldFullName
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AccountUpdateParamsFieldFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An operation to modify a relationship. Provide one of `add`, `remove`, or
// `replace`.
type AccountUpdateParamsRelationship struct {
	// The entity ID to set as the relationship replacement, or null to clear supported
	// relationships.
	Replace param.Opt[string] `json:"replace,omitzero"`
	// Entity ID(s) to add to the relationship.
	Add AccountUpdateParamsRelationshipAddUnion `json:"add,omitzero"`
	// Entity ID(s) to remove from the relationship.
	Remove AccountUpdateParamsRelationshipRemoveUnion `json:"remove,omitzero"`
	paramObj
}

func (r AccountUpdateParamsRelationship) MarshalJSON() (data []byte, err error) {
	type shadow AccountUpdateParamsRelationship
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AccountUpdateParamsRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AccountUpdateParamsRelationshipAddUnion struct {
	OfString      param.Opt[string] `json:",omitzero,inline"`
	OfStringArray []string          `json:",omitzero,inline"`
	paramUnion
}

func (u AccountUpdateParamsRelationshipAddUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString, u.OfStringArray)
}
func (u *AccountUpdateParamsRelationshipAddUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AccountUpdateParamsRelationshipRemoveUnion struct {
	OfString      param.Opt[string] `json:",omitzero,inline"`
	OfStringArray []string          `json:",omitzero,inline"`
	paramUnion
}

func (u AccountUpdateParamsRelationshipRemoveUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString, u.OfStringArray)
}
func (u *AccountUpdateParamsRelationshipRemoveUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

type AccountListParams struct {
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
	Sort AccountListParamsSort `query:"sort,omitzero" json:"-"`
	// Which records to return by trash state. Defaults to "active". Use "trashed" to
	// list records currently in the trash; this additionally requires this resource's
	// `restore` scope.
	//
	// Any of "active", "trashed".
	Status AccountListParamsStatus `query:"status,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AccountListParams]'s query parameters as `url.Values`.
func (r AccountListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Result order: `$createdAt` or `$updatedAt`, oldest first, or prefixed with `-`
// for newest first. Defaults to `-$createdAt`. Use `$updatedAt` to process changes
// oldest first.
type AccountListParamsSort string

const (
	AccountListParamsSortCreatedAt      AccountListParamsSort = "$createdAt"
	AccountListParamsSortMinusCreatedAt AccountListParamsSort = "-$createdAt"
	AccountListParamsSortUpdatedAt      AccountListParamsSort = "$updatedAt"
	AccountListParamsSortMinusUpdatedAt AccountListParamsSort = "-$updatedAt"
)

// Which records to return by trash state. Defaults to "active". Use "trashed" to
// list records currently in the trash; this additionally requires this resource's
// `restore` scope.
type AccountListParamsStatus string

const (
	AccountListParamsStatusActive  AccountListParamsStatus = "active"
	AccountListParamsStatusTrashed AccountListParamsStatus = "trashed"
)

type AccountDeleteParams struct {
	Body AccountDeleteParamsBody
	paramObj
}

func (r AccountDeleteParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.Body)
}
func (r *AccountDeleteParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountDeleteParamsBody struct {
	paramObj
}

func (r AccountDeleteParamsBody) MarshalJSON() (data []byte, err error) {
	type shadow AccountDeleteParamsBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AccountDeleteParamsBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountNewPipelineParams struct {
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
	Stages []AccountNewPipelineParamsStage `json:"stages,omitzero"`
	paramObj
}

func (r AccountNewPipelineParams) MarshalJSON() (data []byte, err error) {
	type shadow AccountNewPipelineParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AccountNewPipelineParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Category, Color, Icon, Label are required.
type AccountNewPipelineParamsStage struct {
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

func (r AccountNewPipelineParamsStage) MarshalJSON() (data []byte, err error) {
	type shadow AccountNewPipelineParamsStage
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AccountNewPipelineParamsStage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AccountNewPipelineParamsStage](
		"category", "ACTIVE", "COMPLETED",
	)
	apijson.RegisterFieldValidator[AccountNewPipelineParamsStage](
		"color", "RED", "ORANGE", "YELLOW", "LIME", "GREEN", "BLUE", "INDIGO", "PURPLE", "COPPER", "GRAY",
	)
	apijson.RegisterFieldValidator[AccountNewPipelineParamsStage](
		"icon", "BACKLOG", "QUALIFICATION", "DISCOVERY", "ACTIVE", "NEGOTIATION", "CLOSED_WON", "CLOSED_LOST",
	)
}

type AccountDefinitionsParams struct {
	// Include archived field and relationship definitions, and those of an archived
	// custom object type or whose other end is one. Defaults to false.
	IncludeArchived param.Opt[bool] `query:"includeArchived,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AccountDefinitionsParams]'s query parameters as
// `url.Values`.
func (r AccountDefinitionsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AccountDeletePipelineParams struct {
	// Check the request and count the records it would clear, without changing
	// anything. Defaults to false.
	DryRun param.Opt[bool] `query:"dryRun,omitzero" json:"-"`
	Body   AccountDeletePipelineParamsBody
	paramObj
}

func (r AccountDeletePipelineParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.Body)
}
func (r *AccountDeletePipelineParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// URLQuery serializes [AccountDeletePipelineParams]'s query parameters as
// `url.Values`.
func (r AccountDeletePipelineParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AccountDeletePipelineParamsBody struct {
	paramObj
}

func (r AccountDeletePipelineParamsBody) MarshalJSON() (data []byte, err error) {
	type shadow AccountDeletePipelineParamsBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AccountDeletePipelineParamsBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountFieldHistoryParams struct {
	// Unique identifier of the record.
	ID string `path:"id" api:"required" json:"-"`
	// Cursor from a previous response’s `nextCursor` to fetch the next page.
	After param.Opt[string] `query:"after,omitzero" json:"-"`
	// Maximum number of history entries to return. Defaults to 20, maximum 100.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AccountFieldHistoryParams]'s query parameters as
// `url.Values`.
func (r AccountFieldHistoryParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AccountRestoreParams struct {
	Body AccountRestoreParamsBody
	paramObj
}

func (r AccountRestoreParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.Body)
}
func (r *AccountRestoreParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountRestoreParamsBody struct {
	paramObj
}

func (r AccountRestoreParamsBody) MarshalJSON() (data []byte, err error) {
	type shadow AccountRestoreParamsBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AccountRestoreParamsBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountUpdateDefinitionsParams struct {
	// Field definitions to create or change, keyed by field key. A key that names no
	// field creates one with that key, and needs `label` and `valueType`. `filter`,
	// `fields` and `sort` can't be new keys, since list endpoints use them as query
	// params. A key that names a field changes only the properties sent. `archived`
	// archives or restores it. At most 10 definitions per request.
	FieldDefinitions map[string]AccountUpdateDefinitionsParamsFieldDefinition `json:"fieldDefinitions,omitzero"`
	// Relationship definitions to create or change, keyed by relationship key.
	// Creating one needs `label`, `cardinality`, `objectType` and
	// `inverse.cardinality`.
	RelationshipDefinitions map[string]AccountUpdateDefinitionsParamsRelationshipDefinition `json:"relationshipDefinitions,omitzero"`
	// Relationship group definitions to create or change, keyed by group key. Creating
	// one needs `label` and `objectType`. Groups are written before relationships, so
	// a relationship in the same request can name a new group.
	RelationshipGroupDefinitions map[string]AccountUpdateDefinitionsParamsRelationshipGroupDefinition `json:"relationshipGroupDefinitions,omitzero"`
	// Validation rules to create, replace or delete, keyed by rule key. A key that
	// names no rule creates one. A rule sent replaces the stored one whole; null
	// deletes it. Rules not sent are kept. Required fields are set with `required` on
	// the field instead. All rule and `required` changes in a request are saved
	// together, after the field and relationship writes, so a rule can use a field the
	// same request creates.
	ValidationRules map[string]AccountUpdateDefinitionsParamsValidationRule `json:"validationRules,omitzero"`
	paramObj
}

func (r AccountUpdateDefinitionsParams) MarshalJSON() (data []byte, err error) {
	type shadow AccountUpdateDefinitionsParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AccountUpdateDefinitionsParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountUpdateDefinitionsParamsFieldDefinition struct {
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
	TypeConfiguration AccountUpdateDefinitionsParamsFieldDefinitionTypeConfiguration `json:"typeConfiguration,omitzero"`
	// Data type of the field.
	//
	// Any of "ADDRESS", "CHECKBOX", "CURRENCY", "DATE", "DATETIME", "EMAIL",
	// "FULL_NAME", "MARKDOWN", "MULTI_SELECT", "NUMBER", "SINGLE_SELECT",
	// "SOCIAL_HANDLE", "TELEPHONE", "TEXT", "URL", "HTML".
	ValueType string `json:"valueType,omitzero"`
	paramObj
}

func (r AccountUpdateDefinitionsParamsFieldDefinition) MarshalJSON() (data []byte, err error) {
	type shadow AccountUpdateDefinitionsParamsFieldDefinition
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AccountUpdateDefinitionsParamsFieldDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AccountUpdateDefinitionsParamsFieldDefinition](
		"aiFillable", "ON", "OFF", "SUGGEST",
	)
	apijson.RegisterFieldValidator[AccountUpdateDefinitionsParamsFieldDefinition](
		"valueType", "ADDRESS", "CHECKBOX", "CURRENCY", "DATE", "DATETIME", "EMAIL", "FULL_NAME", "MARKDOWN", "MULTI_SELECT", "NUMBER", "SINGLE_SELECT", "SOCIAL_HANDLE", "TELEPHONE", "TEXT", "URL", "HTML",
	)
}

type AccountUpdateDefinitionsParamsFieldDefinitionTypeConfiguration struct {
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
	Options []AccountUpdateDefinitionsParamsFieldDefinitionTypeConfigurationOption `json:"options,omitzero"`
	paramObj
}

func (r AccountUpdateDefinitionsParamsFieldDefinitionTypeConfiguration) MarshalJSON() (data []byte, err error) {
	type shadow AccountUpdateDefinitionsParamsFieldDefinitionTypeConfiguration
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AccountUpdateDefinitionsParamsFieldDefinitionTypeConfiguration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AccountUpdateDefinitionsParamsFieldDefinitionTypeConfiguration](
		"handleService", "TWITTER", "LINKEDIN", "FACEBOOK", "INSTAGRAM",
	)
}

// The properties ID, Label are required.
type AccountUpdateDefinitionsParamsFieldDefinitionTypeConfigurationOption struct {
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

func (r AccountUpdateDefinitionsParamsFieldDefinitionTypeConfigurationOption) MarshalJSON() (data []byte, err error) {
	type shadow AccountUpdateDefinitionsParamsFieldDefinitionTypeConfigurationOption
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AccountUpdateDefinitionsParamsFieldDefinitionTypeConfigurationOption) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AccountUpdateDefinitionsParamsFieldDefinitionTypeConfigurationOption](
		"color", "RED", "ORANGE", "YELLOW", "LIME", "GREEN", "BLUE", "INDIGO", "PURPLE", "COPPER", "GRAY",
	)
}

type AccountUpdateDefinitionsParamsRelationshipDefinition struct {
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
	Inverse     AccountUpdateDefinitionsParamsRelationshipDefinitionInverse `json:"inverse,omitzero"`
	paramObj
}

func (r AccountUpdateDefinitionsParamsRelationshipDefinition) MarshalJSON() (data []byte, err error) {
	type shadow AccountUpdateDefinitionsParamsRelationshipDefinition
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AccountUpdateDefinitionsParamsRelationshipDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AccountUpdateDefinitionsParamsRelationshipDefinition](
		"cardinality", "HAS_ONE", "HAS_MANY",
	)
}

type AccountUpdateDefinitionsParamsRelationshipDefinitionInverse struct {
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

func (r AccountUpdateDefinitionsParamsRelationshipDefinitionInverse) MarshalJSON() (data []byte, err error) {
	type shadow AccountUpdateDefinitionsParamsRelationshipDefinitionInverse
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AccountUpdateDefinitionsParamsRelationshipDefinitionInverse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AccountUpdateDefinitionsParamsRelationshipDefinitionInverse](
		"cardinality", "HAS_ONE", "HAS_MANY",
	)
}

type AccountUpdateDefinitionsParamsRelationshipGroupDefinition struct {
	// Whether the relationship group is archived.
	Archived param.Opt[bool] `json:"archived,omitzero"`
	// Human-readable display name of the group, as it reads from this object type.
	Label param.Opt[string] `json:"label,omitzero"`
	// The type of the related object every relationship in the group points to.
	ObjectType param.Opt[string]                                                `json:"objectType,omitzero"`
	Inverse    AccountUpdateDefinitionsParamsRelationshipGroupDefinitionInverse `json:"inverse,omitzero"`
	paramObj
}

func (r AccountUpdateDefinitionsParamsRelationshipGroupDefinition) MarshalJSON() (data []byte, err error) {
	type shadow AccountUpdateDefinitionsParamsRelationshipGroupDefinition
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AccountUpdateDefinitionsParamsRelationshipGroupDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountUpdateDefinitionsParamsRelationshipGroupDefinitionInverse struct {
	// Display name of the group as it reads from the related object type. Defaults to
	// `label`.
	Label param.Opt[string] `json:"label,omitzero"`
	paramObj
}

func (r AccountUpdateDefinitionsParamsRelationshipGroupDefinitionInverse) MarshalJSON() (data []byte, err error) {
	type shadow AccountUpdateDefinitionsParamsRelationshipGroupDefinitionInverse
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AccountUpdateDefinitionsParamsRelationshipGroupDefinitionInverse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Name, Require, When are required.
type AccountUpdateDefinitionsParamsValidationRule struct {
	// Name of the rule, shown when a write breaks it.
	Name string `json:"name" api:"required"`
	// What a record the rule applies to must meet. A requirement sent without an `id`
	// is given one.
	Require []AccountUpdateDefinitionsParamsValidationRuleRequire `json:"require,omitzero" api:"required"`
	// Formula deciding whether the rule applies to a record, with fields and
	// relationships referenced by key. It can't be `true`; to always require a field,
	// set `required` on the field.
	When string `json:"when" api:"required"`
	paramObj
}

func (r AccountUpdateDefinitionsParamsValidationRule) MarshalJSON() (data []byte, err error) {
	type shadow AccountUpdateDefinitionsParamsValidationRule
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AccountUpdateDefinitionsParamsValidationRule) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Expression is required.
type AccountUpdateDefinitionsParamsValidationRuleRequire struct {
	// Formula a record the rule applies to must make true, with fields and
	// relationships referenced by key.
	Expression string `json:"expression" api:"required"`
	// Identifier of the requirement.
	ID param.Opt[string] `json:"id,omitzero"`
	paramObj
}

func (r AccountUpdateDefinitionsParamsValidationRuleRequire) MarshalJSON() (data []byte, err error) {
	type shadow AccountUpdateDefinitionsParamsValidationRuleRequire
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AccountUpdateDefinitionsParamsValidationRuleRequire) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountUpdatePipelineParams struct {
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
	Stages []AccountUpdatePipelineParamsStage `json:"stages,omitzero"`
	paramObj
}

func (r AccountUpdatePipelineParams) MarshalJSON() (data []byte, err error) {
	type shadow AccountUpdatePipelineParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AccountUpdatePipelineParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// URLQuery serializes [AccountUpdatePipelineParams]'s query parameters as
// `url.Values`.
func (r AccountUpdatePipelineParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AccountUpdatePipelineParamsStage struct {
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

func (r AccountUpdatePipelineParamsStage) MarshalJSON() (data []byte, err error) {
	type shadow AccountUpdatePipelineParamsStage
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AccountUpdatePipelineParamsStage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[AccountUpdatePipelineParamsStage](
		"category", "ACTIVE", "COMPLETED",
	)
	apijson.RegisterFieldValidator[AccountUpdatePipelineParamsStage](
		"color", "RED", "ORANGE", "YELLOW", "LIME", "GREEN", "BLUE", "INDIGO", "PURPLE", "COPPER", "GRAY",
	)
	apijson.RegisterFieldValidator[AccountUpdatePipelineParamsStage](
		"icon", "BACKLOG", "QUALIFICATION", "DISCOVERY", "ACTIVE", "NEGOTIATION", "CLOSED_WON", "CLOSED_LOST",
	)
}
