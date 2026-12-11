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

// Tasks represent action items in Lightfield. Each task belongs to an account, is
// assigned to a member, and can optionally be associated with an opportunity.
//
// TaskService contains methods and other services that help with interacting with
// the Lightfield API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewTaskService] method instead.
type TaskService struct {
	Options []option.RequestOption
}

// NewTaskService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewTaskService(opts ...option.RequestOption) (r TaskService) {
	r = TaskService{}
	r.Options = opts
	return
}

// Creates a new task record. The `$title` and `$status` fields and the
// `$assignedTo` relationship are required.
//
// If `$createdBy` is omitted it defaults to the authenticated user (for a
// workspace API key, the member who created the key), or to the assignee when no
// member is acting. The `$note` relationship is read-only — manage notes via their
// own relationships.
//
// Supports idempotency via the `Idempotency-Key` header.
//
// **[Required scope](/using-the-api/scopes/):** `tasks:create`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *TaskService) New(ctx context.Context, body TaskNewParams, opts ...option.RequestOption) (res *TaskCreateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/tasks"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieves a single task by its ID.
//
// **[Required scope](/using-the-api/scopes/):** `tasks:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Read
func (r *TaskService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *TaskRetrieveResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/tasks/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Updates an existing task by ID. Only included fields and relationships are
// modified.
//
// The `$note` relationship is read-only — manage notes via their own
// relationships.
//
// Supports idempotency via the `Idempotency-Key` header.
//
// **[Required scope](/using-the-api/scopes/):** `tasks:update`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *TaskService) Update(ctx context.Context, id string, body TaskUpdateParams, opts ...option.RequestOption) (res *TaskUpdateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/tasks/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Returns a paginated list of tasks. Results are sorted by when the record was
// created in Lightfield (`createdAt`), newest first, unless you set `sort`; sort
// by `$updatedAt` to poll for changes. Filter with `field[operator]=value`
// parameters, which must all match, or with a JSON `filter` for `or` logic and
// nested groups. Use `fields` to return only the fields you need, which makes
// large pulls much smaller. Use `offset` and `limit` to paginate through results.
// Pass `status=trashed` to list tasks currently in the trash instead of live
// records. Listing trashed records additionally requires the `tasks:restore`
// scope. See <u>[List endpoints](/using-the-api/list-endpoints/)</u> for more
// information about pagination.
//
// **[Required scope](/using-the-api/scopes/):** `tasks:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Search
func (r *TaskService) List(ctx context.Context, query TaskListParams, opts ...option.RequestOption) (res *TaskListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/tasks"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Moves a task to the trash. The task is soft-deleted and may be restored from the
// Lightfield UI.
//
// Calling delete on an already-trashed task is a no-op and returns the existing
// record.
//
// **[Required scope](/using-the-api/scopes/):** `tasks:delete`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *TaskService) Delete(ctx context.Context, id string, body TaskDeleteParams, opts ...option.RequestOption) (res *TaskDeleteResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/tasks/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, body, &res, opts...)
	return res, err
}

// Returns the schema for the field and relationship definitions available on
// tasks. Useful for understanding the shape of task data before creating or
// updating records. See
// <u>[Fields and relationships](/using-the-api/fields-and-relationships/)</u> for
// more details.
//
// **[Required scope](/using-the-api/scopes/):** `tasks:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Read
func (r *TaskService) Definitions(ctx context.Context, query TaskDefinitionsParams, opts ...option.RequestOption) (res *TaskDefinitionsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/tasks/definitions"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Restores a trashed task, bringing it back to active. Find trashed tasks via
// `GET /v1/tasks?status=trashed`.
//
// Calling restore on a task that is not trashed is a no-op and returns the
// existing record.
//
// **[Required scope](/using-the-api/scopes/):** `tasks:restore`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *TaskService) Restore(ctx context.Context, id string, body TaskRestoreParams, opts ...option.RequestOption) (res *TaskRestoreResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/tasks/%s/restore", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

type TaskCreateResponse struct {
	// Unique identifier for the entity.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp of when the entity was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Map of field names to their typed values. System fields are prefixed with `$`
	// (e.g. `$name`, `$email`); custom attributes use their bare slug.
	Fields map[string]TaskCreateResponseField `json:"fields" api:"required"`
	// URL to view the entity in the Lightfield web app, or null.
	HTTPLink string `json:"httpLink" api:"required"`
	// Map of relationship names to their associated entities. System relationships are
	// prefixed with `$` (e.g. `$owner`, `$contact`). A self-referential relationship
	// keeps its merged values and includes optional directional values. List filters
	// select the current record's role with `:asSource` or `:asDestination`, for
	// example `?parent:asSource[contains]=account_id`.
	Relationships map[string]TaskCreateResponseRelationship `json:"relationships" api:"required"`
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
func (r TaskCreateResponse) RawJSON() string { return r.JSON.raw }
func (r *TaskCreateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskCreateResponseField struct {
	// The field value, or null if unset.
	Value TaskCreateResponseFieldValueUnion `json:"value" api:"required"`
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
func (r TaskCreateResponseField) RawJSON() string { return r.JSON.raw }
func (r *TaskCreateResponseField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TaskCreateResponseFieldValueUnion contains all possible properties and values
// from [string], [float64], [bool], [[]string],
// [TaskCreateResponseFieldValueAddress], [TaskCreateResponseFieldValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type TaskCreateResponseFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [TaskCreateResponseFieldValueAddress].
	City string `json:"city"`
	// This field is from variant [TaskCreateResponseFieldValueAddress].
	Country string `json:"country"`
	// This field is from variant [TaskCreateResponseFieldValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [TaskCreateResponseFieldValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [TaskCreateResponseFieldValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [TaskCreateResponseFieldValueAddress].
	State string `json:"state"`
	// This field is from variant [TaskCreateResponseFieldValueAddress].
	Street string `json:"street"`
	// This field is from variant [TaskCreateResponseFieldValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [TaskCreateResponseFieldValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [TaskCreateResponseFieldValueFullName].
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

func (u TaskCreateResponseFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TaskCreateResponseFieldValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TaskCreateResponseFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TaskCreateResponseFieldValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TaskCreateResponseFieldValueUnion) AsAddress() (v TaskCreateResponseFieldValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TaskCreateResponseFieldValueUnion) AsFullName() (v TaskCreateResponseFieldValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TaskCreateResponseFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *TaskCreateResponseFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskCreateResponseFieldValueAddress struct {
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
func (r TaskCreateResponseFieldValueAddress) RawJSON() string { return r.JSON.raw }
func (r *TaskCreateResponseFieldValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskCreateResponseFieldValueFullName struct {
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
func (r TaskCreateResponseFieldValueFullName) RawJSON() string { return r.JSON.raw }
func (r *TaskCreateResponseFieldValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskCreateResponseRelationship struct {
	// Whether the relationship is `has_one` or `has_many`.
	Cardinality string `json:"cardinality" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// IDs of the related entities.
	Values []string `json:"values" api:"required"`
	// Directional values for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions TaskCreateResponseRelationshipDirections `json:"directions"`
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
func (r TaskCreateResponseRelationship) RawJSON() string { return r.JSON.raw }
func (r *TaskCreateResponseRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional values for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type TaskCreateResponseRelationshipDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination TaskCreateResponseRelationshipDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource TaskCreateResponseRelationshipDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TaskCreateResponseRelationshipDirections) RawJSON() string { return r.JSON.raw }
func (r *TaskCreateResponseRelationshipDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type TaskCreateResponseRelationshipDirectionsAsDestination struct {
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
func (r TaskCreateResponseRelationshipDirectionsAsDestination) RawJSON() string { return r.JSON.raw }
func (r *TaskCreateResponseRelationshipDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type TaskCreateResponseRelationshipDirectionsAsSource struct {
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
func (r TaskCreateResponseRelationshipDirectionsAsSource) RawJSON() string { return r.JSON.raw }
func (r *TaskCreateResponseRelationshipDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskDefinitionsResponse struct {
	// Map of field keys to their definitions, including both system and custom fields.
	FieldDefinitions map[string]TaskDefinitionsResponseFieldDefinition `json:"fieldDefinitions" api:"required"`
	// The object type these definitions belong to (e.g. `account`).
	ObjectType string `json:"objectType" api:"required"`
	// Map of relationship keys to their definitions. Self-referential relationships
	// include optional directional metadata on the bare definition.
	RelationshipDefinitions map[string]TaskDefinitionsResponseRelationshipDefinition `json:"relationshipDefinitions" api:"required"`
	// Map of relationship group keys to their definitions. A group collects
	// relationships between the same two object types, such as the roles a contact can
	// hold on an opportunity. Relationships name their group with `groupKey`.
	RelationshipGroupDefinitions map[string]TaskDefinitionsResponseRelationshipGroupDefinition `json:"relationshipGroupDefinitions" api:"required"`
	// Map of rule keys to the validation rules records of this object type must meet.
	// Required fields are listed as `required` on the field instead. Absent when
	// validation rules are not available for the object type.
	ValidationRules map[string]TaskDefinitionsResponseValidationRule `json:"validationRules"`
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
func (r TaskDefinitionsResponse) RawJSON() string { return r.JSON.raw }
func (r *TaskDefinitionsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskDefinitionsResponseFieldDefinition struct {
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
	TypeConfiguration TaskDefinitionsResponseFieldDefinitionTypeConfiguration `json:"typeConfiguration" api:"required"`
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
func (r TaskDefinitionsResponseFieldDefinition) RawJSON() string { return r.JSON.raw }
func (r *TaskDefinitionsResponseFieldDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Type-specific configuration (e.g. select options, currency code). A key the
// field type does not support is absent; a supported key with nothing set is null.
type TaskDefinitionsResponseFieldDefinitionTypeConfiguration struct {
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
	Options []TaskDefinitionsResponseFieldDefinitionTypeConfigurationOption `json:"options"`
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
func (r TaskDefinitionsResponseFieldDefinitionTypeConfiguration) RawJSON() string { return r.JSON.raw }
func (r *TaskDefinitionsResponseFieldDefinitionTypeConfiguration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskDefinitionsResponseFieldDefinitionTypeConfigurationOption struct {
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
func (r TaskDefinitionsResponseFieldDefinitionTypeConfigurationOption) RawJSON() string {
	return r.JSON.raw
}
func (r *TaskDefinitionsResponseFieldDefinitionTypeConfigurationOption) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskDefinitionsResponseRelationshipDefinition struct {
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
	Directions TaskDefinitionsResponseRelationshipDefinitionDirections `json:"directions"`
	// Whether synced emails and meetings of the linked contacts, or of the linked
	// accounts' contacts, also show on the custom object's records. Present only on a
	// relationship between a custom object type and `$contact` or `$account`.
	ForwardSyncedActivity bool `json:"forwardSyncedActivity"`
	// Key of the relationship group this relationship belongs to, as listed under
	// `relationshipGroupDefinitions`. Absent when the relationship is not in a group.
	GroupKey string `json:"groupKey"`
	// How the same relationship reads from the related object type.
	Inverse TaskDefinitionsResponseRelationshipDefinitionInverse `json:"inverse"`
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
func (r TaskDefinitionsResponseRelationshipDefinition) RawJSON() string { return r.JSON.raw }
func (r *TaskDefinitionsResponseRelationshipDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional metadata for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type TaskDefinitionsResponseRelationshipDefinitionDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination TaskDefinitionsResponseRelationshipDefinitionDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource TaskDefinitionsResponseRelationshipDefinitionDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TaskDefinitionsResponseRelationshipDefinitionDirections) RawJSON() string { return r.JSON.raw }
func (r *TaskDefinitionsResponseRelationshipDefinitionDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type TaskDefinitionsResponseRelationshipDefinitionDirectionsAsDestination struct {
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
func (r TaskDefinitionsResponseRelationshipDefinitionDirectionsAsDestination) RawJSON() string {
	return r.JSON.raw
}
func (r *TaskDefinitionsResponseRelationshipDefinitionDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type TaskDefinitionsResponseRelationshipDefinitionDirectionsAsSource struct {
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
func (r TaskDefinitionsResponseRelationshipDefinitionDirectionsAsSource) RawJSON() string {
	return r.JSON.raw
}
func (r *TaskDefinitionsResponseRelationshipDefinitionDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How the same relationship reads from the related object type.
type TaskDefinitionsResponseRelationshipDefinitionInverse struct {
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
func (r TaskDefinitionsResponseRelationshipDefinitionInverse) RawJSON() string { return r.JSON.raw }
func (r *TaskDefinitionsResponseRelationshipDefinitionInverse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskDefinitionsResponseRelationshipGroupDefinition struct {
	// Unique identifier of the relationship group.
	ID string `json:"id" api:"required"`
	// Whether the relationship group is archived.
	Archived bool `json:"archived" api:"required"`
	// When the relationship group was archived, or null if active.
	ArchivedAt time.Time `json:"archivedAt" api:"required" format:"date-time"`
	// How the same group reads from the related object type.
	Inverse TaskDefinitionsResponseRelationshipGroupDefinitionInverse `json:"inverse" api:"required"`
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
func (r TaskDefinitionsResponseRelationshipGroupDefinition) RawJSON() string { return r.JSON.raw }
func (r *TaskDefinitionsResponseRelationshipGroupDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How the same group reads from the related object type.
type TaskDefinitionsResponseRelationshipGroupDefinitionInverse struct {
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
func (r TaskDefinitionsResponseRelationshipGroupDefinitionInverse) RawJSON() string {
	return r.JSON.raw
}
func (r *TaskDefinitionsResponseRelationshipGroupDefinitionInverse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskDefinitionsResponseValidationRule struct {
	// Name of the rule, shown when a write breaks it.
	Name string `json:"name" api:"required"`
	// What a record the rule applies to must meet.
	Require []TaskDefinitionsResponseValidationRuleRequire `json:"require" api:"required"`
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
func (r TaskDefinitionsResponseValidationRule) RawJSON() string { return r.JSON.raw }
func (r *TaskDefinitionsResponseValidationRule) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskDefinitionsResponseValidationRuleRequire struct {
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
func (r TaskDefinitionsResponseValidationRuleRequire) RawJSON() string { return r.JSON.raw }
func (r *TaskDefinitionsResponseValidationRuleRequire) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskDeleteResponse struct {
	// Unique identifier for the entity.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp of when the entity was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Map of field names to their typed values. System fields are prefixed with `$`
	// (e.g. `$name`, `$email`); custom attributes use their bare slug.
	Fields map[string]TaskDeleteResponseField `json:"fields" api:"required"`
	// URL to view the entity in the Lightfield web app, or null.
	HTTPLink string `json:"httpLink" api:"required"`
	// Map of relationship names to their associated entities. System relationships are
	// prefixed with `$` (e.g. `$owner`, `$contact`). A self-referential relationship
	// keeps its merged values and includes optional directional values. List filters
	// select the current record's role with `:asSource` or `:asDestination`, for
	// example `?parent:asSource[contains]=account_id`.
	Relationships map[string]TaskDeleteResponseRelationship `json:"relationships" api:"required"`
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
func (r TaskDeleteResponse) RawJSON() string { return r.JSON.raw }
func (r *TaskDeleteResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskDeleteResponseField struct {
	// The field value, or null if unset.
	Value TaskDeleteResponseFieldValueUnion `json:"value" api:"required"`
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
func (r TaskDeleteResponseField) RawJSON() string { return r.JSON.raw }
func (r *TaskDeleteResponseField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TaskDeleteResponseFieldValueUnion contains all possible properties and values
// from [string], [float64], [bool], [[]string],
// [TaskDeleteResponseFieldValueAddress], [TaskDeleteResponseFieldValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type TaskDeleteResponseFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [TaskDeleteResponseFieldValueAddress].
	City string `json:"city"`
	// This field is from variant [TaskDeleteResponseFieldValueAddress].
	Country string `json:"country"`
	// This field is from variant [TaskDeleteResponseFieldValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [TaskDeleteResponseFieldValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [TaskDeleteResponseFieldValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [TaskDeleteResponseFieldValueAddress].
	State string `json:"state"`
	// This field is from variant [TaskDeleteResponseFieldValueAddress].
	Street string `json:"street"`
	// This field is from variant [TaskDeleteResponseFieldValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [TaskDeleteResponseFieldValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [TaskDeleteResponseFieldValueFullName].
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

func (u TaskDeleteResponseFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TaskDeleteResponseFieldValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TaskDeleteResponseFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TaskDeleteResponseFieldValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TaskDeleteResponseFieldValueUnion) AsAddress() (v TaskDeleteResponseFieldValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TaskDeleteResponseFieldValueUnion) AsFullName() (v TaskDeleteResponseFieldValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TaskDeleteResponseFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *TaskDeleteResponseFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskDeleteResponseFieldValueAddress struct {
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
func (r TaskDeleteResponseFieldValueAddress) RawJSON() string { return r.JSON.raw }
func (r *TaskDeleteResponseFieldValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskDeleteResponseFieldValueFullName struct {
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
func (r TaskDeleteResponseFieldValueFullName) RawJSON() string { return r.JSON.raw }
func (r *TaskDeleteResponseFieldValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskDeleteResponseRelationship struct {
	// Whether the relationship is `has_one` or `has_many`.
	Cardinality string `json:"cardinality" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// IDs of the related entities.
	Values []string `json:"values" api:"required"`
	// Directional values for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions TaskDeleteResponseRelationshipDirections `json:"directions"`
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
func (r TaskDeleteResponseRelationship) RawJSON() string { return r.JSON.raw }
func (r *TaskDeleteResponseRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional values for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type TaskDeleteResponseRelationshipDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination TaskDeleteResponseRelationshipDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource TaskDeleteResponseRelationshipDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TaskDeleteResponseRelationshipDirections) RawJSON() string { return r.JSON.raw }
func (r *TaskDeleteResponseRelationshipDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type TaskDeleteResponseRelationshipDirectionsAsDestination struct {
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
func (r TaskDeleteResponseRelationshipDirectionsAsDestination) RawJSON() string { return r.JSON.raw }
func (r *TaskDeleteResponseRelationshipDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type TaskDeleteResponseRelationshipDirectionsAsSource struct {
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
func (r TaskDeleteResponseRelationshipDirectionsAsSource) RawJSON() string { return r.JSON.raw }
func (r *TaskDeleteResponseRelationshipDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskListResponse struct {
	// Array of entity objects for the current page.
	Data []TaskListResponseData `json:"data" api:"required"`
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
func (r TaskListResponse) RawJSON() string { return r.JSON.raw }
func (r *TaskListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskListResponseData struct {
	// Unique identifier for the entity.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp of when the entity was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Map of field names to their typed values. System fields are prefixed with `$`
	// (e.g. `$name`, `$email`); custom attributes use their bare slug.
	Fields map[string]TaskListResponseDataField `json:"fields" api:"required"`
	// URL to view the entity in the Lightfield web app, or null.
	HTTPLink string `json:"httpLink" api:"required"`
	// Map of relationship names to their associated entities. System relationships are
	// prefixed with `$` (e.g. `$owner`, `$contact`). A self-referential relationship
	// keeps its merged values and includes optional directional values. List filters
	// select the current record's role with `:asSource` or `:asDestination`, for
	// example `?parent:asSource[contains]=account_id`.
	Relationships map[string]TaskListResponseDataRelationship `json:"relationships" api:"required"`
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
func (r TaskListResponseData) RawJSON() string { return r.JSON.raw }
func (r *TaskListResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskListResponseDataField struct {
	// The field value, or null if unset.
	Value TaskListResponseDataFieldValueUnion `json:"value" api:"required"`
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
func (r TaskListResponseDataField) RawJSON() string { return r.JSON.raw }
func (r *TaskListResponseDataField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TaskListResponseDataFieldValueUnion contains all possible properties and values
// from [string], [float64], [bool], [[]string],
// [TaskListResponseDataFieldValueAddress],
// [TaskListResponseDataFieldValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type TaskListResponseDataFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [TaskListResponseDataFieldValueAddress].
	City string `json:"city"`
	// This field is from variant [TaskListResponseDataFieldValueAddress].
	Country string `json:"country"`
	// This field is from variant [TaskListResponseDataFieldValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [TaskListResponseDataFieldValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [TaskListResponseDataFieldValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [TaskListResponseDataFieldValueAddress].
	State string `json:"state"`
	// This field is from variant [TaskListResponseDataFieldValueAddress].
	Street string `json:"street"`
	// This field is from variant [TaskListResponseDataFieldValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [TaskListResponseDataFieldValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [TaskListResponseDataFieldValueFullName].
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

func (u TaskListResponseDataFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TaskListResponseDataFieldValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TaskListResponseDataFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TaskListResponseDataFieldValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TaskListResponseDataFieldValueUnion) AsAddress() (v TaskListResponseDataFieldValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TaskListResponseDataFieldValueUnion) AsFullName() (v TaskListResponseDataFieldValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TaskListResponseDataFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *TaskListResponseDataFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskListResponseDataFieldValueAddress struct {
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
func (r TaskListResponseDataFieldValueAddress) RawJSON() string { return r.JSON.raw }
func (r *TaskListResponseDataFieldValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskListResponseDataFieldValueFullName struct {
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
func (r TaskListResponseDataFieldValueFullName) RawJSON() string { return r.JSON.raw }
func (r *TaskListResponseDataFieldValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskListResponseDataRelationship struct {
	// Whether the relationship is `has_one` or `has_many`.
	Cardinality string `json:"cardinality" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// IDs of the related entities.
	Values []string `json:"values" api:"required"`
	// Directional values for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions TaskListResponseDataRelationshipDirections `json:"directions"`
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
func (r TaskListResponseDataRelationship) RawJSON() string { return r.JSON.raw }
func (r *TaskListResponseDataRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional values for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type TaskListResponseDataRelationshipDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination TaskListResponseDataRelationshipDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource TaskListResponseDataRelationshipDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TaskListResponseDataRelationshipDirections) RawJSON() string { return r.JSON.raw }
func (r *TaskListResponseDataRelationshipDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type TaskListResponseDataRelationshipDirectionsAsDestination struct {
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
func (r TaskListResponseDataRelationshipDirectionsAsDestination) RawJSON() string { return r.JSON.raw }
func (r *TaskListResponseDataRelationshipDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type TaskListResponseDataRelationshipDirectionsAsSource struct {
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
func (r TaskListResponseDataRelationshipDirectionsAsSource) RawJSON() string { return r.JSON.raw }
func (r *TaskListResponseDataRelationshipDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskRestoreResponse struct {
	// Unique identifier for the entity.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp of when the entity was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Map of field names to their typed values. System fields are prefixed with `$`
	// (e.g. `$name`, `$email`); custom attributes use their bare slug.
	Fields map[string]TaskRestoreResponseField `json:"fields" api:"required"`
	// URL to view the entity in the Lightfield web app, or null.
	HTTPLink string `json:"httpLink" api:"required"`
	// Map of relationship names to their associated entities. System relationships are
	// prefixed with `$` (e.g. `$owner`, `$contact`). A self-referential relationship
	// keeps its merged values and includes optional directional values. List filters
	// select the current record's role with `:asSource` or `:asDestination`, for
	// example `?parent:asSource[contains]=account_id`.
	Relationships map[string]TaskRestoreResponseRelationship `json:"relationships" api:"required"`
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
func (r TaskRestoreResponse) RawJSON() string { return r.JSON.raw }
func (r *TaskRestoreResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskRestoreResponseField struct {
	// The field value, or null if unset.
	Value TaskRestoreResponseFieldValueUnion `json:"value" api:"required"`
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
func (r TaskRestoreResponseField) RawJSON() string { return r.JSON.raw }
func (r *TaskRestoreResponseField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TaskRestoreResponseFieldValueUnion contains all possible properties and values
// from [string], [float64], [bool], [[]string],
// [TaskRestoreResponseFieldValueAddress], [TaskRestoreResponseFieldValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type TaskRestoreResponseFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [TaskRestoreResponseFieldValueAddress].
	City string `json:"city"`
	// This field is from variant [TaskRestoreResponseFieldValueAddress].
	Country string `json:"country"`
	// This field is from variant [TaskRestoreResponseFieldValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [TaskRestoreResponseFieldValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [TaskRestoreResponseFieldValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [TaskRestoreResponseFieldValueAddress].
	State string `json:"state"`
	// This field is from variant [TaskRestoreResponseFieldValueAddress].
	Street string `json:"street"`
	// This field is from variant [TaskRestoreResponseFieldValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [TaskRestoreResponseFieldValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [TaskRestoreResponseFieldValueFullName].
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

func (u TaskRestoreResponseFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TaskRestoreResponseFieldValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TaskRestoreResponseFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TaskRestoreResponseFieldValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TaskRestoreResponseFieldValueUnion) AsAddress() (v TaskRestoreResponseFieldValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TaskRestoreResponseFieldValueUnion) AsFullName() (v TaskRestoreResponseFieldValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TaskRestoreResponseFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *TaskRestoreResponseFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskRestoreResponseFieldValueAddress struct {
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
func (r TaskRestoreResponseFieldValueAddress) RawJSON() string { return r.JSON.raw }
func (r *TaskRestoreResponseFieldValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskRestoreResponseFieldValueFullName struct {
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
func (r TaskRestoreResponseFieldValueFullName) RawJSON() string { return r.JSON.raw }
func (r *TaskRestoreResponseFieldValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskRestoreResponseRelationship struct {
	// Whether the relationship is `has_one` or `has_many`.
	Cardinality string `json:"cardinality" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// IDs of the related entities.
	Values []string `json:"values" api:"required"`
	// Directional values for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions TaskRestoreResponseRelationshipDirections `json:"directions"`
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
func (r TaskRestoreResponseRelationship) RawJSON() string { return r.JSON.raw }
func (r *TaskRestoreResponseRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional values for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type TaskRestoreResponseRelationshipDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination TaskRestoreResponseRelationshipDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource TaskRestoreResponseRelationshipDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TaskRestoreResponseRelationshipDirections) RawJSON() string { return r.JSON.raw }
func (r *TaskRestoreResponseRelationshipDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type TaskRestoreResponseRelationshipDirectionsAsDestination struct {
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
func (r TaskRestoreResponseRelationshipDirectionsAsDestination) RawJSON() string { return r.JSON.raw }
func (r *TaskRestoreResponseRelationshipDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type TaskRestoreResponseRelationshipDirectionsAsSource struct {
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
func (r TaskRestoreResponseRelationshipDirectionsAsSource) RawJSON() string { return r.JSON.raw }
func (r *TaskRestoreResponseRelationshipDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskRetrieveResponse struct {
	// Unique identifier for the entity.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp of when the entity was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Map of field names to their typed values. System fields are prefixed with `$`
	// (e.g. `$name`, `$email`); custom attributes use their bare slug.
	Fields map[string]TaskRetrieveResponseField `json:"fields" api:"required"`
	// URL to view the entity in the Lightfield web app, or null.
	HTTPLink string `json:"httpLink" api:"required"`
	// Map of relationship names to their associated entities. System relationships are
	// prefixed with `$` (e.g. `$owner`, `$contact`). A self-referential relationship
	// keeps its merged values and includes optional directional values. List filters
	// select the current record's role with `:asSource` or `:asDestination`, for
	// example `?parent:asSource[contains]=account_id`.
	Relationships map[string]TaskRetrieveResponseRelationship `json:"relationships" api:"required"`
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
func (r TaskRetrieveResponse) RawJSON() string { return r.JSON.raw }
func (r *TaskRetrieveResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskRetrieveResponseField struct {
	// The field value, or null if unset.
	Value TaskRetrieveResponseFieldValueUnion `json:"value" api:"required"`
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
func (r TaskRetrieveResponseField) RawJSON() string { return r.JSON.raw }
func (r *TaskRetrieveResponseField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TaskRetrieveResponseFieldValueUnion contains all possible properties and values
// from [string], [float64], [bool], [[]string],
// [TaskRetrieveResponseFieldValueAddress],
// [TaskRetrieveResponseFieldValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type TaskRetrieveResponseFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [TaskRetrieveResponseFieldValueAddress].
	City string `json:"city"`
	// This field is from variant [TaskRetrieveResponseFieldValueAddress].
	Country string `json:"country"`
	// This field is from variant [TaskRetrieveResponseFieldValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [TaskRetrieveResponseFieldValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [TaskRetrieveResponseFieldValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [TaskRetrieveResponseFieldValueAddress].
	State string `json:"state"`
	// This field is from variant [TaskRetrieveResponseFieldValueAddress].
	Street string `json:"street"`
	// This field is from variant [TaskRetrieveResponseFieldValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [TaskRetrieveResponseFieldValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [TaskRetrieveResponseFieldValueFullName].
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

func (u TaskRetrieveResponseFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TaskRetrieveResponseFieldValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TaskRetrieveResponseFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TaskRetrieveResponseFieldValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TaskRetrieveResponseFieldValueUnion) AsAddress() (v TaskRetrieveResponseFieldValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TaskRetrieveResponseFieldValueUnion) AsFullName() (v TaskRetrieveResponseFieldValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TaskRetrieveResponseFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *TaskRetrieveResponseFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskRetrieveResponseFieldValueAddress struct {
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
func (r TaskRetrieveResponseFieldValueAddress) RawJSON() string { return r.JSON.raw }
func (r *TaskRetrieveResponseFieldValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskRetrieveResponseFieldValueFullName struct {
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
func (r TaskRetrieveResponseFieldValueFullName) RawJSON() string { return r.JSON.raw }
func (r *TaskRetrieveResponseFieldValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskRetrieveResponseRelationship struct {
	// Whether the relationship is `has_one` or `has_many`.
	Cardinality string `json:"cardinality" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// IDs of the related entities.
	Values []string `json:"values" api:"required"`
	// Directional values for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions TaskRetrieveResponseRelationshipDirections `json:"directions"`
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
func (r TaskRetrieveResponseRelationship) RawJSON() string { return r.JSON.raw }
func (r *TaskRetrieveResponseRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional values for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type TaskRetrieveResponseRelationshipDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination TaskRetrieveResponseRelationshipDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource TaskRetrieveResponseRelationshipDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TaskRetrieveResponseRelationshipDirections) RawJSON() string { return r.JSON.raw }
func (r *TaskRetrieveResponseRelationshipDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type TaskRetrieveResponseRelationshipDirectionsAsDestination struct {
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
func (r TaskRetrieveResponseRelationshipDirectionsAsDestination) RawJSON() string { return r.JSON.raw }
func (r *TaskRetrieveResponseRelationshipDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type TaskRetrieveResponseRelationshipDirectionsAsSource struct {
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
func (r TaskRetrieveResponseRelationshipDirectionsAsSource) RawJSON() string { return r.JSON.raw }
func (r *TaskRetrieveResponseRelationshipDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskUpdateResponse struct {
	// Unique identifier for the entity.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp of when the entity was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Map of field names to their typed values. System fields are prefixed with `$`
	// (e.g. `$name`, `$email`); custom attributes use their bare slug.
	Fields map[string]TaskUpdateResponseField `json:"fields" api:"required"`
	// URL to view the entity in the Lightfield web app, or null.
	HTTPLink string `json:"httpLink" api:"required"`
	// Map of relationship names to their associated entities. System relationships are
	// prefixed with `$` (e.g. `$owner`, `$contact`). A self-referential relationship
	// keeps its merged values and includes optional directional values. List filters
	// select the current record's role with `:asSource` or `:asDestination`, for
	// example `?parent:asSource[contains]=account_id`.
	Relationships map[string]TaskUpdateResponseRelationship `json:"relationships" api:"required"`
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
func (r TaskUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *TaskUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskUpdateResponseField struct {
	// The field value, or null if unset.
	Value TaskUpdateResponseFieldValueUnion `json:"value" api:"required"`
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
func (r TaskUpdateResponseField) RawJSON() string { return r.JSON.raw }
func (r *TaskUpdateResponseField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// TaskUpdateResponseFieldValueUnion contains all possible properties and values
// from [string], [float64], [bool], [[]string],
// [TaskUpdateResponseFieldValueAddress], [TaskUpdateResponseFieldValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type TaskUpdateResponseFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [TaskUpdateResponseFieldValueAddress].
	City string `json:"city"`
	// This field is from variant [TaskUpdateResponseFieldValueAddress].
	Country string `json:"country"`
	// This field is from variant [TaskUpdateResponseFieldValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [TaskUpdateResponseFieldValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [TaskUpdateResponseFieldValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [TaskUpdateResponseFieldValueAddress].
	State string `json:"state"`
	// This field is from variant [TaskUpdateResponseFieldValueAddress].
	Street string `json:"street"`
	// This field is from variant [TaskUpdateResponseFieldValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [TaskUpdateResponseFieldValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [TaskUpdateResponseFieldValueFullName].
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

func (u TaskUpdateResponseFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TaskUpdateResponseFieldValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TaskUpdateResponseFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TaskUpdateResponseFieldValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TaskUpdateResponseFieldValueUnion) AsAddress() (v TaskUpdateResponseFieldValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u TaskUpdateResponseFieldValueUnion) AsFullName() (v TaskUpdateResponseFieldValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u TaskUpdateResponseFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *TaskUpdateResponseFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskUpdateResponseFieldValueAddress struct {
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
func (r TaskUpdateResponseFieldValueAddress) RawJSON() string { return r.JSON.raw }
func (r *TaskUpdateResponseFieldValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskUpdateResponseFieldValueFullName struct {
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
func (r TaskUpdateResponseFieldValueFullName) RawJSON() string { return r.JSON.raw }
func (r *TaskUpdateResponseFieldValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskUpdateResponseRelationship struct {
	// Whether the relationship is `has_one` or `has_many`.
	Cardinality string `json:"cardinality" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// IDs of the related entities.
	Values []string `json:"values" api:"required"`
	// Directional values for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions TaskUpdateResponseRelationshipDirections `json:"directions"`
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
func (r TaskUpdateResponseRelationship) RawJSON() string { return r.JSON.raw }
func (r *TaskUpdateResponseRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional values for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type TaskUpdateResponseRelationshipDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination TaskUpdateResponseRelationshipDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource TaskUpdateResponseRelationshipDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TaskUpdateResponseRelationshipDirections) RawJSON() string { return r.JSON.raw }
func (r *TaskUpdateResponseRelationshipDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type TaskUpdateResponseRelationshipDirectionsAsDestination struct {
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
func (r TaskUpdateResponseRelationshipDirectionsAsDestination) RawJSON() string { return r.JSON.raw }
func (r *TaskUpdateResponseRelationshipDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type TaskUpdateResponseRelationshipDirectionsAsSource struct {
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
func (r TaskUpdateResponseRelationshipDirectionsAsSource) RawJSON() string { return r.JSON.raw }
func (r *TaskUpdateResponseRelationshipDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskNewParams struct {
	// Field values for the new task. Tasks only support the documented system fields,
	// all prefixed with `$` (e.g. `$title`, `$status`). Required: `$title` (string)
	// and `$status` (one of `TODO`, `IN_PROGRESS`, `COMPLETE`, `CANCELLED`). Call the
	// <u>[definitions endpoint](/api/resources/task/methods/definitions)</u> to
	// discover the available fields. See
	// <u>[Fields and relationships](/using-the-api/fields-and-relationships/)</u> for
	// value type details.
	Fields TaskNewParamsFields `json:"fields,omitzero" api:"required"`
	// Relationships to set on the new task. System relationships use a `$` prefix
	// (e.g. `$account`, `$assignedTo`); custom relationships use their bare slug.
	// `$assignedTo` is required. Each value is a single entity ID or an array of IDs.
	// Call the <u>[definitions endpoint](/api/resources/task/methods/definitions)</u>
	// to list available relationship keys.
	Relationships map[string]TaskNewParamsRelationshipUnion `json:"relationships,omitzero" api:"required"`
	paramObj
}

func (r TaskNewParams) MarshalJSON() (data []byte, err error) {
	type shadow TaskNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TaskNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Field values for the new task. Tasks only support the documented system fields,
// all prefixed with `$` (e.g. `$title`, `$status`). Required: `$title` (string)
// and `$status` (one of `TODO`, `IN_PROGRESS`, `COMPLETE`, `CANCELLED`). Call the
// <u>[definitions endpoint](/api/resources/task/methods/definitions)</u> to
// discover the available fields. See
// <u>[Fields and relationships](/using-the-api/fields-and-relationships/)</u> for
// value type details.
//
// The properties Status, Title are required.
type TaskNewParamsFields struct {
	// Task status. One of: `TODO`, `IN_PROGRESS`, `COMPLETE`, `CANCELLED`.
	Status string `json:"$status" api:"required"`
	// Title of the task.
	Title string `json:"$title" api:"required"`
	// Description of the task in markdown format.
	Description param.Opt[string] `json:"$description,omitzero"`
	// Due date as an ISO 8601 datetime string.
	DueAt param.Opt[string] `json:"$dueAt,omitzero"`
	paramObj
}

func (r TaskNewParamsFields) MarshalJSON() (data []byte, err error) {
	type shadow TaskNewParamsFields
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TaskNewParamsFields) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type TaskNewParamsRelationshipUnion struct {
	OfString      param.Opt[string] `json:",omitzero,inline"`
	OfStringArray []string          `json:",omitzero,inline"`
	paramUnion
}

func (u TaskNewParamsRelationshipUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString, u.OfStringArray)
}
func (u *TaskNewParamsRelationshipUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

type TaskUpdateParams struct {
	// Field values to update — only provided fields are modified; omitted fields are
	// left unchanged. Tasks only support the documented system fields, all prefixed
	// with `$` (e.g. `$title`, `$status`). Call the
	// <u>[definitions endpoint](/api/resources/task/methods/definitions)</u> for
	// available fields. See
	// <u>[Fields and relationships](/using-the-api/fields-and-relationships/)</u> for
	// value type details.
	Fields TaskUpdateParamsFields `json:"fields,omitzero"`
	// Relationship operations to apply. System relationships use a `$` prefix (e.g.
	// `$account`, `$assignedTo`). Each value is an operation object with `add`,
	// `remove`, or `replace`.
	Relationships map[string]TaskUpdateParamsRelationship `json:"relationships,omitzero"`
	paramObj
}

func (r TaskUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow TaskUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TaskUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Field values to update — only provided fields are modified; omitted fields are
// left unchanged. Tasks only support the documented system fields, all prefixed
// with `$` (e.g. `$title`, `$status`). Call the
// <u>[definitions endpoint](/api/resources/task/methods/definitions)</u> for
// available fields. See
// <u>[Fields and relationships](/using-the-api/fields-and-relationships/)</u> for
// value type details.
type TaskUpdateParamsFields struct {
	// Description of the task in markdown format.
	Description param.Opt[string] `json:"$description,omitzero"`
	// Due date as an ISO 8601 datetime string.
	DueAt param.Opt[string] `json:"$dueAt,omitzero"`
	// Task status. One of: `TODO`, `IN_PROGRESS`, `COMPLETE`, `CANCELLED`.
	Status param.Opt[string] `json:"$status,omitzero"`
	// Title of the task.
	Title param.Opt[string] `json:"$title,omitzero"`
	paramObj
}

func (r TaskUpdateParamsFields) MarshalJSON() (data []byte, err error) {
	type shadow TaskUpdateParamsFields
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TaskUpdateParamsFields) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An operation to modify a relationship. Provide one of `add`, `remove`, or
// `replace`.
type TaskUpdateParamsRelationship struct {
	// The entity ID to set as the relationship replacement, or null to clear supported
	// relationships.
	Replace param.Opt[string] `json:"replace,omitzero"`
	// Entity ID(s) to add to the relationship.
	Add TaskUpdateParamsRelationshipAddUnion `json:"add,omitzero"`
	// Entity ID(s) to remove from the relationship.
	Remove TaskUpdateParamsRelationshipRemoveUnion `json:"remove,omitzero"`
	paramObj
}

func (r TaskUpdateParamsRelationship) MarshalJSON() (data []byte, err error) {
	type shadow TaskUpdateParamsRelationship
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TaskUpdateParamsRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type TaskUpdateParamsRelationshipAddUnion struct {
	OfString      param.Opt[string] `json:",omitzero,inline"`
	OfStringArray []string          `json:",omitzero,inline"`
	paramUnion
}

func (u TaskUpdateParamsRelationshipAddUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString, u.OfStringArray)
}
func (u *TaskUpdateParamsRelationshipAddUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type TaskUpdateParamsRelationshipRemoveUnion struct {
	OfString      param.Opt[string] `json:",omitzero,inline"`
	OfStringArray []string          `json:",omitzero,inline"`
	paramUnion
}

func (u TaskUpdateParamsRelationshipRemoveUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString, u.OfStringArray)
}
func (u *TaskUpdateParamsRelationshipRemoveUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

type TaskListParams struct {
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
	Sort TaskListParamsSort `query:"sort,omitzero" json:"-"`
	// Which records to return by trash state. Defaults to "active". Use "trashed" to
	// list records currently in the trash; this additionally requires this resource's
	// `restore` scope.
	//
	// Any of "active", "trashed".
	Status TaskListParamsStatus `query:"status,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [TaskListParams]'s query parameters as `url.Values`.
func (r TaskListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Result order: `$createdAt` or `$updatedAt`, oldest first, or prefixed with `-`
// for newest first. Defaults to `-$createdAt`. Use `$updatedAt` to process changes
// oldest first.
type TaskListParamsSort string

const (
	TaskListParamsSortCreatedAt      TaskListParamsSort = "$createdAt"
	TaskListParamsSortMinusCreatedAt TaskListParamsSort = "-$createdAt"
	TaskListParamsSortUpdatedAt      TaskListParamsSort = "$updatedAt"
	TaskListParamsSortMinusUpdatedAt TaskListParamsSort = "-$updatedAt"
)

// Which records to return by trash state. Defaults to "active". Use "trashed" to
// list records currently in the trash; this additionally requires this resource's
// `restore` scope.
type TaskListParamsStatus string

const (
	TaskListParamsStatusActive  TaskListParamsStatus = "active"
	TaskListParamsStatusTrashed TaskListParamsStatus = "trashed"
)

type TaskDeleteParams struct {
	Body TaskDeleteParamsBody
	paramObj
}

func (r TaskDeleteParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.Body)
}
func (r *TaskDeleteParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskDeleteParamsBody struct {
	paramObj
}

func (r TaskDeleteParamsBody) MarshalJSON() (data []byte, err error) {
	type shadow TaskDeleteParamsBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TaskDeleteParamsBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskDefinitionsParams struct {
	// Include archived field and relationship definitions, and those of an archived
	// custom object type or whose other end is one. Defaults to false.
	IncludeArchived param.Opt[bool] `query:"includeArchived,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [TaskDefinitionsParams]'s query parameters as `url.Values`.
func (r TaskDefinitionsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type TaskRestoreParams struct {
	Body TaskRestoreParamsBody
	paramObj
}

func (r TaskRestoreParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.Body)
}
func (r *TaskRestoreParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TaskRestoreParamsBody struct {
	paramObj
}

func (r TaskRestoreParamsBody) MarshalJSON() (data []byte, err error) {
	type shadow TaskRestoreParamsBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TaskRestoreParamsBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
