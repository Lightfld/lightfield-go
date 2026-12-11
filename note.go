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

// Notes represent free-form text records in Lightfield. Each note can be
// associated with zero or more accounts, opportunities, and contacts.
//
// NoteService contains methods and other services that help with interacting with
// the Lightfield API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewNoteService] method instead.
type NoteService struct {
	Options []option.RequestOption
}

// NewNoteService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewNoteService(opts ...option.RequestOption) (r NoteService) {
	r = NoteService{}
	r.Options = opts
	return
}

// Creates a new note record.
//
// The note author is automatically set to the API key owner.
//
// Supports idempotency via the `Idempotency-Key` header.
//
// **[Required scope](/using-the-api/scopes/):** `notes:create`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *NoteService) New(ctx context.Context, body NoteNewParams, opts ...option.RequestOption) (res *NoteCreateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/notes"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieves a single note by its ID. A note attached to a meeting you cannot fully
// see is not found, unless you created the note.
//
// **[Required scope](/using-the-api/scopes/):** `notes:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Read
func (r *NoteService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *NoteRetrieveResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/notes/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Updates an existing note by ID. Only included fields and relationships are
// modified. A note attached to a meeting you cannot fully see is not found, unless
// you created the note.
//
// `$account`, `$opportunity`, `$contact`, and `$meeting` relationships can be
// modified via `add` and/or `remove` operations (combined in one call or
// separately).
//
// Supports idempotency via the `Idempotency-Key` header.
//
// **[Required scope](/using-the-api/scopes/):** `notes:update`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *NoteService) Update(ctx context.Context, id string, body NoteUpdateParams, opts ...option.RequestOption) (res *NoteUpdateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/notes/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Returns a paginated list of notes. A note attached to a meeting you cannot fully
// see is left out, unless you created the note. Results are sorted by when the
// record was created in Lightfield (`createdAt`), newest first, unless you set
// `sort`; sort by `$updatedAt` to poll for changes. Filter with
// `field[operator]=value` parameters, which must all match, or with a JSON
// `filter` for `or` logic and nested groups. Use `fields` to return only the
// fields you need, which makes large pulls much smaller. Use `offset` and `limit`
// to paginate through results. Pass `status=trashed` to list notes currently in
// the trash instead of live records. Listing trashed records additionally requires
// the `notes:restore` scope. See
// <u>[List endpoints](/using-the-api/list-endpoints/)</u> for more information
// about pagination.
//
// **[Required scope](/using-the-api/scopes/):** `notes:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Search
func (r *NoteService) List(ctx context.Context, query NoteListParams, opts ...option.RequestOption) (res *NoteListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/notes"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Moves a note to the trash. The note is soft-deleted and may be restored from the
// Lightfield UI. A note attached to a meeting you cannot fully see is not found,
// unless you created the note.
//
// Calling delete on an already-trashed note is a no-op and returns the existing
// record.
//
// **[Required scope](/using-the-api/scopes/):** `notes:delete`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *NoteService) Delete(ctx context.Context, id string, body NoteDeleteParams, opts ...option.RequestOption) (res *NoteDeleteResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/notes/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, body, &res, opts...)
	return res, err
}

// Returns the schema for the field and relationship definitions available on
// notes. Useful for understanding the shape of note data before creating or
// updating records. See
// <u>[Fields and relationships](/using-the-api/fields-and-relationships/)</u> for
// more details.
//
// **[Required scope](/using-the-api/scopes/):** `notes:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Read
func (r *NoteService) Definitions(ctx context.Context, query NoteDefinitionsParams, opts ...option.RequestOption) (res *NoteDefinitionsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/notes/definitions"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Restores a trashed note, bringing it back to active. Find trashed notes via
// `GET /v1/notes?status=trashed`.
//
// Calling restore on a note that is not trashed is a no-op and returns the
// existing record.
//
// A note attached to a meeting you cannot fully see is not found, unless you
// created the note.
//
// **[Required scope](/using-the-api/scopes/):** `notes:restore`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *NoteService) Restore(ctx context.Context, id string, body NoteRestoreParams, opts ...option.RequestOption) (res *NoteRestoreResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/notes/%s/restore", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

type NoteCreateResponse struct {
	// Unique identifier for the entity.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp of when the entity was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Map of field names to their typed values. System fields are prefixed with `$`
	// (e.g. `$name`, `$email`); custom attributes use their bare slug.
	Fields map[string]NoteCreateResponseField `json:"fields" api:"required"`
	// URL to view the entity in the Lightfield web app, or null.
	HTTPLink string `json:"httpLink" api:"required"`
	// Map of relationship names to their associated entities. System relationships are
	// prefixed with `$` (e.g. `$owner`, `$contact`). A self-referential relationship
	// keeps its merged values and includes optional directional values. List filters
	// select the current record's role with `:asSource` or `:asDestination`, for
	// example `?parent:asSource[contains]=account_id`.
	Relationships map[string]NoteCreateResponseRelationship `json:"relationships" api:"required"`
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
func (r NoteCreateResponse) RawJSON() string { return r.JSON.raw }
func (r *NoteCreateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteCreateResponseField struct {
	// The field value, or null if unset.
	Value NoteCreateResponseFieldValueUnion `json:"value" api:"required"`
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
func (r NoteCreateResponseField) RawJSON() string { return r.JSON.raw }
func (r *NoteCreateResponseField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// NoteCreateResponseFieldValueUnion contains all possible properties and values
// from [string], [float64], [bool], [[]string],
// [NoteCreateResponseFieldValueAddress], [NoteCreateResponseFieldValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type NoteCreateResponseFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [NoteCreateResponseFieldValueAddress].
	City string `json:"city"`
	// This field is from variant [NoteCreateResponseFieldValueAddress].
	Country string `json:"country"`
	// This field is from variant [NoteCreateResponseFieldValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [NoteCreateResponseFieldValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [NoteCreateResponseFieldValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [NoteCreateResponseFieldValueAddress].
	State string `json:"state"`
	// This field is from variant [NoteCreateResponseFieldValueAddress].
	Street string `json:"street"`
	// This field is from variant [NoteCreateResponseFieldValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [NoteCreateResponseFieldValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [NoteCreateResponseFieldValueFullName].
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

func (u NoteCreateResponseFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u NoteCreateResponseFieldValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u NoteCreateResponseFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u NoteCreateResponseFieldValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u NoteCreateResponseFieldValueUnion) AsAddress() (v NoteCreateResponseFieldValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u NoteCreateResponseFieldValueUnion) AsFullName() (v NoteCreateResponseFieldValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u NoteCreateResponseFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *NoteCreateResponseFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteCreateResponseFieldValueAddress struct {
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
func (r NoteCreateResponseFieldValueAddress) RawJSON() string { return r.JSON.raw }
func (r *NoteCreateResponseFieldValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteCreateResponseFieldValueFullName struct {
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
func (r NoteCreateResponseFieldValueFullName) RawJSON() string { return r.JSON.raw }
func (r *NoteCreateResponseFieldValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteCreateResponseRelationship struct {
	// Whether the relationship is `has_one` or `has_many`.
	Cardinality string `json:"cardinality" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// IDs of the related entities.
	Values []string `json:"values" api:"required"`
	// Directional values for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions NoteCreateResponseRelationshipDirections `json:"directions"`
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
func (r NoteCreateResponseRelationship) RawJSON() string { return r.JSON.raw }
func (r *NoteCreateResponseRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional values for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type NoteCreateResponseRelationshipDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination NoteCreateResponseRelationshipDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource NoteCreateResponseRelationshipDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NoteCreateResponseRelationshipDirections) RawJSON() string { return r.JSON.raw }
func (r *NoteCreateResponseRelationshipDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type NoteCreateResponseRelationshipDirectionsAsDestination struct {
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
func (r NoteCreateResponseRelationshipDirectionsAsDestination) RawJSON() string { return r.JSON.raw }
func (r *NoteCreateResponseRelationshipDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type NoteCreateResponseRelationshipDirectionsAsSource struct {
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
func (r NoteCreateResponseRelationshipDirectionsAsSource) RawJSON() string { return r.JSON.raw }
func (r *NoteCreateResponseRelationshipDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteDefinitionsResponse struct {
	// Map of field keys to their definitions, including both system and custom fields.
	FieldDefinitions map[string]NoteDefinitionsResponseFieldDefinition `json:"fieldDefinitions" api:"required"`
	// The object type these definitions belong to (e.g. `account`).
	ObjectType string `json:"objectType" api:"required"`
	// Map of relationship keys to their definitions. Self-referential relationships
	// include optional directional metadata on the bare definition.
	RelationshipDefinitions map[string]NoteDefinitionsResponseRelationshipDefinition `json:"relationshipDefinitions" api:"required"`
	// Map of relationship group keys to their definitions. A group collects
	// relationships between the same two object types, such as the roles a contact can
	// hold on an opportunity. Relationships name their group with `groupKey`.
	RelationshipGroupDefinitions map[string]NoteDefinitionsResponseRelationshipGroupDefinition `json:"relationshipGroupDefinitions" api:"required"`
	// Map of rule keys to the validation rules records of this object type must meet.
	// Required fields are listed as `required` on the field instead. Absent when
	// validation rules are not available for the object type.
	ValidationRules map[string]NoteDefinitionsResponseValidationRule `json:"validationRules"`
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
func (r NoteDefinitionsResponse) RawJSON() string { return r.JSON.raw }
func (r *NoteDefinitionsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteDefinitionsResponseFieldDefinition struct {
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
	TypeConfiguration NoteDefinitionsResponseFieldDefinitionTypeConfiguration `json:"typeConfiguration" api:"required"`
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
func (r NoteDefinitionsResponseFieldDefinition) RawJSON() string { return r.JSON.raw }
func (r *NoteDefinitionsResponseFieldDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Type-specific configuration (e.g. select options, currency code). A key the
// field type does not support is absent; a supported key with nothing set is null.
type NoteDefinitionsResponseFieldDefinitionTypeConfiguration struct {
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
	Options []NoteDefinitionsResponseFieldDefinitionTypeConfigurationOption `json:"options"`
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
func (r NoteDefinitionsResponseFieldDefinitionTypeConfiguration) RawJSON() string { return r.JSON.raw }
func (r *NoteDefinitionsResponseFieldDefinitionTypeConfiguration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteDefinitionsResponseFieldDefinitionTypeConfigurationOption struct {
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
func (r NoteDefinitionsResponseFieldDefinitionTypeConfigurationOption) RawJSON() string {
	return r.JSON.raw
}
func (r *NoteDefinitionsResponseFieldDefinitionTypeConfigurationOption) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteDefinitionsResponseRelationshipDefinition struct {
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
	Directions NoteDefinitionsResponseRelationshipDefinitionDirections `json:"directions"`
	// Whether synced emails and meetings of the linked contacts, or of the linked
	// accounts' contacts, also show on the custom object's records. Present only on a
	// relationship between a custom object type and `$contact` or `$account`.
	ForwardSyncedActivity bool `json:"forwardSyncedActivity"`
	// Key of the relationship group this relationship belongs to, as listed under
	// `relationshipGroupDefinitions`. Absent when the relationship is not in a group.
	GroupKey string `json:"groupKey"`
	// How the same relationship reads from the related object type.
	Inverse NoteDefinitionsResponseRelationshipDefinitionInverse `json:"inverse"`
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
func (r NoteDefinitionsResponseRelationshipDefinition) RawJSON() string { return r.JSON.raw }
func (r *NoteDefinitionsResponseRelationshipDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional metadata for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type NoteDefinitionsResponseRelationshipDefinitionDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination NoteDefinitionsResponseRelationshipDefinitionDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource NoteDefinitionsResponseRelationshipDefinitionDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NoteDefinitionsResponseRelationshipDefinitionDirections) RawJSON() string { return r.JSON.raw }
func (r *NoteDefinitionsResponseRelationshipDefinitionDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type NoteDefinitionsResponseRelationshipDefinitionDirectionsAsDestination struct {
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
func (r NoteDefinitionsResponseRelationshipDefinitionDirectionsAsDestination) RawJSON() string {
	return r.JSON.raw
}
func (r *NoteDefinitionsResponseRelationshipDefinitionDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type NoteDefinitionsResponseRelationshipDefinitionDirectionsAsSource struct {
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
func (r NoteDefinitionsResponseRelationshipDefinitionDirectionsAsSource) RawJSON() string {
	return r.JSON.raw
}
func (r *NoteDefinitionsResponseRelationshipDefinitionDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How the same relationship reads from the related object type.
type NoteDefinitionsResponseRelationshipDefinitionInverse struct {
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
func (r NoteDefinitionsResponseRelationshipDefinitionInverse) RawJSON() string { return r.JSON.raw }
func (r *NoteDefinitionsResponseRelationshipDefinitionInverse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteDefinitionsResponseRelationshipGroupDefinition struct {
	// Unique identifier of the relationship group.
	ID string `json:"id" api:"required"`
	// Whether the relationship group is archived.
	Archived bool `json:"archived" api:"required"`
	// When the relationship group was archived, or null if active.
	ArchivedAt time.Time `json:"archivedAt" api:"required" format:"date-time"`
	// How the same group reads from the related object type.
	Inverse NoteDefinitionsResponseRelationshipGroupDefinitionInverse `json:"inverse" api:"required"`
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
func (r NoteDefinitionsResponseRelationshipGroupDefinition) RawJSON() string { return r.JSON.raw }
func (r *NoteDefinitionsResponseRelationshipGroupDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How the same group reads from the related object type.
type NoteDefinitionsResponseRelationshipGroupDefinitionInverse struct {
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
func (r NoteDefinitionsResponseRelationshipGroupDefinitionInverse) RawJSON() string {
	return r.JSON.raw
}
func (r *NoteDefinitionsResponseRelationshipGroupDefinitionInverse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteDefinitionsResponseValidationRule struct {
	// Name of the rule, shown when a write breaks it.
	Name string `json:"name" api:"required"`
	// What a record the rule applies to must meet.
	Require []NoteDefinitionsResponseValidationRuleRequire `json:"require" api:"required"`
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
func (r NoteDefinitionsResponseValidationRule) RawJSON() string { return r.JSON.raw }
func (r *NoteDefinitionsResponseValidationRule) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteDefinitionsResponseValidationRuleRequire struct {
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
func (r NoteDefinitionsResponseValidationRuleRequire) RawJSON() string { return r.JSON.raw }
func (r *NoteDefinitionsResponseValidationRuleRequire) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteDeleteResponse struct {
	// Unique identifier for the entity.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp of when the entity was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Map of field names to their typed values. System fields are prefixed with `$`
	// (e.g. `$name`, `$email`); custom attributes use their bare slug.
	Fields map[string]NoteDeleteResponseField `json:"fields" api:"required"`
	// URL to view the entity in the Lightfield web app, or null.
	HTTPLink string `json:"httpLink" api:"required"`
	// Map of relationship names to their associated entities. System relationships are
	// prefixed with `$` (e.g. `$owner`, `$contact`). A self-referential relationship
	// keeps its merged values and includes optional directional values. List filters
	// select the current record's role with `:asSource` or `:asDestination`, for
	// example `?parent:asSource[contains]=account_id`.
	Relationships map[string]NoteDeleteResponseRelationship `json:"relationships" api:"required"`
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
func (r NoteDeleteResponse) RawJSON() string { return r.JSON.raw }
func (r *NoteDeleteResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteDeleteResponseField struct {
	// The field value, or null if unset.
	Value NoteDeleteResponseFieldValueUnion `json:"value" api:"required"`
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
func (r NoteDeleteResponseField) RawJSON() string { return r.JSON.raw }
func (r *NoteDeleteResponseField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// NoteDeleteResponseFieldValueUnion contains all possible properties and values
// from [string], [float64], [bool], [[]string],
// [NoteDeleteResponseFieldValueAddress], [NoteDeleteResponseFieldValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type NoteDeleteResponseFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [NoteDeleteResponseFieldValueAddress].
	City string `json:"city"`
	// This field is from variant [NoteDeleteResponseFieldValueAddress].
	Country string `json:"country"`
	// This field is from variant [NoteDeleteResponseFieldValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [NoteDeleteResponseFieldValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [NoteDeleteResponseFieldValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [NoteDeleteResponseFieldValueAddress].
	State string `json:"state"`
	// This field is from variant [NoteDeleteResponseFieldValueAddress].
	Street string `json:"street"`
	// This field is from variant [NoteDeleteResponseFieldValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [NoteDeleteResponseFieldValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [NoteDeleteResponseFieldValueFullName].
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

func (u NoteDeleteResponseFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u NoteDeleteResponseFieldValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u NoteDeleteResponseFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u NoteDeleteResponseFieldValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u NoteDeleteResponseFieldValueUnion) AsAddress() (v NoteDeleteResponseFieldValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u NoteDeleteResponseFieldValueUnion) AsFullName() (v NoteDeleteResponseFieldValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u NoteDeleteResponseFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *NoteDeleteResponseFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteDeleteResponseFieldValueAddress struct {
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
func (r NoteDeleteResponseFieldValueAddress) RawJSON() string { return r.JSON.raw }
func (r *NoteDeleteResponseFieldValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteDeleteResponseFieldValueFullName struct {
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
func (r NoteDeleteResponseFieldValueFullName) RawJSON() string { return r.JSON.raw }
func (r *NoteDeleteResponseFieldValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteDeleteResponseRelationship struct {
	// Whether the relationship is `has_one` or `has_many`.
	Cardinality string `json:"cardinality" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// IDs of the related entities.
	Values []string `json:"values" api:"required"`
	// Directional values for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions NoteDeleteResponseRelationshipDirections `json:"directions"`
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
func (r NoteDeleteResponseRelationship) RawJSON() string { return r.JSON.raw }
func (r *NoteDeleteResponseRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional values for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type NoteDeleteResponseRelationshipDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination NoteDeleteResponseRelationshipDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource NoteDeleteResponseRelationshipDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NoteDeleteResponseRelationshipDirections) RawJSON() string { return r.JSON.raw }
func (r *NoteDeleteResponseRelationshipDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type NoteDeleteResponseRelationshipDirectionsAsDestination struct {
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
func (r NoteDeleteResponseRelationshipDirectionsAsDestination) RawJSON() string { return r.JSON.raw }
func (r *NoteDeleteResponseRelationshipDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type NoteDeleteResponseRelationshipDirectionsAsSource struct {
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
func (r NoteDeleteResponseRelationshipDirectionsAsSource) RawJSON() string { return r.JSON.raw }
func (r *NoteDeleteResponseRelationshipDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteListResponse struct {
	// Array of entity objects for the current page.
	Data []NoteListResponseData `json:"data" api:"required"`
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
func (r NoteListResponse) RawJSON() string { return r.JSON.raw }
func (r *NoteListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteListResponseData struct {
	// Unique identifier for the entity.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp of when the entity was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Map of field names to their typed values. System fields are prefixed with `$`
	// (e.g. `$name`, `$email`); custom attributes use their bare slug.
	Fields map[string]NoteListResponseDataField `json:"fields" api:"required"`
	// URL to view the entity in the Lightfield web app, or null.
	HTTPLink string `json:"httpLink" api:"required"`
	// Map of relationship names to their associated entities. System relationships are
	// prefixed with `$` (e.g. `$owner`, `$contact`). A self-referential relationship
	// keeps its merged values and includes optional directional values. List filters
	// select the current record's role with `:asSource` or `:asDestination`, for
	// example `?parent:asSource[contains]=account_id`.
	Relationships map[string]NoteListResponseDataRelationship `json:"relationships" api:"required"`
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
func (r NoteListResponseData) RawJSON() string { return r.JSON.raw }
func (r *NoteListResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteListResponseDataField struct {
	// The field value, or null if unset.
	Value NoteListResponseDataFieldValueUnion `json:"value" api:"required"`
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
func (r NoteListResponseDataField) RawJSON() string { return r.JSON.raw }
func (r *NoteListResponseDataField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// NoteListResponseDataFieldValueUnion contains all possible properties and values
// from [string], [float64], [bool], [[]string],
// [NoteListResponseDataFieldValueAddress],
// [NoteListResponseDataFieldValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type NoteListResponseDataFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [NoteListResponseDataFieldValueAddress].
	City string `json:"city"`
	// This field is from variant [NoteListResponseDataFieldValueAddress].
	Country string `json:"country"`
	// This field is from variant [NoteListResponseDataFieldValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [NoteListResponseDataFieldValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [NoteListResponseDataFieldValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [NoteListResponseDataFieldValueAddress].
	State string `json:"state"`
	// This field is from variant [NoteListResponseDataFieldValueAddress].
	Street string `json:"street"`
	// This field is from variant [NoteListResponseDataFieldValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [NoteListResponseDataFieldValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [NoteListResponseDataFieldValueFullName].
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

func (u NoteListResponseDataFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u NoteListResponseDataFieldValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u NoteListResponseDataFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u NoteListResponseDataFieldValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u NoteListResponseDataFieldValueUnion) AsAddress() (v NoteListResponseDataFieldValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u NoteListResponseDataFieldValueUnion) AsFullName() (v NoteListResponseDataFieldValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u NoteListResponseDataFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *NoteListResponseDataFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteListResponseDataFieldValueAddress struct {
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
func (r NoteListResponseDataFieldValueAddress) RawJSON() string { return r.JSON.raw }
func (r *NoteListResponseDataFieldValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteListResponseDataFieldValueFullName struct {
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
func (r NoteListResponseDataFieldValueFullName) RawJSON() string { return r.JSON.raw }
func (r *NoteListResponseDataFieldValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteListResponseDataRelationship struct {
	// Whether the relationship is `has_one` or `has_many`.
	Cardinality string `json:"cardinality" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// IDs of the related entities.
	Values []string `json:"values" api:"required"`
	// Directional values for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions NoteListResponseDataRelationshipDirections `json:"directions"`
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
func (r NoteListResponseDataRelationship) RawJSON() string { return r.JSON.raw }
func (r *NoteListResponseDataRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional values for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type NoteListResponseDataRelationshipDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination NoteListResponseDataRelationshipDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource NoteListResponseDataRelationshipDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NoteListResponseDataRelationshipDirections) RawJSON() string { return r.JSON.raw }
func (r *NoteListResponseDataRelationshipDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type NoteListResponseDataRelationshipDirectionsAsDestination struct {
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
func (r NoteListResponseDataRelationshipDirectionsAsDestination) RawJSON() string { return r.JSON.raw }
func (r *NoteListResponseDataRelationshipDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type NoteListResponseDataRelationshipDirectionsAsSource struct {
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
func (r NoteListResponseDataRelationshipDirectionsAsSource) RawJSON() string { return r.JSON.raw }
func (r *NoteListResponseDataRelationshipDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteRestoreResponse struct {
	// Unique identifier for the entity.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp of when the entity was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Map of field names to their typed values. System fields are prefixed with `$`
	// (e.g. `$name`, `$email`); custom attributes use their bare slug.
	Fields map[string]NoteRestoreResponseField `json:"fields" api:"required"`
	// URL to view the entity in the Lightfield web app, or null.
	HTTPLink string `json:"httpLink" api:"required"`
	// Map of relationship names to their associated entities. System relationships are
	// prefixed with `$` (e.g. `$owner`, `$contact`). A self-referential relationship
	// keeps its merged values and includes optional directional values. List filters
	// select the current record's role with `:asSource` or `:asDestination`, for
	// example `?parent:asSource[contains]=account_id`.
	Relationships map[string]NoteRestoreResponseRelationship `json:"relationships" api:"required"`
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
func (r NoteRestoreResponse) RawJSON() string { return r.JSON.raw }
func (r *NoteRestoreResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteRestoreResponseField struct {
	// The field value, or null if unset.
	Value NoteRestoreResponseFieldValueUnion `json:"value" api:"required"`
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
func (r NoteRestoreResponseField) RawJSON() string { return r.JSON.raw }
func (r *NoteRestoreResponseField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// NoteRestoreResponseFieldValueUnion contains all possible properties and values
// from [string], [float64], [bool], [[]string],
// [NoteRestoreResponseFieldValueAddress], [NoteRestoreResponseFieldValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type NoteRestoreResponseFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [NoteRestoreResponseFieldValueAddress].
	City string `json:"city"`
	// This field is from variant [NoteRestoreResponseFieldValueAddress].
	Country string `json:"country"`
	// This field is from variant [NoteRestoreResponseFieldValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [NoteRestoreResponseFieldValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [NoteRestoreResponseFieldValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [NoteRestoreResponseFieldValueAddress].
	State string `json:"state"`
	// This field is from variant [NoteRestoreResponseFieldValueAddress].
	Street string `json:"street"`
	// This field is from variant [NoteRestoreResponseFieldValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [NoteRestoreResponseFieldValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [NoteRestoreResponseFieldValueFullName].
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

func (u NoteRestoreResponseFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u NoteRestoreResponseFieldValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u NoteRestoreResponseFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u NoteRestoreResponseFieldValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u NoteRestoreResponseFieldValueUnion) AsAddress() (v NoteRestoreResponseFieldValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u NoteRestoreResponseFieldValueUnion) AsFullName() (v NoteRestoreResponseFieldValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u NoteRestoreResponseFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *NoteRestoreResponseFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteRestoreResponseFieldValueAddress struct {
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
func (r NoteRestoreResponseFieldValueAddress) RawJSON() string { return r.JSON.raw }
func (r *NoteRestoreResponseFieldValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteRestoreResponseFieldValueFullName struct {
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
func (r NoteRestoreResponseFieldValueFullName) RawJSON() string { return r.JSON.raw }
func (r *NoteRestoreResponseFieldValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteRestoreResponseRelationship struct {
	// Whether the relationship is `has_one` or `has_many`.
	Cardinality string `json:"cardinality" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// IDs of the related entities.
	Values []string `json:"values" api:"required"`
	// Directional values for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions NoteRestoreResponseRelationshipDirections `json:"directions"`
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
func (r NoteRestoreResponseRelationship) RawJSON() string { return r.JSON.raw }
func (r *NoteRestoreResponseRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional values for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type NoteRestoreResponseRelationshipDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination NoteRestoreResponseRelationshipDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource NoteRestoreResponseRelationshipDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NoteRestoreResponseRelationshipDirections) RawJSON() string { return r.JSON.raw }
func (r *NoteRestoreResponseRelationshipDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type NoteRestoreResponseRelationshipDirectionsAsDestination struct {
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
func (r NoteRestoreResponseRelationshipDirectionsAsDestination) RawJSON() string { return r.JSON.raw }
func (r *NoteRestoreResponseRelationshipDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type NoteRestoreResponseRelationshipDirectionsAsSource struct {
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
func (r NoteRestoreResponseRelationshipDirectionsAsSource) RawJSON() string { return r.JSON.raw }
func (r *NoteRestoreResponseRelationshipDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteRetrieveResponse struct {
	// Unique identifier for the entity.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp of when the entity was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Map of field names to their typed values. System fields are prefixed with `$`
	// (e.g. `$name`, `$email`); custom attributes use their bare slug.
	Fields map[string]NoteRetrieveResponseField `json:"fields" api:"required"`
	// URL to view the entity in the Lightfield web app, or null.
	HTTPLink string `json:"httpLink" api:"required"`
	// Map of relationship names to their associated entities. System relationships are
	// prefixed with `$` (e.g. `$owner`, `$contact`). A self-referential relationship
	// keeps its merged values and includes optional directional values. List filters
	// select the current record's role with `:asSource` or `:asDestination`, for
	// example `?parent:asSource[contains]=account_id`.
	Relationships map[string]NoteRetrieveResponseRelationship `json:"relationships" api:"required"`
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
func (r NoteRetrieveResponse) RawJSON() string { return r.JSON.raw }
func (r *NoteRetrieveResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteRetrieveResponseField struct {
	// The field value, or null if unset.
	Value NoteRetrieveResponseFieldValueUnion `json:"value" api:"required"`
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
func (r NoteRetrieveResponseField) RawJSON() string { return r.JSON.raw }
func (r *NoteRetrieveResponseField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// NoteRetrieveResponseFieldValueUnion contains all possible properties and values
// from [string], [float64], [bool], [[]string],
// [NoteRetrieveResponseFieldValueAddress],
// [NoteRetrieveResponseFieldValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type NoteRetrieveResponseFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [NoteRetrieveResponseFieldValueAddress].
	City string `json:"city"`
	// This field is from variant [NoteRetrieveResponseFieldValueAddress].
	Country string `json:"country"`
	// This field is from variant [NoteRetrieveResponseFieldValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [NoteRetrieveResponseFieldValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [NoteRetrieveResponseFieldValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [NoteRetrieveResponseFieldValueAddress].
	State string `json:"state"`
	// This field is from variant [NoteRetrieveResponseFieldValueAddress].
	Street string `json:"street"`
	// This field is from variant [NoteRetrieveResponseFieldValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [NoteRetrieveResponseFieldValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [NoteRetrieveResponseFieldValueFullName].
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

func (u NoteRetrieveResponseFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u NoteRetrieveResponseFieldValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u NoteRetrieveResponseFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u NoteRetrieveResponseFieldValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u NoteRetrieveResponseFieldValueUnion) AsAddress() (v NoteRetrieveResponseFieldValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u NoteRetrieveResponseFieldValueUnion) AsFullName() (v NoteRetrieveResponseFieldValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u NoteRetrieveResponseFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *NoteRetrieveResponseFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteRetrieveResponseFieldValueAddress struct {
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
func (r NoteRetrieveResponseFieldValueAddress) RawJSON() string { return r.JSON.raw }
func (r *NoteRetrieveResponseFieldValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteRetrieveResponseFieldValueFullName struct {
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
func (r NoteRetrieveResponseFieldValueFullName) RawJSON() string { return r.JSON.raw }
func (r *NoteRetrieveResponseFieldValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteRetrieveResponseRelationship struct {
	// Whether the relationship is `has_one` or `has_many`.
	Cardinality string `json:"cardinality" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// IDs of the related entities.
	Values []string `json:"values" api:"required"`
	// Directional values for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions NoteRetrieveResponseRelationshipDirections `json:"directions"`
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
func (r NoteRetrieveResponseRelationship) RawJSON() string { return r.JSON.raw }
func (r *NoteRetrieveResponseRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional values for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type NoteRetrieveResponseRelationshipDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination NoteRetrieveResponseRelationshipDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource NoteRetrieveResponseRelationshipDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NoteRetrieveResponseRelationshipDirections) RawJSON() string { return r.JSON.raw }
func (r *NoteRetrieveResponseRelationshipDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type NoteRetrieveResponseRelationshipDirectionsAsDestination struct {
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
func (r NoteRetrieveResponseRelationshipDirectionsAsDestination) RawJSON() string { return r.JSON.raw }
func (r *NoteRetrieveResponseRelationshipDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type NoteRetrieveResponseRelationshipDirectionsAsSource struct {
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
func (r NoteRetrieveResponseRelationshipDirectionsAsSource) RawJSON() string { return r.JSON.raw }
func (r *NoteRetrieveResponseRelationshipDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteUpdateResponse struct {
	// Unique identifier for the entity.
	ID string `json:"id" api:"required"`
	// ISO 8601 timestamp of when the entity was created.
	CreatedAt string `json:"createdAt" api:"required"`
	// Map of field names to their typed values. System fields are prefixed with `$`
	// (e.g. `$name`, `$email`); custom attributes use their bare slug.
	Fields map[string]NoteUpdateResponseField `json:"fields" api:"required"`
	// URL to view the entity in the Lightfield web app, or null.
	HTTPLink string `json:"httpLink" api:"required"`
	// Map of relationship names to their associated entities. System relationships are
	// prefixed with `$` (e.g. `$owner`, `$contact`). A self-referential relationship
	// keeps its merged values and includes optional directional values. List filters
	// select the current record's role with `:asSource` or `:asDestination`, for
	// example `?parent:asSource[contains]=account_id`.
	Relationships map[string]NoteUpdateResponseRelationship `json:"relationships" api:"required"`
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
func (r NoteUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *NoteUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteUpdateResponseField struct {
	// The field value, or null if unset.
	Value NoteUpdateResponseFieldValueUnion `json:"value" api:"required"`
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
func (r NoteUpdateResponseField) RawJSON() string { return r.JSON.raw }
func (r *NoteUpdateResponseField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// NoteUpdateResponseFieldValueUnion contains all possible properties and values
// from [string], [float64], [bool], [[]string],
// [NoteUpdateResponseFieldValueAddress], [NoteUpdateResponseFieldValueFullName].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type NoteUpdateResponseFieldValueUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	// This field is from variant [NoteUpdateResponseFieldValueAddress].
	City string `json:"city"`
	// This field is from variant [NoteUpdateResponseFieldValueAddress].
	Country string `json:"country"`
	// This field is from variant [NoteUpdateResponseFieldValueAddress].
	Latitude float64 `json:"latitude"`
	// This field is from variant [NoteUpdateResponseFieldValueAddress].
	Longitude float64 `json:"longitude"`
	// This field is from variant [NoteUpdateResponseFieldValueAddress].
	PostalCode string `json:"postalCode"`
	// This field is from variant [NoteUpdateResponseFieldValueAddress].
	State string `json:"state"`
	// This field is from variant [NoteUpdateResponseFieldValueAddress].
	Street string `json:"street"`
	// This field is from variant [NoteUpdateResponseFieldValueAddress].
	Street2 string `json:"street2"`
	// This field is from variant [NoteUpdateResponseFieldValueFullName].
	FirstName string `json:"firstName"`
	// This field is from variant [NoteUpdateResponseFieldValueFullName].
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

func (u NoteUpdateResponseFieldValueUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u NoteUpdateResponseFieldValueUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u NoteUpdateResponseFieldValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u NoteUpdateResponseFieldValueUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u NoteUpdateResponseFieldValueUnion) AsAddress() (v NoteUpdateResponseFieldValueAddress) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u NoteUpdateResponseFieldValueUnion) AsFullName() (v NoteUpdateResponseFieldValueFullName) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u NoteUpdateResponseFieldValueUnion) RawJSON() string { return u.JSON.raw }

func (r *NoteUpdateResponseFieldValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteUpdateResponseFieldValueAddress struct {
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
func (r NoteUpdateResponseFieldValueAddress) RawJSON() string { return r.JSON.raw }
func (r *NoteUpdateResponseFieldValueAddress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteUpdateResponseFieldValueFullName struct {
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
func (r NoteUpdateResponseFieldValueFullName) RawJSON() string { return r.JSON.raw }
func (r *NoteUpdateResponseFieldValueFullName) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteUpdateResponseRelationship struct {
	// Whether the relationship is `has_one` or `has_many`.
	Cardinality string `json:"cardinality" api:"required"`
	// The type of the related object (e.g. `account`, `contact`).
	ObjectType string `json:"objectType" api:"required"`
	// IDs of the related entities.
	Values []string `json:"values" api:"required"`
	// Directional values for a self-referential relationship. List filters use the
	// relationship key with `:asSource` or `:asDestination`; writes continue to use
	// the bare key.
	Directions NoteUpdateResponseRelationshipDirections `json:"directions"`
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
func (r NoteUpdateResponseRelationship) RawJSON() string { return r.JSON.raw }
func (r *NoteUpdateResponseRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directional values for a self-referential relationship. List filters use the
// relationship key with `:asSource` or `:asDestination`; writes continue to use
// the bare key.
type NoteUpdateResponseRelationshipDirections struct {
	// The current record is the destination (incoming) endpoint.
	AsDestination NoteUpdateResponseRelationshipDirectionsAsDestination `json:"asDestination" api:"required"`
	// The current record is the source (outgoing) endpoint.
	AsSource NoteUpdateResponseRelationshipDirectionsAsSource `json:"asSource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AsDestination respjson.Field
		AsSource      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NoteUpdateResponseRelationshipDirections) RawJSON() string { return r.JSON.raw }
func (r *NoteUpdateResponseRelationshipDirections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the destination (incoming) endpoint.
type NoteUpdateResponseRelationshipDirectionsAsDestination struct {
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
func (r NoteUpdateResponseRelationshipDirectionsAsDestination) RawJSON() string { return r.JSON.raw }
func (r *NoteUpdateResponseRelationshipDirectionsAsDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current record is the source (outgoing) endpoint.
type NoteUpdateResponseRelationshipDirectionsAsSource struct {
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
func (r NoteUpdateResponseRelationshipDirectionsAsSource) RawJSON() string { return r.JSON.raw }
func (r *NoteUpdateResponseRelationshipDirectionsAsSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteNewParams struct {
	// Field values for the new note. `$title` is required; `$content` is optional. See
	// **[Fields and relationships](/using-the-api/fields-and-relationships/)** for
	// value type details.
	Fields NoteNewParamsFields `json:"fields,omitzero" api:"required"`
	// Relationships to set on the new note. System relationships use a `$` prefix
	// (e.g. `$account`, `$opportunity`, `$contact`, `$meeting`); custom relationships
	// use their bare slug. Each value is a single entity ID or an array of IDs. The
	// note author is automatically set to the API key owner.
	Relationships map[string]NoteNewParamsRelationshipUnion `json:"relationships,omitzero"`
	paramObj
}

func (r NoteNewParams) MarshalJSON() (data []byte, err error) {
	type shadow NoteNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NoteNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Field values for the new note. `$title` is required; `$content` is optional. See
// **[Fields and relationships](/using-the-api/fields-and-relationships/)** for
// value type details.
//
// The property Title is required.
type NoteNewParamsFields struct {
	// Title of the note.
	Title string `json:"$title" api:"required"`
	// Content of the note as markdown formatted text.
	Content param.Opt[string] `json:"$content,omitzero"`
	paramObj
}

func (r NoteNewParamsFields) MarshalJSON() (data []byte, err error) {
	type shadow NoteNewParamsFields
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NoteNewParamsFields) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type NoteNewParamsRelationshipUnion struct {
	OfString      param.Opt[string] `json:",omitzero,inline"`
	OfStringArray []string          `json:",omitzero,inline"`
	paramUnion
}

func (u NoteNewParamsRelationshipUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString, u.OfStringArray)
}
func (u *NoteNewParamsRelationshipUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

type NoteUpdateParams struct {
	// Field values to update — only provided fields are modified; omitted fields are
	// left unchanged. See
	// **[Fields and relationships](/using-the-api/fields-and-relationships/)** for
	// value type details.
	Fields NoteUpdateParamsFields `json:"fields,omitzero"`
	// Relationship operations to apply. System relationships use a `$` prefix (e.g.
	// `$account`, `$opportunity`, `$contact`, `$meeting`); custom relationships use
	// their bare slug. Each value is an operation object with `add` and/or `remove`.
	// `replace` is not supported since note relationships are HAS_MANY.
	Relationships map[string]NoteUpdateParamsRelationship `json:"relationships,omitzero"`
	paramObj
}

func (r NoteUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow NoteUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NoteUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Field values to update — only provided fields are modified; omitted fields are
// left unchanged. See
// **[Fields and relationships](/using-the-api/fields-and-relationships/)** for
// value type details.
type NoteUpdateParamsFields struct {
	// Content of the note as markdown formatted text.
	Content param.Opt[string] `json:"$content,omitzero"`
	// Title of the note.
	Title param.Opt[string] `json:"$title,omitzero"`
	paramObj
}

func (r NoteUpdateParamsFields) MarshalJSON() (data []byte, err error) {
	type shadow NoteUpdateParamsFields
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NoteUpdateParamsFields) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An operation to modify a relationship. Provide one of `add`, `remove`, or
// `replace`.
type NoteUpdateParamsRelationship struct {
	// The entity ID to set as the relationship replacement, or null to clear supported
	// relationships.
	Replace param.Opt[string] `json:"replace,omitzero"`
	// Entity ID(s) to add to the relationship.
	Add NoteUpdateParamsRelationshipAddUnion `json:"add,omitzero"`
	// Entity ID(s) to remove from the relationship.
	Remove NoteUpdateParamsRelationshipRemoveUnion `json:"remove,omitzero"`
	paramObj
}

func (r NoteUpdateParamsRelationship) MarshalJSON() (data []byte, err error) {
	type shadow NoteUpdateParamsRelationship
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NoteUpdateParamsRelationship) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type NoteUpdateParamsRelationshipAddUnion struct {
	OfString      param.Opt[string] `json:",omitzero,inline"`
	OfStringArray []string          `json:",omitzero,inline"`
	paramUnion
}

func (u NoteUpdateParamsRelationshipAddUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString, u.OfStringArray)
}
func (u *NoteUpdateParamsRelationshipAddUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type NoteUpdateParamsRelationshipRemoveUnion struct {
	OfString      param.Opt[string] `json:",omitzero,inline"`
	OfStringArray []string          `json:",omitzero,inline"`
	paramUnion
}

func (u NoteUpdateParamsRelationshipRemoveUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString, u.OfStringArray)
}
func (u *NoteUpdateParamsRelationshipRemoveUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

type NoteListParams struct {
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
	Sort NoteListParamsSort `query:"sort,omitzero" json:"-"`
	// Which records to return by trash state. Defaults to "active". Use "trashed" to
	// list records currently in the trash; this additionally requires this resource's
	// `restore` scope.
	//
	// Any of "active", "trashed".
	Status NoteListParamsStatus `query:"status,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [NoteListParams]'s query parameters as `url.Values`.
func (r NoteListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Result order: `$createdAt` or `$updatedAt`, oldest first, or prefixed with `-`
// for newest first. Defaults to `-$createdAt`. Use `$updatedAt` to process changes
// oldest first.
type NoteListParamsSort string

const (
	NoteListParamsSortCreatedAt      NoteListParamsSort = "$createdAt"
	NoteListParamsSortMinusCreatedAt NoteListParamsSort = "-$createdAt"
	NoteListParamsSortUpdatedAt      NoteListParamsSort = "$updatedAt"
	NoteListParamsSortMinusUpdatedAt NoteListParamsSort = "-$updatedAt"
)

// Which records to return by trash state. Defaults to "active". Use "trashed" to
// list records currently in the trash; this additionally requires this resource's
// `restore` scope.
type NoteListParamsStatus string

const (
	NoteListParamsStatusActive  NoteListParamsStatus = "active"
	NoteListParamsStatusTrashed NoteListParamsStatus = "trashed"
)

type NoteDeleteParams struct {
	Body NoteDeleteParamsBody
	paramObj
}

func (r NoteDeleteParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.Body)
}
func (r *NoteDeleteParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteDeleteParamsBody struct {
	paramObj
}

func (r NoteDeleteParamsBody) MarshalJSON() (data []byte, err error) {
	type shadow NoteDeleteParamsBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NoteDeleteParamsBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteDefinitionsParams struct {
	// Include archived field and relationship definitions, and those of an archived
	// custom object type or whose other end is one. Defaults to false.
	IncludeArchived param.Opt[bool] `query:"includeArchived,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [NoteDefinitionsParams]'s query parameters as `url.Values`.
func (r NoteDefinitionsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type NoteRestoreParams struct {
	Body NoteRestoreParamsBody
	paramObj
}

func (r NoteRestoreParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.Body)
}
func (r *NoteRestoreParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NoteRestoreParamsBody struct {
	paramObj
}

func (r NoteRestoreParamsBody) MarshalJSON() (data []byte, err error) {
	type shadow NoteRestoreParamsBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NoteRestoreParamsBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
