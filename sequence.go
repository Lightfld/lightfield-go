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

// > [!WARNING] The Sequences API is in Preview. Endpoints, parameters, and
// > response schemas may change, including breaking changes, as we incorporate
// > feedback.
//
// Sequences are multi-step outreach cadences that send email and LinkedIn messages
// to enrolled contacts. A sequence is edited through its draft, published, then
// activated; contacts are enrolled into the published sequence. Start with
// [Using sequences with the API](/sequences/using-the-api) for the lifecycle, the
// draft and version model, and a worked example.
//
// SequenceService contains methods and other services that help with interacting
// with the Lightfield API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewSequenceService] method instead.
type SequenceService struct {
	Options []option.RequestOption
}

// NewSequenceService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewSequenceService(opts ...option.RequestOption) (r SequenceService) {
	r = SequenceService{}
	r.Options = opts
	return
}

// Creates a new sequence and its first draft, and returns the draft. The sequence
// sends nothing until the draft is published and the sequence is activated.
//
// Supports idempotency via the `Idempotency-Key` header.
//
// Returns 400 `invalid_configuration` listing the draft’s problems under `issues`,
// and 400 `referenced_resource_missing` for a reviewer or sender that does not
// exist. See <u>[Sequence errors](/using-the-api/errors/#sequence-errors)</u>.
//
// **[Required scope](/using-the-api/scopes/):** `sequences:create`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *SequenceService) New(ctx context.Context, body SequenceNewParams, opts ...option.RequestOption) (res *SequenceCreateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/sequences"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieves a single sequence by its ID. Edits that have not been published are
// not included; those can be read with
// [Retrieve a sequence draft](/api/resources/sequence/methods/retrieveDraft).
//
// **[Required scope](/using-the-api/scopes/):** `sequences:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Read
func (r *SequenceService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *SequenceRetrieveResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/sequences/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Returns a paginated list of sequences, including ones that have never been
// published. Results are sorted by when the sequence was created (`createdAt`),
// newest first. Use `offset` and `limit` to paginate through results, and
// bracketed filters to narrow the list. See
// <u>[List endpoints](/using-the-api/list-endpoints/)</u> for more information
// about pagination.
//
// Supported filters: `status[equal]` (DRAFT, ACTIVE, DEACTIVATED),
// `channels[contains]` (EMAIL, LINKEDIN), and `createdAt`, `firstActivatedAt` or
// `lastActivatedAt` with `[greaterThanOrEqual]` or `[lessThanOrEqual]` (ISO 8601
// timestamps with a timezone). Filters are combined with AND.
//
// **[Required scope](/using-the-api/scopes/):** `sequences:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Search
func (r *SequenceService) List(ctx context.Context, query SequenceListParams, opts ...option.RequestOption) (res *SequenceListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/sequences"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Starts sending a published sequence to its enrolled contacts and returns it.
// Requires a published version and an available sender for each channel the steps
// use; senders are added through the draft. An active sequence is returned
// unchanged. The sequence’s status changes immediately; its enrollments’ statuses
// follow asynchronously. Returns 400 `sequence_not_published` before the first
// publish, 400 `no_selectable_sender` when a channel has no available sender, and
// 409 when the sequence changed while the request ran: re-read it to see the
// change, then retry.
//
// **[Required scope](/using-the-api/scopes/):** `sequences:update`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *SequenceService) Activate(ctx context.Context, id string, body SequenceActivateParams, opts ...option.RequestOption) (res *SequenceActivateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/sequences/%s/activate", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Pauses sending for a published sequence and returns it. Enrollments stay in
// place and resume when the sequence is activated again; a paused sequence is
// returned unchanged. The sequence’s status changes immediately; its enrollments’
// statuses follow asynchronously. Returns 400 `sequence_not_published` before the
// first publish, and 409 when the sequence changed while the request ran: re-read
// it to see the change, then retry.
//
// **[Required scope](/using-the-api/scopes/):** `sequences:update`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *SequenceService) Deactivate(ctx context.Context, id string, body SequenceDeactivateParams, opts ...option.RequestOption) (res *SequenceDeactivateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/sequences/%s/deactivate", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Discards the open draft at `expectedVersion`. A published sequence keeps its
// published version. A sequence that has never been published is deleted with its
// draft, and `sequenceDeleted` is true. Returns 404 `draft_not_found` when no
// draft is open, and 409 when `expectedVersion` is not the open draft’s `version`;
// retrieve the draft and retry.
//
// **[Required scope](/using-the-api/scopes/):** `sequences:update`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *SequenceService) DiscardDraft(ctx context.Context, id string, body SequenceDiscardDraftParams, opts ...option.RequestOption) (res *SequenceDiscardDraftResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/sequences/%s/draft/discard", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Returns a paginated list of a sequence’s enrollments, including completed and
// cancelled ones. Results are sorted by when the contact was enrolled
// (`enrolledAt`), newest first. Test-run enrollments are not included. Use
// `offset` and `limit` to paginate through results, and bracketed filters to
// narrow the list. See <u>[List endpoints](/using-the-api/list-endpoints/)</u> for
// more information about pagination.
//
// Supported filters: `status[equal]` (ACTIVE, AWAITING_REVIEW, NEEDS_ATTENTION,
// REPLIED, COMPLETED, PAUSED, CANCELLED, FAILED), `contactId[equal]`,
// `currentStepId[equal]`, and `enrolledAt`, `lastActivityAt` or `repliedAt` with
// `[greaterThanOrEqual]` or `[lessThanOrEqual]` (ISO 8601 timestamps with a
// timezone). Filters are combined with AND.
//
// **[Required scope](/using-the-api/scopes/):** `sequences:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Search
func (r *SequenceService) ListEnrollments(ctx context.Context, id string, query SequenceListEnrollmentsParams, opts ...option.RequestOption) (res *SequenceListEnrollmentsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/sequences/%s/enrollments", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Returns a paginated list of a sequence’s messages: every outbound email and
// LinkedIn message, and each enrollment’s first reply. Results are sorted by
// `createdAt`, newest first. Superseded outbound attempts are not included, and
// list items omit content; retrieve a message to read it. Use `offset` and `limit`
// to paginate through results, and bracketed filters to narrow the list. See
// <u>[List endpoints](/using-the-api/list-endpoints/)</u> for more information
// about pagination.
//
// Supported filters: `contactId`, `enrollmentId`, `sequenceSenderId` (a sender ID
// from the sequence’s `senders`), `sequenceStepId`, `sequenceStepType` (EMAIL,
// LINKEDIN_MESSAGE, LINKEDIN_INVITE), `channel` (EMAIL, LINKEDIN), `direction`
// (OUTBOUND, INBOUND) and `status` (AWAITING_REVIEW, SCHEDULED, QUEUED, SENT,
// SKIPPED, FAILED, CANCELLED), with `[equal]` or no operator; `sentAt`,
// `openedAt`, `readAt`, `repliedAt`, `bouncedAt`, `acceptedAt` or `receivedAt`
// with `[greaterThan]`, `[greaterThanOrEqual]`, `[lessThan]` or
// `[lessThanOrEqual]` (ISO 8601 timestamps with a timezone); and
// `bouncedAt[isEmpty]=true` for messages that never bounced. Filters are combined
// with AND; a `status` filter excludes incoming replies. To list the messages
// behind a sequence performance count, combine `status[equal]=SENT` with its
// `sentAt` range and sender, plus `bouncedAt[isEmpty]=true` for delivered, opened
// and replied emails.
//
// **[Required scope](/using-the-api/scopes/):** `sequences:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Search
func (r *SequenceService) ListMessages(ctx context.Context, id string, query SequenceListMessagesParams, opts ...option.RequestOption) (res *SequenceListMessagesResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/sequences/%s/messages", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Lists the variables a sequence template may use: the first and last name, the
// contact’s and its first account’s fields of a type a message can print, and the
// sender’s name and email. Use an entry’s `ref` in a send step’s subject or body.
// A variable needs a fallback for contacts missing the value: `{{ {attr:ad_…} }}`
// is written `{{ coalesce({attr:ad_…}, "fallback") }}`, and one without a fallback
// is refused when the draft is saved. Anything else inside `{{ }}` is refused too.
//
// **[Required scopes](/using-the-api/scopes/):** `sequences:read`, `contacts:read`
// and `accounts:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Read
func (r *SequenceService) ListTemplateVariables(ctx context.Context, opts ...option.RequestOption) (res *SequenceListTemplateVariablesResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/sequences/template/variables"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Publishes the open draft at `expectedVersion` and returns the sequence. A first
// publish leaves the sequence `DEACTIVATED`; activate it to start sending. A
// sequence that is not active publishes without senders; it needs an available
// sender for each channel its steps use only to activate. LinkedIn steps still
// need a plan that includes LinkedIn, whether or not the sequence is active.
// Contacts already enrolled continue on the new version.
//
// A refused publish changes nothing. Returns 400 `invalid_configuration` with the
// problems under `issues`, including `not_entitled` on `definition.steps` when the
// plan does not include LinkedIn, 400 `permissions_not_granted` when the draft has
// step permissions not yet granted, 400 `no_selectable_sender` when the sequence
// is active and a channel its steps use has no available sender, 404
// `draft_not_found` when no draft is open, and 409 when `expectedVersion` is not
// the open draft’s `version`; retrieve the draft and retry. See
// <u>[Sequence errors](/using-the-api/errors/#sequence-errors)</u> for what each
// code means and how to resolve it.
//
// **[Required scope](/using-the-api/scopes/):** `sequences:update`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *SequenceService) PublishDraft(ctx context.Context, id string, body SequencePublishDraftParams, opts ...option.RequestOption) (res *SequencePublishDraftResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/sequences/%s/draft/publish", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieves the sequence’s open draft, the same one editors see in Lightfield.
// Returns 404 `draft_not_found` when no draft is open.
//
// **[Required scope](/using-the-api/scopes/):** `sequences:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Read
func (r *SequenceService) GetDraft(ctx context.Context, id string, opts ...option.RequestOption) (res *SequenceRetrieveDraftResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/sequences/%s/draft", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Retrieves a single enrollment by its ID: the contact’s position in the cadence
// and its latest activity. Test-run enrollments are not returned.
//
// **[Required scope](/using-the-api/scopes/):** `sequences:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Read
func (r *SequenceService) GetEnrollment(ctx context.Context, enrollmentID string, query SequenceGetEnrollmentParams, opts ...option.RequestOption) (res *SequenceRetrieveEnrollmentResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if query.ID == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if enrollmentID == "" {
		err = errors.New("missing required enrollmentId parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/sequences/%s/enrollments/%s", url.PathEscape(query.ID), url.PathEscape(enrollmentID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Retrieves a single sequence message by its ID: an outbound email or LinkedIn
// message, or an enrollment’s first reply, with its plain-text content. Content is
// returned with `sequences:read` regardless of the email’s privacy; see
// <u>[Sequence message access](/using-the-api/scopes/#sequence-message-access)</u>.
//
// Returns 403 `sequence_message_record_restricted` for an outbound message when
// you may not read in full what it was written from, with `reason`:
// `RECORD_RESTRICTED` when you may see its contact, or an account its enrollment’s
// messages were written from, by name only, or `RECORD_MISSING` when one of them
// no longer exists. Returns 503 when that could not be checked; retry shortly.
//
// **[Required scope](/using-the-api/scopes/):** `sequences:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Read
func (r *SequenceService) GetMessage(ctx context.Context, messageID string, query SequenceGetMessageParams, opts ...option.RequestOption) (res *SequenceRetrieveMessageResponseUnion, err error) {
	opts = slices.Concat(r.Options, opts)
	if query.ID == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if messageID == "" {
		err = errors.New("missing required messageId parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/sequences/%s/messages/%s", url.PathEscape(query.ID), url.PathEscape(messageID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Retrieves a sequence’s lifetime engagement, totalled by step type and broken
// down per step, with the live enrollments currently on each step. Test runs are
// not counted. A sequence that has never been published reports zero counts and no
// steps.
//
// **[Required scope](/using-the-api/scopes/):** `sequences:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Read
func (r *SequenceService) GetPerformance(ctx context.Context, id string, opts ...option.RequestOption) (res *SequenceRetrievePerformanceResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/sequences/%s/performance", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Retrieves the result of a test started with
// [Start a sequence test](/api/resources/sequence/methods/startTest): its status,
// and for every step of the tested version whether it composed a message, was
// skipped or failed. Poll it until `status` is `COMPLETED` or `FAILED`.
//
// An email step’s message is its subject and a markdown body, and a LinkedIn
// step’s message is its text. A step that failed carries the reason under `error`;
// a template step whose variable could not be filled for the contact fails this
// way, naming the fields. Steps that have not run are `PENDING`, including a step
// a finished test never reached; a step that produced nothing is `SKIPPED`. A test
// never waits, so a wait is always `SKIPPED`; a send step is `SKIPPED` when it has
// nothing to send, such as a LinkedIn invite another step already sent. A test
// never sends anything.
//
// Returns 404 for a test that does not exist, belongs to another sequence, or is a
// live enrollment: use
// [Retrieve a sequence enrollment](/api/resources/sequence/methods/retrieveEnrollment)
// for those. Returns 403 `sequence_test_record_restricted` when you may not read
// in full what the test was composed from, with `reason`: `RECORD_RESTRICTED` when
// you may see its contact or an account its messages were composed from by name
// only, `RECORD_MISSING` when one of them no longer exists, or `SOURCE_UNRECORDED`
// for a test composed before tests recorded the account they read. Returns 503
// when that could not be checked; retry shortly.
//
// **[Required scope](/using-the-api/scopes/):** `sequences:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Read
func (r *SequenceService) GetTest(ctx context.Context, testID string, query SequenceGetTestParams, opts ...option.RequestOption) (res *SequenceRetrieveTestResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if query.ID == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if testID == "" {
		err = errors.New("missing required testId parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/sequences/%s/tests/%s", url.PathEscape(query.ID), url.PathEscape(testID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Tries the sequence on one contact without sending anything: the contact is
// enrolled in a test, its steps run back to back with waits skipped, and each
// message is composed from the contact’s real data and kept as a draft. Use it to
// check what a step, a template variable or its fallback produces before
// publishing.
//
// Tests the open draft when there is one or the sequence has never been published,
// otherwise the published version; `target` in the response says which. Send
// `expectedVersion` to test exactly the draft you last read. The test continues
// after the response, so the request returns right away with status `RUNNING`.
//
// Returns 400 `invalid_configuration` with `invalidContacts` naming a contact that
// does not exist or lacks what a step needs (an email address, a LinkedIn URL or a
// phone number), or with `issues` when the draft cannot run, 400
// `permissions_not_granted` when the draft has agent steps whose permissions are
// not granted (grant them in Lightfield), 400 `no_selectable_sender` when a
// channel has no available sender, 403 `sequence_test_record_restricted` with
// `reason` `RECORD_RESTRICTED` when you may see the contact, or the account its
// template fields read, by name only, 409 when `expectedVersion` is not the open
// draft’s `version`; retrieve the draft and retry, 429 when a test limit is
// reached, with a message naming it: the workspace already has 10 tests running
// (retry once one is `COMPLETED` or `FAILED`), or it started more than 5 tests a
// minute (retry after `Retry-After` seconds), and 503 when access to the contact
// could not be checked; retry shortly. See
// <u>[Sequence errors](/using-the-api/errors/#sequence-errors)</u>.
//
// Each call creates a test enrollment and drafts, and agent steps use model
// credits.
//
// **[Required scope](/using-the-api/scopes/):** `sequences:update`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *SequenceService) StartTest(ctx context.Context, id string, body SequenceStartTestParams, opts ...option.RequestOption) (res *SequenceStartTestResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/sequences/%s/tests", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Saves changes to the sequence’s open draft, or opens one from the published
// version when none is open. Only the fields sent are changed; `definition.steps`
// replaces the whole step list. Changes take effect when the draft is published.
// See
// <u>[Using sequences with the API](/sequences/using-the-api#editing-a-draft)</u>
// for the draft and version model.
//
// Returns 409 when `expectedVersion` is not the open draft’s `version`, or for a
// `steps` save while the draft has unfinished edits in Lightfield; retrieve the
// draft and retry. A refused save changes nothing: 400 `invalid_configuration`
// lists every problem under `issues`, 400 `referenced_resource_missing` names a
// reviewer or sender that does not exist, and a value outside its field’s
// documented bounds returns 400 naming the field in `param`. See
// <u>[Sequence errors](/using-the-api/errors/#sequence-errors)</u>.
//
// **[Required scope](/using-the-api/scopes/):** `sequences:update`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *SequenceService) UpdateDraft(ctx context.Context, id string, body SequenceUpdateDraftParams, opts ...option.RequestOption) (res *SequenceUpdateDraftResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/sequences/%s/draft", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Enrolls the contacts in `add` and cancels the open enrollments of the contacts
// in `remove`, in one request: if any addition is invalid, nothing changes. Send
// add, remove or both, with at most 25 contact IDs in total; duplicate IDs are
// ignored, and an ID cannot be in both lists. The response has one result per
// contact: `enrolled`, `already_enrolled`, `unenrolled`, or `no_active_enrollment`
// for a removal with nothing open.
//
// In a sequence with both email and LinkedIn steps, a contact with only one of the
// two is enrolled and `missingChannel` names the other: its steps on that channel
// skip. A contact with neither cannot be enrolled.
//
// A contact already enrolled, paused included, is left as is; one whose earlier
// enrollment ended is enrolled again. Cancelling stops the contact’s remaining
// steps and leaves the enrollment readable with status `CANCELLED`. A paused
// sequence accepts enrollments and sends to them once it is activated; sending
// starts asynchronously.
//
// New enrollments send as the member the API key belongs to unless `sendAs` names
// another member or `ANY` sender. A contact hears from one person on every
// channel, so that person needs a healthy sender on the sequence for each channel
// its steps use.
//
// Returns 400 `sequence_not_published` for a sequence that has never been
// published, 400 `no_selectable_sender` when no one `sendAs` allows can send on
// every channel, and 400 `invalid_configuration` with `invalidContacts` naming
// each contact that cannot be enrolled and why. See
// <u>[Sequence errors](/using-the-api/errors/#sequence-errors)</u>.
//
// **[Required scope](/using-the-api/scopes/):** `sequences:update`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *SequenceService) UpdateEnrollments(ctx context.Context, id string, body SequenceUpdateEnrollmentsParams, opts ...option.RequestOption) (res *SequenceUpdateEnrollmentsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/sequences/%s/enrollments", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

type SequenceActivateResponse struct {
	// Unique identifier of the sequence.
	ID string `json:"id" api:"required"`
	// Channels the published steps send on; empty before the first publish.
	//
	// Any of "EMAIL", "LINKEDIN".
	Channels []string `json:"channels" api:"required"`
	// ISO 8601 creation timestamp.
	CreatedAt string `json:"createdAt" api:"required"`
	// Published configuration, or null before the first publish.
	Definition SequenceActivateResponseDefinition `json:"definition" api:"required"`
	// When the sequence was first activated.
	FirstActivatedAt string `json:"firstActivatedAt" api:"required"`
	// When the sequence was most recently activated.
	LastActivatedAt string `json:"lastActivatedAt" api:"required"`
	// Name of the sequence.
	Name string `json:"name" api:"required"`
	// Always `sequence`.
	//
	// Any of "sequence".
	ObjectType SequenceActivateResponseObjectType `json:"objectType" api:"required"`
	// Extra members who may approve this sequence’s `FOR_REVIEW` messages before they
	// send. The sending member and the sequence’s creator always review, whether or
	// not they are listed.
	Reviewers []SequenceActivateResponseReviewer `json:"reviewers" api:"required"`
	// The senders this sequence sends from; new contacts rotate across them. An
	// archived sender stays listed but never sends; any change to the list drops it.
	Senders []SequenceActivateResponseSender `json:"senders" api:"required"`
	// `DRAFT` has not been published; `ACTIVE` is enabled for sending; `DEACTIVATED`
	// is published but paused.
	//
	// Any of "DRAFT", "ACTIVE", "DEACTIVATED".
	Status SequenceActivateResponseStatus `json:"status" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID               respjson.Field
		Channels         respjson.Field
		CreatedAt        respjson.Field
		Definition       respjson.Field
		FirstActivatedAt respjson.Field
		LastActivatedAt  respjson.Field
		Name             respjson.Field
		ObjectType       respjson.Field
		Reviewers        respjson.Field
		Senders          respjson.Field
		Status           respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceActivateResponse) RawJSON() string { return r.JSON.raw }
func (r *SequenceActivateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Published configuration, or null before the first publish.
type SequenceActivateResponseDefinition struct {
	// What this version of the sequence is for.
	Description string `json:"description" api:"required"`
	// Messaging inputs that frame every step.
	Messaging SequenceActivateResponseDefinitionMessaging `json:"messaging" api:"required"`
	// How the whole sequence paces each step type it sends, keyed by sequence step
	// type.
	Pacing SequenceActivateResponseDefinitionPacing `json:"pacing" api:"required"`
	// Send priority relative to other sequences.
	//
	// Any of "HIGH", "NORMAL".
	Priority string `json:"priority" api:"required"`
	// When the sequence may send.
	SendWindow SequenceActivateResponseDefinitionSendWindow `json:"sendWindow" api:"required"`
	// Email, LinkedIn and wait steps in execution order.
	Steps []SequenceActivateResponseDefinitionStepUnion `json:"steps" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		Messaging   respjson.Field
		Pacing      respjson.Field
		Priority    respjson.Field
		SendWindow  respjson.Field
		Steps       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceActivateResponseDefinition) RawJSON() string { return r.JSON.raw }
func (r *SequenceActivateResponseDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Messaging inputs that frame every step.
type SequenceActivateResponseDefinitionMessaging struct {
	// What the recipient is asked to do.
	CallToAction string `json:"callToAction" api:"required"`
	// Who the sequence targets.
	Persona string `json:"persona" api:"required"`
	// Why the outreach is timely.
	Trigger string `json:"trigger" api:"required"`
	// The value proposition.
	ValueProp string `json:"valueProp" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallToAction respjson.Field
		Persona      respjson.Field
		Trigger      respjson.Field
		ValueProp    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceActivateResponseDefinitionMessaging) RawJSON() string { return r.JSON.raw }
func (r *SequenceActivateResponseDefinitionMessaging) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How the whole sequence paces each step type it sends, keyed by sequence step
// type.
type SequenceActivateResponseDefinitionPacing struct {
	// Email steps.
	Email SequenceActivateResponseDefinitionPacingEmail `json:"EMAIL" api:"required"`
	// LinkedIn connection requests.
	LinkedinInvite SequenceActivateResponseDefinitionPacingLinkedinInvite `json:"LINKEDIN_INVITE" api:"required"`
	// LinkedIn messages.
	LinkedinMessage SequenceActivateResponseDefinitionPacingLinkedinMessage `json:"LINKEDIN_MESSAGE" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Email           respjson.Field
		LinkedinInvite  respjson.Field
		LinkedinMessage respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceActivateResponseDefinitionPacing) RawJSON() string { return r.JSON.raw }
func (r *SequenceActivateResponseDefinitionPacing) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Email steps.
type SequenceActivateResponseDefinitionPacingEmail struct {
	// Most sends of this step type across the whole sequence in any rolling 24 hours,
	// or null when the sequence sets no daily cap. Workspace and sender limits still
	// apply.
	DailyLimit int64 `json:"dailyLimit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DailyLimit  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceActivateResponseDefinitionPacingEmail) RawJSON() string { return r.JSON.raw }
func (r *SequenceActivateResponseDefinitionPacingEmail) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// LinkedIn connection requests.
type SequenceActivateResponseDefinitionPacingLinkedinInvite struct {
	// Most sends of this step type across the whole sequence in any rolling 24 hours,
	// or null when the sequence sets no daily cap. Workspace and sender limits still
	// apply.
	DailyLimit int64 `json:"dailyLimit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DailyLimit  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceActivateResponseDefinitionPacingLinkedinInvite) RawJSON() string { return r.JSON.raw }
func (r *SequenceActivateResponseDefinitionPacingLinkedinInvite) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// LinkedIn messages.
type SequenceActivateResponseDefinitionPacingLinkedinMessage struct {
	// Most sends of this step type across the whole sequence in any rolling 24 hours,
	// or null when the sequence sets no daily cap. Workspace and sender limits still
	// apply.
	DailyLimit int64 `json:"dailyLimit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DailyLimit  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceActivateResponseDefinitionPacingLinkedinMessage) RawJSON() string { return r.JSON.raw }
func (r *SequenceActivateResponseDefinitionPacingLinkedinMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// When the sequence may send.
type SequenceActivateResponseDefinitionSendWindow struct {
	// Days sends may go out, 0 = Sunday.
	DaysOfWeek []int64 `json:"daysOfWeek" api:"required"`
	// Local hour sends stop, exclusive (1–24).
	EndHour int64 `json:"endHour" api:"required"`
	// First local hour sends may go out (0–23).
	StartHour int64 `json:"startHour" api:"required"`
	// IANA timezone of the window.
	Timezone string `json:"timezone" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DaysOfWeek  respjson.Field
		EndHour     respjson.Field
		StartHour   respjson.Field
		Timezone    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceActivateResponseDefinitionSendWindow) RawJSON() string { return r.JSON.raw }
func (r *SequenceActivateResponseDefinitionSendWindow) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// SequenceActivateResponseDefinitionStepUnion contains all possible properties and
// values from [SequenceActivateResponseDefinitionStepObject],
// [SequenceActivateResponseDefinitionStepObject2],
// [SequenceActivateResponseDefinitionStepObject3],
// [SequenceActivateResponseDefinitionStepObject4],
// [SequenceActivateResponseDefinitionStepObject5],
// [SequenceActivateResponseDefinitionStepObject6].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type SequenceActivateResponseDefinitionStepUnion struct {
	ID           string `json:"id"`
	DeliveryMode string `json:"deliveryMode"`
	Mode         string `json:"mode"`
	Name         string `json:"name"`
	Prompt       string `json:"prompt"`
	Type         string `json:"type"`
	Threading    string `json:"threading"`
	IncludeNote  bool   `json:"includeNote"`
	// This field is a union of
	// [SequenceActivateResponseDefinitionStepObject3Template],
	// [SequenceActivateResponseDefinitionStepObject4Template],
	// [SequenceActivateResponseDefinitionStepObject5Template]
	Template SequenceActivateResponseDefinitionStepUnionTemplate `json:"template"`
	// This field is from variant [SequenceActivateResponseDefinitionStepObject6].
	Duration int64 `json:"duration"`
	// This field is from variant [SequenceActivateResponseDefinitionStepObject6].
	Unit string `json:"unit"`
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Prompt       respjson.Field
		Type         respjson.Field
		Threading    respjson.Field
		IncludeNote  respjson.Field
		Template     respjson.Field
		Duration     respjson.Field
		Unit         respjson.Field
		raw          string
	} `json:"-"`
}

func (u SequenceActivateResponseDefinitionStepUnion) AsSequenceActivateResponseDefinitionStepObject() (v SequenceActivateResponseDefinitionStepObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceActivateResponseDefinitionStepUnion) AsSequenceActivateResponseDefinitionStepObject2() (v SequenceActivateResponseDefinitionStepObject2) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceActivateResponseDefinitionStepUnion) AsSequenceActivateResponseDefinitionStepObject3() (v SequenceActivateResponseDefinitionStepObject3) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceActivateResponseDefinitionStepUnion) AsSequenceActivateResponseDefinitionStepObject4() (v SequenceActivateResponseDefinitionStepObject4) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceActivateResponseDefinitionStepUnion) AsSequenceActivateResponseDefinitionStepObject5() (v SequenceActivateResponseDefinitionStepObject5) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceActivateResponseDefinitionStepUnion) AsSequenceActivateResponseDefinitionStepObject6() (v SequenceActivateResponseDefinitionStepObject6) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u SequenceActivateResponseDefinitionStepUnion) RawJSON() string { return u.JSON.raw }

func (r *SequenceActivateResponseDefinitionStepUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// SequenceActivateResponseDefinitionStepUnionTemplate is an implicit subunion of
// [SequenceActivateResponseDefinitionStepUnion].
// SequenceActivateResponseDefinitionStepUnionTemplate provides convenient access
// to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [SequenceActivateResponseDefinitionStepUnion].
type SequenceActivateResponseDefinitionStepUnionTemplate struct {
	Body string `json:"body"`
	// This field is from variant
	// [SequenceActivateResponseDefinitionStepObject3Template].
	Subject string `json:"subject"`
	JSON    struct {
		Body    respjson.Field
		Subject respjson.Field
		raw     string
	} `json:"-"`
}

func (r *SequenceActivateResponseDefinitionStepUnionTemplate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceActivateResponseDefinitionStepObject struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "AGENT".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// Instructions the agent follows when composing this message.
	Prompt string `json:"prompt" api:"required"`
	// Step type.
	//
	// Any of "EMAIL", "LINKEDIN_MESSAGE".
	Type string `json:"type" api:"required"`
	// Email steps only. `REPLY` sends the email as a reply in the thread of the email
	// sent just before it, under that thread's subject; `NEW_THREAD` sends it as a new
	// email with its own subject. The first email always starts a thread.
	//
	// Any of "REPLY", "NEW_THREAD".
	Threading string `json:"threading"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Prompt       respjson.Field
		Type         respjson.Field
		Threading    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceActivateResponseDefinitionStepObject) RawJSON() string { return r.JSON.raw }
func (r *SequenceActivateResponseDefinitionStepObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceActivateResponseDefinitionStepObject2 struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// Whether the connection request carries a note. A step authored before this
	// setting existed reads as true.
	IncludeNote bool `json:"includeNote" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "AGENT".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// Instructions the agent follows when composing this message.
	Prompt string `json:"prompt" api:"required"`
	// Step type.
	//
	// Any of "LINKEDIN_INVITE".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		IncludeNote  respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Prompt       respjson.Field
		Type         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceActivateResponseDefinitionStepObject2) RawJSON() string { return r.JSON.raw }
func (r *SequenceActivateResponseDefinitionStepObject2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceActivateResponseDefinitionStepObject3 struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "TEMPLATE".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// The email every contact receives.
	Template SequenceActivateResponseDefinitionStepObject3Template `json:"template" api:"required"`
	// Step type.
	//
	// Any of "EMAIL".
	Type string `json:"type" api:"required"`
	// Email steps only. `REPLY` sends the email as a reply in the thread of the email
	// sent just before it, under that thread's subject; `NEW_THREAD` sends it as a new
	// email with its own subject. The first email always starts a thread.
	//
	// Any of "REPLY", "NEW_THREAD".
	Threading string `json:"threading"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Template     respjson.Field
		Type         respjson.Field
		Threading    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceActivateResponseDefinitionStepObject3) RawJSON() string { return r.JSON.raw }
func (r *SequenceActivateResponseDefinitionStepObject3) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The email every contact receives.
type SequenceActivateResponseDefinitionStepObject3Template struct {
	// Email body as Markdown, without the sign-off or signature, which are added when
	// the message is written. Each `{{ }}` is a variable filled in per contact, with a
	// fallback for a contact missing the value; a field variable names the field by
	// the `ad_` ID the field-definitions endpoints list.
	Body string `json:"body" api:"required"`
	// Plain-text subject line. Each `{{ }}` is a variable filled in per contact, with
	// a fallback for a contact missing the value; a field variable names the field by
	// the `ad_` ID the field-definitions endpoints list.
	Subject string `json:"subject" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		Subject     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceActivateResponseDefinitionStepObject3Template) RawJSON() string { return r.JSON.raw }
func (r *SequenceActivateResponseDefinitionStepObject3Template) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceActivateResponseDefinitionStepObject4 struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "TEMPLATE".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// The message every contact receives; for an invite, its connection note, sent
	// only with `includeNote`.
	Template SequenceActivateResponseDefinitionStepObject4Template `json:"template" api:"required"`
	// Step type.
	//
	// Any of "LINKEDIN_MESSAGE".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Template     respjson.Field
		Type         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceActivateResponseDefinitionStepObject4) RawJSON() string { return r.JSON.raw }
func (r *SequenceActivateResponseDefinitionStepObject4) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The message every contact receives; for an invite, its connection note, sent
// only with `includeNote`.
type SequenceActivateResponseDefinitionStepObject4Template struct {
	// Plain-text message. Each `{{ }}` is a variable filled in per contact, with a
	// fallback for a contact missing the value; a field variable names the field by
	// the `ad_` ID the field-definitions endpoints list.
	Body string `json:"body" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceActivateResponseDefinitionStepObject4Template) RawJSON() string { return r.JSON.raw }
func (r *SequenceActivateResponseDefinitionStepObject4Template) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceActivateResponseDefinitionStepObject5 struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// Whether the connection request carries a note. A step authored before this
	// setting existed reads as true.
	IncludeNote bool `json:"includeNote" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "TEMPLATE".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// The message every contact receives; for an invite, its connection note, sent
	// only with `includeNote`.
	Template SequenceActivateResponseDefinitionStepObject5Template `json:"template" api:"required"`
	// Step type.
	//
	// Any of "LINKEDIN_INVITE".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		IncludeNote  respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Template     respjson.Field
		Type         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceActivateResponseDefinitionStepObject5) RawJSON() string { return r.JSON.raw }
func (r *SequenceActivateResponseDefinitionStepObject5) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The message every contact receives; for an invite, its connection note, sent
// only with `includeNote`.
type SequenceActivateResponseDefinitionStepObject5Template struct {
	// Plain-text message. Each `{{ }}` is a variable filled in per contact, with a
	// fallback for a contact missing the value; a field variable names the field by
	// the `ad_` ID the field-definitions endpoints list.
	Body string `json:"body" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceActivateResponseDefinitionStepObject5Template) RawJSON() string { return r.JSON.raw }
func (r *SequenceActivateResponseDefinitionStepObject5Template) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceActivateResponseDefinitionStepObject6 struct {
	// Step identifier.
	ID string `json:"id" api:"required"`
	// Length of the wait.
	Duration int64 `json:"duration" api:"required"`
	// `WAIT` pauses for a fixed time; `WAIT_FOR_CONNECTION` waits up to that long for
	// a LinkedIn invite to be accepted.
	//
	// Any of "WAIT", "WAIT_FOR_CONNECTION".
	Type string `json:"type" api:"required"`
	// Unit of `duration`.
	//
	// Any of "DAY", "MINUTE".
	Unit string `json:"unit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Duration    respjson.Field
		Type        respjson.Field
		Unit        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceActivateResponseDefinitionStepObject6) RawJSON() string { return r.JSON.raw }
func (r *SequenceActivateResponseDefinitionStepObject6) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Always `sequence`.
type SequenceActivateResponseObjectType string

const (
	SequenceActivateResponseObjectTypeSequence SequenceActivateResponseObjectType = "sequence"
)

type SequenceActivateResponseReviewer struct {
	// ID of the member.
	ID string `json:"id" api:"required"`
	// Always `member`.
	//
	// Any of "member".
	ObjectType string `json:"objectType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ObjectType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceActivateResponseReviewer) RawJSON() string { return r.JSON.raw }
func (r *SequenceActivateResponseReviewer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceActivateResponseSender struct {
	// ID of the sender.
	ID string `json:"id" api:"required"`
	// Always `sender`.
	//
	// Any of "sender".
	ObjectType string `json:"objectType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ObjectType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceActivateResponseSender) RawJSON() string { return r.JSON.raw }
func (r *SequenceActivateResponseSender) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `DRAFT` has not been published; `ACTIVE` is enabled for sending; `DEACTIVATED`
// is published but paused.
type SequenceActivateResponseStatus string

const (
	SequenceActivateResponseStatusDraft       SequenceActivateResponseStatus = "DRAFT"
	SequenceActivateResponseStatusActive      SequenceActivateResponseStatus = "ACTIVE"
	SequenceActivateResponseStatusDeactivated SequenceActivateResponseStatus = "DEACTIVATED"
)

type SequenceCreateResponse struct {
	// Channels the draft's steps send on.
	//
	// Any of "EMAIL", "LINKEDIN".
	Channels []string `json:"channels" api:"required"`
	// The draft configuration, in the same shape as a published definition.
	Definition SequenceCreateResponseDefinition `json:"definition" api:"required"`
	// Name the sequence takes when the draft is published.
	Name string `json:"name" api:"required"`
	// What publishing this draft would change for contacts already in the sequence;
	// empty when nothing is affected. Before the first publish, the only possible
	// warning is a proposed sender that was archived and would be left off.
	PublishWarnings []SequenceCreateResponsePublishWarning `json:"publishWarnings" api:"required"`
	// Extra members who may approve this sequence’s `FOR_REVIEW` messages before they
	// send. The sending member and the sequence’s creator always review, whether or
	// not they are listed.
	Reviewers []SequenceCreateResponseReviewer `json:"reviewers" api:"required"`
	// The senders this draft will publish; new contacts rotate across them. Until a
	// save changes it, this is the sequence’s live list. An archived sender stays
	// listed but never sends; any change to the list drops it.
	Senders []SequenceCreateResponseSender `json:"senders" api:"required"`
	// The sequence this draft belongs to.
	SequenceID string `json:"sequenceId" api:"required"`
	// When the draft last changed.
	UpdatedAt string `json:"updatedAt" api:"required"`
	// Opaque token for the current state of the draft. Send it as `expectedVersion` on
	// the next save, publish or discard; it changes whenever anyone edits the draft.
	Version string `json:"version" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Channels        respjson.Field
		Definition      respjson.Field
		Name            respjson.Field
		PublishWarnings respjson.Field
		Reviewers       respjson.Field
		Senders         respjson.Field
		SequenceID      respjson.Field
		UpdatedAt       respjson.Field
		Version         respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceCreateResponse) RawJSON() string { return r.JSON.raw }
func (r *SequenceCreateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The draft configuration, in the same shape as a published definition.
type SequenceCreateResponseDefinition struct {
	// What this version of the sequence is for.
	Description string `json:"description" api:"required"`
	// Messaging inputs that frame every step.
	Messaging SequenceCreateResponseDefinitionMessaging `json:"messaging" api:"required"`
	// How the whole sequence paces each step type it sends, keyed by sequence step
	// type.
	Pacing SequenceCreateResponseDefinitionPacing `json:"pacing" api:"required"`
	// Send priority relative to other sequences.
	//
	// Any of "HIGH", "NORMAL".
	Priority string `json:"priority" api:"required"`
	// When the sequence may send.
	SendWindow SequenceCreateResponseDefinitionSendWindow `json:"sendWindow" api:"required"`
	// Email, LinkedIn and wait steps in execution order.
	Steps []SequenceCreateResponseDefinitionStepUnion `json:"steps" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		Messaging   respjson.Field
		Pacing      respjson.Field
		Priority    respjson.Field
		SendWindow  respjson.Field
		Steps       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceCreateResponseDefinition) RawJSON() string { return r.JSON.raw }
func (r *SequenceCreateResponseDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Messaging inputs that frame every step.
type SequenceCreateResponseDefinitionMessaging struct {
	// What the recipient is asked to do.
	CallToAction string `json:"callToAction" api:"required"`
	// Who the sequence targets.
	Persona string `json:"persona" api:"required"`
	// Why the outreach is timely.
	Trigger string `json:"trigger" api:"required"`
	// The value proposition.
	ValueProp string `json:"valueProp" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallToAction respjson.Field
		Persona      respjson.Field
		Trigger      respjson.Field
		ValueProp    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceCreateResponseDefinitionMessaging) RawJSON() string { return r.JSON.raw }
func (r *SequenceCreateResponseDefinitionMessaging) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How the whole sequence paces each step type it sends, keyed by sequence step
// type.
type SequenceCreateResponseDefinitionPacing struct {
	// Email steps.
	Email SequenceCreateResponseDefinitionPacingEmail `json:"EMAIL" api:"required"`
	// LinkedIn connection requests.
	LinkedinInvite SequenceCreateResponseDefinitionPacingLinkedinInvite `json:"LINKEDIN_INVITE" api:"required"`
	// LinkedIn messages.
	LinkedinMessage SequenceCreateResponseDefinitionPacingLinkedinMessage `json:"LINKEDIN_MESSAGE" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Email           respjson.Field
		LinkedinInvite  respjson.Field
		LinkedinMessage respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceCreateResponseDefinitionPacing) RawJSON() string { return r.JSON.raw }
func (r *SequenceCreateResponseDefinitionPacing) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Email steps.
type SequenceCreateResponseDefinitionPacingEmail struct {
	// Most sends of this step type across the whole sequence in any rolling 24 hours,
	// or null when the sequence sets no daily cap. Workspace and sender limits still
	// apply.
	DailyLimit int64 `json:"dailyLimit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DailyLimit  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceCreateResponseDefinitionPacingEmail) RawJSON() string { return r.JSON.raw }
func (r *SequenceCreateResponseDefinitionPacingEmail) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// LinkedIn connection requests.
type SequenceCreateResponseDefinitionPacingLinkedinInvite struct {
	// Most sends of this step type across the whole sequence in any rolling 24 hours,
	// or null when the sequence sets no daily cap. Workspace and sender limits still
	// apply.
	DailyLimit int64 `json:"dailyLimit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DailyLimit  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceCreateResponseDefinitionPacingLinkedinInvite) RawJSON() string { return r.JSON.raw }
func (r *SequenceCreateResponseDefinitionPacingLinkedinInvite) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// LinkedIn messages.
type SequenceCreateResponseDefinitionPacingLinkedinMessage struct {
	// Most sends of this step type across the whole sequence in any rolling 24 hours,
	// or null when the sequence sets no daily cap. Workspace and sender limits still
	// apply.
	DailyLimit int64 `json:"dailyLimit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DailyLimit  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceCreateResponseDefinitionPacingLinkedinMessage) RawJSON() string { return r.JSON.raw }
func (r *SequenceCreateResponseDefinitionPacingLinkedinMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// When the sequence may send.
type SequenceCreateResponseDefinitionSendWindow struct {
	// Days sends may go out, 0 = Sunday.
	DaysOfWeek []int64 `json:"daysOfWeek" api:"required"`
	// Local hour sends stop, exclusive (1–24).
	EndHour int64 `json:"endHour" api:"required"`
	// First local hour sends may go out (0–23).
	StartHour int64 `json:"startHour" api:"required"`
	// IANA timezone of the window.
	Timezone string `json:"timezone" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DaysOfWeek  respjson.Field
		EndHour     respjson.Field
		StartHour   respjson.Field
		Timezone    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceCreateResponseDefinitionSendWindow) RawJSON() string { return r.JSON.raw }
func (r *SequenceCreateResponseDefinitionSendWindow) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// SequenceCreateResponseDefinitionStepUnion contains all possible properties and
// values from [SequenceCreateResponseDefinitionStepObject],
// [SequenceCreateResponseDefinitionStepObject2],
// [SequenceCreateResponseDefinitionStepObject3],
// [SequenceCreateResponseDefinitionStepObject4],
// [SequenceCreateResponseDefinitionStepObject5],
// [SequenceCreateResponseDefinitionStepObject6].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type SequenceCreateResponseDefinitionStepUnion struct {
	ID           string `json:"id"`
	DeliveryMode string `json:"deliveryMode"`
	Mode         string `json:"mode"`
	Name         string `json:"name"`
	Prompt       string `json:"prompt"`
	Type         string `json:"type"`
	Threading    string `json:"threading"`
	IncludeNote  bool   `json:"includeNote"`
	// This field is a union of [SequenceCreateResponseDefinitionStepObject3Template],
	// [SequenceCreateResponseDefinitionStepObject4Template],
	// [SequenceCreateResponseDefinitionStepObject5Template]
	Template SequenceCreateResponseDefinitionStepUnionTemplate `json:"template"`
	// This field is from variant [SequenceCreateResponseDefinitionStepObject6].
	Duration int64 `json:"duration"`
	// This field is from variant [SequenceCreateResponseDefinitionStepObject6].
	Unit string `json:"unit"`
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Prompt       respjson.Field
		Type         respjson.Field
		Threading    respjson.Field
		IncludeNote  respjson.Field
		Template     respjson.Field
		Duration     respjson.Field
		Unit         respjson.Field
		raw          string
	} `json:"-"`
}

func (u SequenceCreateResponseDefinitionStepUnion) AsSequenceCreateResponseDefinitionStepObject() (v SequenceCreateResponseDefinitionStepObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceCreateResponseDefinitionStepUnion) AsSequenceCreateResponseDefinitionStepObject2() (v SequenceCreateResponseDefinitionStepObject2) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceCreateResponseDefinitionStepUnion) AsSequenceCreateResponseDefinitionStepObject3() (v SequenceCreateResponseDefinitionStepObject3) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceCreateResponseDefinitionStepUnion) AsSequenceCreateResponseDefinitionStepObject4() (v SequenceCreateResponseDefinitionStepObject4) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceCreateResponseDefinitionStepUnion) AsSequenceCreateResponseDefinitionStepObject5() (v SequenceCreateResponseDefinitionStepObject5) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceCreateResponseDefinitionStepUnion) AsSequenceCreateResponseDefinitionStepObject6() (v SequenceCreateResponseDefinitionStepObject6) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u SequenceCreateResponseDefinitionStepUnion) RawJSON() string { return u.JSON.raw }

func (r *SequenceCreateResponseDefinitionStepUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// SequenceCreateResponseDefinitionStepUnionTemplate is an implicit subunion of
// [SequenceCreateResponseDefinitionStepUnion].
// SequenceCreateResponseDefinitionStepUnionTemplate provides convenient access to
// the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [SequenceCreateResponseDefinitionStepUnion].
type SequenceCreateResponseDefinitionStepUnionTemplate struct {
	Body string `json:"body"`
	// This field is from variant
	// [SequenceCreateResponseDefinitionStepObject3Template].
	Subject string `json:"subject"`
	JSON    struct {
		Body    respjson.Field
		Subject respjson.Field
		raw     string
	} `json:"-"`
}

func (r *SequenceCreateResponseDefinitionStepUnionTemplate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceCreateResponseDefinitionStepObject struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "AGENT".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// Instructions the agent follows when composing this message.
	Prompt string `json:"prompt" api:"required"`
	// Step type.
	//
	// Any of "EMAIL", "LINKEDIN_MESSAGE".
	Type string `json:"type" api:"required"`
	// Email steps only. `REPLY` sends the email as a reply in the thread of the email
	// sent just before it, under that thread's subject; `NEW_THREAD` sends it as a new
	// email with its own subject. The first email always starts a thread.
	//
	// Any of "REPLY", "NEW_THREAD".
	Threading string `json:"threading"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Prompt       respjson.Field
		Type         respjson.Field
		Threading    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceCreateResponseDefinitionStepObject) RawJSON() string { return r.JSON.raw }
func (r *SequenceCreateResponseDefinitionStepObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceCreateResponseDefinitionStepObject2 struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// Whether the connection request carries a note. A step authored before this
	// setting existed reads as true.
	IncludeNote bool `json:"includeNote" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "AGENT".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// Instructions the agent follows when composing this message.
	Prompt string `json:"prompt" api:"required"`
	// Step type.
	//
	// Any of "LINKEDIN_INVITE".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		IncludeNote  respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Prompt       respjson.Field
		Type         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceCreateResponseDefinitionStepObject2) RawJSON() string { return r.JSON.raw }
func (r *SequenceCreateResponseDefinitionStepObject2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceCreateResponseDefinitionStepObject3 struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "TEMPLATE".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// The email every contact receives.
	Template SequenceCreateResponseDefinitionStepObject3Template `json:"template" api:"required"`
	// Step type.
	//
	// Any of "EMAIL".
	Type string `json:"type" api:"required"`
	// Email steps only. `REPLY` sends the email as a reply in the thread of the email
	// sent just before it, under that thread's subject; `NEW_THREAD` sends it as a new
	// email with its own subject. The first email always starts a thread.
	//
	// Any of "REPLY", "NEW_THREAD".
	Threading string `json:"threading"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Template     respjson.Field
		Type         respjson.Field
		Threading    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceCreateResponseDefinitionStepObject3) RawJSON() string { return r.JSON.raw }
func (r *SequenceCreateResponseDefinitionStepObject3) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The email every contact receives.
type SequenceCreateResponseDefinitionStepObject3Template struct {
	// Email body as Markdown, without the sign-off or signature, which are added when
	// the message is written. Each `{{ }}` is a variable filled in per contact, with a
	// fallback for a contact missing the value; a field variable names the field by
	// the `ad_` ID the field-definitions endpoints list.
	Body string `json:"body" api:"required"`
	// Plain-text subject line. Each `{{ }}` is a variable filled in per contact, with
	// a fallback for a contact missing the value; a field variable names the field by
	// the `ad_` ID the field-definitions endpoints list.
	Subject string `json:"subject" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		Subject     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceCreateResponseDefinitionStepObject3Template) RawJSON() string { return r.JSON.raw }
func (r *SequenceCreateResponseDefinitionStepObject3Template) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceCreateResponseDefinitionStepObject4 struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "TEMPLATE".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// The message every contact receives; for an invite, its connection note, sent
	// only with `includeNote`.
	Template SequenceCreateResponseDefinitionStepObject4Template `json:"template" api:"required"`
	// Step type.
	//
	// Any of "LINKEDIN_MESSAGE".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Template     respjson.Field
		Type         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceCreateResponseDefinitionStepObject4) RawJSON() string { return r.JSON.raw }
func (r *SequenceCreateResponseDefinitionStepObject4) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The message every contact receives; for an invite, its connection note, sent
// only with `includeNote`.
type SequenceCreateResponseDefinitionStepObject4Template struct {
	// Plain-text message. Each `{{ }}` is a variable filled in per contact, with a
	// fallback for a contact missing the value; a field variable names the field by
	// the `ad_` ID the field-definitions endpoints list.
	Body string `json:"body" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceCreateResponseDefinitionStepObject4Template) RawJSON() string { return r.JSON.raw }
func (r *SequenceCreateResponseDefinitionStepObject4Template) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceCreateResponseDefinitionStepObject5 struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// Whether the connection request carries a note. A step authored before this
	// setting existed reads as true.
	IncludeNote bool `json:"includeNote" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "TEMPLATE".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// The message every contact receives; for an invite, its connection note, sent
	// only with `includeNote`.
	Template SequenceCreateResponseDefinitionStepObject5Template `json:"template" api:"required"`
	// Step type.
	//
	// Any of "LINKEDIN_INVITE".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		IncludeNote  respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Template     respjson.Field
		Type         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceCreateResponseDefinitionStepObject5) RawJSON() string { return r.JSON.raw }
func (r *SequenceCreateResponseDefinitionStepObject5) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The message every contact receives; for an invite, its connection note, sent
// only with `includeNote`.
type SequenceCreateResponseDefinitionStepObject5Template struct {
	// Plain-text message. Each `{{ }}` is a variable filled in per contact, with a
	// fallback for a contact missing the value; a field variable names the field by
	// the `ad_` ID the field-definitions endpoints list.
	Body string `json:"body" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceCreateResponseDefinitionStepObject5Template) RawJSON() string { return r.JSON.raw }
func (r *SequenceCreateResponseDefinitionStepObject5Template) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceCreateResponseDefinitionStepObject6 struct {
	// Step identifier.
	ID string `json:"id" api:"required"`
	// Length of the wait.
	Duration int64 `json:"duration" api:"required"`
	// `WAIT` pauses for a fixed time; `WAIT_FOR_CONNECTION` waits up to that long for
	// a LinkedIn invite to be accepted.
	//
	// Any of "WAIT", "WAIT_FOR_CONNECTION".
	Type string `json:"type" api:"required"`
	// Unit of `duration`.
	//
	// Any of "DAY", "MINUTE".
	Unit string `json:"unit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Duration    respjson.Field
		Type        respjson.Field
		Unit        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceCreateResponseDefinitionStepObject6) RawJSON() string { return r.JSON.raw }
func (r *SequenceCreateResponseDefinitionStepObject6) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceCreateResponsePublishWarning struct {
	// What publishing would change.
	//
	// Any of "delay_shortened", "delay_lengthened", "connection_wait_shortened",
	// "connection_wait_lengthened", "send_schedule_changed",
	// "send_configuration_changed", "send_priority_changed", "senders_changed",
	// "email_sender_pool_emptied", "linkedin_account_pool_emptied",
	// "assigned_sender_removed", "delivery_became_automatic", "invite_note_enabled",
	// "invite_note_disabled", "step_inserted", "automatic_send_step_inserted",
	// "step_removed", "step_type_changed", "step_order_changed",
	// "full_identity_rewrite", "low_identity_overlap".
	Code string `json:"code" api:"required"`
	// What would change, in plain language.
	Message string `json:"message" api:"required"`
	// `destructive` when contacts already in the sequence may skip, repeat or receive
	// a step they would not have; `warning` otherwise.
	//
	// Any of "warning", "destructive".
	Severity string `json:"severity" api:"required"`
	// The steps involved; empty for a sequence-wide change.
	StepIDs []string `json:"stepIds" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code        respjson.Field
		Message     respjson.Field
		Severity    respjson.Field
		StepIDs     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceCreateResponsePublishWarning) RawJSON() string { return r.JSON.raw }
func (r *SequenceCreateResponsePublishWarning) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceCreateResponseReviewer struct {
	// ID of the member.
	ID string `json:"id" api:"required"`
	// Always `member`.
	//
	// Any of "member".
	ObjectType string `json:"objectType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ObjectType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceCreateResponseReviewer) RawJSON() string { return r.JSON.raw }
func (r *SequenceCreateResponseReviewer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceCreateResponseSender struct {
	// ID of the sender.
	ID string `json:"id" api:"required"`
	// Always `sender`.
	//
	// Any of "sender".
	ObjectType string `json:"objectType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ObjectType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceCreateResponseSender) RawJSON() string { return r.JSON.raw }
func (r *SequenceCreateResponseSender) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceDeactivateResponse struct {
	// Unique identifier of the sequence.
	ID string `json:"id" api:"required"`
	// Channels the published steps send on; empty before the first publish.
	//
	// Any of "EMAIL", "LINKEDIN".
	Channels []string `json:"channels" api:"required"`
	// ISO 8601 creation timestamp.
	CreatedAt string `json:"createdAt" api:"required"`
	// Published configuration, or null before the first publish.
	Definition SequenceDeactivateResponseDefinition `json:"definition" api:"required"`
	// When the sequence was first activated.
	FirstActivatedAt string `json:"firstActivatedAt" api:"required"`
	// When the sequence was most recently activated.
	LastActivatedAt string `json:"lastActivatedAt" api:"required"`
	// Name of the sequence.
	Name string `json:"name" api:"required"`
	// Always `sequence`.
	//
	// Any of "sequence".
	ObjectType SequenceDeactivateResponseObjectType `json:"objectType" api:"required"`
	// Extra members who may approve this sequence’s `FOR_REVIEW` messages before they
	// send. The sending member and the sequence’s creator always review, whether or
	// not they are listed.
	Reviewers []SequenceDeactivateResponseReviewer `json:"reviewers" api:"required"`
	// The senders this sequence sends from; new contacts rotate across them. An
	// archived sender stays listed but never sends; any change to the list drops it.
	Senders []SequenceDeactivateResponseSender `json:"senders" api:"required"`
	// `DRAFT` has not been published; `ACTIVE` is enabled for sending; `DEACTIVATED`
	// is published but paused.
	//
	// Any of "DRAFT", "ACTIVE", "DEACTIVATED".
	Status SequenceDeactivateResponseStatus `json:"status" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID               respjson.Field
		Channels         respjson.Field
		CreatedAt        respjson.Field
		Definition       respjson.Field
		FirstActivatedAt respjson.Field
		LastActivatedAt  respjson.Field
		Name             respjson.Field
		ObjectType       respjson.Field
		Reviewers        respjson.Field
		Senders          respjson.Field
		Status           respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceDeactivateResponse) RawJSON() string { return r.JSON.raw }
func (r *SequenceDeactivateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Published configuration, or null before the first publish.
type SequenceDeactivateResponseDefinition struct {
	// What this version of the sequence is for.
	Description string `json:"description" api:"required"`
	// Messaging inputs that frame every step.
	Messaging SequenceDeactivateResponseDefinitionMessaging `json:"messaging" api:"required"`
	// How the whole sequence paces each step type it sends, keyed by sequence step
	// type.
	Pacing SequenceDeactivateResponseDefinitionPacing `json:"pacing" api:"required"`
	// Send priority relative to other sequences.
	//
	// Any of "HIGH", "NORMAL".
	Priority string `json:"priority" api:"required"`
	// When the sequence may send.
	SendWindow SequenceDeactivateResponseDefinitionSendWindow `json:"sendWindow" api:"required"`
	// Email, LinkedIn and wait steps in execution order.
	Steps []SequenceDeactivateResponseDefinitionStepUnion `json:"steps" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		Messaging   respjson.Field
		Pacing      respjson.Field
		Priority    respjson.Field
		SendWindow  respjson.Field
		Steps       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceDeactivateResponseDefinition) RawJSON() string { return r.JSON.raw }
func (r *SequenceDeactivateResponseDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Messaging inputs that frame every step.
type SequenceDeactivateResponseDefinitionMessaging struct {
	// What the recipient is asked to do.
	CallToAction string `json:"callToAction" api:"required"`
	// Who the sequence targets.
	Persona string `json:"persona" api:"required"`
	// Why the outreach is timely.
	Trigger string `json:"trigger" api:"required"`
	// The value proposition.
	ValueProp string `json:"valueProp" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallToAction respjson.Field
		Persona      respjson.Field
		Trigger      respjson.Field
		ValueProp    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceDeactivateResponseDefinitionMessaging) RawJSON() string { return r.JSON.raw }
func (r *SequenceDeactivateResponseDefinitionMessaging) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How the whole sequence paces each step type it sends, keyed by sequence step
// type.
type SequenceDeactivateResponseDefinitionPacing struct {
	// Email steps.
	Email SequenceDeactivateResponseDefinitionPacingEmail `json:"EMAIL" api:"required"`
	// LinkedIn connection requests.
	LinkedinInvite SequenceDeactivateResponseDefinitionPacingLinkedinInvite `json:"LINKEDIN_INVITE" api:"required"`
	// LinkedIn messages.
	LinkedinMessage SequenceDeactivateResponseDefinitionPacingLinkedinMessage `json:"LINKEDIN_MESSAGE" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Email           respjson.Field
		LinkedinInvite  respjson.Field
		LinkedinMessage respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceDeactivateResponseDefinitionPacing) RawJSON() string { return r.JSON.raw }
func (r *SequenceDeactivateResponseDefinitionPacing) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Email steps.
type SequenceDeactivateResponseDefinitionPacingEmail struct {
	// Most sends of this step type across the whole sequence in any rolling 24 hours,
	// or null when the sequence sets no daily cap. Workspace and sender limits still
	// apply.
	DailyLimit int64 `json:"dailyLimit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DailyLimit  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceDeactivateResponseDefinitionPacingEmail) RawJSON() string { return r.JSON.raw }
func (r *SequenceDeactivateResponseDefinitionPacingEmail) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// LinkedIn connection requests.
type SequenceDeactivateResponseDefinitionPacingLinkedinInvite struct {
	// Most sends of this step type across the whole sequence in any rolling 24 hours,
	// or null when the sequence sets no daily cap. Workspace and sender limits still
	// apply.
	DailyLimit int64 `json:"dailyLimit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DailyLimit  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceDeactivateResponseDefinitionPacingLinkedinInvite) RawJSON() string { return r.JSON.raw }
func (r *SequenceDeactivateResponseDefinitionPacingLinkedinInvite) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// LinkedIn messages.
type SequenceDeactivateResponseDefinitionPacingLinkedinMessage struct {
	// Most sends of this step type across the whole sequence in any rolling 24 hours,
	// or null when the sequence sets no daily cap. Workspace and sender limits still
	// apply.
	DailyLimit int64 `json:"dailyLimit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DailyLimit  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceDeactivateResponseDefinitionPacingLinkedinMessage) RawJSON() string {
	return r.JSON.raw
}
func (r *SequenceDeactivateResponseDefinitionPacingLinkedinMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// When the sequence may send.
type SequenceDeactivateResponseDefinitionSendWindow struct {
	// Days sends may go out, 0 = Sunday.
	DaysOfWeek []int64 `json:"daysOfWeek" api:"required"`
	// Local hour sends stop, exclusive (1–24).
	EndHour int64 `json:"endHour" api:"required"`
	// First local hour sends may go out (0–23).
	StartHour int64 `json:"startHour" api:"required"`
	// IANA timezone of the window.
	Timezone string `json:"timezone" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DaysOfWeek  respjson.Field
		EndHour     respjson.Field
		StartHour   respjson.Field
		Timezone    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceDeactivateResponseDefinitionSendWindow) RawJSON() string { return r.JSON.raw }
func (r *SequenceDeactivateResponseDefinitionSendWindow) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// SequenceDeactivateResponseDefinitionStepUnion contains all possible properties
// and values from [SequenceDeactivateResponseDefinitionStepObject],
// [SequenceDeactivateResponseDefinitionStepObject2],
// [SequenceDeactivateResponseDefinitionStepObject3],
// [SequenceDeactivateResponseDefinitionStepObject4],
// [SequenceDeactivateResponseDefinitionStepObject5],
// [SequenceDeactivateResponseDefinitionStepObject6].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type SequenceDeactivateResponseDefinitionStepUnion struct {
	ID           string `json:"id"`
	DeliveryMode string `json:"deliveryMode"`
	Mode         string `json:"mode"`
	Name         string `json:"name"`
	Prompt       string `json:"prompt"`
	Type         string `json:"type"`
	Threading    string `json:"threading"`
	IncludeNote  bool   `json:"includeNote"`
	// This field is a union of
	// [SequenceDeactivateResponseDefinitionStepObject3Template],
	// [SequenceDeactivateResponseDefinitionStepObject4Template],
	// [SequenceDeactivateResponseDefinitionStepObject5Template]
	Template SequenceDeactivateResponseDefinitionStepUnionTemplate `json:"template"`
	// This field is from variant [SequenceDeactivateResponseDefinitionStepObject6].
	Duration int64 `json:"duration"`
	// This field is from variant [SequenceDeactivateResponseDefinitionStepObject6].
	Unit string `json:"unit"`
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Prompt       respjson.Field
		Type         respjson.Field
		Threading    respjson.Field
		IncludeNote  respjson.Field
		Template     respjson.Field
		Duration     respjson.Field
		Unit         respjson.Field
		raw          string
	} `json:"-"`
}

func (u SequenceDeactivateResponseDefinitionStepUnion) AsSequenceDeactivateResponseDefinitionStepObject() (v SequenceDeactivateResponseDefinitionStepObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceDeactivateResponseDefinitionStepUnion) AsSequenceDeactivateResponseDefinitionStepObject2() (v SequenceDeactivateResponseDefinitionStepObject2) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceDeactivateResponseDefinitionStepUnion) AsSequenceDeactivateResponseDefinitionStepObject3() (v SequenceDeactivateResponseDefinitionStepObject3) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceDeactivateResponseDefinitionStepUnion) AsSequenceDeactivateResponseDefinitionStepObject4() (v SequenceDeactivateResponseDefinitionStepObject4) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceDeactivateResponseDefinitionStepUnion) AsSequenceDeactivateResponseDefinitionStepObject5() (v SequenceDeactivateResponseDefinitionStepObject5) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceDeactivateResponseDefinitionStepUnion) AsSequenceDeactivateResponseDefinitionStepObject6() (v SequenceDeactivateResponseDefinitionStepObject6) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u SequenceDeactivateResponseDefinitionStepUnion) RawJSON() string { return u.JSON.raw }

func (r *SequenceDeactivateResponseDefinitionStepUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// SequenceDeactivateResponseDefinitionStepUnionTemplate is an implicit subunion of
// [SequenceDeactivateResponseDefinitionStepUnion].
// SequenceDeactivateResponseDefinitionStepUnionTemplate provides convenient access
// to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [SequenceDeactivateResponseDefinitionStepUnion].
type SequenceDeactivateResponseDefinitionStepUnionTemplate struct {
	Body string `json:"body"`
	// This field is from variant
	// [SequenceDeactivateResponseDefinitionStepObject3Template].
	Subject string `json:"subject"`
	JSON    struct {
		Body    respjson.Field
		Subject respjson.Field
		raw     string
	} `json:"-"`
}

func (r *SequenceDeactivateResponseDefinitionStepUnionTemplate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceDeactivateResponseDefinitionStepObject struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "AGENT".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// Instructions the agent follows when composing this message.
	Prompt string `json:"prompt" api:"required"`
	// Step type.
	//
	// Any of "EMAIL", "LINKEDIN_MESSAGE".
	Type string `json:"type" api:"required"`
	// Email steps only. `REPLY` sends the email as a reply in the thread of the email
	// sent just before it, under that thread's subject; `NEW_THREAD` sends it as a new
	// email with its own subject. The first email always starts a thread.
	//
	// Any of "REPLY", "NEW_THREAD".
	Threading string `json:"threading"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Prompt       respjson.Field
		Type         respjson.Field
		Threading    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceDeactivateResponseDefinitionStepObject) RawJSON() string { return r.JSON.raw }
func (r *SequenceDeactivateResponseDefinitionStepObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceDeactivateResponseDefinitionStepObject2 struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// Whether the connection request carries a note. A step authored before this
	// setting existed reads as true.
	IncludeNote bool `json:"includeNote" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "AGENT".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// Instructions the agent follows when composing this message.
	Prompt string `json:"prompt" api:"required"`
	// Step type.
	//
	// Any of "LINKEDIN_INVITE".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		IncludeNote  respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Prompt       respjson.Field
		Type         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceDeactivateResponseDefinitionStepObject2) RawJSON() string { return r.JSON.raw }
func (r *SequenceDeactivateResponseDefinitionStepObject2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceDeactivateResponseDefinitionStepObject3 struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "TEMPLATE".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// The email every contact receives.
	Template SequenceDeactivateResponseDefinitionStepObject3Template `json:"template" api:"required"`
	// Step type.
	//
	// Any of "EMAIL".
	Type string `json:"type" api:"required"`
	// Email steps only. `REPLY` sends the email as a reply in the thread of the email
	// sent just before it, under that thread's subject; `NEW_THREAD` sends it as a new
	// email with its own subject. The first email always starts a thread.
	//
	// Any of "REPLY", "NEW_THREAD".
	Threading string `json:"threading"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Template     respjson.Field
		Type         respjson.Field
		Threading    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceDeactivateResponseDefinitionStepObject3) RawJSON() string { return r.JSON.raw }
func (r *SequenceDeactivateResponseDefinitionStepObject3) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The email every contact receives.
type SequenceDeactivateResponseDefinitionStepObject3Template struct {
	// Email body as Markdown, without the sign-off or signature, which are added when
	// the message is written. Each `{{ }}` is a variable filled in per contact, with a
	// fallback for a contact missing the value; a field variable names the field by
	// the `ad_` ID the field-definitions endpoints list.
	Body string `json:"body" api:"required"`
	// Plain-text subject line. Each `{{ }}` is a variable filled in per contact, with
	// a fallback for a contact missing the value; a field variable names the field by
	// the `ad_` ID the field-definitions endpoints list.
	Subject string `json:"subject" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		Subject     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceDeactivateResponseDefinitionStepObject3Template) RawJSON() string { return r.JSON.raw }
func (r *SequenceDeactivateResponseDefinitionStepObject3Template) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceDeactivateResponseDefinitionStepObject4 struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "TEMPLATE".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// The message every contact receives; for an invite, its connection note, sent
	// only with `includeNote`.
	Template SequenceDeactivateResponseDefinitionStepObject4Template `json:"template" api:"required"`
	// Step type.
	//
	// Any of "LINKEDIN_MESSAGE".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Template     respjson.Field
		Type         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceDeactivateResponseDefinitionStepObject4) RawJSON() string { return r.JSON.raw }
func (r *SequenceDeactivateResponseDefinitionStepObject4) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The message every contact receives; for an invite, its connection note, sent
// only with `includeNote`.
type SequenceDeactivateResponseDefinitionStepObject4Template struct {
	// Plain-text message. Each `{{ }}` is a variable filled in per contact, with a
	// fallback for a contact missing the value; a field variable names the field by
	// the `ad_` ID the field-definitions endpoints list.
	Body string `json:"body" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceDeactivateResponseDefinitionStepObject4Template) RawJSON() string { return r.JSON.raw }
func (r *SequenceDeactivateResponseDefinitionStepObject4Template) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceDeactivateResponseDefinitionStepObject5 struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// Whether the connection request carries a note. A step authored before this
	// setting existed reads as true.
	IncludeNote bool `json:"includeNote" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "TEMPLATE".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// The message every contact receives; for an invite, its connection note, sent
	// only with `includeNote`.
	Template SequenceDeactivateResponseDefinitionStepObject5Template `json:"template" api:"required"`
	// Step type.
	//
	// Any of "LINKEDIN_INVITE".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		IncludeNote  respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Template     respjson.Field
		Type         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceDeactivateResponseDefinitionStepObject5) RawJSON() string { return r.JSON.raw }
func (r *SequenceDeactivateResponseDefinitionStepObject5) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The message every contact receives; for an invite, its connection note, sent
// only with `includeNote`.
type SequenceDeactivateResponseDefinitionStepObject5Template struct {
	// Plain-text message. Each `{{ }}` is a variable filled in per contact, with a
	// fallback for a contact missing the value; a field variable names the field by
	// the `ad_` ID the field-definitions endpoints list.
	Body string `json:"body" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceDeactivateResponseDefinitionStepObject5Template) RawJSON() string { return r.JSON.raw }
func (r *SequenceDeactivateResponseDefinitionStepObject5Template) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceDeactivateResponseDefinitionStepObject6 struct {
	// Step identifier.
	ID string `json:"id" api:"required"`
	// Length of the wait.
	Duration int64 `json:"duration" api:"required"`
	// `WAIT` pauses for a fixed time; `WAIT_FOR_CONNECTION` waits up to that long for
	// a LinkedIn invite to be accepted.
	//
	// Any of "WAIT", "WAIT_FOR_CONNECTION".
	Type string `json:"type" api:"required"`
	// Unit of `duration`.
	//
	// Any of "DAY", "MINUTE".
	Unit string `json:"unit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Duration    respjson.Field
		Type        respjson.Field
		Unit        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceDeactivateResponseDefinitionStepObject6) RawJSON() string { return r.JSON.raw }
func (r *SequenceDeactivateResponseDefinitionStepObject6) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Always `sequence`.
type SequenceDeactivateResponseObjectType string

const (
	SequenceDeactivateResponseObjectTypeSequence SequenceDeactivateResponseObjectType = "sequence"
)

type SequenceDeactivateResponseReviewer struct {
	// ID of the member.
	ID string `json:"id" api:"required"`
	// Always `member`.
	//
	// Any of "member".
	ObjectType string `json:"objectType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ObjectType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceDeactivateResponseReviewer) RawJSON() string { return r.JSON.raw }
func (r *SequenceDeactivateResponseReviewer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceDeactivateResponseSender struct {
	// ID of the sender.
	ID string `json:"id" api:"required"`
	// Always `sender`.
	//
	// Any of "sender".
	ObjectType string `json:"objectType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ObjectType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceDeactivateResponseSender) RawJSON() string { return r.JSON.raw }
func (r *SequenceDeactivateResponseSender) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `DRAFT` has not been published; `ACTIVE` is enabled for sending; `DEACTIVATED`
// is published but paused.
type SequenceDeactivateResponseStatus string

const (
	SequenceDeactivateResponseStatusDraft       SequenceDeactivateResponseStatus = "DRAFT"
	SequenceDeactivateResponseStatusActive      SequenceDeactivateResponseStatus = "ACTIVE"
	SequenceDeactivateResponseStatusDeactivated SequenceDeactivateResponseStatus = "DEACTIVATED"
)

type SequenceDiscardDraftResponse struct {
	// True when the sequence had never been published, so discarding its only draft
	// deleted it.
	SequenceDeleted bool `json:"sequenceDeleted" api:"required"`
	// The sequence whose draft was discarded.
	SequenceID string `json:"sequenceId" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		SequenceDeleted respjson.Field
		SequenceID      respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceDiscardDraftResponse) RawJSON() string { return r.JSON.raw }
func (r *SequenceDiscardDraftResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceListEnrollmentsResponse struct {
	Data []SequenceListEnrollmentsResponseData `json:"data" api:"required"`
	// Any of "list".
	Object     SequenceListEnrollmentsResponseObject `json:"object" api:"required"`
	TotalCount int64                                 `json:"totalCount" api:"required"`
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
func (r SequenceListEnrollmentsResponse) RawJSON() string { return r.JSON.raw }
func (r *SequenceListEnrollmentsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceListEnrollmentsResponseData struct {
	// Unique identifier of the enrollment.
	ID string `json:"id" api:"required"`
	// When the enrollment was cancelled, or null if it was not.
	CancelledAt string `json:"cancelledAt" api:"required"`
	// When the enrollment completed, or null if it has not.
	CompletedAt string `json:"completedAt" api:"required"`
	// ID of the enrolled contact.
	ContactID string `json:"contactId" api:"required"`
	// ID of the step the contact is on, matching `definition.steps`; null when the
	// contact has no current step the API returns.
	CurrentStepID string `json:"currentStepId" api:"required"`
	// When the contact was enrolled.
	EnrolledAt string `json:"enrolledAt" api:"required"`
	// Member ID of whoever enrolled the contact; null when they are no longer a member
	// or the enrollment was automatic.
	EnrolledBy string `json:"enrolledBy" api:"required"`
	// When `lastActivityKind` happened; null when there has been no activity.
	LastActivityAt string `json:"lastActivityAt" api:"required"`
	// The latest activity on the enrollment. A reply or bounce that ended the
	// enrollment is reported over a later open.
	//
	// Any of "SENT", "OPENED", "REPLIED", "BOUNCED", "INVITED", "CONNECTED", "SEEN".
	LastActivityKind string `json:"lastActivityKind" api:"required"`
	// Estimated time of the next send, from the cadence, send window, pacing and
	// sender; queue order and random gaps can push it later. Null while a message
	// awaits review or is sending, while paused, or when it cannot be estimated.
	NextSendAt string `json:"nextSendAt" api:"required"`
	// Email and LinkedIn steps not yet sent, connection requests included.
	RemainingSends int64 `json:"remainingSends" api:"required"`
	// When the contact first replied, on email or LinkedIn; null if they have not.
	RepliedAt string `json:"repliedAt" api:"required"`
	// `ACTIVE` is progressing; `AWAITING_REVIEW` has a message waiting for approval;
	// `NEEDS_ATTENTION` is held by a failed step, a held draft or an unavailable
	// sender; `PAUSED` is stopped because the sequence is deactivated or it was paused
	// in Lightfield. `REPLIED`, `COMPLETED`, `CANCELLED` and `FAILED` are final. Null,
	// as is `remainingSends`, while a change to the enrollment is being indexed,
	// usually for a few seconds after enrolling, pausing or cancelling.
	//
	// Any of "ACTIVE", "AWAITING_REVIEW", "NEEDS_ATTENTION", "REPLIED", "COMPLETED",
	// "PAUSED", "CANCELLED", "FAILED".
	Status string `json:"status" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID               respjson.Field
		CancelledAt      respjson.Field
		CompletedAt      respjson.Field
		ContactID        respjson.Field
		CurrentStepID    respjson.Field
		EnrolledAt       respjson.Field
		EnrolledBy       respjson.Field
		LastActivityAt   respjson.Field
		LastActivityKind respjson.Field
		NextSendAt       respjson.Field
		RemainingSends   respjson.Field
		RepliedAt        respjson.Field
		Status           respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceListEnrollmentsResponseData) RawJSON() string { return r.JSON.raw }
func (r *SequenceListEnrollmentsResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceListEnrollmentsResponseObject string

const (
	SequenceListEnrollmentsResponseObjectList SequenceListEnrollmentsResponseObject = "list"
)

type SequenceListMessagesResponse struct {
	Data []SequenceListMessagesResponseDataUnion `json:"data" api:"required"`
	// Any of "list".
	Object     SequenceListMessagesResponseObject `json:"object" api:"required"`
	TotalCount int64                              `json:"totalCount" api:"required"`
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
func (r SequenceListMessagesResponse) RawJSON() string { return r.JSON.raw }
func (r *SequenceListMessagesResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// SequenceListMessagesResponseDataUnion contains all possible properties and
// values from [SequenceListMessagesResponseDataOutboundMessage],
// [SequenceListMessagesResponseDataReply].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type SequenceListMessagesResponseDataUnion struct {
	ID string `json:"id"`
	// This field is from variant [SequenceListMessagesResponseDataOutboundMessage].
	AcceptedAt string `json:"acceptedAt"`
	// This field is from variant [SequenceListMessagesResponseDataOutboundMessage].
	BouncedAt    string `json:"bouncedAt"`
	Channel      string `json:"channel"`
	ContactID    string `json:"contactId"`
	CreatedAt    string `json:"createdAt"`
	Direction    string `json:"direction"`
	EnrollmentID string `json:"enrollmentId"`
	// This field is from variant [SequenceListMessagesResponseDataOutboundMessage].
	OpenedAt string `json:"openedAt"`
	// This field is from variant [SequenceListMessagesResponseDataOutboundMessage].
	ReadAt string `json:"readAt"`
	// This field is a union of
	// [SequenceListMessagesResponseDataOutboundMessageReferenceUnion],
	// [SequenceListMessagesResponseDataReplyReferenceUnion]
	Reference SequenceListMessagesResponseDataUnionReference `json:"reference"`
	// This field is from variant [SequenceListMessagesResponseDataOutboundMessage].
	RepliedAt string `json:"repliedAt"`
	// This field is from variant [SequenceListMessagesResponseDataOutboundMessage].
	SentAt           string `json:"sentAt"`
	SequenceStepID   string `json:"sequenceStepId"`
	SequenceStepType string `json:"sequenceStepType"`
	// This field is from variant [SequenceListMessagesResponseDataOutboundMessage].
	Status string `json:"status"`
	// This field is from variant [SequenceListMessagesResponseDataOutboundMessage].
	StatusChangedAt string `json:"statusChangedAt"`
	// This field is from variant [SequenceListMessagesResponseDataReply].
	ReceivedAt string `json:"receivedAt"`
	JSON       struct {
		ID               respjson.Field
		AcceptedAt       respjson.Field
		BouncedAt        respjson.Field
		Channel          respjson.Field
		ContactID        respjson.Field
		CreatedAt        respjson.Field
		Direction        respjson.Field
		EnrollmentID     respjson.Field
		OpenedAt         respjson.Field
		ReadAt           respjson.Field
		Reference        respjson.Field
		RepliedAt        respjson.Field
		SentAt           respjson.Field
		SequenceStepID   respjson.Field
		SequenceStepType respjson.Field
		Status           respjson.Field
		StatusChangedAt  respjson.Field
		ReceivedAt       respjson.Field
		raw              string
	} `json:"-"`
}

func (u SequenceListMessagesResponseDataUnion) AsOutboundMessage() (v SequenceListMessagesResponseDataOutboundMessage) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceListMessagesResponseDataUnion) AsReply() (v SequenceListMessagesResponseDataReply) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u SequenceListMessagesResponseDataUnion) RawJSON() string { return u.JSON.raw }

func (r *SequenceListMessagesResponseDataUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// SequenceListMessagesResponseDataUnionReference is an implicit subunion of
// [SequenceListMessagesResponseDataUnion].
// SequenceListMessagesResponseDataUnionReference provides convenient access to the
// sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [SequenceListMessagesResponseDataUnion].
type SequenceListMessagesResponseDataUnionReference struct {
	ID         string `json:"id"`
	ObjectType string `json:"objectType"`
	JSON       struct {
		ID         respjson.Field
		ObjectType respjson.Field
		raw        string
	} `json:"-"`
}

func (r *SequenceListMessagesResponseDataUnionReference) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceListMessagesResponseDataOutboundMessage struct {
	// Unique identifier of the message.
	ID string `json:"id" api:"required"`
	// When the connection request was accepted; null until then.
	AcceptedAt string `json:"acceptedAt" api:"required"`
	// When the email bounced; null until then.
	BouncedAt string `json:"bouncedAt" api:"required"`
	// Channel the message went over.
	//
	// Any of "EMAIL", "LINKEDIN".
	Channel string `json:"channel" api:"required"`
	// ID of the contact.
	ContactID string `json:"contactId" api:"required"`
	// When the message was created, or when a reply was received. Lists sort by this
	// field, newest first.
	CreatedAt string `json:"createdAt" api:"required"`
	// Always `OUTBOUND`.
	//
	// Any of "OUTBOUND".
	Direction string `json:"direction" api:"required"`
	// ID of the enrollment the message belongs to.
	EnrollmentID string `json:"enrollmentId" api:"required"`
	// When the email was opened; null until then.
	OpenedAt string `json:"openedAt" api:"required"`
	// When the LinkedIn message was read; null until then.
	ReadAt string `json:"readAt" api:"required"`
	// The email or LinkedIn message record behind this sequence message, readable with
	// <u>[Retrieve an email](/api/resources/email/methods/retrieve)</u> or
	// <u>[Retrieve a message](/api/resources/message/methods/retrieve)</u> under their
	// own scopes; null when there is none.
	Reference SequenceListMessagesResponseDataOutboundMessageReferenceUnion `json:"reference" api:"required"`
	// When the contact replied to this message; null until then.
	RepliedAt string `json:"repliedAt" api:"required"`
	// When the message was sent; null until then.
	SentAt string `json:"sentAt" api:"required"`
	// ID of the step that sent the message or, for a reply, the step it replied to.
	SequenceStepID string `json:"sequenceStepId" api:"required"`
	// Type of that step.
	//
	// Any of "EMAIL", "LINKEDIN_MESSAGE", "LINKEDIN_INVITE".
	SequenceStepType string `json:"sequenceStepType" api:"required"`
	// `AWAITING_REVIEW` is waiting for approval; `SCHEDULED` is composed and waiting
	// for its send time; `QUEUED` is due and waiting on the sender. `SENT`, `SKIPPED`,
	// `FAILED` and `CANCELLED` are final.
	//
	// Any of "AWAITING_REVIEW", "SCHEDULED", "QUEUED", "SENT", "SKIPPED", "FAILED",
	// "CANCELLED".
	Status string `json:"status" api:"required"`
	// When `status` last changed.
	StatusChangedAt string `json:"statusChangedAt" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID               respjson.Field
		AcceptedAt       respjson.Field
		BouncedAt        respjson.Field
		Channel          respjson.Field
		ContactID        respjson.Field
		CreatedAt        respjson.Field
		Direction        respjson.Field
		EnrollmentID     respjson.Field
		OpenedAt         respjson.Field
		ReadAt           respjson.Field
		Reference        respjson.Field
		RepliedAt        respjson.Field
		SentAt           respjson.Field
		SequenceStepID   respjson.Field
		SequenceStepType respjson.Field
		Status           respjson.Field
		StatusChangedAt  respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceListMessagesResponseDataOutboundMessage) RawJSON() string { return r.JSON.raw }
func (r *SequenceListMessagesResponseDataOutboundMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// SequenceListMessagesResponseDataOutboundMessageReferenceUnion contains all
// possible properties and values from
// [SequenceListMessagesResponseDataOutboundMessageReferenceEmail],
// [SequenceListMessagesResponseDataOutboundMessageReferenceMessage].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type SequenceListMessagesResponseDataOutboundMessageReferenceUnion struct {
	ID         string `json:"id"`
	ObjectType string `json:"objectType"`
	JSON       struct {
		ID         respjson.Field
		ObjectType respjson.Field
		raw        string
	} `json:"-"`
}

func (u SequenceListMessagesResponseDataOutboundMessageReferenceUnion) AsEmail() (v SequenceListMessagesResponseDataOutboundMessageReferenceEmail) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceListMessagesResponseDataOutboundMessageReferenceUnion) AsMessage() (v SequenceListMessagesResponseDataOutboundMessageReferenceMessage) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u SequenceListMessagesResponseDataOutboundMessageReferenceUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *SequenceListMessagesResponseDataOutboundMessageReferenceUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceListMessagesResponseDataOutboundMessageReferenceEmail struct {
	// ID of the email.
	ID string `json:"id" api:"required"`
	// Always `email`.
	//
	// Any of "email".
	ObjectType string `json:"objectType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ObjectType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceListMessagesResponseDataOutboundMessageReferenceEmail) RawJSON() string {
	return r.JSON.raw
}
func (r *SequenceListMessagesResponseDataOutboundMessageReferenceEmail) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceListMessagesResponseDataOutboundMessageReferenceMessage struct {
	// ID of the message.
	ID string `json:"id" api:"required"`
	// Always `message`.
	//
	// Any of "message".
	ObjectType string `json:"objectType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ObjectType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceListMessagesResponseDataOutboundMessageReferenceMessage) RawJSON() string {
	return r.JSON.raw
}
func (r *SequenceListMessagesResponseDataOutboundMessageReferenceMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceListMessagesResponseDataReply struct {
	// Unique identifier of the message.
	ID string `json:"id" api:"required"`
	// Channel the message went over.
	//
	// Any of "EMAIL", "LINKEDIN".
	Channel string `json:"channel" api:"required"`
	// ID of the contact.
	ContactID string `json:"contactId" api:"required"`
	// When the message was created, or when a reply was received. Lists sort by this
	// field, newest first.
	CreatedAt string `json:"createdAt" api:"required"`
	// Always `INBOUND`.
	//
	// Any of "INBOUND".
	Direction string `json:"direction" api:"required"`
	// ID of the enrollment the message belongs to.
	EnrollmentID string `json:"enrollmentId" api:"required"`
	// When the reply was received.
	ReceivedAt string `json:"receivedAt" api:"required"`
	// The email or LinkedIn message record behind this sequence message, readable with
	// <u>[Retrieve an email](/api/resources/email/methods/retrieve)</u> or
	// <u>[Retrieve a message](/api/resources/message/methods/retrieve)</u> under their
	// own scopes; null when there is none.
	Reference SequenceListMessagesResponseDataReplyReferenceUnion `json:"reference" api:"required"`
	// ID of the step that sent the message or, for a reply, the step it replied to.
	SequenceStepID string `json:"sequenceStepId" api:"required"`
	// Type of that step.
	//
	// Any of "EMAIL", "LINKEDIN_MESSAGE", "LINKEDIN_INVITE".
	SequenceStepType string `json:"sequenceStepType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID               respjson.Field
		Channel          respjson.Field
		ContactID        respjson.Field
		CreatedAt        respjson.Field
		Direction        respjson.Field
		EnrollmentID     respjson.Field
		ReceivedAt       respjson.Field
		Reference        respjson.Field
		SequenceStepID   respjson.Field
		SequenceStepType respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceListMessagesResponseDataReply) RawJSON() string { return r.JSON.raw }
func (r *SequenceListMessagesResponseDataReply) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// SequenceListMessagesResponseDataReplyReferenceUnion contains all possible
// properties and values from
// [SequenceListMessagesResponseDataReplyReferenceEmail],
// [SequenceListMessagesResponseDataReplyReferenceMessage].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type SequenceListMessagesResponseDataReplyReferenceUnion struct {
	ID         string `json:"id"`
	ObjectType string `json:"objectType"`
	JSON       struct {
		ID         respjson.Field
		ObjectType respjson.Field
		raw        string
	} `json:"-"`
}

func (u SequenceListMessagesResponseDataReplyReferenceUnion) AsEmail() (v SequenceListMessagesResponseDataReplyReferenceEmail) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceListMessagesResponseDataReplyReferenceUnion) AsMessage() (v SequenceListMessagesResponseDataReplyReferenceMessage) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u SequenceListMessagesResponseDataReplyReferenceUnion) RawJSON() string { return u.JSON.raw }

func (r *SequenceListMessagesResponseDataReplyReferenceUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceListMessagesResponseDataReplyReferenceEmail struct {
	// ID of the email.
	ID string `json:"id" api:"required"`
	// Always `email`.
	//
	// Any of "email".
	ObjectType string `json:"objectType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ObjectType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceListMessagesResponseDataReplyReferenceEmail) RawJSON() string { return r.JSON.raw }
func (r *SequenceListMessagesResponseDataReplyReferenceEmail) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceListMessagesResponseDataReplyReferenceMessage struct {
	// ID of the message.
	ID string `json:"id" api:"required"`
	// Always `message`.
	//
	// Any of "message".
	ObjectType string `json:"objectType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ObjectType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceListMessagesResponseDataReplyReferenceMessage) RawJSON() string { return r.JSON.raw }
func (r *SequenceListMessagesResponseDataReplyReferenceMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceListMessagesResponseObject string

const (
	SequenceListMessagesResponseObjectList SequenceListMessagesResponseObject = "list"
)

type SequenceListResponse struct {
	Data []SequenceListResponseData `json:"data" api:"required"`
	// Any of "list".
	Object     SequenceListResponseObject `json:"object" api:"required"`
	TotalCount int64                      `json:"totalCount" api:"required"`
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
func (r SequenceListResponse) RawJSON() string { return r.JSON.raw }
func (r *SequenceListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceListResponseData struct {
	// Unique identifier of the sequence.
	ID string `json:"id" api:"required"`
	// Channels the published steps send on; empty before the first publish.
	//
	// Any of "EMAIL", "LINKEDIN".
	Channels []string `json:"channels" api:"required"`
	// ISO 8601 creation timestamp.
	CreatedAt string `json:"createdAt" api:"required"`
	// Published configuration, or null before the first publish.
	Definition SequenceListResponseDataDefinition `json:"definition" api:"required"`
	// When the sequence was first activated.
	FirstActivatedAt string `json:"firstActivatedAt" api:"required"`
	// When the sequence was most recently activated.
	LastActivatedAt string `json:"lastActivatedAt" api:"required"`
	// Name of the sequence.
	Name string `json:"name" api:"required"`
	// Always `sequence`.
	//
	// Any of "sequence".
	ObjectType string `json:"objectType" api:"required"`
	// Extra members who may approve this sequence’s `FOR_REVIEW` messages before they
	// send. The sending member and the sequence’s creator always review, whether or
	// not they are listed.
	Reviewers []SequenceListResponseDataReviewer `json:"reviewers" api:"required"`
	// The senders this sequence sends from; new contacts rotate across them. An
	// archived sender stays listed but never sends; any change to the list drops it.
	Senders []SequenceListResponseDataSender `json:"senders" api:"required"`
	// `DRAFT` has not been published; `ACTIVE` is enabled for sending; `DEACTIVATED`
	// is published but paused.
	//
	// Any of "DRAFT", "ACTIVE", "DEACTIVATED".
	Status string `json:"status" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID               respjson.Field
		Channels         respjson.Field
		CreatedAt        respjson.Field
		Definition       respjson.Field
		FirstActivatedAt respjson.Field
		LastActivatedAt  respjson.Field
		Name             respjson.Field
		ObjectType       respjson.Field
		Reviewers        respjson.Field
		Senders          respjson.Field
		Status           respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceListResponseData) RawJSON() string { return r.JSON.raw }
func (r *SequenceListResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Published configuration, or null before the first publish.
type SequenceListResponseDataDefinition struct {
	// What this version of the sequence is for.
	Description string `json:"description" api:"required"`
	// Messaging inputs that frame every step.
	Messaging SequenceListResponseDataDefinitionMessaging `json:"messaging" api:"required"`
	// How the whole sequence paces each step type it sends, keyed by sequence step
	// type.
	Pacing SequenceListResponseDataDefinitionPacing `json:"pacing" api:"required"`
	// Send priority relative to other sequences.
	//
	// Any of "HIGH", "NORMAL".
	Priority string `json:"priority" api:"required"`
	// When the sequence may send.
	SendWindow SequenceListResponseDataDefinitionSendWindow `json:"sendWindow" api:"required"`
	// Email, LinkedIn and wait steps in execution order.
	Steps []SequenceListResponseDataDefinitionStepUnion `json:"steps" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		Messaging   respjson.Field
		Pacing      respjson.Field
		Priority    respjson.Field
		SendWindow  respjson.Field
		Steps       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceListResponseDataDefinition) RawJSON() string { return r.JSON.raw }
func (r *SequenceListResponseDataDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Messaging inputs that frame every step.
type SequenceListResponseDataDefinitionMessaging struct {
	// What the recipient is asked to do.
	CallToAction string `json:"callToAction" api:"required"`
	// Who the sequence targets.
	Persona string `json:"persona" api:"required"`
	// Why the outreach is timely.
	Trigger string `json:"trigger" api:"required"`
	// The value proposition.
	ValueProp string `json:"valueProp" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallToAction respjson.Field
		Persona      respjson.Field
		Trigger      respjson.Field
		ValueProp    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceListResponseDataDefinitionMessaging) RawJSON() string { return r.JSON.raw }
func (r *SequenceListResponseDataDefinitionMessaging) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How the whole sequence paces each step type it sends, keyed by sequence step
// type.
type SequenceListResponseDataDefinitionPacing struct {
	// Email steps.
	Email SequenceListResponseDataDefinitionPacingEmail `json:"EMAIL" api:"required"`
	// LinkedIn connection requests.
	LinkedinInvite SequenceListResponseDataDefinitionPacingLinkedinInvite `json:"LINKEDIN_INVITE" api:"required"`
	// LinkedIn messages.
	LinkedinMessage SequenceListResponseDataDefinitionPacingLinkedinMessage `json:"LINKEDIN_MESSAGE" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Email           respjson.Field
		LinkedinInvite  respjson.Field
		LinkedinMessage respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceListResponseDataDefinitionPacing) RawJSON() string { return r.JSON.raw }
func (r *SequenceListResponseDataDefinitionPacing) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Email steps.
type SequenceListResponseDataDefinitionPacingEmail struct {
	// Most sends of this step type across the whole sequence in any rolling 24 hours,
	// or null when the sequence sets no daily cap. Workspace and sender limits still
	// apply.
	DailyLimit int64 `json:"dailyLimit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DailyLimit  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceListResponseDataDefinitionPacingEmail) RawJSON() string { return r.JSON.raw }
func (r *SequenceListResponseDataDefinitionPacingEmail) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// LinkedIn connection requests.
type SequenceListResponseDataDefinitionPacingLinkedinInvite struct {
	// Most sends of this step type across the whole sequence in any rolling 24 hours,
	// or null when the sequence sets no daily cap. Workspace and sender limits still
	// apply.
	DailyLimit int64 `json:"dailyLimit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DailyLimit  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceListResponseDataDefinitionPacingLinkedinInvite) RawJSON() string { return r.JSON.raw }
func (r *SequenceListResponseDataDefinitionPacingLinkedinInvite) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// LinkedIn messages.
type SequenceListResponseDataDefinitionPacingLinkedinMessage struct {
	// Most sends of this step type across the whole sequence in any rolling 24 hours,
	// or null when the sequence sets no daily cap. Workspace and sender limits still
	// apply.
	DailyLimit int64 `json:"dailyLimit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DailyLimit  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceListResponseDataDefinitionPacingLinkedinMessage) RawJSON() string { return r.JSON.raw }
func (r *SequenceListResponseDataDefinitionPacingLinkedinMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// When the sequence may send.
type SequenceListResponseDataDefinitionSendWindow struct {
	// Days sends may go out, 0 = Sunday.
	DaysOfWeek []int64 `json:"daysOfWeek" api:"required"`
	// Local hour sends stop, exclusive (1–24).
	EndHour int64 `json:"endHour" api:"required"`
	// First local hour sends may go out (0–23).
	StartHour int64 `json:"startHour" api:"required"`
	// IANA timezone of the window.
	Timezone string `json:"timezone" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DaysOfWeek  respjson.Field
		EndHour     respjson.Field
		StartHour   respjson.Field
		Timezone    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceListResponseDataDefinitionSendWindow) RawJSON() string { return r.JSON.raw }
func (r *SequenceListResponseDataDefinitionSendWindow) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// SequenceListResponseDataDefinitionStepUnion contains all possible properties and
// values from [SequenceListResponseDataDefinitionStepObject],
// [SequenceListResponseDataDefinitionStepObject2],
// [SequenceListResponseDataDefinitionStepObject3],
// [SequenceListResponseDataDefinitionStepObject4],
// [SequenceListResponseDataDefinitionStepObject5],
// [SequenceListResponseDataDefinitionStepObject6].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type SequenceListResponseDataDefinitionStepUnion struct {
	ID           string `json:"id"`
	DeliveryMode string `json:"deliveryMode"`
	Mode         string `json:"mode"`
	Name         string `json:"name"`
	Prompt       string `json:"prompt"`
	Type         string `json:"type"`
	Threading    string `json:"threading"`
	IncludeNote  bool   `json:"includeNote"`
	// This field is a union of
	// [SequenceListResponseDataDefinitionStepObject3Template],
	// [SequenceListResponseDataDefinitionStepObject4Template],
	// [SequenceListResponseDataDefinitionStepObject5Template]
	Template SequenceListResponseDataDefinitionStepUnionTemplate `json:"template"`
	// This field is from variant [SequenceListResponseDataDefinitionStepObject6].
	Duration int64 `json:"duration"`
	// This field is from variant [SequenceListResponseDataDefinitionStepObject6].
	Unit string `json:"unit"`
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Prompt       respjson.Field
		Type         respjson.Field
		Threading    respjson.Field
		IncludeNote  respjson.Field
		Template     respjson.Field
		Duration     respjson.Field
		Unit         respjson.Field
		raw          string
	} `json:"-"`
}

func (u SequenceListResponseDataDefinitionStepUnion) AsSequenceListResponseDataDefinitionStepObject() (v SequenceListResponseDataDefinitionStepObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceListResponseDataDefinitionStepUnion) AsSequenceListResponseDataDefinitionStepObject2() (v SequenceListResponseDataDefinitionStepObject2) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceListResponseDataDefinitionStepUnion) AsSequenceListResponseDataDefinitionStepObject3() (v SequenceListResponseDataDefinitionStepObject3) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceListResponseDataDefinitionStepUnion) AsSequenceListResponseDataDefinitionStepObject4() (v SequenceListResponseDataDefinitionStepObject4) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceListResponseDataDefinitionStepUnion) AsSequenceListResponseDataDefinitionStepObject5() (v SequenceListResponseDataDefinitionStepObject5) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceListResponseDataDefinitionStepUnion) AsSequenceListResponseDataDefinitionStepObject6() (v SequenceListResponseDataDefinitionStepObject6) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u SequenceListResponseDataDefinitionStepUnion) RawJSON() string { return u.JSON.raw }

func (r *SequenceListResponseDataDefinitionStepUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// SequenceListResponseDataDefinitionStepUnionTemplate is an implicit subunion of
// [SequenceListResponseDataDefinitionStepUnion].
// SequenceListResponseDataDefinitionStepUnionTemplate provides convenient access
// to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [SequenceListResponseDataDefinitionStepUnion].
type SequenceListResponseDataDefinitionStepUnionTemplate struct {
	Body string `json:"body"`
	// This field is from variant
	// [SequenceListResponseDataDefinitionStepObject3Template].
	Subject string `json:"subject"`
	JSON    struct {
		Body    respjson.Field
		Subject respjson.Field
		raw     string
	} `json:"-"`
}

func (r *SequenceListResponseDataDefinitionStepUnionTemplate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceListResponseDataDefinitionStepObject struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "AGENT".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// Instructions the agent follows when composing this message.
	Prompt string `json:"prompt" api:"required"`
	// Step type.
	//
	// Any of "EMAIL", "LINKEDIN_MESSAGE".
	Type string `json:"type" api:"required"`
	// Email steps only. `REPLY` sends the email as a reply in the thread of the email
	// sent just before it, under that thread's subject; `NEW_THREAD` sends it as a new
	// email with its own subject. The first email always starts a thread.
	//
	// Any of "REPLY", "NEW_THREAD".
	Threading string `json:"threading"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Prompt       respjson.Field
		Type         respjson.Field
		Threading    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceListResponseDataDefinitionStepObject) RawJSON() string { return r.JSON.raw }
func (r *SequenceListResponseDataDefinitionStepObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceListResponseDataDefinitionStepObject2 struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// Whether the connection request carries a note. A step authored before this
	// setting existed reads as true.
	IncludeNote bool `json:"includeNote" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "AGENT".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// Instructions the agent follows when composing this message.
	Prompt string `json:"prompt" api:"required"`
	// Step type.
	//
	// Any of "LINKEDIN_INVITE".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		IncludeNote  respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Prompt       respjson.Field
		Type         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceListResponseDataDefinitionStepObject2) RawJSON() string { return r.JSON.raw }
func (r *SequenceListResponseDataDefinitionStepObject2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceListResponseDataDefinitionStepObject3 struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "TEMPLATE".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// The email every contact receives.
	Template SequenceListResponseDataDefinitionStepObject3Template `json:"template" api:"required"`
	// Step type.
	//
	// Any of "EMAIL".
	Type string `json:"type" api:"required"`
	// Email steps only. `REPLY` sends the email as a reply in the thread of the email
	// sent just before it, under that thread's subject; `NEW_THREAD` sends it as a new
	// email with its own subject. The first email always starts a thread.
	//
	// Any of "REPLY", "NEW_THREAD".
	Threading string `json:"threading"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Template     respjson.Field
		Type         respjson.Field
		Threading    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceListResponseDataDefinitionStepObject3) RawJSON() string { return r.JSON.raw }
func (r *SequenceListResponseDataDefinitionStepObject3) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The email every contact receives.
type SequenceListResponseDataDefinitionStepObject3Template struct {
	// Email body as Markdown, without the sign-off or signature, which are added when
	// the message is written. Each `{{ }}` is a variable filled in per contact, with a
	// fallback for a contact missing the value; a field variable names the field by
	// the `ad_` ID the field-definitions endpoints list.
	Body string `json:"body" api:"required"`
	// Plain-text subject line. Each `{{ }}` is a variable filled in per contact, with
	// a fallback for a contact missing the value; a field variable names the field by
	// the `ad_` ID the field-definitions endpoints list.
	Subject string `json:"subject" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		Subject     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceListResponseDataDefinitionStepObject3Template) RawJSON() string { return r.JSON.raw }
func (r *SequenceListResponseDataDefinitionStepObject3Template) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceListResponseDataDefinitionStepObject4 struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "TEMPLATE".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// The message every contact receives; for an invite, its connection note, sent
	// only with `includeNote`.
	Template SequenceListResponseDataDefinitionStepObject4Template `json:"template" api:"required"`
	// Step type.
	//
	// Any of "LINKEDIN_MESSAGE".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Template     respjson.Field
		Type         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceListResponseDataDefinitionStepObject4) RawJSON() string { return r.JSON.raw }
func (r *SequenceListResponseDataDefinitionStepObject4) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The message every contact receives; for an invite, its connection note, sent
// only with `includeNote`.
type SequenceListResponseDataDefinitionStepObject4Template struct {
	// Plain-text message. Each `{{ }}` is a variable filled in per contact, with a
	// fallback for a contact missing the value; a field variable names the field by
	// the `ad_` ID the field-definitions endpoints list.
	Body string `json:"body" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceListResponseDataDefinitionStepObject4Template) RawJSON() string { return r.JSON.raw }
func (r *SequenceListResponseDataDefinitionStepObject4Template) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceListResponseDataDefinitionStepObject5 struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// Whether the connection request carries a note. A step authored before this
	// setting existed reads as true.
	IncludeNote bool `json:"includeNote" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "TEMPLATE".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// The message every contact receives; for an invite, its connection note, sent
	// only with `includeNote`.
	Template SequenceListResponseDataDefinitionStepObject5Template `json:"template" api:"required"`
	// Step type.
	//
	// Any of "LINKEDIN_INVITE".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		IncludeNote  respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Template     respjson.Field
		Type         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceListResponseDataDefinitionStepObject5) RawJSON() string { return r.JSON.raw }
func (r *SequenceListResponseDataDefinitionStepObject5) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The message every contact receives; for an invite, its connection note, sent
// only with `includeNote`.
type SequenceListResponseDataDefinitionStepObject5Template struct {
	// Plain-text message. Each `{{ }}` is a variable filled in per contact, with a
	// fallback for a contact missing the value; a field variable names the field by
	// the `ad_` ID the field-definitions endpoints list.
	Body string `json:"body" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceListResponseDataDefinitionStepObject5Template) RawJSON() string { return r.JSON.raw }
func (r *SequenceListResponseDataDefinitionStepObject5Template) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceListResponseDataDefinitionStepObject6 struct {
	// Step identifier.
	ID string `json:"id" api:"required"`
	// Length of the wait.
	Duration int64 `json:"duration" api:"required"`
	// `WAIT` pauses for a fixed time; `WAIT_FOR_CONNECTION` waits up to that long for
	// a LinkedIn invite to be accepted.
	//
	// Any of "WAIT", "WAIT_FOR_CONNECTION".
	Type string `json:"type" api:"required"`
	// Unit of `duration`.
	//
	// Any of "DAY", "MINUTE".
	Unit string `json:"unit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Duration    respjson.Field
		Type        respjson.Field
		Unit        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceListResponseDataDefinitionStepObject6) RawJSON() string { return r.JSON.raw }
func (r *SequenceListResponseDataDefinitionStepObject6) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceListResponseDataReviewer struct {
	// ID of the member.
	ID string `json:"id" api:"required"`
	// Always `member`.
	//
	// Any of "member".
	ObjectType string `json:"objectType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ObjectType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceListResponseDataReviewer) RawJSON() string { return r.JSON.raw }
func (r *SequenceListResponseDataReviewer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceListResponseDataSender struct {
	// ID of the sender.
	ID string `json:"id" api:"required"`
	// Always `sender`.
	//
	// Any of "sender".
	ObjectType string `json:"objectType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ObjectType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceListResponseDataSender) RawJSON() string { return r.JSON.raw }
func (r *SequenceListResponseDataSender) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceListResponseObject string

const (
	SequenceListResponseObjectList SequenceListResponseObject = "list"
)

type SequenceListTemplateVariablesResponse struct {
	Data []SequenceListTemplateVariablesResponseData `json:"data" api:"required"`
	// Any of "list".
	Object     SequenceListTemplateVariablesResponseObject `json:"object" api:"required"`
	TotalCount int64                                       `json:"totalCount" api:"required"`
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
func (r SequenceListTemplateVariablesResponse) RawJSON() string { return r.JSON.raw }
func (r *SequenceListTemplateVariablesResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceListTemplateVariablesResponseData struct {
	// The field the variable reads; null for built-in variables.
	Field SequenceListTemplateVariablesResponseDataField `json:"field" api:"required"`
	// Whose value the variable prints: the enrolled contact, its first account, or the
	// step’s sender.
	//
	// Any of "contact", "account", "sender".
	Group string `json:"group" api:"required"`
	// Name of the variable, as the editor shows it.
	Label string `json:"label" api:"required"`
	// The variable, e.g. `{{ {attr:ad_…} }}`. A variable needs a fallback for contacts
	// missing the value: `{{ {attr:ad_…} }}` is written
	// `{{ coalesce({attr:ad_…}, "fallback") }}`, and one without a fallback is refused
	// when the draft is saved.
	Ref string `json:"ref" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Field       respjson.Field
		Group       respjson.Field
		Label       respjson.Field
		Ref         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceListTemplateVariablesResponseData) RawJSON() string { return r.JSON.raw }
func (r *SequenceListTemplateVariablesResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The field the variable reads; null for built-in variables.
type SequenceListTemplateVariablesResponseDataField struct {
	// The `ad_` id of the field, as the field-definitions endpoints list it.
	ID string `json:"id" api:"required"`
	// Type of the field.
	//
	// Any of "ADDRESS", "CHECKBOX", "CURRENCY", "DATE", "DATETIME", "EMAIL",
	// "FULL_NAME", "MARKDOWN", "MULTI_SELECT", "NUMBER", "SINGLE_SELECT",
	// "SOCIAL_HANDLE", "TELEPHONE", "TEXT", "URL", "HTML".
	ValueType string `json:"valueType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ValueType   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceListTemplateVariablesResponseDataField) RawJSON() string { return r.JSON.raw }
func (r *SequenceListTemplateVariablesResponseDataField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceListTemplateVariablesResponseObject string

const (
	SequenceListTemplateVariablesResponseObjectList SequenceListTemplateVariablesResponseObject = "list"
)

type SequencePublishDraftResponse struct {
	// Unique identifier of the sequence.
	ID string `json:"id" api:"required"`
	// Channels the published steps send on; empty before the first publish.
	//
	// Any of "EMAIL", "LINKEDIN".
	Channels []string `json:"channels" api:"required"`
	// ISO 8601 creation timestamp.
	CreatedAt string `json:"createdAt" api:"required"`
	// Published configuration, or null before the first publish.
	Definition SequencePublishDraftResponseDefinition `json:"definition" api:"required"`
	// When the sequence was first activated.
	FirstActivatedAt string `json:"firstActivatedAt" api:"required"`
	// When the sequence was most recently activated.
	LastActivatedAt string `json:"lastActivatedAt" api:"required"`
	// Name of the sequence.
	Name string `json:"name" api:"required"`
	// Always `sequence`.
	//
	// Any of "sequence".
	ObjectType SequencePublishDraftResponseObjectType `json:"objectType" api:"required"`
	// Extra members who may approve this sequence’s `FOR_REVIEW` messages before they
	// send. The sending member and the sequence’s creator always review, whether or
	// not they are listed.
	Reviewers []SequencePublishDraftResponseReviewer `json:"reviewers" api:"required"`
	// The senders this sequence sends from; new contacts rotate across them. An
	// archived sender stays listed but never sends; any change to the list drops it.
	Senders []SequencePublishDraftResponseSender `json:"senders" api:"required"`
	// `DRAFT` has not been published; `ACTIVE` is enabled for sending; `DEACTIVATED`
	// is published but paused.
	//
	// Any of "DRAFT", "ACTIVE", "DEACTIVATED".
	Status SequencePublishDraftResponseStatus `json:"status" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID               respjson.Field
		Channels         respjson.Field
		CreatedAt        respjson.Field
		Definition       respjson.Field
		FirstActivatedAt respjson.Field
		LastActivatedAt  respjson.Field
		Name             respjson.Field
		ObjectType       respjson.Field
		Reviewers        respjson.Field
		Senders          respjson.Field
		Status           respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequencePublishDraftResponse) RawJSON() string { return r.JSON.raw }
func (r *SequencePublishDraftResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Published configuration, or null before the first publish.
type SequencePublishDraftResponseDefinition struct {
	// What this version of the sequence is for.
	Description string `json:"description" api:"required"`
	// Messaging inputs that frame every step.
	Messaging SequencePublishDraftResponseDefinitionMessaging `json:"messaging" api:"required"`
	// How the whole sequence paces each step type it sends, keyed by sequence step
	// type.
	Pacing SequencePublishDraftResponseDefinitionPacing `json:"pacing" api:"required"`
	// Send priority relative to other sequences.
	//
	// Any of "HIGH", "NORMAL".
	Priority string `json:"priority" api:"required"`
	// When the sequence may send.
	SendWindow SequencePublishDraftResponseDefinitionSendWindow `json:"sendWindow" api:"required"`
	// Email, LinkedIn and wait steps in execution order.
	Steps []SequencePublishDraftResponseDefinitionStepUnion `json:"steps" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		Messaging   respjson.Field
		Pacing      respjson.Field
		Priority    respjson.Field
		SendWindow  respjson.Field
		Steps       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequencePublishDraftResponseDefinition) RawJSON() string { return r.JSON.raw }
func (r *SequencePublishDraftResponseDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Messaging inputs that frame every step.
type SequencePublishDraftResponseDefinitionMessaging struct {
	// What the recipient is asked to do.
	CallToAction string `json:"callToAction" api:"required"`
	// Who the sequence targets.
	Persona string `json:"persona" api:"required"`
	// Why the outreach is timely.
	Trigger string `json:"trigger" api:"required"`
	// The value proposition.
	ValueProp string `json:"valueProp" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallToAction respjson.Field
		Persona      respjson.Field
		Trigger      respjson.Field
		ValueProp    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequencePublishDraftResponseDefinitionMessaging) RawJSON() string { return r.JSON.raw }
func (r *SequencePublishDraftResponseDefinitionMessaging) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How the whole sequence paces each step type it sends, keyed by sequence step
// type.
type SequencePublishDraftResponseDefinitionPacing struct {
	// Email steps.
	Email SequencePublishDraftResponseDefinitionPacingEmail `json:"EMAIL" api:"required"`
	// LinkedIn connection requests.
	LinkedinInvite SequencePublishDraftResponseDefinitionPacingLinkedinInvite `json:"LINKEDIN_INVITE" api:"required"`
	// LinkedIn messages.
	LinkedinMessage SequencePublishDraftResponseDefinitionPacingLinkedinMessage `json:"LINKEDIN_MESSAGE" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Email           respjson.Field
		LinkedinInvite  respjson.Field
		LinkedinMessage respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequencePublishDraftResponseDefinitionPacing) RawJSON() string { return r.JSON.raw }
func (r *SequencePublishDraftResponseDefinitionPacing) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Email steps.
type SequencePublishDraftResponseDefinitionPacingEmail struct {
	// Most sends of this step type across the whole sequence in any rolling 24 hours,
	// or null when the sequence sets no daily cap. Workspace and sender limits still
	// apply.
	DailyLimit int64 `json:"dailyLimit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DailyLimit  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequencePublishDraftResponseDefinitionPacingEmail) RawJSON() string { return r.JSON.raw }
func (r *SequencePublishDraftResponseDefinitionPacingEmail) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// LinkedIn connection requests.
type SequencePublishDraftResponseDefinitionPacingLinkedinInvite struct {
	// Most sends of this step type across the whole sequence in any rolling 24 hours,
	// or null when the sequence sets no daily cap. Workspace and sender limits still
	// apply.
	DailyLimit int64 `json:"dailyLimit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DailyLimit  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequencePublishDraftResponseDefinitionPacingLinkedinInvite) RawJSON() string {
	return r.JSON.raw
}
func (r *SequencePublishDraftResponseDefinitionPacingLinkedinInvite) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// LinkedIn messages.
type SequencePublishDraftResponseDefinitionPacingLinkedinMessage struct {
	// Most sends of this step type across the whole sequence in any rolling 24 hours,
	// or null when the sequence sets no daily cap. Workspace and sender limits still
	// apply.
	DailyLimit int64 `json:"dailyLimit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DailyLimit  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequencePublishDraftResponseDefinitionPacingLinkedinMessage) RawJSON() string {
	return r.JSON.raw
}
func (r *SequencePublishDraftResponseDefinitionPacingLinkedinMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// When the sequence may send.
type SequencePublishDraftResponseDefinitionSendWindow struct {
	// Days sends may go out, 0 = Sunday.
	DaysOfWeek []int64 `json:"daysOfWeek" api:"required"`
	// Local hour sends stop, exclusive (1–24).
	EndHour int64 `json:"endHour" api:"required"`
	// First local hour sends may go out (0–23).
	StartHour int64 `json:"startHour" api:"required"`
	// IANA timezone of the window.
	Timezone string `json:"timezone" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DaysOfWeek  respjson.Field
		EndHour     respjson.Field
		StartHour   respjson.Field
		Timezone    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequencePublishDraftResponseDefinitionSendWindow) RawJSON() string { return r.JSON.raw }
func (r *SequencePublishDraftResponseDefinitionSendWindow) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// SequencePublishDraftResponseDefinitionStepUnion contains all possible properties
// and values from [SequencePublishDraftResponseDefinitionStepObject],
// [SequencePublishDraftResponseDefinitionStepObject2],
// [SequencePublishDraftResponseDefinitionStepObject3],
// [SequencePublishDraftResponseDefinitionStepObject4],
// [SequencePublishDraftResponseDefinitionStepObject5],
// [SequencePublishDraftResponseDefinitionStepObject6].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type SequencePublishDraftResponseDefinitionStepUnion struct {
	ID           string `json:"id"`
	DeliveryMode string `json:"deliveryMode"`
	Mode         string `json:"mode"`
	Name         string `json:"name"`
	Prompt       string `json:"prompt"`
	Type         string `json:"type"`
	Threading    string `json:"threading"`
	IncludeNote  bool   `json:"includeNote"`
	// This field is a union of
	// [SequencePublishDraftResponseDefinitionStepObject3Template],
	// [SequencePublishDraftResponseDefinitionStepObject4Template],
	// [SequencePublishDraftResponseDefinitionStepObject5Template]
	Template SequencePublishDraftResponseDefinitionStepUnionTemplate `json:"template"`
	// This field is from variant [SequencePublishDraftResponseDefinitionStepObject6].
	Duration int64 `json:"duration"`
	// This field is from variant [SequencePublishDraftResponseDefinitionStepObject6].
	Unit string `json:"unit"`
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Prompt       respjson.Field
		Type         respjson.Field
		Threading    respjson.Field
		IncludeNote  respjson.Field
		Template     respjson.Field
		Duration     respjson.Field
		Unit         respjson.Field
		raw          string
	} `json:"-"`
}

func (u SequencePublishDraftResponseDefinitionStepUnion) AsSequencePublishDraftResponseDefinitionStepObject() (v SequencePublishDraftResponseDefinitionStepObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequencePublishDraftResponseDefinitionStepUnion) AsSequencePublishDraftResponseDefinitionStepObject2() (v SequencePublishDraftResponseDefinitionStepObject2) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequencePublishDraftResponseDefinitionStepUnion) AsSequencePublishDraftResponseDefinitionStepObject3() (v SequencePublishDraftResponseDefinitionStepObject3) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequencePublishDraftResponseDefinitionStepUnion) AsSequencePublishDraftResponseDefinitionStepObject4() (v SequencePublishDraftResponseDefinitionStepObject4) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequencePublishDraftResponseDefinitionStepUnion) AsSequencePublishDraftResponseDefinitionStepObject5() (v SequencePublishDraftResponseDefinitionStepObject5) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequencePublishDraftResponseDefinitionStepUnion) AsSequencePublishDraftResponseDefinitionStepObject6() (v SequencePublishDraftResponseDefinitionStepObject6) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u SequencePublishDraftResponseDefinitionStepUnion) RawJSON() string { return u.JSON.raw }

func (r *SequencePublishDraftResponseDefinitionStepUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// SequencePublishDraftResponseDefinitionStepUnionTemplate is an implicit subunion
// of [SequencePublishDraftResponseDefinitionStepUnion].
// SequencePublishDraftResponseDefinitionStepUnionTemplate provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [SequencePublishDraftResponseDefinitionStepUnion].
type SequencePublishDraftResponseDefinitionStepUnionTemplate struct {
	Body string `json:"body"`
	// This field is from variant
	// [SequencePublishDraftResponseDefinitionStepObject3Template].
	Subject string `json:"subject"`
	JSON    struct {
		Body    respjson.Field
		Subject respjson.Field
		raw     string
	} `json:"-"`
}

func (r *SequencePublishDraftResponseDefinitionStepUnionTemplate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequencePublishDraftResponseDefinitionStepObject struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "AGENT".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// Instructions the agent follows when composing this message.
	Prompt string `json:"prompt" api:"required"`
	// Step type.
	//
	// Any of "EMAIL", "LINKEDIN_MESSAGE".
	Type string `json:"type" api:"required"`
	// Email steps only. `REPLY` sends the email as a reply in the thread of the email
	// sent just before it, under that thread's subject; `NEW_THREAD` sends it as a new
	// email with its own subject. The first email always starts a thread.
	//
	// Any of "REPLY", "NEW_THREAD".
	Threading string `json:"threading"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Prompt       respjson.Field
		Type         respjson.Field
		Threading    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequencePublishDraftResponseDefinitionStepObject) RawJSON() string { return r.JSON.raw }
func (r *SequencePublishDraftResponseDefinitionStepObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequencePublishDraftResponseDefinitionStepObject2 struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// Whether the connection request carries a note. A step authored before this
	// setting existed reads as true.
	IncludeNote bool `json:"includeNote" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "AGENT".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// Instructions the agent follows when composing this message.
	Prompt string `json:"prompt" api:"required"`
	// Step type.
	//
	// Any of "LINKEDIN_INVITE".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		IncludeNote  respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Prompt       respjson.Field
		Type         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequencePublishDraftResponseDefinitionStepObject2) RawJSON() string { return r.JSON.raw }
func (r *SequencePublishDraftResponseDefinitionStepObject2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequencePublishDraftResponseDefinitionStepObject3 struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "TEMPLATE".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// The email every contact receives.
	Template SequencePublishDraftResponseDefinitionStepObject3Template `json:"template" api:"required"`
	// Step type.
	//
	// Any of "EMAIL".
	Type string `json:"type" api:"required"`
	// Email steps only. `REPLY` sends the email as a reply in the thread of the email
	// sent just before it, under that thread's subject; `NEW_THREAD` sends it as a new
	// email with its own subject. The first email always starts a thread.
	//
	// Any of "REPLY", "NEW_THREAD".
	Threading string `json:"threading"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Template     respjson.Field
		Type         respjson.Field
		Threading    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequencePublishDraftResponseDefinitionStepObject3) RawJSON() string { return r.JSON.raw }
func (r *SequencePublishDraftResponseDefinitionStepObject3) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The email every contact receives.
type SequencePublishDraftResponseDefinitionStepObject3Template struct {
	// Email body as Markdown, without the sign-off or signature, which are added when
	// the message is written. Each `{{ }}` is a variable filled in per contact, with a
	// fallback for a contact missing the value; a field variable names the field by
	// the `ad_` ID the field-definitions endpoints list.
	Body string `json:"body" api:"required"`
	// Plain-text subject line. Each `{{ }}` is a variable filled in per contact, with
	// a fallback for a contact missing the value; a field variable names the field by
	// the `ad_` ID the field-definitions endpoints list.
	Subject string `json:"subject" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		Subject     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequencePublishDraftResponseDefinitionStepObject3Template) RawJSON() string {
	return r.JSON.raw
}
func (r *SequencePublishDraftResponseDefinitionStepObject3Template) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequencePublishDraftResponseDefinitionStepObject4 struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "TEMPLATE".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// The message every contact receives; for an invite, its connection note, sent
	// only with `includeNote`.
	Template SequencePublishDraftResponseDefinitionStepObject4Template `json:"template" api:"required"`
	// Step type.
	//
	// Any of "LINKEDIN_MESSAGE".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Template     respjson.Field
		Type         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequencePublishDraftResponseDefinitionStepObject4) RawJSON() string { return r.JSON.raw }
func (r *SequencePublishDraftResponseDefinitionStepObject4) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The message every contact receives; for an invite, its connection note, sent
// only with `includeNote`.
type SequencePublishDraftResponseDefinitionStepObject4Template struct {
	// Plain-text message. Each `{{ }}` is a variable filled in per contact, with a
	// fallback for a contact missing the value; a field variable names the field by
	// the `ad_` ID the field-definitions endpoints list.
	Body string `json:"body" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequencePublishDraftResponseDefinitionStepObject4Template) RawJSON() string {
	return r.JSON.raw
}
func (r *SequencePublishDraftResponseDefinitionStepObject4Template) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequencePublishDraftResponseDefinitionStepObject5 struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// Whether the connection request carries a note. A step authored before this
	// setting existed reads as true.
	IncludeNote bool `json:"includeNote" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "TEMPLATE".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// The message every contact receives; for an invite, its connection note, sent
	// only with `includeNote`.
	Template SequencePublishDraftResponseDefinitionStepObject5Template `json:"template" api:"required"`
	// Step type.
	//
	// Any of "LINKEDIN_INVITE".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		IncludeNote  respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Template     respjson.Field
		Type         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequencePublishDraftResponseDefinitionStepObject5) RawJSON() string { return r.JSON.raw }
func (r *SequencePublishDraftResponseDefinitionStepObject5) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The message every contact receives; for an invite, its connection note, sent
// only with `includeNote`.
type SequencePublishDraftResponseDefinitionStepObject5Template struct {
	// Plain-text message. Each `{{ }}` is a variable filled in per contact, with a
	// fallback for a contact missing the value; a field variable names the field by
	// the `ad_` ID the field-definitions endpoints list.
	Body string `json:"body" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequencePublishDraftResponseDefinitionStepObject5Template) RawJSON() string {
	return r.JSON.raw
}
func (r *SequencePublishDraftResponseDefinitionStepObject5Template) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequencePublishDraftResponseDefinitionStepObject6 struct {
	// Step identifier.
	ID string `json:"id" api:"required"`
	// Length of the wait.
	Duration int64 `json:"duration" api:"required"`
	// `WAIT` pauses for a fixed time; `WAIT_FOR_CONNECTION` waits up to that long for
	// a LinkedIn invite to be accepted.
	//
	// Any of "WAIT", "WAIT_FOR_CONNECTION".
	Type string `json:"type" api:"required"`
	// Unit of `duration`.
	//
	// Any of "DAY", "MINUTE".
	Unit string `json:"unit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Duration    respjson.Field
		Type        respjson.Field
		Unit        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequencePublishDraftResponseDefinitionStepObject6) RawJSON() string { return r.JSON.raw }
func (r *SequencePublishDraftResponseDefinitionStepObject6) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Always `sequence`.
type SequencePublishDraftResponseObjectType string

const (
	SequencePublishDraftResponseObjectTypeSequence SequencePublishDraftResponseObjectType = "sequence"
)

type SequencePublishDraftResponseReviewer struct {
	// ID of the member.
	ID string `json:"id" api:"required"`
	// Always `member`.
	//
	// Any of "member".
	ObjectType string `json:"objectType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ObjectType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequencePublishDraftResponseReviewer) RawJSON() string { return r.JSON.raw }
func (r *SequencePublishDraftResponseReviewer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequencePublishDraftResponseSender struct {
	// ID of the sender.
	ID string `json:"id" api:"required"`
	// Always `sender`.
	//
	// Any of "sender".
	ObjectType string `json:"objectType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ObjectType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequencePublishDraftResponseSender) RawJSON() string { return r.JSON.raw }
func (r *SequencePublishDraftResponseSender) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `DRAFT` has not been published; `ACTIVE` is enabled for sending; `DEACTIVATED`
// is published but paused.
type SequencePublishDraftResponseStatus string

const (
	SequencePublishDraftResponseStatusDraft       SequencePublishDraftResponseStatus = "DRAFT"
	SequencePublishDraftResponseStatusActive      SequencePublishDraftResponseStatus = "ACTIVE"
	SequencePublishDraftResponseStatusDeactivated SequencePublishDraftResponseStatus = "DEACTIVATED"
)

type SequenceRetrieveDraftResponse struct {
	// Channels the draft's steps send on.
	//
	// Any of "EMAIL", "LINKEDIN".
	Channels []string `json:"channels" api:"required"`
	// The draft configuration, in the same shape as a published definition.
	Definition SequenceRetrieveDraftResponseDefinition `json:"definition" api:"required"`
	// Name the sequence takes when the draft is published.
	Name string `json:"name" api:"required"`
	// What publishing this draft would change for contacts already in the sequence;
	// empty when nothing is affected. Before the first publish, the only possible
	// warning is a proposed sender that was archived and would be left off.
	PublishWarnings []SequenceRetrieveDraftResponsePublishWarning `json:"publishWarnings" api:"required"`
	// Extra members who may approve this sequence’s `FOR_REVIEW` messages before they
	// send. The sending member and the sequence’s creator always review, whether or
	// not they are listed.
	Reviewers []SequenceRetrieveDraftResponseReviewer `json:"reviewers" api:"required"`
	// The senders this draft will publish; new contacts rotate across them. Until a
	// save changes it, this is the sequence’s live list. An archived sender stays
	// listed but never sends; any change to the list drops it.
	Senders []SequenceRetrieveDraftResponseSender `json:"senders" api:"required"`
	// The sequence this draft belongs to.
	SequenceID string `json:"sequenceId" api:"required"`
	// When the draft last changed.
	UpdatedAt string `json:"updatedAt" api:"required"`
	// Opaque token for the current state of the draft. Send it as `expectedVersion` on
	// the next save, publish or discard; it changes whenever anyone edits the draft.
	Version string `json:"version" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Channels        respjson.Field
		Definition      respjson.Field
		Name            respjson.Field
		PublishWarnings respjson.Field
		Reviewers       respjson.Field
		Senders         respjson.Field
		SequenceID      respjson.Field
		UpdatedAt       respjson.Field
		Version         respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveDraftResponse) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveDraftResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The draft configuration, in the same shape as a published definition.
type SequenceRetrieveDraftResponseDefinition struct {
	// What this version of the sequence is for.
	Description string `json:"description" api:"required"`
	// Messaging inputs that frame every step.
	Messaging SequenceRetrieveDraftResponseDefinitionMessaging `json:"messaging" api:"required"`
	// How the whole sequence paces each step type it sends, keyed by sequence step
	// type.
	Pacing SequenceRetrieveDraftResponseDefinitionPacing `json:"pacing" api:"required"`
	// Send priority relative to other sequences.
	//
	// Any of "HIGH", "NORMAL".
	Priority string `json:"priority" api:"required"`
	// When the sequence may send.
	SendWindow SequenceRetrieveDraftResponseDefinitionSendWindow `json:"sendWindow" api:"required"`
	// Email, LinkedIn and wait steps in execution order.
	Steps []SequenceRetrieveDraftResponseDefinitionStepUnion `json:"steps" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		Messaging   respjson.Field
		Pacing      respjson.Field
		Priority    respjson.Field
		SendWindow  respjson.Field
		Steps       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveDraftResponseDefinition) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveDraftResponseDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Messaging inputs that frame every step.
type SequenceRetrieveDraftResponseDefinitionMessaging struct {
	// What the recipient is asked to do.
	CallToAction string `json:"callToAction" api:"required"`
	// Who the sequence targets.
	Persona string `json:"persona" api:"required"`
	// Why the outreach is timely.
	Trigger string `json:"trigger" api:"required"`
	// The value proposition.
	ValueProp string `json:"valueProp" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallToAction respjson.Field
		Persona      respjson.Field
		Trigger      respjson.Field
		ValueProp    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveDraftResponseDefinitionMessaging) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveDraftResponseDefinitionMessaging) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How the whole sequence paces each step type it sends, keyed by sequence step
// type.
type SequenceRetrieveDraftResponseDefinitionPacing struct {
	// Email steps.
	Email SequenceRetrieveDraftResponseDefinitionPacingEmail `json:"EMAIL" api:"required"`
	// LinkedIn connection requests.
	LinkedinInvite SequenceRetrieveDraftResponseDefinitionPacingLinkedinInvite `json:"LINKEDIN_INVITE" api:"required"`
	// LinkedIn messages.
	LinkedinMessage SequenceRetrieveDraftResponseDefinitionPacingLinkedinMessage `json:"LINKEDIN_MESSAGE" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Email           respjson.Field
		LinkedinInvite  respjson.Field
		LinkedinMessage respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveDraftResponseDefinitionPacing) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveDraftResponseDefinitionPacing) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Email steps.
type SequenceRetrieveDraftResponseDefinitionPacingEmail struct {
	// Most sends of this step type across the whole sequence in any rolling 24 hours,
	// or null when the sequence sets no daily cap. Workspace and sender limits still
	// apply.
	DailyLimit int64 `json:"dailyLimit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DailyLimit  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveDraftResponseDefinitionPacingEmail) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveDraftResponseDefinitionPacingEmail) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// LinkedIn connection requests.
type SequenceRetrieveDraftResponseDefinitionPacingLinkedinInvite struct {
	// Most sends of this step type across the whole sequence in any rolling 24 hours,
	// or null when the sequence sets no daily cap. Workspace and sender limits still
	// apply.
	DailyLimit int64 `json:"dailyLimit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DailyLimit  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveDraftResponseDefinitionPacingLinkedinInvite) RawJSON() string {
	return r.JSON.raw
}
func (r *SequenceRetrieveDraftResponseDefinitionPacingLinkedinInvite) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// LinkedIn messages.
type SequenceRetrieveDraftResponseDefinitionPacingLinkedinMessage struct {
	// Most sends of this step type across the whole sequence in any rolling 24 hours,
	// or null when the sequence sets no daily cap. Workspace and sender limits still
	// apply.
	DailyLimit int64 `json:"dailyLimit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DailyLimit  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveDraftResponseDefinitionPacingLinkedinMessage) RawJSON() string {
	return r.JSON.raw
}
func (r *SequenceRetrieveDraftResponseDefinitionPacingLinkedinMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// When the sequence may send.
type SequenceRetrieveDraftResponseDefinitionSendWindow struct {
	// Days sends may go out, 0 = Sunday.
	DaysOfWeek []int64 `json:"daysOfWeek" api:"required"`
	// Local hour sends stop, exclusive (1–24).
	EndHour int64 `json:"endHour" api:"required"`
	// First local hour sends may go out (0–23).
	StartHour int64 `json:"startHour" api:"required"`
	// IANA timezone of the window.
	Timezone string `json:"timezone" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DaysOfWeek  respjson.Field
		EndHour     respjson.Field
		StartHour   respjson.Field
		Timezone    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveDraftResponseDefinitionSendWindow) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveDraftResponseDefinitionSendWindow) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// SequenceRetrieveDraftResponseDefinitionStepUnion contains all possible
// properties and values from [SequenceRetrieveDraftResponseDefinitionStepObject],
// [SequenceRetrieveDraftResponseDefinitionStepObject2],
// [SequenceRetrieveDraftResponseDefinitionStepObject3],
// [SequenceRetrieveDraftResponseDefinitionStepObject4],
// [SequenceRetrieveDraftResponseDefinitionStepObject5],
// [SequenceRetrieveDraftResponseDefinitionStepObject6].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type SequenceRetrieveDraftResponseDefinitionStepUnion struct {
	ID           string `json:"id"`
	DeliveryMode string `json:"deliveryMode"`
	Mode         string `json:"mode"`
	Name         string `json:"name"`
	Prompt       string `json:"prompt"`
	Type         string `json:"type"`
	Threading    string `json:"threading"`
	IncludeNote  bool   `json:"includeNote"`
	// This field is a union of
	// [SequenceRetrieveDraftResponseDefinitionStepObject3Template],
	// [SequenceRetrieveDraftResponseDefinitionStepObject4Template],
	// [SequenceRetrieveDraftResponseDefinitionStepObject5Template]
	Template SequenceRetrieveDraftResponseDefinitionStepUnionTemplate `json:"template"`
	// This field is from variant [SequenceRetrieveDraftResponseDefinitionStepObject6].
	Duration int64 `json:"duration"`
	// This field is from variant [SequenceRetrieveDraftResponseDefinitionStepObject6].
	Unit string `json:"unit"`
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Prompt       respjson.Field
		Type         respjson.Field
		Threading    respjson.Field
		IncludeNote  respjson.Field
		Template     respjson.Field
		Duration     respjson.Field
		Unit         respjson.Field
		raw          string
	} `json:"-"`
}

func (u SequenceRetrieveDraftResponseDefinitionStepUnion) AsSequenceRetrieveDraftResponseDefinitionStepObject() (v SequenceRetrieveDraftResponseDefinitionStepObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceRetrieveDraftResponseDefinitionStepUnion) AsSequenceRetrieveDraftResponseDefinitionStepObject2() (v SequenceRetrieveDraftResponseDefinitionStepObject2) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceRetrieveDraftResponseDefinitionStepUnion) AsSequenceRetrieveDraftResponseDefinitionStepObject3() (v SequenceRetrieveDraftResponseDefinitionStepObject3) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceRetrieveDraftResponseDefinitionStepUnion) AsSequenceRetrieveDraftResponseDefinitionStepObject4() (v SequenceRetrieveDraftResponseDefinitionStepObject4) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceRetrieveDraftResponseDefinitionStepUnion) AsSequenceRetrieveDraftResponseDefinitionStepObject5() (v SequenceRetrieveDraftResponseDefinitionStepObject5) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceRetrieveDraftResponseDefinitionStepUnion) AsSequenceRetrieveDraftResponseDefinitionStepObject6() (v SequenceRetrieveDraftResponseDefinitionStepObject6) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u SequenceRetrieveDraftResponseDefinitionStepUnion) RawJSON() string { return u.JSON.raw }

func (r *SequenceRetrieveDraftResponseDefinitionStepUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// SequenceRetrieveDraftResponseDefinitionStepUnionTemplate is an implicit subunion
// of [SequenceRetrieveDraftResponseDefinitionStepUnion].
// SequenceRetrieveDraftResponseDefinitionStepUnionTemplate provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [SequenceRetrieveDraftResponseDefinitionStepUnion].
type SequenceRetrieveDraftResponseDefinitionStepUnionTemplate struct {
	Body string `json:"body"`
	// This field is from variant
	// [SequenceRetrieveDraftResponseDefinitionStepObject3Template].
	Subject string `json:"subject"`
	JSON    struct {
		Body    respjson.Field
		Subject respjson.Field
		raw     string
	} `json:"-"`
}

func (r *SequenceRetrieveDraftResponseDefinitionStepUnionTemplate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceRetrieveDraftResponseDefinitionStepObject struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "AGENT".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// Instructions the agent follows when composing this message.
	Prompt string `json:"prompt" api:"required"`
	// Step type.
	//
	// Any of "EMAIL", "LINKEDIN_MESSAGE".
	Type string `json:"type" api:"required"`
	// Email steps only. `REPLY` sends the email as a reply in the thread of the email
	// sent just before it, under that thread's subject; `NEW_THREAD` sends it as a new
	// email with its own subject. The first email always starts a thread.
	//
	// Any of "REPLY", "NEW_THREAD".
	Threading string `json:"threading"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Prompt       respjson.Field
		Type         respjson.Field
		Threading    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveDraftResponseDefinitionStepObject) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveDraftResponseDefinitionStepObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceRetrieveDraftResponseDefinitionStepObject2 struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// Whether the connection request carries a note. A step authored before this
	// setting existed reads as true.
	IncludeNote bool `json:"includeNote" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "AGENT".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// Instructions the agent follows when composing this message.
	Prompt string `json:"prompt" api:"required"`
	// Step type.
	//
	// Any of "LINKEDIN_INVITE".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		IncludeNote  respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Prompt       respjson.Field
		Type         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveDraftResponseDefinitionStepObject2) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveDraftResponseDefinitionStepObject2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceRetrieveDraftResponseDefinitionStepObject3 struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "TEMPLATE".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// The email every contact receives.
	Template SequenceRetrieveDraftResponseDefinitionStepObject3Template `json:"template" api:"required"`
	// Step type.
	//
	// Any of "EMAIL".
	Type string `json:"type" api:"required"`
	// Email steps only. `REPLY` sends the email as a reply in the thread of the email
	// sent just before it, under that thread's subject; `NEW_THREAD` sends it as a new
	// email with its own subject. The first email always starts a thread.
	//
	// Any of "REPLY", "NEW_THREAD".
	Threading string `json:"threading"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Template     respjson.Field
		Type         respjson.Field
		Threading    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveDraftResponseDefinitionStepObject3) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveDraftResponseDefinitionStepObject3) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The email every contact receives.
type SequenceRetrieveDraftResponseDefinitionStepObject3Template struct {
	// Email body as Markdown, without the sign-off or signature, which are added when
	// the message is written. Each `{{ }}` is a variable filled in per contact, with a
	// fallback for a contact missing the value; a field variable names the field by
	// the `ad_` ID the field-definitions endpoints list.
	Body string `json:"body" api:"required"`
	// Plain-text subject line. Each `{{ }}` is a variable filled in per contact, with
	// a fallback for a contact missing the value; a field variable names the field by
	// the `ad_` ID the field-definitions endpoints list.
	Subject string `json:"subject" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		Subject     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveDraftResponseDefinitionStepObject3Template) RawJSON() string {
	return r.JSON.raw
}
func (r *SequenceRetrieveDraftResponseDefinitionStepObject3Template) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceRetrieveDraftResponseDefinitionStepObject4 struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "TEMPLATE".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// The message every contact receives; for an invite, its connection note, sent
	// only with `includeNote`.
	Template SequenceRetrieveDraftResponseDefinitionStepObject4Template `json:"template" api:"required"`
	// Step type.
	//
	// Any of "LINKEDIN_MESSAGE".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Template     respjson.Field
		Type         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveDraftResponseDefinitionStepObject4) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveDraftResponseDefinitionStepObject4) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The message every contact receives; for an invite, its connection note, sent
// only with `includeNote`.
type SequenceRetrieveDraftResponseDefinitionStepObject4Template struct {
	// Plain-text message. Each `{{ }}` is a variable filled in per contact, with a
	// fallback for a contact missing the value; a field variable names the field by
	// the `ad_` ID the field-definitions endpoints list.
	Body string `json:"body" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveDraftResponseDefinitionStepObject4Template) RawJSON() string {
	return r.JSON.raw
}
func (r *SequenceRetrieveDraftResponseDefinitionStepObject4Template) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceRetrieveDraftResponseDefinitionStepObject5 struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// Whether the connection request carries a note. A step authored before this
	// setting existed reads as true.
	IncludeNote bool `json:"includeNote" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "TEMPLATE".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// The message every contact receives; for an invite, its connection note, sent
	// only with `includeNote`.
	Template SequenceRetrieveDraftResponseDefinitionStepObject5Template `json:"template" api:"required"`
	// Step type.
	//
	// Any of "LINKEDIN_INVITE".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		IncludeNote  respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Template     respjson.Field
		Type         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveDraftResponseDefinitionStepObject5) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveDraftResponseDefinitionStepObject5) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The message every contact receives; for an invite, its connection note, sent
// only with `includeNote`.
type SequenceRetrieveDraftResponseDefinitionStepObject5Template struct {
	// Plain-text message. Each `{{ }}` is a variable filled in per contact, with a
	// fallback for a contact missing the value; a field variable names the field by
	// the `ad_` ID the field-definitions endpoints list.
	Body string `json:"body" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveDraftResponseDefinitionStepObject5Template) RawJSON() string {
	return r.JSON.raw
}
func (r *SequenceRetrieveDraftResponseDefinitionStepObject5Template) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceRetrieveDraftResponseDefinitionStepObject6 struct {
	// Step identifier.
	ID string `json:"id" api:"required"`
	// Length of the wait.
	Duration int64 `json:"duration" api:"required"`
	// `WAIT` pauses for a fixed time; `WAIT_FOR_CONNECTION` waits up to that long for
	// a LinkedIn invite to be accepted.
	//
	// Any of "WAIT", "WAIT_FOR_CONNECTION".
	Type string `json:"type" api:"required"`
	// Unit of `duration`.
	//
	// Any of "DAY", "MINUTE".
	Unit string `json:"unit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Duration    respjson.Field
		Type        respjson.Field
		Unit        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveDraftResponseDefinitionStepObject6) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveDraftResponseDefinitionStepObject6) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceRetrieveDraftResponsePublishWarning struct {
	// What publishing would change.
	//
	// Any of "delay_shortened", "delay_lengthened", "connection_wait_shortened",
	// "connection_wait_lengthened", "send_schedule_changed",
	// "send_configuration_changed", "send_priority_changed", "senders_changed",
	// "email_sender_pool_emptied", "linkedin_account_pool_emptied",
	// "assigned_sender_removed", "delivery_became_automatic", "invite_note_enabled",
	// "invite_note_disabled", "step_inserted", "automatic_send_step_inserted",
	// "step_removed", "step_type_changed", "step_order_changed",
	// "full_identity_rewrite", "low_identity_overlap".
	Code string `json:"code" api:"required"`
	// What would change, in plain language.
	Message string `json:"message" api:"required"`
	// `destructive` when contacts already in the sequence may skip, repeat or receive
	// a step they would not have; `warning` otherwise.
	//
	// Any of "warning", "destructive".
	Severity string `json:"severity" api:"required"`
	// The steps involved; empty for a sequence-wide change.
	StepIDs []string `json:"stepIds" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code        respjson.Field
		Message     respjson.Field
		Severity    respjson.Field
		StepIDs     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveDraftResponsePublishWarning) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveDraftResponsePublishWarning) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceRetrieveDraftResponseReviewer struct {
	// ID of the member.
	ID string `json:"id" api:"required"`
	// Always `member`.
	//
	// Any of "member".
	ObjectType string `json:"objectType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ObjectType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveDraftResponseReviewer) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveDraftResponseReviewer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceRetrieveDraftResponseSender struct {
	// ID of the sender.
	ID string `json:"id" api:"required"`
	// Always `sender`.
	//
	// Any of "sender".
	ObjectType string `json:"objectType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ObjectType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveDraftResponseSender) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveDraftResponseSender) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceRetrieveEnrollmentResponse struct {
	// Unique identifier of the enrollment.
	ID string `json:"id" api:"required"`
	// When the enrollment was cancelled, or null if it was not.
	CancelledAt string `json:"cancelledAt" api:"required"`
	// When the enrollment completed, or null if it has not.
	CompletedAt string `json:"completedAt" api:"required"`
	// ID of the enrolled contact.
	ContactID string `json:"contactId" api:"required"`
	// ID of the step the contact is on, matching `definition.steps`; null when the
	// contact has no current step the API returns.
	CurrentStepID string `json:"currentStepId" api:"required"`
	// When the contact was enrolled.
	EnrolledAt string `json:"enrolledAt" api:"required"`
	// Member ID of whoever enrolled the contact; null when they are no longer a member
	// or the enrollment was automatic.
	EnrolledBy string `json:"enrolledBy" api:"required"`
	// When `lastActivityKind` happened; null when there has been no activity.
	LastActivityAt string `json:"lastActivityAt" api:"required"`
	// The latest activity on the enrollment. A reply or bounce that ended the
	// enrollment is reported over a later open.
	//
	// Any of "SENT", "OPENED", "REPLIED", "BOUNCED", "INVITED", "CONNECTED", "SEEN".
	LastActivityKind SequenceRetrieveEnrollmentResponseLastActivityKind `json:"lastActivityKind" api:"required"`
	// Estimated time of the next send, from the cadence, send window, pacing and
	// sender; queue order and random gaps can push it later. Null while a message
	// awaits review or is sending, while paused, or when it cannot be estimated.
	NextSendAt string `json:"nextSendAt" api:"required"`
	// Email and LinkedIn steps not yet sent, connection requests included.
	RemainingSends int64 `json:"remainingSends" api:"required"`
	// When the contact first replied, on email or LinkedIn; null if they have not.
	RepliedAt string `json:"repliedAt" api:"required"`
	// `ACTIVE` is progressing; `AWAITING_REVIEW` has a message waiting for approval;
	// `NEEDS_ATTENTION` is held by a failed step, a held draft or an unavailable
	// sender; `PAUSED` is stopped because the sequence is deactivated or it was paused
	// in Lightfield. `REPLIED`, `COMPLETED`, `CANCELLED` and `FAILED` are final. Null,
	// as is `remainingSends`, while a change to the enrollment is being indexed,
	// usually for a few seconds after enrolling, pausing or cancelling.
	//
	// Any of "ACTIVE", "AWAITING_REVIEW", "NEEDS_ATTENTION", "REPLIED", "COMPLETED",
	// "PAUSED", "CANCELLED", "FAILED".
	Status SequenceRetrieveEnrollmentResponseStatus `json:"status" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID               respjson.Field
		CancelledAt      respjson.Field
		CompletedAt      respjson.Field
		ContactID        respjson.Field
		CurrentStepID    respjson.Field
		EnrolledAt       respjson.Field
		EnrolledBy       respjson.Field
		LastActivityAt   respjson.Field
		LastActivityKind respjson.Field
		NextSendAt       respjson.Field
		RemainingSends   respjson.Field
		RepliedAt        respjson.Field
		Status           respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveEnrollmentResponse) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveEnrollmentResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The latest activity on the enrollment. A reply or bounce that ended the
// enrollment is reported over a later open.
type SequenceRetrieveEnrollmentResponseLastActivityKind string

const (
	SequenceRetrieveEnrollmentResponseLastActivityKindSent      SequenceRetrieveEnrollmentResponseLastActivityKind = "SENT"
	SequenceRetrieveEnrollmentResponseLastActivityKindOpened    SequenceRetrieveEnrollmentResponseLastActivityKind = "OPENED"
	SequenceRetrieveEnrollmentResponseLastActivityKindReplied   SequenceRetrieveEnrollmentResponseLastActivityKind = "REPLIED"
	SequenceRetrieveEnrollmentResponseLastActivityKindBounced   SequenceRetrieveEnrollmentResponseLastActivityKind = "BOUNCED"
	SequenceRetrieveEnrollmentResponseLastActivityKindInvited   SequenceRetrieveEnrollmentResponseLastActivityKind = "INVITED"
	SequenceRetrieveEnrollmentResponseLastActivityKindConnected SequenceRetrieveEnrollmentResponseLastActivityKind = "CONNECTED"
	SequenceRetrieveEnrollmentResponseLastActivityKindSeen      SequenceRetrieveEnrollmentResponseLastActivityKind = "SEEN"
)

// `ACTIVE` is progressing; `AWAITING_REVIEW` has a message waiting for approval;
// `NEEDS_ATTENTION` is held by a failed step, a held draft or an unavailable
// sender; `PAUSED` is stopped because the sequence is deactivated or it was paused
// in Lightfield. `REPLIED`, `COMPLETED`, `CANCELLED` and `FAILED` are final. Null,
// as is `remainingSends`, while a change to the enrollment is being indexed,
// usually for a few seconds after enrolling, pausing or cancelling.
type SequenceRetrieveEnrollmentResponseStatus string

const (
	SequenceRetrieveEnrollmentResponseStatusActive         SequenceRetrieveEnrollmentResponseStatus = "ACTIVE"
	SequenceRetrieveEnrollmentResponseStatusAwaitingReview SequenceRetrieveEnrollmentResponseStatus = "AWAITING_REVIEW"
	SequenceRetrieveEnrollmentResponseStatusNeedsAttention SequenceRetrieveEnrollmentResponseStatus = "NEEDS_ATTENTION"
	SequenceRetrieveEnrollmentResponseStatusReplied        SequenceRetrieveEnrollmentResponseStatus = "REPLIED"
	SequenceRetrieveEnrollmentResponseStatusCompleted      SequenceRetrieveEnrollmentResponseStatus = "COMPLETED"
	SequenceRetrieveEnrollmentResponseStatusPaused         SequenceRetrieveEnrollmentResponseStatus = "PAUSED"
	SequenceRetrieveEnrollmentResponseStatusCancelled      SequenceRetrieveEnrollmentResponseStatus = "CANCELLED"
	SequenceRetrieveEnrollmentResponseStatusFailed         SequenceRetrieveEnrollmentResponseStatus = "FAILED"
)

// SequenceRetrieveMessageResponseUnion contains all possible properties and values
// from [SequenceRetrieveMessageResponseOutboundMessage],
// [SequenceRetrieveMessageResponseReply].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type SequenceRetrieveMessageResponseUnion struct {
	ID string `json:"id"`
	// This field is from variant [SequenceRetrieveMessageResponseOutboundMessage].
	AcceptedAt string `json:"acceptedAt"`
	// This field is from variant [SequenceRetrieveMessageResponseOutboundMessage].
	BouncedAt string `json:"bouncedAt"`
	Channel   string `json:"channel"`
	ContactID string `json:"contactId"`
	// This field is a union of
	// [SequenceRetrieveMessageResponseOutboundMessageContent],
	// [SequenceRetrieveMessageResponseReplyContent]
	Content      SequenceRetrieveMessageResponseUnionContent `json:"content"`
	CreatedAt    string                                      `json:"createdAt"`
	Direction    string                                      `json:"direction"`
	EnrollmentID string                                      `json:"enrollmentId"`
	// This field is from variant [SequenceRetrieveMessageResponseOutboundMessage].
	OpenedAt string `json:"openedAt"`
	// This field is from variant [SequenceRetrieveMessageResponseOutboundMessage].
	ReadAt string `json:"readAt"`
	// This field is a union of
	// [SequenceRetrieveMessageResponseOutboundMessageReferenceUnion],
	// [SequenceRetrieveMessageResponseReplyReferenceUnion]
	Reference SequenceRetrieveMessageResponseUnionReference `json:"reference"`
	// This field is from variant [SequenceRetrieveMessageResponseOutboundMessage].
	RepliedAt string `json:"repliedAt"`
	// This field is from variant [SequenceRetrieveMessageResponseOutboundMessage].
	SentAt           string `json:"sentAt"`
	SequenceStepID   string `json:"sequenceStepId"`
	SequenceStepType string `json:"sequenceStepType"`
	// This field is from variant [SequenceRetrieveMessageResponseOutboundMessage].
	Status string `json:"status"`
	// This field is from variant [SequenceRetrieveMessageResponseOutboundMessage].
	StatusChangedAt string `json:"statusChangedAt"`
	// This field is from variant [SequenceRetrieveMessageResponseReply].
	ReceivedAt string `json:"receivedAt"`
	JSON       struct {
		ID               respjson.Field
		AcceptedAt       respjson.Field
		BouncedAt        respjson.Field
		Channel          respjson.Field
		ContactID        respjson.Field
		Content          respjson.Field
		CreatedAt        respjson.Field
		Direction        respjson.Field
		EnrollmentID     respjson.Field
		OpenedAt         respjson.Field
		ReadAt           respjson.Field
		Reference        respjson.Field
		RepliedAt        respjson.Field
		SentAt           respjson.Field
		SequenceStepID   respjson.Field
		SequenceStepType respjson.Field
		Status           respjson.Field
		StatusChangedAt  respjson.Field
		ReceivedAt       respjson.Field
		raw              string
	} `json:"-"`
}

func (u SequenceRetrieveMessageResponseUnion) AsOutboundMessage() (v SequenceRetrieveMessageResponseOutboundMessage) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceRetrieveMessageResponseUnion) AsReply() (v SequenceRetrieveMessageResponseReply) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u SequenceRetrieveMessageResponseUnion) RawJSON() string { return u.JSON.raw }

func (r *SequenceRetrieveMessageResponseUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// SequenceRetrieveMessageResponseUnionContent is an implicit subunion of
// [SequenceRetrieveMessageResponseUnion].
// SequenceRetrieveMessageResponseUnionContent provides convenient access to the
// sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [SequenceRetrieveMessageResponseUnion].
type SequenceRetrieveMessageResponseUnionContent struct {
	Body    string `json:"body"`
	Subject string `json:"subject"`
	JSON    struct {
		Body    respjson.Field
		Subject respjson.Field
		raw     string
	} `json:"-"`
}

func (r *SequenceRetrieveMessageResponseUnionContent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// SequenceRetrieveMessageResponseUnionReference is an implicit subunion of
// [SequenceRetrieveMessageResponseUnion].
// SequenceRetrieveMessageResponseUnionReference provides convenient access to the
// sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [SequenceRetrieveMessageResponseUnion].
type SequenceRetrieveMessageResponseUnionReference struct {
	ID         string `json:"id"`
	ObjectType string `json:"objectType"`
	JSON       struct {
		ID         respjson.Field
		ObjectType respjson.Field
		raw        string
	} `json:"-"`
}

func (r *SequenceRetrieveMessageResponseUnionReference) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceRetrieveMessageResponseOutboundMessage struct {
	// Unique identifier of the message.
	ID string `json:"id" api:"required"`
	// When the connection request was accepted; null until then.
	AcceptedAt string `json:"acceptedAt" api:"required"`
	// When the email bounced; null until then.
	BouncedAt string `json:"bouncedAt" api:"required"`
	// Channel the message went over.
	//
	// Any of "EMAIL", "LINKEDIN".
	Channel string `json:"channel" api:"required"`
	// ID of the contact.
	ContactID string `json:"contactId" api:"required"`
	// Plain-text content of the message. Null when the underlying record is no longer
	// available; not included in list responses.
	Content SequenceRetrieveMessageResponseOutboundMessageContent `json:"content" api:"required"`
	// When the message was created, or when a reply was received. Lists sort by this
	// field, newest first.
	CreatedAt string `json:"createdAt" api:"required"`
	// Always `OUTBOUND`.
	//
	// Any of "OUTBOUND".
	Direction string `json:"direction" api:"required"`
	// ID of the enrollment the message belongs to.
	EnrollmentID string `json:"enrollmentId" api:"required"`
	// When the email was opened; null until then.
	OpenedAt string `json:"openedAt" api:"required"`
	// When the LinkedIn message was read; null until then.
	ReadAt string `json:"readAt" api:"required"`
	// The email or LinkedIn message record behind this sequence message, readable with
	// <u>[Retrieve an email](/api/resources/email/methods/retrieve)</u> or
	// <u>[Retrieve a message](/api/resources/message/methods/retrieve)</u> under their
	// own scopes; null when there is none.
	Reference SequenceRetrieveMessageResponseOutboundMessageReferenceUnion `json:"reference" api:"required"`
	// When the contact replied to this message; null until then.
	RepliedAt string `json:"repliedAt" api:"required"`
	// When the message was sent; null until then.
	SentAt string `json:"sentAt" api:"required"`
	// ID of the step that sent the message or, for a reply, the step it replied to.
	SequenceStepID string `json:"sequenceStepId" api:"required"`
	// Type of that step.
	//
	// Any of "EMAIL", "LINKEDIN_MESSAGE", "LINKEDIN_INVITE".
	SequenceStepType string `json:"sequenceStepType" api:"required"`
	// `AWAITING_REVIEW` is waiting for approval; `SCHEDULED` is composed and waiting
	// for its send time; `QUEUED` is due and waiting on the sender. `SENT`, `SKIPPED`,
	// `FAILED` and `CANCELLED` are final.
	//
	// Any of "AWAITING_REVIEW", "SCHEDULED", "QUEUED", "SENT", "SKIPPED", "FAILED",
	// "CANCELLED".
	Status string `json:"status" api:"required"`
	// When `status` last changed.
	StatusChangedAt string `json:"statusChangedAt" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID               respjson.Field
		AcceptedAt       respjson.Field
		BouncedAt        respjson.Field
		Channel          respjson.Field
		ContactID        respjson.Field
		Content          respjson.Field
		CreatedAt        respjson.Field
		Direction        respjson.Field
		EnrollmentID     respjson.Field
		OpenedAt         respjson.Field
		ReadAt           respjson.Field
		Reference        respjson.Field
		RepliedAt        respjson.Field
		SentAt           respjson.Field
		SequenceStepID   respjson.Field
		SequenceStepType respjson.Field
		Status           respjson.Field
		StatusChangedAt  respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveMessageResponseOutboundMessage) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveMessageResponseOutboundMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Plain-text content of the message. Null when the underlying record is no longer
// available; not included in list responses.
type SequenceRetrieveMessageResponseOutboundMessageContent struct {
	// Plain-text body; null for a connection request sent without a note.
	Body string `json:"body" api:"required"`
	// Email subject; null for LinkedIn.
	Subject string `json:"subject" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		Subject     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveMessageResponseOutboundMessageContent) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveMessageResponseOutboundMessageContent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// SequenceRetrieveMessageResponseOutboundMessageReferenceUnion contains all
// possible properties and values from
// [SequenceRetrieveMessageResponseOutboundMessageReferenceEmail],
// [SequenceRetrieveMessageResponseOutboundMessageReferenceMessage].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type SequenceRetrieveMessageResponseOutboundMessageReferenceUnion struct {
	ID         string `json:"id"`
	ObjectType string `json:"objectType"`
	JSON       struct {
		ID         respjson.Field
		ObjectType respjson.Field
		raw        string
	} `json:"-"`
}

func (u SequenceRetrieveMessageResponseOutboundMessageReferenceUnion) AsEmail() (v SequenceRetrieveMessageResponseOutboundMessageReferenceEmail) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceRetrieveMessageResponseOutboundMessageReferenceUnion) AsMessage() (v SequenceRetrieveMessageResponseOutboundMessageReferenceMessage) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u SequenceRetrieveMessageResponseOutboundMessageReferenceUnion) RawJSON() string {
	return u.JSON.raw
}

func (r *SequenceRetrieveMessageResponseOutboundMessageReferenceUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceRetrieveMessageResponseOutboundMessageReferenceEmail struct {
	// ID of the email.
	ID string `json:"id" api:"required"`
	// Always `email`.
	//
	// Any of "email".
	ObjectType string `json:"objectType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ObjectType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveMessageResponseOutboundMessageReferenceEmail) RawJSON() string {
	return r.JSON.raw
}
func (r *SequenceRetrieveMessageResponseOutboundMessageReferenceEmail) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceRetrieveMessageResponseOutboundMessageReferenceMessage struct {
	// ID of the message.
	ID string `json:"id" api:"required"`
	// Always `message`.
	//
	// Any of "message".
	ObjectType string `json:"objectType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ObjectType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveMessageResponseOutboundMessageReferenceMessage) RawJSON() string {
	return r.JSON.raw
}
func (r *SequenceRetrieveMessageResponseOutboundMessageReferenceMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceRetrieveMessageResponseReply struct {
	// Unique identifier of the message.
	ID string `json:"id" api:"required"`
	// Channel the message went over.
	//
	// Any of "EMAIL", "LINKEDIN".
	Channel string `json:"channel" api:"required"`
	// ID of the contact.
	ContactID string `json:"contactId" api:"required"`
	// Plain-text content of the message. Null when the underlying record is no longer
	// available; not included in list responses.
	Content SequenceRetrieveMessageResponseReplyContent `json:"content" api:"required"`
	// When the message was created, or when a reply was received. Lists sort by this
	// field, newest first.
	CreatedAt string `json:"createdAt" api:"required"`
	// Always `INBOUND`.
	//
	// Any of "INBOUND".
	Direction string `json:"direction" api:"required"`
	// ID of the enrollment the message belongs to.
	EnrollmentID string `json:"enrollmentId" api:"required"`
	// When the reply was received.
	ReceivedAt string `json:"receivedAt" api:"required"`
	// The email or LinkedIn message record behind this sequence message, readable with
	// <u>[Retrieve an email](/api/resources/email/methods/retrieve)</u> or
	// <u>[Retrieve a message](/api/resources/message/methods/retrieve)</u> under their
	// own scopes; null when there is none.
	Reference SequenceRetrieveMessageResponseReplyReferenceUnion `json:"reference" api:"required"`
	// ID of the step that sent the message or, for a reply, the step it replied to.
	SequenceStepID string `json:"sequenceStepId" api:"required"`
	// Type of that step.
	//
	// Any of "EMAIL", "LINKEDIN_MESSAGE", "LINKEDIN_INVITE".
	SequenceStepType string `json:"sequenceStepType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID               respjson.Field
		Channel          respjson.Field
		ContactID        respjson.Field
		Content          respjson.Field
		CreatedAt        respjson.Field
		Direction        respjson.Field
		EnrollmentID     respjson.Field
		ReceivedAt       respjson.Field
		Reference        respjson.Field
		SequenceStepID   respjson.Field
		SequenceStepType respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveMessageResponseReply) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveMessageResponseReply) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Plain-text content of the message. Null when the underlying record is no longer
// available; not included in list responses.
type SequenceRetrieveMessageResponseReplyContent struct {
	// Plain-text body; null for a connection request sent without a note.
	Body string `json:"body" api:"required"`
	// Email subject; null for LinkedIn.
	Subject string `json:"subject" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		Subject     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveMessageResponseReplyContent) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveMessageResponseReplyContent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// SequenceRetrieveMessageResponseReplyReferenceUnion contains all possible
// properties and values from [SequenceRetrieveMessageResponseReplyReferenceEmail],
// [SequenceRetrieveMessageResponseReplyReferenceMessage].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type SequenceRetrieveMessageResponseReplyReferenceUnion struct {
	ID         string `json:"id"`
	ObjectType string `json:"objectType"`
	JSON       struct {
		ID         respjson.Field
		ObjectType respjson.Field
		raw        string
	} `json:"-"`
}

func (u SequenceRetrieveMessageResponseReplyReferenceUnion) AsEmail() (v SequenceRetrieveMessageResponseReplyReferenceEmail) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceRetrieveMessageResponseReplyReferenceUnion) AsMessage() (v SequenceRetrieveMessageResponseReplyReferenceMessage) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u SequenceRetrieveMessageResponseReplyReferenceUnion) RawJSON() string { return u.JSON.raw }

func (r *SequenceRetrieveMessageResponseReplyReferenceUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceRetrieveMessageResponseReplyReferenceEmail struct {
	// ID of the email.
	ID string `json:"id" api:"required"`
	// Always `email`.
	//
	// Any of "email".
	ObjectType string `json:"objectType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ObjectType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveMessageResponseReplyReferenceEmail) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveMessageResponseReplyReferenceEmail) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceRetrieveMessageResponseReplyReferenceMessage struct {
	// ID of the message.
	ID string `json:"id" api:"required"`
	// Always `message`.
	//
	// Any of "message".
	ObjectType string `json:"objectType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ObjectType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveMessageResponseReplyReferenceMessage) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveMessageResponseReplyReferenceMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceRetrievePerformanceResponse struct {
	// Lifetime totals for each step type, across all of its steps.
	ByStepType SequenceRetrievePerformanceResponseByStepType `json:"byStepType" api:"required"`
	// Per-step statistics in published sequence order, including steps with no
	// activity. Steps no longer in the published definition are included if they have
	// sent messages.
	PerStep []SequenceRetrievePerformanceResponsePerStepUnion `json:"perStep" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ByStepType  respjson.Field
		PerStep     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrievePerformanceResponse) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrievePerformanceResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lifetime totals for each step type, across all of its steps.
type SequenceRetrievePerformanceResponseByStepType struct {
	// Email steps.
	Email SequenceRetrievePerformanceResponseByStepTypeEmail `json:"EMAIL" api:"required"`
	// LinkedIn connection request steps.
	LinkedinInvite SequenceRetrievePerformanceResponseByStepTypeLinkedinInvite `json:"LINKEDIN_INVITE" api:"required"`
	// LinkedIn message steps.
	LinkedinMessage SequenceRetrievePerformanceResponseByStepTypeLinkedinMessage `json:"LINKEDIN_MESSAGE" api:"required"`
	// Wait steps.
	Wait SequenceRetrievePerformanceResponseByStepTypeWait `json:"WAIT" api:"required"`
	// Wait-for-connection steps.
	WaitForConnection SequenceRetrievePerformanceResponseByStepTypeWaitForConnection `json:"WAIT_FOR_CONNECTION" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Email             respjson.Field
		LinkedinInvite    respjson.Field
		LinkedinMessage   respjson.Field
		Wait              respjson.Field
		WaitForConnection respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrievePerformanceResponseByStepType) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrievePerformanceResponseByStepType) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Email steps.
type SequenceRetrievePerformanceResponseByStepTypeEmail struct {
	// Sent emails that bounced.
	Bounced int64 `json:"bounced" api:"required"`
	// Bounced divided by sent; null if none sent.
	BounceRate float64 `json:"bounceRate" api:"required"`
	// Enrollments currently on steps of this type, paused ones included.
	CurrentEnrollments int64 `json:"currentEnrollments" api:"required"`
	// Sent minus bounced, never below zero.
	Delivered int64 `json:"delivered" api:"required"`
	// Sent emails that were opened.
	Opened int64 `json:"opened" api:"required"`
	// Opened divided by delivered; null if none delivered.
	OpenRate float64 `json:"openRate" api:"required"`
	// Sent messages that received a reply.
	Replied int64 `json:"replied" api:"required"`
	// Replied divided by delivered; null if none delivered.
	ReplyRate float64 `json:"replyRate" api:"required"`
	// Messages sent.
	Sent int64 `json:"sent" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bounced            respjson.Field
		BounceRate         respjson.Field
		CurrentEnrollments respjson.Field
		Delivered          respjson.Field
		Opened             respjson.Field
		OpenRate           respjson.Field
		Replied            respjson.Field
		ReplyRate          respjson.Field
		Sent               respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrievePerformanceResponseByStepTypeEmail) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrievePerformanceResponseByStepTypeEmail) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// LinkedIn connection request steps.
type SequenceRetrievePerformanceResponseByStepTypeLinkedinInvite struct {
	// Accepted divided by sent; null if none sent.
	AcceptanceRate float64 `json:"acceptanceRate" api:"required"`
	// Connection requests that were accepted.
	Accepted int64 `json:"accepted" api:"required"`
	// Enrollments currently on steps of this type, paused ones included.
	CurrentEnrollments int64 `json:"currentEnrollments" api:"required"`
	// Sent messages that received a reply.
	Replied int64 `json:"replied" api:"required"`
	// Replied divided by sent; null if none sent.
	ReplyRate float64 `json:"replyRate" api:"required"`
	// Messages sent.
	Sent int64 `json:"sent" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AcceptanceRate     respjson.Field
		Accepted           respjson.Field
		CurrentEnrollments respjson.Field
		Replied            respjson.Field
		ReplyRate          respjson.Field
		Sent               respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrievePerformanceResponseByStepTypeLinkedinInvite) RawJSON() string {
	return r.JSON.raw
}
func (r *SequenceRetrievePerformanceResponseByStepTypeLinkedinInvite) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// LinkedIn message steps.
type SequenceRetrievePerformanceResponseByStepTypeLinkedinMessage struct {
	// Enrollments currently on steps of this type, paused ones included.
	CurrentEnrollments int64 `json:"currentEnrollments" api:"required"`
	// Sent messages that were read.
	Read int64 `json:"read" api:"required"`
	// Read divided by sent; null if none sent.
	ReadRate float64 `json:"readRate" api:"required"`
	// Sent messages that received a reply.
	Replied int64 `json:"replied" api:"required"`
	// Replied divided by sent; null if none sent.
	ReplyRate float64 `json:"replyRate" api:"required"`
	// Messages sent.
	Sent int64 `json:"sent" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CurrentEnrollments respjson.Field
		Read               respjson.Field
		ReadRate           respjson.Field
		Replied            respjson.Field
		ReplyRate          respjson.Field
		Sent               respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrievePerformanceResponseByStepTypeLinkedinMessage) RawJSON() string {
	return r.JSON.raw
}
func (r *SequenceRetrievePerformanceResponseByStepTypeLinkedinMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Wait steps.
type SequenceRetrievePerformanceResponseByStepTypeWait struct {
	// Enrollments currently on steps of this type, paused ones included.
	CurrentEnrollments int64 `json:"currentEnrollments" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CurrentEnrollments respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrievePerformanceResponseByStepTypeWait) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrievePerformanceResponseByStepTypeWait) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Wait-for-connection steps.
type SequenceRetrievePerformanceResponseByStepTypeWaitForConnection struct {
	// Enrollments currently on steps of this type, paused ones included.
	CurrentEnrollments int64 `json:"currentEnrollments" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CurrentEnrollments respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrievePerformanceResponseByStepTypeWaitForConnection) RawJSON() string {
	return r.JSON.raw
}
func (r *SequenceRetrievePerformanceResponseByStepTypeWaitForConnection) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// SequenceRetrievePerformanceResponsePerStepUnion contains all possible properties
// and values from [SequenceRetrievePerformanceResponsePerStepEmailStep],
// [SequenceRetrievePerformanceResponsePerStepLinkedInMessageStep],
// [SequenceRetrievePerformanceResponsePerStepLinkedInInviteStep],
// [SequenceRetrievePerformanceResponsePerStepWaitStep],
// [SequenceRetrievePerformanceResponsePerStepWaitForConnectionStep].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type SequenceRetrievePerformanceResponsePerStepUnion struct {
	// This field is from variant
	// [SequenceRetrievePerformanceResponsePerStepEmailStep].
	Bounced int64 `json:"bounced"`
	// This field is from variant
	// [SequenceRetrievePerformanceResponsePerStepEmailStep].
	BounceRate         float64 `json:"bounceRate"`
	CurrentEnrollments int64   `json:"currentEnrollments"`
	// This field is from variant
	// [SequenceRetrievePerformanceResponsePerStepEmailStep].
	Delivered int64 `json:"delivered"`
	// This field is from variant
	// [SequenceRetrievePerformanceResponsePerStepEmailStep].
	Opened int64 `json:"opened"`
	// This field is from variant
	// [SequenceRetrievePerformanceResponsePerStepEmailStep].
	OpenRate         float64 `json:"openRate"`
	Replied          int64   `json:"replied"`
	ReplyRate        float64 `json:"replyRate"`
	Sent             int64   `json:"sent"`
	SequenceStepID   string  `json:"sequenceStepId"`
	SequenceStepType string  `json:"sequenceStepType"`
	// This field is from variant
	// [SequenceRetrievePerformanceResponsePerStepLinkedInMessageStep].
	Read int64 `json:"read"`
	// This field is from variant
	// [SequenceRetrievePerformanceResponsePerStepLinkedInMessageStep].
	ReadRate float64 `json:"readRate"`
	// This field is from variant
	// [SequenceRetrievePerformanceResponsePerStepLinkedInInviteStep].
	AcceptanceRate float64 `json:"acceptanceRate"`
	// This field is from variant
	// [SequenceRetrievePerformanceResponsePerStepLinkedInInviteStep].
	Accepted int64 `json:"accepted"`
	JSON     struct {
		Bounced            respjson.Field
		BounceRate         respjson.Field
		CurrentEnrollments respjson.Field
		Delivered          respjson.Field
		Opened             respjson.Field
		OpenRate           respjson.Field
		Replied            respjson.Field
		ReplyRate          respjson.Field
		Sent               respjson.Field
		SequenceStepID     respjson.Field
		SequenceStepType   respjson.Field
		Read               respjson.Field
		ReadRate           respjson.Field
		AcceptanceRate     respjson.Field
		Accepted           respjson.Field
		raw                string
	} `json:"-"`
}

func (u SequenceRetrievePerformanceResponsePerStepUnion) AsEmailStep() (v SequenceRetrievePerformanceResponsePerStepEmailStep) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceRetrievePerformanceResponsePerStepUnion) AsLinkedInMessageStep() (v SequenceRetrievePerformanceResponsePerStepLinkedInMessageStep) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceRetrievePerformanceResponsePerStepUnion) AsLinkedInInviteStep() (v SequenceRetrievePerformanceResponsePerStepLinkedInInviteStep) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceRetrievePerformanceResponsePerStepUnion) AsWaitStep() (v SequenceRetrievePerformanceResponsePerStepWaitStep) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceRetrievePerformanceResponsePerStepUnion) AsWaitForConnectionStep() (v SequenceRetrievePerformanceResponsePerStepWaitForConnectionStep) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u SequenceRetrievePerformanceResponsePerStepUnion) RawJSON() string { return u.JSON.raw }

func (r *SequenceRetrievePerformanceResponsePerStepUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceRetrievePerformanceResponsePerStepEmailStep struct {
	// Sent emails that bounced.
	Bounced int64 `json:"bounced" api:"required"`
	// Bounced divided by sent; null if none sent.
	BounceRate float64 `json:"bounceRate" api:"required"`
	// Enrollments currently on this step, paused ones included.
	CurrentEnrollments int64 `json:"currentEnrollments" api:"required"`
	// Sent minus bounced, never below zero.
	Delivered int64 `json:"delivered" api:"required"`
	// Sent emails that were opened.
	Opened int64 `json:"opened" api:"required"`
	// Opened divided by delivered; null if none delivered.
	OpenRate float64 `json:"openRate" api:"required"`
	// Sent messages that received a reply.
	Replied int64 `json:"replied" api:"required"`
	// Replied divided by delivered; null if none delivered.
	ReplyRate float64 `json:"replyRate" api:"required"`
	// Messages sent.
	Sent int64 `json:"sent" api:"required"`
	// ID of the step. A step no longer in the published definition keeps its original
	// ID.
	SequenceStepID string `json:"sequenceStepId" api:"required"`
	// Any of "EMAIL".
	SequenceStepType string `json:"sequenceStepType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bounced            respjson.Field
		BounceRate         respjson.Field
		CurrentEnrollments respjson.Field
		Delivered          respjson.Field
		Opened             respjson.Field
		OpenRate           respjson.Field
		Replied            respjson.Field
		ReplyRate          respjson.Field
		Sent               respjson.Field
		SequenceStepID     respjson.Field
		SequenceStepType   respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrievePerformanceResponsePerStepEmailStep) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrievePerformanceResponsePerStepEmailStep) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceRetrievePerformanceResponsePerStepLinkedInMessageStep struct {
	// Enrollments currently on this step, paused ones included.
	CurrentEnrollments int64 `json:"currentEnrollments" api:"required"`
	// Sent messages that were read.
	Read int64 `json:"read" api:"required"`
	// Read divided by sent; null if none sent.
	ReadRate float64 `json:"readRate" api:"required"`
	// Sent messages that received a reply.
	Replied int64 `json:"replied" api:"required"`
	// Replied divided by sent; null if none sent.
	ReplyRate float64 `json:"replyRate" api:"required"`
	// Messages sent.
	Sent int64 `json:"sent" api:"required"`
	// ID of the step. A step no longer in the published definition keeps its original
	// ID.
	SequenceStepID string `json:"sequenceStepId" api:"required"`
	// Any of "LINKEDIN_MESSAGE".
	SequenceStepType string `json:"sequenceStepType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CurrentEnrollments respjson.Field
		Read               respjson.Field
		ReadRate           respjson.Field
		Replied            respjson.Field
		ReplyRate          respjson.Field
		Sent               respjson.Field
		SequenceStepID     respjson.Field
		SequenceStepType   respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrievePerformanceResponsePerStepLinkedInMessageStep) RawJSON() string {
	return r.JSON.raw
}
func (r *SequenceRetrievePerformanceResponsePerStepLinkedInMessageStep) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceRetrievePerformanceResponsePerStepLinkedInInviteStep struct {
	// Accepted divided by sent; null if none sent.
	AcceptanceRate float64 `json:"acceptanceRate" api:"required"`
	// Connection requests that were accepted.
	Accepted int64 `json:"accepted" api:"required"`
	// Enrollments currently on this step, paused ones included.
	CurrentEnrollments int64 `json:"currentEnrollments" api:"required"`
	// Sent messages that received a reply.
	Replied int64 `json:"replied" api:"required"`
	// Replied divided by sent; null if none sent.
	ReplyRate float64 `json:"replyRate" api:"required"`
	// Messages sent.
	Sent int64 `json:"sent" api:"required"`
	// ID of the step. A step no longer in the published definition keeps its original
	// ID.
	SequenceStepID string `json:"sequenceStepId" api:"required"`
	// Any of "LINKEDIN_INVITE".
	SequenceStepType string `json:"sequenceStepType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AcceptanceRate     respjson.Field
		Accepted           respjson.Field
		CurrentEnrollments respjson.Field
		Replied            respjson.Field
		ReplyRate          respjson.Field
		Sent               respjson.Field
		SequenceStepID     respjson.Field
		SequenceStepType   respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrievePerformanceResponsePerStepLinkedInInviteStep) RawJSON() string {
	return r.JSON.raw
}
func (r *SequenceRetrievePerformanceResponsePerStepLinkedInInviteStep) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceRetrievePerformanceResponsePerStepWaitStep struct {
	// Enrollments currently on this step, paused ones included.
	CurrentEnrollments int64 `json:"currentEnrollments" api:"required"`
	// ID of the step. A step no longer in the published definition keeps its original
	// ID.
	SequenceStepID string `json:"sequenceStepId" api:"required"`
	// Any of "WAIT".
	SequenceStepType string `json:"sequenceStepType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CurrentEnrollments respjson.Field
		SequenceStepID     respjson.Field
		SequenceStepType   respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrievePerformanceResponsePerStepWaitStep) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrievePerformanceResponsePerStepWaitStep) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceRetrievePerformanceResponsePerStepWaitForConnectionStep struct {
	// Enrollments currently on this step, paused ones included.
	CurrentEnrollments int64 `json:"currentEnrollments" api:"required"`
	// ID of the step. A step no longer in the published definition keeps its original
	// ID.
	SequenceStepID string `json:"sequenceStepId" api:"required"`
	// Any of "WAIT_FOR_CONNECTION".
	SequenceStepType string `json:"sequenceStepType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CurrentEnrollments respjson.Field
		SequenceStepID     respjson.Field
		SequenceStepType   respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrievePerformanceResponsePerStepWaitForConnectionStep) RawJSON() string {
	return r.JSON.raw
}
func (r *SequenceRetrievePerformanceResponsePerStepWaitForConnectionStep) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceRetrieveResponse struct {
	// Unique identifier of the sequence.
	ID string `json:"id" api:"required"`
	// Channels the published steps send on; empty before the first publish.
	//
	// Any of "EMAIL", "LINKEDIN".
	Channels []string `json:"channels" api:"required"`
	// ISO 8601 creation timestamp.
	CreatedAt string `json:"createdAt" api:"required"`
	// Published configuration, or null before the first publish.
	Definition SequenceRetrieveResponseDefinition `json:"definition" api:"required"`
	// When the sequence was first activated.
	FirstActivatedAt string `json:"firstActivatedAt" api:"required"`
	// When the sequence was most recently activated.
	LastActivatedAt string `json:"lastActivatedAt" api:"required"`
	// Name of the sequence.
	Name string `json:"name" api:"required"`
	// Always `sequence`.
	//
	// Any of "sequence".
	ObjectType SequenceRetrieveResponseObjectType `json:"objectType" api:"required"`
	// Extra members who may approve this sequence’s `FOR_REVIEW` messages before they
	// send. The sending member and the sequence’s creator always review, whether or
	// not they are listed.
	Reviewers []SequenceRetrieveResponseReviewer `json:"reviewers" api:"required"`
	// The senders this sequence sends from; new contacts rotate across them. An
	// archived sender stays listed but never sends; any change to the list drops it.
	Senders []SequenceRetrieveResponseSender `json:"senders" api:"required"`
	// `DRAFT` has not been published; `ACTIVE` is enabled for sending; `DEACTIVATED`
	// is published but paused.
	//
	// Any of "DRAFT", "ACTIVE", "DEACTIVATED".
	Status SequenceRetrieveResponseStatus `json:"status" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID               respjson.Field
		Channels         respjson.Field
		CreatedAt        respjson.Field
		Definition       respjson.Field
		FirstActivatedAt respjson.Field
		LastActivatedAt  respjson.Field
		Name             respjson.Field
		ObjectType       respjson.Field
		Reviewers        respjson.Field
		Senders          respjson.Field
		Status           respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveResponse) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Published configuration, or null before the first publish.
type SequenceRetrieveResponseDefinition struct {
	// What this version of the sequence is for.
	Description string `json:"description" api:"required"`
	// Messaging inputs that frame every step.
	Messaging SequenceRetrieveResponseDefinitionMessaging `json:"messaging" api:"required"`
	// How the whole sequence paces each step type it sends, keyed by sequence step
	// type.
	Pacing SequenceRetrieveResponseDefinitionPacing `json:"pacing" api:"required"`
	// Send priority relative to other sequences.
	//
	// Any of "HIGH", "NORMAL".
	Priority string `json:"priority" api:"required"`
	// When the sequence may send.
	SendWindow SequenceRetrieveResponseDefinitionSendWindow `json:"sendWindow" api:"required"`
	// Email, LinkedIn and wait steps in execution order.
	Steps []SequenceRetrieveResponseDefinitionStepUnion `json:"steps" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		Messaging   respjson.Field
		Pacing      respjson.Field
		Priority    respjson.Field
		SendWindow  respjson.Field
		Steps       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveResponseDefinition) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveResponseDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Messaging inputs that frame every step.
type SequenceRetrieveResponseDefinitionMessaging struct {
	// What the recipient is asked to do.
	CallToAction string `json:"callToAction" api:"required"`
	// Who the sequence targets.
	Persona string `json:"persona" api:"required"`
	// Why the outreach is timely.
	Trigger string `json:"trigger" api:"required"`
	// The value proposition.
	ValueProp string `json:"valueProp" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallToAction respjson.Field
		Persona      respjson.Field
		Trigger      respjson.Field
		ValueProp    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveResponseDefinitionMessaging) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveResponseDefinitionMessaging) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How the whole sequence paces each step type it sends, keyed by sequence step
// type.
type SequenceRetrieveResponseDefinitionPacing struct {
	// Email steps.
	Email SequenceRetrieveResponseDefinitionPacingEmail `json:"EMAIL" api:"required"`
	// LinkedIn connection requests.
	LinkedinInvite SequenceRetrieveResponseDefinitionPacingLinkedinInvite `json:"LINKEDIN_INVITE" api:"required"`
	// LinkedIn messages.
	LinkedinMessage SequenceRetrieveResponseDefinitionPacingLinkedinMessage `json:"LINKEDIN_MESSAGE" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Email           respjson.Field
		LinkedinInvite  respjson.Field
		LinkedinMessage respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveResponseDefinitionPacing) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveResponseDefinitionPacing) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Email steps.
type SequenceRetrieveResponseDefinitionPacingEmail struct {
	// Most sends of this step type across the whole sequence in any rolling 24 hours,
	// or null when the sequence sets no daily cap. Workspace and sender limits still
	// apply.
	DailyLimit int64 `json:"dailyLimit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DailyLimit  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveResponseDefinitionPacingEmail) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveResponseDefinitionPacingEmail) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// LinkedIn connection requests.
type SequenceRetrieveResponseDefinitionPacingLinkedinInvite struct {
	// Most sends of this step type across the whole sequence in any rolling 24 hours,
	// or null when the sequence sets no daily cap. Workspace and sender limits still
	// apply.
	DailyLimit int64 `json:"dailyLimit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DailyLimit  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveResponseDefinitionPacingLinkedinInvite) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveResponseDefinitionPacingLinkedinInvite) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// LinkedIn messages.
type SequenceRetrieveResponseDefinitionPacingLinkedinMessage struct {
	// Most sends of this step type across the whole sequence in any rolling 24 hours,
	// or null when the sequence sets no daily cap. Workspace and sender limits still
	// apply.
	DailyLimit int64 `json:"dailyLimit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DailyLimit  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveResponseDefinitionPacingLinkedinMessage) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveResponseDefinitionPacingLinkedinMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// When the sequence may send.
type SequenceRetrieveResponseDefinitionSendWindow struct {
	// Days sends may go out, 0 = Sunday.
	DaysOfWeek []int64 `json:"daysOfWeek" api:"required"`
	// Local hour sends stop, exclusive (1–24).
	EndHour int64 `json:"endHour" api:"required"`
	// First local hour sends may go out (0–23).
	StartHour int64 `json:"startHour" api:"required"`
	// IANA timezone of the window.
	Timezone string `json:"timezone" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DaysOfWeek  respjson.Field
		EndHour     respjson.Field
		StartHour   respjson.Field
		Timezone    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveResponseDefinitionSendWindow) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveResponseDefinitionSendWindow) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// SequenceRetrieveResponseDefinitionStepUnion contains all possible properties and
// values from [SequenceRetrieveResponseDefinitionStepObject],
// [SequenceRetrieveResponseDefinitionStepObject2],
// [SequenceRetrieveResponseDefinitionStepObject3],
// [SequenceRetrieveResponseDefinitionStepObject4],
// [SequenceRetrieveResponseDefinitionStepObject5],
// [SequenceRetrieveResponseDefinitionStepObject6].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type SequenceRetrieveResponseDefinitionStepUnion struct {
	ID           string `json:"id"`
	DeliveryMode string `json:"deliveryMode"`
	Mode         string `json:"mode"`
	Name         string `json:"name"`
	Prompt       string `json:"prompt"`
	Type         string `json:"type"`
	Threading    string `json:"threading"`
	IncludeNote  bool   `json:"includeNote"`
	// This field is a union of
	// [SequenceRetrieveResponseDefinitionStepObject3Template],
	// [SequenceRetrieveResponseDefinitionStepObject4Template],
	// [SequenceRetrieveResponseDefinitionStepObject5Template]
	Template SequenceRetrieveResponseDefinitionStepUnionTemplate `json:"template"`
	// This field is from variant [SequenceRetrieveResponseDefinitionStepObject6].
	Duration int64 `json:"duration"`
	// This field is from variant [SequenceRetrieveResponseDefinitionStepObject6].
	Unit string `json:"unit"`
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Prompt       respjson.Field
		Type         respjson.Field
		Threading    respjson.Field
		IncludeNote  respjson.Field
		Template     respjson.Field
		Duration     respjson.Field
		Unit         respjson.Field
		raw          string
	} `json:"-"`
}

func (u SequenceRetrieveResponseDefinitionStepUnion) AsSequenceRetrieveResponseDefinitionStepObject() (v SequenceRetrieveResponseDefinitionStepObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceRetrieveResponseDefinitionStepUnion) AsSequenceRetrieveResponseDefinitionStepObject2() (v SequenceRetrieveResponseDefinitionStepObject2) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceRetrieveResponseDefinitionStepUnion) AsSequenceRetrieveResponseDefinitionStepObject3() (v SequenceRetrieveResponseDefinitionStepObject3) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceRetrieveResponseDefinitionStepUnion) AsSequenceRetrieveResponseDefinitionStepObject4() (v SequenceRetrieveResponseDefinitionStepObject4) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceRetrieveResponseDefinitionStepUnion) AsSequenceRetrieveResponseDefinitionStepObject5() (v SequenceRetrieveResponseDefinitionStepObject5) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceRetrieveResponseDefinitionStepUnion) AsSequenceRetrieveResponseDefinitionStepObject6() (v SequenceRetrieveResponseDefinitionStepObject6) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u SequenceRetrieveResponseDefinitionStepUnion) RawJSON() string { return u.JSON.raw }

func (r *SequenceRetrieveResponseDefinitionStepUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// SequenceRetrieveResponseDefinitionStepUnionTemplate is an implicit subunion of
// [SequenceRetrieveResponseDefinitionStepUnion].
// SequenceRetrieveResponseDefinitionStepUnionTemplate provides convenient access
// to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [SequenceRetrieveResponseDefinitionStepUnion].
type SequenceRetrieveResponseDefinitionStepUnionTemplate struct {
	Body string `json:"body"`
	// This field is from variant
	// [SequenceRetrieveResponseDefinitionStepObject3Template].
	Subject string `json:"subject"`
	JSON    struct {
		Body    respjson.Field
		Subject respjson.Field
		raw     string
	} `json:"-"`
}

func (r *SequenceRetrieveResponseDefinitionStepUnionTemplate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceRetrieveResponseDefinitionStepObject struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "AGENT".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// Instructions the agent follows when composing this message.
	Prompt string `json:"prompt" api:"required"`
	// Step type.
	//
	// Any of "EMAIL", "LINKEDIN_MESSAGE".
	Type string `json:"type" api:"required"`
	// Email steps only. `REPLY` sends the email as a reply in the thread of the email
	// sent just before it, under that thread's subject; `NEW_THREAD` sends it as a new
	// email with its own subject. The first email always starts a thread.
	//
	// Any of "REPLY", "NEW_THREAD".
	Threading string `json:"threading"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Prompt       respjson.Field
		Type         respjson.Field
		Threading    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveResponseDefinitionStepObject) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveResponseDefinitionStepObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceRetrieveResponseDefinitionStepObject2 struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// Whether the connection request carries a note. A step authored before this
	// setting existed reads as true.
	IncludeNote bool `json:"includeNote" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "AGENT".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// Instructions the agent follows when composing this message.
	Prompt string `json:"prompt" api:"required"`
	// Step type.
	//
	// Any of "LINKEDIN_INVITE".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		IncludeNote  respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Prompt       respjson.Field
		Type         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveResponseDefinitionStepObject2) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveResponseDefinitionStepObject2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceRetrieveResponseDefinitionStepObject3 struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "TEMPLATE".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// The email every contact receives.
	Template SequenceRetrieveResponseDefinitionStepObject3Template `json:"template" api:"required"`
	// Step type.
	//
	// Any of "EMAIL".
	Type string `json:"type" api:"required"`
	// Email steps only. `REPLY` sends the email as a reply in the thread of the email
	// sent just before it, under that thread's subject; `NEW_THREAD` sends it as a new
	// email with its own subject. The first email always starts a thread.
	//
	// Any of "REPLY", "NEW_THREAD".
	Threading string `json:"threading"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Template     respjson.Field
		Type         respjson.Field
		Threading    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveResponseDefinitionStepObject3) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveResponseDefinitionStepObject3) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The email every contact receives.
type SequenceRetrieveResponseDefinitionStepObject3Template struct {
	// Email body as Markdown, without the sign-off or signature, which are added when
	// the message is written. Each `{{ }}` is a variable filled in per contact, with a
	// fallback for a contact missing the value; a field variable names the field by
	// the `ad_` ID the field-definitions endpoints list.
	Body string `json:"body" api:"required"`
	// Plain-text subject line. Each `{{ }}` is a variable filled in per contact, with
	// a fallback for a contact missing the value; a field variable names the field by
	// the `ad_` ID the field-definitions endpoints list.
	Subject string `json:"subject" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		Subject     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveResponseDefinitionStepObject3Template) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveResponseDefinitionStepObject3Template) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceRetrieveResponseDefinitionStepObject4 struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "TEMPLATE".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// The message every contact receives; for an invite, its connection note, sent
	// only with `includeNote`.
	Template SequenceRetrieveResponseDefinitionStepObject4Template `json:"template" api:"required"`
	// Step type.
	//
	// Any of "LINKEDIN_MESSAGE".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Template     respjson.Field
		Type         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveResponseDefinitionStepObject4) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveResponseDefinitionStepObject4) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The message every contact receives; for an invite, its connection note, sent
// only with `includeNote`.
type SequenceRetrieveResponseDefinitionStepObject4Template struct {
	// Plain-text message. Each `{{ }}` is a variable filled in per contact, with a
	// fallback for a contact missing the value; a field variable names the field by
	// the `ad_` ID the field-definitions endpoints list.
	Body string `json:"body" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveResponseDefinitionStepObject4Template) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveResponseDefinitionStepObject4Template) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceRetrieveResponseDefinitionStepObject5 struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// Whether the connection request carries a note. A step authored before this
	// setting existed reads as true.
	IncludeNote bool `json:"includeNote" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "TEMPLATE".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// The message every contact receives; for an invite, its connection note, sent
	// only with `includeNote`.
	Template SequenceRetrieveResponseDefinitionStepObject5Template `json:"template" api:"required"`
	// Step type.
	//
	// Any of "LINKEDIN_INVITE".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		IncludeNote  respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Template     respjson.Field
		Type         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveResponseDefinitionStepObject5) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveResponseDefinitionStepObject5) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The message every contact receives; for an invite, its connection note, sent
// only with `includeNote`.
type SequenceRetrieveResponseDefinitionStepObject5Template struct {
	// Plain-text message. Each `{{ }}` is a variable filled in per contact, with a
	// fallback for a contact missing the value; a field variable names the field by
	// the `ad_` ID the field-definitions endpoints list.
	Body string `json:"body" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveResponseDefinitionStepObject5Template) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveResponseDefinitionStepObject5Template) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceRetrieveResponseDefinitionStepObject6 struct {
	// Step identifier.
	ID string `json:"id" api:"required"`
	// Length of the wait.
	Duration int64 `json:"duration" api:"required"`
	// `WAIT` pauses for a fixed time; `WAIT_FOR_CONNECTION` waits up to that long for
	// a LinkedIn invite to be accepted.
	//
	// Any of "WAIT", "WAIT_FOR_CONNECTION".
	Type string `json:"type" api:"required"`
	// Unit of `duration`.
	//
	// Any of "DAY", "MINUTE".
	Unit string `json:"unit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Duration    respjson.Field
		Type        respjson.Field
		Unit        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveResponseDefinitionStepObject6) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveResponseDefinitionStepObject6) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Always `sequence`.
type SequenceRetrieveResponseObjectType string

const (
	SequenceRetrieveResponseObjectTypeSequence SequenceRetrieveResponseObjectType = "sequence"
)

type SequenceRetrieveResponseReviewer struct {
	// ID of the member.
	ID string `json:"id" api:"required"`
	// Always `member`.
	//
	// Any of "member".
	ObjectType string `json:"objectType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ObjectType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveResponseReviewer) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveResponseReviewer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceRetrieveResponseSender struct {
	// ID of the sender.
	ID string `json:"id" api:"required"`
	// Always `sender`.
	//
	// Any of "sender".
	ObjectType string `json:"objectType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ObjectType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveResponseSender) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveResponseSender) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `DRAFT` has not been published; `ACTIVE` is enabled for sending; `DEACTIVATED`
// is published but paused.
type SequenceRetrieveResponseStatus string

const (
	SequenceRetrieveResponseStatusDraft       SequenceRetrieveResponseStatus = "DRAFT"
	SequenceRetrieveResponseStatusActive      SequenceRetrieveResponseStatus = "ACTIVE"
	SequenceRetrieveResponseStatusDeactivated SequenceRetrieveResponseStatus = "DEACTIVATED"
)

type SequenceRetrieveTestResponse struct {
	// ID of the test, an enrollment ID.
	ID string `json:"id" api:"required"`
	// ID of the contact tested.
	ContactID string `json:"contactId" api:"required"`
	// `RUNNING` until every step has finished, then `COMPLETED`, or `FAILED` when the
	// test ended on a failure.
	//
	// Any of "RUNNING", "COMPLETED", "FAILED".
	Status SequenceRetrieveTestResponseStatus `json:"status" api:"required"`
	// Every step of the tested version, in run order.
	Steps []SequenceRetrieveTestResponseStep `json:"steps" api:"required"`
	// Which version was tested.
	//
	// Any of "DRAFT", "PUBLISHED".
	Target SequenceRetrieveTestResponseTarget `json:"target" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ContactID   respjson.Field
		Status      respjson.Field
		Steps       respjson.Field
		Target      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveTestResponse) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveTestResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `RUNNING` until every step has finished, then `COMPLETED`, or `FAILED` when the
// test ended on a failure.
type SequenceRetrieveTestResponseStatus string

const (
	SequenceRetrieveTestResponseStatusRunning   SequenceRetrieveTestResponseStatus = "RUNNING"
	SequenceRetrieveTestResponseStatusCompleted SequenceRetrieveTestResponseStatus = "COMPLETED"
	SequenceRetrieveTestResponseStatusFailed    SequenceRetrieveTestResponseStatus = "FAILED"
)

type SequenceRetrieveTestResponseStep struct {
	// Why the step failed; null unless `outcome` is `FAILED`.
	Error SequenceRetrieveTestResponseStepError `json:"error" api:"required"`
	// The composed message; null when the step has not composed one.
	Message SequenceRetrieveTestResponseStepMessageUnion `json:"message" api:"required"`
	// How a send step’s content is composed; null for a wait step.
	//
	// Any of "AGENT", "TEMPLATE".
	Mode string `json:"mode" api:"required"`
	// Name of the step, as in `definition.steps`; null for a wait step.
	Name string `json:"name" api:"required"`
	// `PENDING` while the step has not run, including a step a finished test never
	// reached, `COMPOSED` when it produced a message, `SKIPPED` when it produced
	// nothing: a test never waits, so a wait is always `SKIPPED`, and a send step is
	// `SKIPPED` when it has nothing to send, such as a LinkedIn invite another step
	// already sent. `FAILED` when it failed: see `error`.
	//
	// Any of "PENDING", "COMPOSED", "SKIPPED", "FAILED".
	Outcome string `json:"outcome" api:"required"`
	// ID of the step, as in the sequence’s `definition.steps`.
	StepID string `json:"stepId" api:"required"`
	// Step type.
	//
	// Any of "EMAIL", "LINKEDIN_MESSAGE", "LINKEDIN_INVITE", "WAIT",
	// "WAIT_FOR_CONNECTION".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Error       respjson.Field
		Message     respjson.Field
		Mode        respjson.Field
		Name        respjson.Field
		Outcome     respjson.Field
		StepID      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveTestResponseStep) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveTestResponseStep) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Why the step failed; null unless `outcome` is `FAILED`.
type SequenceRetrieveTestResponseStepError struct {
	// `CONFIGURATION_ERROR` when the sequence or the contact needs a change,
	// `SYSTEM_ERROR` when Lightfield failed.
	//
	// Any of "CONFIGURATION_ERROR", "SYSTEM_ERROR".
	Code string `json:"code" api:"required"`
	// What went wrong, in plain words.
	Message string `json:"message" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code        respjson.Field
		Message     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveTestResponseStepError) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveTestResponseStepError) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// SequenceRetrieveTestResponseStepMessageUnion contains all possible properties
// and values from [SequenceRetrieveTestResponseStepMessageEmailMessage],
// [SequenceRetrieveTestResponseStepMessageLinkedInMessage].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type SequenceRetrieveTestResponseStepMessageUnion struct {
	Body string `json:"body"`
	// This field is from variant
	// [SequenceRetrieveTestResponseStepMessageEmailMessage].
	Subject string `json:"subject"`
	JSON    struct {
		Body    respjson.Field
		Subject respjson.Field
		raw     string
	} `json:"-"`
}

func (u SequenceRetrieveTestResponseStepMessageUnion) AsEmailMessage() (v SequenceRetrieveTestResponseStepMessageEmailMessage) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceRetrieveTestResponseStepMessageUnion) AsLinkedInMessage() (v SequenceRetrieveTestResponseStepMessageLinkedInMessage) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u SequenceRetrieveTestResponseStepMessageUnion) RawJSON() string { return u.JSON.raw }

func (r *SequenceRetrieveTestResponseStepMessageUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceRetrieveTestResponseStepMessageEmailMessage struct {
	// Body as markdown, the same form a template step reads back in.
	Body string `json:"body" api:"required"`
	// Subject line, as composed.
	Subject string `json:"subject" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		Subject     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveTestResponseStepMessageEmailMessage) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveTestResponseStepMessageEmailMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceRetrieveTestResponseStepMessageLinkedInMessage struct {
	// Message text, as composed.
	Body string `json:"body" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceRetrieveTestResponseStepMessageLinkedInMessage) RawJSON() string { return r.JSON.raw }
func (r *SequenceRetrieveTestResponseStepMessageLinkedInMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Which version was tested.
type SequenceRetrieveTestResponseTarget string

const (
	SequenceRetrieveTestResponseTargetDraft     SequenceRetrieveTestResponseTarget = "DRAFT"
	SequenceRetrieveTestResponseTargetPublished SequenceRetrieveTestResponseTarget = "PUBLISHED"
)

type SequenceStartTestResponse struct {
	// ID of the test, an enrollment ID. Use it to read the result.
	ID string `json:"id" api:"required"`
	// ID of the contact being tested.
	ContactID string `json:"contactId" api:"required"`
	// Always `RUNNING`: the test continues after the response.
	//
	// Any of "RUNNING".
	Status SequenceStartTestResponseStatus `json:"status" api:"required"`
	// Which version is being tested: the open `DRAFT` when there is one or the
	// sequence was never published, otherwise the `PUBLISHED` version.
	//
	// Any of "DRAFT", "PUBLISHED".
	Target SequenceStartTestResponseTarget `json:"target" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ContactID   respjson.Field
		Status      respjson.Field
		Target      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceStartTestResponse) RawJSON() string { return r.JSON.raw }
func (r *SequenceStartTestResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Always `RUNNING`: the test continues after the response.
type SequenceStartTestResponseStatus string

const (
	SequenceStartTestResponseStatusRunning SequenceStartTestResponseStatus = "RUNNING"
)

// Which version is being tested: the open `DRAFT` when there is one or the
// sequence was never published, otherwise the `PUBLISHED` version.
type SequenceStartTestResponseTarget string

const (
	SequenceStartTestResponseTargetDraft     SequenceStartTestResponseTarget = "DRAFT"
	SequenceStartTestResponseTargetPublished SequenceStartTestResponseTarget = "PUBLISHED"
)

type SequenceUpdateDraftResponse struct {
	// Channels the draft's steps send on.
	//
	// Any of "EMAIL", "LINKEDIN".
	Channels []string `json:"channels" api:"required"`
	// The draft configuration, in the same shape as a published definition.
	Definition SequenceUpdateDraftResponseDefinition `json:"definition" api:"required"`
	// Name the sequence takes when the draft is published.
	Name string `json:"name" api:"required"`
	// What publishing this draft would change for contacts already in the sequence;
	// empty when nothing is affected. Before the first publish, the only possible
	// warning is a proposed sender that was archived and would be left off.
	PublishWarnings []SequenceUpdateDraftResponsePublishWarning `json:"publishWarnings" api:"required"`
	// Extra members who may approve this sequence’s `FOR_REVIEW` messages before they
	// send. The sending member and the sequence’s creator always review, whether or
	// not they are listed.
	Reviewers []SequenceUpdateDraftResponseReviewer `json:"reviewers" api:"required"`
	// The senders this draft will publish; new contacts rotate across them. Until a
	// save changes it, this is the sequence’s live list. An archived sender stays
	// listed but never sends; any change to the list drops it.
	Senders []SequenceUpdateDraftResponseSender `json:"senders" api:"required"`
	// The sequence this draft belongs to.
	SequenceID string `json:"sequenceId" api:"required"`
	// When the draft last changed.
	UpdatedAt string `json:"updatedAt" api:"required"`
	// Opaque token for the current state of the draft. Send it as `expectedVersion` on
	// the next save, publish or discard; it changes whenever anyone edits the draft.
	Version string `json:"version" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Channels        respjson.Field
		Definition      respjson.Field
		Name            respjson.Field
		PublishWarnings respjson.Field
		Reviewers       respjson.Field
		Senders         respjson.Field
		SequenceID      respjson.Field
		UpdatedAt       respjson.Field
		Version         respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceUpdateDraftResponse) RawJSON() string { return r.JSON.raw }
func (r *SequenceUpdateDraftResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The draft configuration, in the same shape as a published definition.
type SequenceUpdateDraftResponseDefinition struct {
	// What this version of the sequence is for.
	Description string `json:"description" api:"required"`
	// Messaging inputs that frame every step.
	Messaging SequenceUpdateDraftResponseDefinitionMessaging `json:"messaging" api:"required"`
	// How the whole sequence paces each step type it sends, keyed by sequence step
	// type.
	Pacing SequenceUpdateDraftResponseDefinitionPacing `json:"pacing" api:"required"`
	// Send priority relative to other sequences.
	//
	// Any of "HIGH", "NORMAL".
	Priority string `json:"priority" api:"required"`
	// When the sequence may send.
	SendWindow SequenceUpdateDraftResponseDefinitionSendWindow `json:"sendWindow" api:"required"`
	// Email, LinkedIn and wait steps in execution order.
	Steps []SequenceUpdateDraftResponseDefinitionStepUnion `json:"steps" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		Messaging   respjson.Field
		Pacing      respjson.Field
		Priority    respjson.Field
		SendWindow  respjson.Field
		Steps       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceUpdateDraftResponseDefinition) RawJSON() string { return r.JSON.raw }
func (r *SequenceUpdateDraftResponseDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Messaging inputs that frame every step.
type SequenceUpdateDraftResponseDefinitionMessaging struct {
	// What the recipient is asked to do.
	CallToAction string `json:"callToAction" api:"required"`
	// Who the sequence targets.
	Persona string `json:"persona" api:"required"`
	// Why the outreach is timely.
	Trigger string `json:"trigger" api:"required"`
	// The value proposition.
	ValueProp string `json:"valueProp" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallToAction respjson.Field
		Persona      respjson.Field
		Trigger      respjson.Field
		ValueProp    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceUpdateDraftResponseDefinitionMessaging) RawJSON() string { return r.JSON.raw }
func (r *SequenceUpdateDraftResponseDefinitionMessaging) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How the whole sequence paces each step type it sends, keyed by sequence step
// type.
type SequenceUpdateDraftResponseDefinitionPacing struct {
	// Email steps.
	Email SequenceUpdateDraftResponseDefinitionPacingEmail `json:"EMAIL" api:"required"`
	// LinkedIn connection requests.
	LinkedinInvite SequenceUpdateDraftResponseDefinitionPacingLinkedinInvite `json:"LINKEDIN_INVITE" api:"required"`
	// LinkedIn messages.
	LinkedinMessage SequenceUpdateDraftResponseDefinitionPacingLinkedinMessage `json:"LINKEDIN_MESSAGE" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Email           respjson.Field
		LinkedinInvite  respjson.Field
		LinkedinMessage respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceUpdateDraftResponseDefinitionPacing) RawJSON() string { return r.JSON.raw }
func (r *SequenceUpdateDraftResponseDefinitionPacing) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Email steps.
type SequenceUpdateDraftResponseDefinitionPacingEmail struct {
	// Most sends of this step type across the whole sequence in any rolling 24 hours,
	// or null when the sequence sets no daily cap. Workspace and sender limits still
	// apply.
	DailyLimit int64 `json:"dailyLimit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DailyLimit  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceUpdateDraftResponseDefinitionPacingEmail) RawJSON() string { return r.JSON.raw }
func (r *SequenceUpdateDraftResponseDefinitionPacingEmail) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// LinkedIn connection requests.
type SequenceUpdateDraftResponseDefinitionPacingLinkedinInvite struct {
	// Most sends of this step type across the whole sequence in any rolling 24 hours,
	// or null when the sequence sets no daily cap. Workspace and sender limits still
	// apply.
	DailyLimit int64 `json:"dailyLimit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DailyLimit  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceUpdateDraftResponseDefinitionPacingLinkedinInvite) RawJSON() string {
	return r.JSON.raw
}
func (r *SequenceUpdateDraftResponseDefinitionPacingLinkedinInvite) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// LinkedIn messages.
type SequenceUpdateDraftResponseDefinitionPacingLinkedinMessage struct {
	// Most sends of this step type across the whole sequence in any rolling 24 hours,
	// or null when the sequence sets no daily cap. Workspace and sender limits still
	// apply.
	DailyLimit int64 `json:"dailyLimit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DailyLimit  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceUpdateDraftResponseDefinitionPacingLinkedinMessage) RawJSON() string {
	return r.JSON.raw
}
func (r *SequenceUpdateDraftResponseDefinitionPacingLinkedinMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// When the sequence may send.
type SequenceUpdateDraftResponseDefinitionSendWindow struct {
	// Days sends may go out, 0 = Sunday.
	DaysOfWeek []int64 `json:"daysOfWeek" api:"required"`
	// Local hour sends stop, exclusive (1–24).
	EndHour int64 `json:"endHour" api:"required"`
	// First local hour sends may go out (0–23).
	StartHour int64 `json:"startHour" api:"required"`
	// IANA timezone of the window.
	Timezone string `json:"timezone" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DaysOfWeek  respjson.Field
		EndHour     respjson.Field
		StartHour   respjson.Field
		Timezone    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceUpdateDraftResponseDefinitionSendWindow) RawJSON() string { return r.JSON.raw }
func (r *SequenceUpdateDraftResponseDefinitionSendWindow) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// SequenceUpdateDraftResponseDefinitionStepUnion contains all possible properties
// and values from [SequenceUpdateDraftResponseDefinitionStepObject],
// [SequenceUpdateDraftResponseDefinitionStepObject2],
// [SequenceUpdateDraftResponseDefinitionStepObject3],
// [SequenceUpdateDraftResponseDefinitionStepObject4],
// [SequenceUpdateDraftResponseDefinitionStepObject5],
// [SequenceUpdateDraftResponseDefinitionStepObject6].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type SequenceUpdateDraftResponseDefinitionStepUnion struct {
	ID           string `json:"id"`
	DeliveryMode string `json:"deliveryMode"`
	Mode         string `json:"mode"`
	Name         string `json:"name"`
	Prompt       string `json:"prompt"`
	Type         string `json:"type"`
	Threading    string `json:"threading"`
	IncludeNote  bool   `json:"includeNote"`
	// This field is a union of
	// [SequenceUpdateDraftResponseDefinitionStepObject3Template],
	// [SequenceUpdateDraftResponseDefinitionStepObject4Template],
	// [SequenceUpdateDraftResponseDefinitionStepObject5Template]
	Template SequenceUpdateDraftResponseDefinitionStepUnionTemplate `json:"template"`
	// This field is from variant [SequenceUpdateDraftResponseDefinitionStepObject6].
	Duration int64 `json:"duration"`
	// This field is from variant [SequenceUpdateDraftResponseDefinitionStepObject6].
	Unit string `json:"unit"`
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Prompt       respjson.Field
		Type         respjson.Field
		Threading    respjson.Field
		IncludeNote  respjson.Field
		Template     respjson.Field
		Duration     respjson.Field
		Unit         respjson.Field
		raw          string
	} `json:"-"`
}

func (u SequenceUpdateDraftResponseDefinitionStepUnion) AsSequenceUpdateDraftResponseDefinitionStepObject() (v SequenceUpdateDraftResponseDefinitionStepObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceUpdateDraftResponseDefinitionStepUnion) AsSequenceUpdateDraftResponseDefinitionStepObject2() (v SequenceUpdateDraftResponseDefinitionStepObject2) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceUpdateDraftResponseDefinitionStepUnion) AsSequenceUpdateDraftResponseDefinitionStepObject3() (v SequenceUpdateDraftResponseDefinitionStepObject3) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceUpdateDraftResponseDefinitionStepUnion) AsSequenceUpdateDraftResponseDefinitionStepObject4() (v SequenceUpdateDraftResponseDefinitionStepObject4) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceUpdateDraftResponseDefinitionStepUnion) AsSequenceUpdateDraftResponseDefinitionStepObject5() (v SequenceUpdateDraftResponseDefinitionStepObject5) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceUpdateDraftResponseDefinitionStepUnion) AsSequenceUpdateDraftResponseDefinitionStepObject6() (v SequenceUpdateDraftResponseDefinitionStepObject6) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u SequenceUpdateDraftResponseDefinitionStepUnion) RawJSON() string { return u.JSON.raw }

func (r *SequenceUpdateDraftResponseDefinitionStepUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// SequenceUpdateDraftResponseDefinitionStepUnionTemplate is an implicit subunion
// of [SequenceUpdateDraftResponseDefinitionStepUnion].
// SequenceUpdateDraftResponseDefinitionStepUnionTemplate provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [SequenceUpdateDraftResponseDefinitionStepUnion].
type SequenceUpdateDraftResponseDefinitionStepUnionTemplate struct {
	Body string `json:"body"`
	// This field is from variant
	// [SequenceUpdateDraftResponseDefinitionStepObject3Template].
	Subject string `json:"subject"`
	JSON    struct {
		Body    respjson.Field
		Subject respjson.Field
		raw     string
	} `json:"-"`
}

func (r *SequenceUpdateDraftResponseDefinitionStepUnionTemplate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceUpdateDraftResponseDefinitionStepObject struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "AGENT".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// Instructions the agent follows when composing this message.
	Prompt string `json:"prompt" api:"required"`
	// Step type.
	//
	// Any of "EMAIL", "LINKEDIN_MESSAGE".
	Type string `json:"type" api:"required"`
	// Email steps only. `REPLY` sends the email as a reply in the thread of the email
	// sent just before it, under that thread's subject; `NEW_THREAD` sends it as a new
	// email with its own subject. The first email always starts a thread.
	//
	// Any of "REPLY", "NEW_THREAD".
	Threading string `json:"threading"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Prompt       respjson.Field
		Type         respjson.Field
		Threading    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceUpdateDraftResponseDefinitionStepObject) RawJSON() string { return r.JSON.raw }
func (r *SequenceUpdateDraftResponseDefinitionStepObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceUpdateDraftResponseDefinitionStepObject2 struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// Whether the connection request carries a note. A step authored before this
	// setting existed reads as true.
	IncludeNote bool `json:"includeNote" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "AGENT".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// Instructions the agent follows when composing this message.
	Prompt string `json:"prompt" api:"required"`
	// Step type.
	//
	// Any of "LINKEDIN_INVITE".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		IncludeNote  respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Prompt       respjson.Field
		Type         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceUpdateDraftResponseDefinitionStepObject2) RawJSON() string { return r.JSON.raw }
func (r *SequenceUpdateDraftResponseDefinitionStepObject2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceUpdateDraftResponseDefinitionStepObject3 struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "TEMPLATE".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// The email every contact receives.
	Template SequenceUpdateDraftResponseDefinitionStepObject3Template `json:"template" api:"required"`
	// Step type.
	//
	// Any of "EMAIL".
	Type string `json:"type" api:"required"`
	// Email steps only. `REPLY` sends the email as a reply in the thread of the email
	// sent just before it, under that thread's subject; `NEW_THREAD` sends it as a new
	// email with its own subject. The first email always starts a thread.
	//
	// Any of "REPLY", "NEW_THREAD".
	Threading string `json:"threading"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Template     respjson.Field
		Type         respjson.Field
		Threading    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceUpdateDraftResponseDefinitionStepObject3) RawJSON() string { return r.JSON.raw }
func (r *SequenceUpdateDraftResponseDefinitionStepObject3) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The email every contact receives.
type SequenceUpdateDraftResponseDefinitionStepObject3Template struct {
	// Email body as Markdown, without the sign-off or signature, which are added when
	// the message is written. Each `{{ }}` is a variable filled in per contact, with a
	// fallback for a contact missing the value; a field variable names the field by
	// the `ad_` ID the field-definitions endpoints list.
	Body string `json:"body" api:"required"`
	// Plain-text subject line. Each `{{ }}` is a variable filled in per contact, with
	// a fallback for a contact missing the value; a field variable names the field by
	// the `ad_` ID the field-definitions endpoints list.
	Subject string `json:"subject" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		Subject     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceUpdateDraftResponseDefinitionStepObject3Template) RawJSON() string { return r.JSON.raw }
func (r *SequenceUpdateDraftResponseDefinitionStepObject3Template) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceUpdateDraftResponseDefinitionStepObject4 struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "TEMPLATE".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// The message every contact receives; for an invite, its connection note, sent
	// only with `includeNote`.
	Template SequenceUpdateDraftResponseDefinitionStepObject4Template `json:"template" api:"required"`
	// Step type.
	//
	// Any of "LINKEDIN_MESSAGE".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Template     respjson.Field
		Type         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceUpdateDraftResponseDefinitionStepObject4) RawJSON() string { return r.JSON.raw }
func (r *SequenceUpdateDraftResponseDefinitionStepObject4) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The message every contact receives; for an invite, its connection note, sent
// only with `includeNote`.
type SequenceUpdateDraftResponseDefinitionStepObject4Template struct {
	// Plain-text message. Each `{{ }}` is a variable filled in per contact, with a
	// fallback for a contact missing the value; a field variable names the field by
	// the `ad_` ID the field-definitions endpoints list.
	Body string `json:"body" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceUpdateDraftResponseDefinitionStepObject4Template) RawJSON() string { return r.JSON.raw }
func (r *SequenceUpdateDraftResponseDefinitionStepObject4Template) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceUpdateDraftResponseDefinitionStepObject5 struct {
	// Step identifier, referenced by enrollment `currentStepId` and message
	// `sequenceStepId`.
	ID string `json:"id" api:"required"`
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode" api:"required"`
	// Whether the connection request carries a note. A step authored before this
	// setting existed reads as true.
	IncludeNote bool `json:"includeNote" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in.
	//
	// Any of "TEMPLATE".
	Mode string `json:"mode" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// The message every contact receives; for an invite, its connection note, sent
	// only with `includeNote`.
	Template SequenceUpdateDraftResponseDefinitionStepObject5Template `json:"template" api:"required"`
	// Step type.
	//
	// Any of "LINKEDIN_INVITE".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DeliveryMode respjson.Field
		IncludeNote  respjson.Field
		Mode         respjson.Field
		Name         respjson.Field
		Template     respjson.Field
		Type         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceUpdateDraftResponseDefinitionStepObject5) RawJSON() string { return r.JSON.raw }
func (r *SequenceUpdateDraftResponseDefinitionStepObject5) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The message every contact receives; for an invite, its connection note, sent
// only with `includeNote`.
type SequenceUpdateDraftResponseDefinitionStepObject5Template struct {
	// Plain-text message. Each `{{ }}` is a variable filled in per contact, with a
	// fallback for a contact missing the value; a field variable names the field by
	// the `ad_` ID the field-definitions endpoints list.
	Body string `json:"body" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceUpdateDraftResponseDefinitionStepObject5Template) RawJSON() string { return r.JSON.raw }
func (r *SequenceUpdateDraftResponseDefinitionStepObject5Template) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceUpdateDraftResponseDefinitionStepObject6 struct {
	// Step identifier.
	ID string `json:"id" api:"required"`
	// Length of the wait.
	Duration int64 `json:"duration" api:"required"`
	// `WAIT` pauses for a fixed time; `WAIT_FOR_CONNECTION` waits up to that long for
	// a LinkedIn invite to be accepted.
	//
	// Any of "WAIT", "WAIT_FOR_CONNECTION".
	Type string `json:"type" api:"required"`
	// Unit of `duration`.
	//
	// Any of "DAY", "MINUTE".
	Unit string `json:"unit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Duration    respjson.Field
		Type        respjson.Field
		Unit        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceUpdateDraftResponseDefinitionStepObject6) RawJSON() string { return r.JSON.raw }
func (r *SequenceUpdateDraftResponseDefinitionStepObject6) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceUpdateDraftResponsePublishWarning struct {
	// What publishing would change.
	//
	// Any of "delay_shortened", "delay_lengthened", "connection_wait_shortened",
	// "connection_wait_lengthened", "send_schedule_changed",
	// "send_configuration_changed", "send_priority_changed", "senders_changed",
	// "email_sender_pool_emptied", "linkedin_account_pool_emptied",
	// "assigned_sender_removed", "delivery_became_automatic", "invite_note_enabled",
	// "invite_note_disabled", "step_inserted", "automatic_send_step_inserted",
	// "step_removed", "step_type_changed", "step_order_changed",
	// "full_identity_rewrite", "low_identity_overlap".
	Code string `json:"code" api:"required"`
	// What would change, in plain language.
	Message string `json:"message" api:"required"`
	// `destructive` when contacts already in the sequence may skip, repeat or receive
	// a step they would not have; `warning` otherwise.
	//
	// Any of "warning", "destructive".
	Severity string `json:"severity" api:"required"`
	// The steps involved; empty for a sequence-wide change.
	StepIDs []string `json:"stepIds" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code        respjson.Field
		Message     respjson.Field
		Severity    respjson.Field
		StepIDs     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceUpdateDraftResponsePublishWarning) RawJSON() string { return r.JSON.raw }
func (r *SequenceUpdateDraftResponsePublishWarning) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceUpdateDraftResponseReviewer struct {
	// ID of the member.
	ID string `json:"id" api:"required"`
	// Always `member`.
	//
	// Any of "member".
	ObjectType string `json:"objectType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ObjectType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceUpdateDraftResponseReviewer) RawJSON() string { return r.JSON.raw }
func (r *SequenceUpdateDraftResponseReviewer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceUpdateDraftResponseSender struct {
	// ID of the sender.
	ID string `json:"id" api:"required"`
	// Always `sender`.
	//
	// Any of "sender".
	ObjectType string `json:"objectType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ObjectType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceUpdateDraftResponseSender) RawJSON() string { return r.JSON.raw }
func (r *SequenceUpdateDraftResponseSender) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceUpdateEnrollmentsResponse struct {
	// One result per distinct contact, additions first, then removals.
	Results []SequenceUpdateEnrollmentsResponseResultUnion `json:"results" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Results     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceUpdateEnrollmentsResponse) RawJSON() string { return r.JSON.raw }
func (r *SequenceUpdateEnrollmentsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// SequenceUpdateEnrollmentsResponseResultUnion contains all possible properties
// and values from [SequenceUpdateEnrollmentsResponseResultEnrollmentChanged],
// [SequenceUpdateEnrollmentsResponseResultNothingToCancel].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type SequenceUpdateEnrollmentsResponseResultUnion struct {
	ContactID string `json:"contactId"`
	// This field is a union of [string], [any]
	EnrollmentID SequenceUpdateEnrollmentsResponseResultUnionEnrollmentID `json:"enrollmentId"`
	// This field is from variant
	// [SequenceUpdateEnrollmentsResponseResultEnrollmentChanged].
	MissingChannel string `json:"missingChannel"`
	Outcome        string `json:"outcome"`
	JSON           struct {
		ContactID      respjson.Field
		EnrollmentID   respjson.Field
		MissingChannel respjson.Field
		Outcome        respjson.Field
		raw            string
	} `json:"-"`
}

func (u SequenceUpdateEnrollmentsResponseResultUnion) AsEnrollmentChanged() (v SequenceUpdateEnrollmentsResponseResultEnrollmentChanged) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u SequenceUpdateEnrollmentsResponseResultUnion) AsNothingToCancel() (v SequenceUpdateEnrollmentsResponseResultNothingToCancel) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u SequenceUpdateEnrollmentsResponseResultUnion) RawJSON() string { return u.JSON.raw }

func (r *SequenceUpdateEnrollmentsResponseResultUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// SequenceUpdateEnrollmentsResponseResultUnionEnrollmentID is an implicit subunion
// of [SequenceUpdateEnrollmentsResponseResultUnion].
// SequenceUpdateEnrollmentsResponseResultUnionEnrollmentID provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [SequenceUpdateEnrollmentsResponseResultUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString
// OfSequenceUpdateEnrollmentsResponseResultNothingToCancelEnrollmentID]
type SequenceUpdateEnrollmentsResponseResultUnionEnrollmentID struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfSequenceUpdateEnrollmentsResponseResultNothingToCancelEnrollmentID any `json:",inline"`
	JSON                                                                 struct {
		OfString                                                             respjson.Field
		OfSequenceUpdateEnrollmentsResponseResultNothingToCancelEnrollmentID respjson.Field
		raw                                                                  string
	} `json:"-"`
}

func (r *SequenceUpdateEnrollmentsResponseResultUnionEnrollmentID) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceUpdateEnrollmentsResponseResultEnrollmentChanged struct {
	// ID of the contact.
	ContactID string `json:"contactId" api:"required"`
	// ID of the enrollment the outcome applies to.
	EnrollmentID string `json:"enrollmentId" api:"required"`
	// Set on an `enrolled` contact that has no email address (`email`) or no LinkedIn
	// URL (`linkedin`) in a sequence that sends on both: the contact is enrolled, and
	// the steps on that channel skip for them. Null otherwise.
	//
	// Any of "email", "linkedin".
	MissingChannel string `json:"missingChannel" api:"required"`
	// `enrolled` created the enrollment, `already_enrolled` left an open one as is,
	// `unenrolled` cancelled it.
	//
	// Any of "enrolled", "already_enrolled", "unenrolled".
	Outcome string `json:"outcome" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ContactID      respjson.Field
		EnrollmentID   respjson.Field
		MissingChannel respjson.Field
		Outcome        respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceUpdateEnrollmentsResponseResultEnrollmentChanged) RawJSON() string { return r.JSON.raw }
func (r *SequenceUpdateEnrollmentsResponseResultEnrollmentChanged) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceUpdateEnrollmentsResponseResultNothingToCancel struct {
	// ID of the contact.
	ContactID string `json:"contactId" api:"required"`
	// Always null.
	EnrollmentID any `json:"enrollmentId" api:"required"`
	// The contact had no open enrollment to cancel.
	//
	// Any of "no_active_enrollment".
	Outcome string `json:"outcome" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ContactID    respjson.Field
		EnrollmentID respjson.Field
		Outcome      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SequenceUpdateEnrollmentsResponseResultNothingToCancel) RawJSON() string { return r.JSON.raw }
func (r *SequenceUpdateEnrollmentsResponseResultNothingToCancel) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceNewParams struct {
	// Configuration of the first draft. `description` and `steps` are required.
	Definition SequenceNewParamsDefinition `json:"definition,omitzero" api:"required"`
	// Name of the sequence.
	Name string `json:"name" api:"required"`
	// Extra members who may approve this sequence’s `FOR_REVIEW` messages before they
	// send. The sending member and the sequence’s creator always review, whether or
	// not they are listed. Member IDs of active members. Omit for none.
	Reviewers []string `json:"reviewers,omitzero"`
	// The senders this sequence sends from; new contacts rotate across them. Sender
	// IDs of unarchived senders. Omit for none; activating needs a sender for each
	// channel the steps use.
	Senders []string `json:"senders,omitzero"`
	paramObj
}

func (r SequenceNewParams) MarshalJSON() (data []byte, err error) {
	type shadow SequenceNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Configuration of the first draft. `description` and `steps` are required.
//
// The properties Description, Steps are required.
type SequenceNewParamsDefinition struct {
	// What this version of the sequence is for.
	Description string `json:"description" api:"required"`
	// The ordered step list.
	Steps []SequenceNewParamsDefinitionStepUnion `json:"steps,omitzero" api:"required"`
	// Messaging inputs that frame every step. Omitted or null fields are left unset.
	Messaging SequenceNewParamsDefinitionMessaging `json:"messaging,omitzero"`
	// How the whole sequence paces each step type it sends, keyed by sequence step
	// type. Omitted step types have no daily cap.
	Pacing SequenceNewParamsDefinitionPacing `json:"pacing,omitzero"`
	// Send priority relative to other sequences. Defaults to `NORMAL`.
	//
	// Any of "HIGH", "NORMAL".
	Priority string `json:"priority,omitzero"`
	// When the sequence may send. Omitted fields take the default: 9:00–17:00, Monday
	// to Friday, UTC.
	SendWindow SequenceNewParamsDefinitionSendWindow `json:"sendWindow,omitzero"`
	paramObj
}

func (r SequenceNewParamsDefinition) MarshalJSON() (data []byte, err error) {
	type shadow SequenceNewParamsDefinition
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceNewParamsDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[SequenceNewParamsDefinition](
		"priority", "HIGH", "NORMAL",
	)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type SequenceNewParamsDefinitionStepUnion struct {
	OfSequenceNewsDefinitionStepObject  *SequenceNewParamsDefinitionStepObject  `json:",omitzero,inline"`
	OfSequenceNewsDefinitionStepObject2 *SequenceNewParamsDefinitionStepObject2 `json:",omitzero,inline"`
	OfSequenceNewsDefinitionStepObject3 *SequenceNewParamsDefinitionStepObject3 `json:",omitzero,inline"`
	OfSequenceNewsDefinitionStepObject4 *SequenceNewParamsDefinitionStepObject4 `json:",omitzero,inline"`
	OfSequenceNewsDefinitionStepObject5 *SequenceNewParamsDefinitionStepObject5 `json:",omitzero,inline"`
	OfSequenceNewsDefinitionStepObject6 *SequenceNewParamsDefinitionStepObject6 `json:",omitzero,inline"`
	paramUnion
}

func (u SequenceNewParamsDefinitionStepUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfSequenceNewsDefinitionStepObject,
		u.OfSequenceNewsDefinitionStepObject2,
		u.OfSequenceNewsDefinitionStepObject3,
		u.OfSequenceNewsDefinitionStepObject4,
		u.OfSequenceNewsDefinitionStepObject5,
		u.OfSequenceNewsDefinitionStepObject6)
}
func (u *SequenceNewParamsDefinitionStepUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// The properties DeliveryMode, Name, Prompt, Type are required.
type SequenceNewParamsDefinitionStepObject struct {
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode,omitzero" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// Instructions the agent follows when composing this message.
	Prompt string `json:"prompt" api:"required"`
	// Step type.
	//
	// Any of "EMAIL", "LINKEDIN_MESSAGE".
	Type string `json:"type,omitzero" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in. Optional: the content
	// decides, a `prompt` for `AGENT` and a `template` for `TEMPLATE`. A kept template
	// step sent with a `prompt` is refused unless `mode` is `AGENT`, so its template
	// is never dropped by accident.
	//
	// Any of "AGENT".
	Mode string `json:"mode,omitzero"`
	// Email steps only. `REPLY` sends the email as a reply in the thread of the email
	// sent just before it, under that thread's subject; `NEW_THREAD` sends it as a new
	// email with its own subject. The first email always starts a thread. Omit to keep
	// the current setting; a new step replies. A `NEW_THREAD` step's subject is its
	// template's, or one the agent writes.
	//
	// Any of "REPLY", "NEW_THREAD".
	Threading string `json:"threading,omitzero"`
	paramObj
}

func (r SequenceNewParamsDefinitionStepObject) MarshalJSON() (data []byte, err error) {
	type shadow SequenceNewParamsDefinitionStepObject
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceNewParamsDefinitionStepObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[SequenceNewParamsDefinitionStepObject](
		"deliveryMode", "AUTO", "FOR_REVIEW",
	)
	apijson.RegisterFieldValidator[SequenceNewParamsDefinitionStepObject](
		"type", "EMAIL", "LINKEDIN_MESSAGE",
	)
	apijson.RegisterFieldValidator[SequenceNewParamsDefinitionStepObject](
		"mode", "AGENT",
	)
	apijson.RegisterFieldValidator[SequenceNewParamsDefinitionStepObject](
		"threading", "REPLY", "NEW_THREAD",
	)
}

// The properties DeliveryMode, Name, Prompt, Type are required.
type SequenceNewParamsDefinitionStepObject2 struct {
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode,omitzero" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// Instructions the agent follows when composing this message.
	Prompt string `json:"prompt" api:"required"`
	// Step type.
	//
	// Any of "LINKEDIN_INVITE".
	Type string `json:"type,omitzero" api:"required"`
	// Whether the connection request carries a note. Defaults to false.
	IncludeNote param.Opt[bool] `json:"includeNote,omitzero"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in. Optional: the content
	// decides, a `prompt` for `AGENT` and a `template` for `TEMPLATE`. A kept template
	// step sent with a `prompt` is refused unless `mode` is `AGENT`, so its template
	// is never dropped by accident.
	//
	// Any of "AGENT".
	Mode string `json:"mode,omitzero"`
	paramObj
}

func (r SequenceNewParamsDefinitionStepObject2) MarshalJSON() (data []byte, err error) {
	type shadow SequenceNewParamsDefinitionStepObject2
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceNewParamsDefinitionStepObject2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[SequenceNewParamsDefinitionStepObject2](
		"deliveryMode", "AUTO", "FOR_REVIEW",
	)
	apijson.RegisterFieldValidator[SequenceNewParamsDefinitionStepObject2](
		"type", "LINKEDIN_INVITE",
	)
	apijson.RegisterFieldValidator[SequenceNewParamsDefinitionStepObject2](
		"mode", "AGENT",
	)
}

// The properties DeliveryMode, Name, Template, Type are required.
type SequenceNewParamsDefinitionStepObject3 struct {
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode,omitzero" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// The email every contact receives. Requires template steps for the workspace.
	Template SequenceNewParamsDefinitionStepObject3Template `json:"template,omitzero" api:"required"`
	// Step type.
	//
	// Any of "EMAIL".
	Type string `json:"type,omitzero" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in. Optional: the content
	// decides, a `prompt` for `AGENT` and a `template` for `TEMPLATE`. A kept template
	// step sent with a `prompt` is refused unless `mode` is `AGENT`, so its template
	// is never dropped by accident.
	//
	// Any of "TEMPLATE".
	Mode string `json:"mode,omitzero"`
	// Email steps only. `REPLY` sends the email as a reply in the thread of the email
	// sent just before it, under that thread's subject; `NEW_THREAD` sends it as a new
	// email with its own subject. The first email always starts a thread. Omit to keep
	// the current setting; a new step replies. A `NEW_THREAD` step's subject is its
	// template's, or one the agent writes.
	//
	// Any of "REPLY", "NEW_THREAD".
	Threading string `json:"threading,omitzero"`
	paramObj
}

func (r SequenceNewParamsDefinitionStepObject3) MarshalJSON() (data []byte, err error) {
	type shadow SequenceNewParamsDefinitionStepObject3
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceNewParamsDefinitionStepObject3) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[SequenceNewParamsDefinitionStepObject3](
		"deliveryMode", "AUTO", "FOR_REVIEW",
	)
	apijson.RegisterFieldValidator[SequenceNewParamsDefinitionStepObject3](
		"type", "EMAIL",
	)
	apijson.RegisterFieldValidator[SequenceNewParamsDefinitionStepObject3](
		"mode", "TEMPLATE",
	)
	apijson.RegisterFieldValidator[SequenceNewParamsDefinitionStepObject3](
		"threading", "REPLY", "NEW_THREAD",
	)
}

// The email every contact receives. Requires template steps for the workspace.
//
// The properties Body, Subject are required.
type SequenceNewParamsDefinitionStepObject3Template struct {
	// Email body as Markdown using only paragraphs, bold, italics, underline (<u>),
	// links and lists; any other formatting, such as a heading, quote, code, table,
	// image or strikethrough, is refused. Leave out the sign-off and signature, which
	// are added when the message is written. A variable cannot be part of a link
	// address. Write each variable as {{ coalesce(<variable>, "fallback") }}, with a
	// fallback for contacts missing the value. A variable reads a contact field as
	// {attr:<id>}, the contact's first or last name as {col:firstName} or
	// {col:lastName}, the contact's first account's field as {rel:account.<id>}, that
	// account's name as {rel:account.col:name}, and the sender's name or email as
	// {rel:sender.col:name} or {rel:sender.col:email}; a SINGLE*SELECT field reads its
	// option's label, as {attr:<id>.label} or {rel:account.<id>.label}. <id> is the
	// literal id of a CrmContact or CrmAccount field in the CRM schema whose type is
	// one of TEXT, NUMBER, CURRENCY, DATE, DATETIME, SINGLE_SELECT, FULL_NAME, EMAIL,
	// URL; never a slug, a name, or an id starting with \_\_synthetic*. Nothing else
	// is a variable: leave such a value out rather than reading a different field. A
	// {{ }} that is not a variable would send as written, so it is refused. A field's
	// <id> may be the `ad_` ID the field-definitions endpoints list.
	Body string `json:"body" api:"required"`
	// Plain-text subject line. Write each variable as
	// {{ coalesce(<variable>, "fallback") }}, with a fallback for contacts missing the
	// value. A variable reads a contact field as {attr:<id>}, the contact's first or
	// last name as {col:firstName} or {col:lastName}, the contact's first account's
	// field as {rel:account.<id>}, that account's name as {rel:account.col:name}, and
	// the sender's name or email as {rel:sender.col:name} or {rel:sender.col:email}; a
	// SINGLE*SELECT field reads its option's label, as {attr:<id>.label} or
	// {rel:account.<id>.label}. <id> is the literal id of a CrmContact or CrmAccount
	// field in the CRM schema whose type is one of TEXT, NUMBER, CURRENCY, DATE,
	// DATETIME, SINGLE_SELECT, FULL_NAME, EMAIL, URL; never a slug, a name, or an id
	// starting with \_\_synthetic*. Nothing else is a variable: leave such a value out
	// rather than reading a different field. A {{ }} that is not a variable would send
	// as written, so it is refused. A field's <id> may be the `ad_` ID the
	// field-definitions endpoints list.
	Subject string `json:"subject" api:"required"`
	paramObj
}

func (r SequenceNewParamsDefinitionStepObject3Template) MarshalJSON() (data []byte, err error) {
	type shadow SequenceNewParamsDefinitionStepObject3Template
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceNewParamsDefinitionStepObject3Template) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties DeliveryMode, Name, Template, Type are required.
type SequenceNewParamsDefinitionStepObject4 struct {
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode,omitzero" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// The message every contact receives; for an invite, its connection note, sent
	// only with `includeNote` and otherwise left empty. Requires template steps for
	// the workspace.
	Template SequenceNewParamsDefinitionStepObject4Template `json:"template,omitzero" api:"required"`
	// Step type.
	//
	// Any of "LINKEDIN_MESSAGE".
	Type string `json:"type,omitzero" api:"required"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in. Optional: the content
	// decides, a `prompt` for `AGENT` and a `template` for `TEMPLATE`. A kept template
	// step sent with a `prompt` is refused unless `mode` is `AGENT`, so its template
	// is never dropped by accident.
	//
	// Any of "TEMPLATE".
	Mode string `json:"mode,omitzero"`
	paramObj
}

func (r SequenceNewParamsDefinitionStepObject4) MarshalJSON() (data []byte, err error) {
	type shadow SequenceNewParamsDefinitionStepObject4
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceNewParamsDefinitionStepObject4) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[SequenceNewParamsDefinitionStepObject4](
		"deliveryMode", "AUTO", "FOR_REVIEW",
	)
	apijson.RegisterFieldValidator[SequenceNewParamsDefinitionStepObject4](
		"type", "LINKEDIN_MESSAGE",
	)
	apijson.RegisterFieldValidator[SequenceNewParamsDefinitionStepObject4](
		"mode", "TEMPLATE",
	)
}

// The message every contact receives; for an invite, its connection note, sent
// only with `includeNote` and otherwise left empty. Requires template steps for
// the workspace.
//
// The property Body is required.
type SequenceNewParamsDefinitionStepObject4Template struct {
	// Plain-text message. Write each variable as
	// {{ coalesce(<variable>, "fallback") }}, with a fallback for contacts missing the
	// value. A variable reads a contact field as {attr:<id>}, the contact's first or
	// last name as {col:firstName} or {col:lastName}, the contact's first account's
	// field as {rel:account.<id>}, that account's name as {rel:account.col:name}, and
	// the sender's name or email as {rel:sender.col:name} or {rel:sender.col:email}; a
	// SINGLE*SELECT field reads its option's label, as {attr:<id>.label} or
	// {rel:account.<id>.label}. <id> is the literal id of a CrmContact or CrmAccount
	// field in the CRM schema whose type is one of TEXT, NUMBER, CURRENCY, DATE,
	// DATETIME, SINGLE_SELECT, FULL_NAME, EMAIL, URL; never a slug, a name, or an id
	// starting with \_\_synthetic*. Nothing else is a variable: leave such a value out
	// rather than reading a different field. A {{ }} that is not a variable would send
	// as written, so it is refused. A field's <id> may be the `ad_` ID the
	// field-definitions endpoints list.
	Body string `json:"body" api:"required"`
	paramObj
}

func (r SequenceNewParamsDefinitionStepObject4Template) MarshalJSON() (data []byte, err error) {
	type shadow SequenceNewParamsDefinitionStepObject4Template
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceNewParamsDefinitionStepObject4Template) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties DeliveryMode, Name, Template, Type are required.
type SequenceNewParamsDefinitionStepObject5 struct {
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode,omitzero" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// The message every contact receives; for an invite, its connection note, sent
	// only with `includeNote` and otherwise left empty. Requires template steps for
	// the workspace.
	Template SequenceNewParamsDefinitionStepObject5Template `json:"template,omitzero" api:"required"`
	// Step type.
	//
	// Any of "LINKEDIN_INVITE".
	Type string `json:"type,omitzero" api:"required"`
	// Whether the connection request carries a note. Defaults to false.
	IncludeNote param.Opt[bool] `json:"includeNote,omitzero"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in. Optional: the content
	// decides, a `prompt` for `AGENT` and a `template` for `TEMPLATE`. A kept template
	// step sent with a `prompt` is refused unless `mode` is `AGENT`, so its template
	// is never dropped by accident.
	//
	// Any of "TEMPLATE".
	Mode string `json:"mode,omitzero"`
	paramObj
}

func (r SequenceNewParamsDefinitionStepObject5) MarshalJSON() (data []byte, err error) {
	type shadow SequenceNewParamsDefinitionStepObject5
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceNewParamsDefinitionStepObject5) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[SequenceNewParamsDefinitionStepObject5](
		"deliveryMode", "AUTO", "FOR_REVIEW",
	)
	apijson.RegisterFieldValidator[SequenceNewParamsDefinitionStepObject5](
		"type", "LINKEDIN_INVITE",
	)
	apijson.RegisterFieldValidator[SequenceNewParamsDefinitionStepObject5](
		"mode", "TEMPLATE",
	)
}

// The message every contact receives; for an invite, its connection note, sent
// only with `includeNote` and otherwise left empty. Requires template steps for
// the workspace.
//
// The property Body is required.
type SequenceNewParamsDefinitionStepObject5Template struct {
	// Plain-text message. Write each variable as
	// {{ coalesce(<variable>, "fallback") }}, with a fallback for contacts missing the
	// value. A variable reads a contact field as {attr:<id>}, the contact's first or
	// last name as {col:firstName} or {col:lastName}, the contact's first account's
	// field as {rel:account.<id>}, that account's name as {rel:account.col:name}, and
	// the sender's name or email as {rel:sender.col:name} or {rel:sender.col:email}; a
	// SINGLE*SELECT field reads its option's label, as {attr:<id>.label} or
	// {rel:account.<id>.label}. <id> is the literal id of a CrmContact or CrmAccount
	// field in the CRM schema whose type is one of TEXT, NUMBER, CURRENCY, DATE,
	// DATETIME, SINGLE_SELECT, FULL_NAME, EMAIL, URL; never a slug, a name, or an id
	// starting with \_\_synthetic*. Nothing else is a variable: leave such a value out
	// rather than reading a different field. A {{ }} that is not a variable would send
	// as written, so it is refused. A field's <id> may be the `ad_` ID the
	// field-definitions endpoints list.
	Body string `json:"body" api:"required"`
	paramObj
}

func (r SequenceNewParamsDefinitionStepObject5Template) MarshalJSON() (data []byte, err error) {
	type shadow SequenceNewParamsDefinitionStepObject5Template
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceNewParamsDefinitionStepObject5Template) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Duration, Type, Unit are required.
type SequenceNewParamsDefinitionStepObject6 struct {
	// Length of the wait.
	Duration int64 `json:"duration" api:"required"`
	// `WAIT` pauses for a fixed time; `WAIT_FOR_CONNECTION` waits up to that long for
	// a LinkedIn invite to be accepted.
	//
	// Any of "WAIT", "WAIT_FOR_CONNECTION".
	Type string `json:"type,omitzero" api:"required"`
	// Unit of `duration`.
	//
	// Any of "DAY", "MINUTE".
	Unit string `json:"unit,omitzero" api:"required"`
	paramObj
}

func (r SequenceNewParamsDefinitionStepObject6) MarshalJSON() (data []byte, err error) {
	type shadow SequenceNewParamsDefinitionStepObject6
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceNewParamsDefinitionStepObject6) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[SequenceNewParamsDefinitionStepObject6](
		"type", "WAIT", "WAIT_FOR_CONNECTION",
	)
	apijson.RegisterFieldValidator[SequenceNewParamsDefinitionStepObject6](
		"unit", "DAY", "MINUTE",
	)
}

// Messaging inputs that frame every step. Omitted or null fields are left unset.
type SequenceNewParamsDefinitionMessaging struct {
	// What the recipient is asked to do.
	CallToAction param.Opt[string] `json:"callToAction,omitzero"`
	// Who the sequence targets.
	Persona param.Opt[string] `json:"persona,omitzero"`
	// Why the outreach is timely.
	Trigger param.Opt[string] `json:"trigger,omitzero"`
	// The value proposition.
	ValueProp param.Opt[string] `json:"valueProp,omitzero"`
	paramObj
}

func (r SequenceNewParamsDefinitionMessaging) MarshalJSON() (data []byte, err error) {
	type shadow SequenceNewParamsDefinitionMessaging
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceNewParamsDefinitionMessaging) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How the whole sequence paces each step type it sends, keyed by sequence step
// type. Omitted step types have no daily cap.
type SequenceNewParamsDefinitionPacing struct {
	// Email steps.
	Email SequenceNewParamsDefinitionPacingEmail `json:"EMAIL,omitzero"`
	// LinkedIn connection requests.
	LinkedinInvite SequenceNewParamsDefinitionPacingLinkedinInvite `json:"LINKEDIN_INVITE,omitzero"`
	// LinkedIn messages.
	LinkedinMessage SequenceNewParamsDefinitionPacingLinkedinMessage `json:"LINKEDIN_MESSAGE,omitzero"`
	paramObj
}

func (r SequenceNewParamsDefinitionPacing) MarshalJSON() (data []byte, err error) {
	type shadow SequenceNewParamsDefinitionPacing
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceNewParamsDefinitionPacing) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Email steps.
//
// The property DailyLimit is required.
type SequenceNewParamsDefinitionPacingEmail struct {
	// Most sends of this step type across the whole sequence in any rolling 24 hours,
	// or null when the sequence sets no daily cap. Workspace and sender limits still
	// apply.
	DailyLimit param.Opt[int64] `json:"dailyLimit,omitzero" api:"required"`
	paramObj
}

func (r SequenceNewParamsDefinitionPacingEmail) MarshalJSON() (data []byte, err error) {
	type shadow SequenceNewParamsDefinitionPacingEmail
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceNewParamsDefinitionPacingEmail) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// LinkedIn connection requests.
//
// The property DailyLimit is required.
type SequenceNewParamsDefinitionPacingLinkedinInvite struct {
	// Most sends of this step type across the whole sequence in any rolling 24 hours,
	// or null when the sequence sets no daily cap. Workspace and sender limits still
	// apply.
	DailyLimit param.Opt[int64] `json:"dailyLimit,omitzero" api:"required"`
	paramObj
}

func (r SequenceNewParamsDefinitionPacingLinkedinInvite) MarshalJSON() (data []byte, err error) {
	type shadow SequenceNewParamsDefinitionPacingLinkedinInvite
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceNewParamsDefinitionPacingLinkedinInvite) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// LinkedIn messages.
//
// The property DailyLimit is required.
type SequenceNewParamsDefinitionPacingLinkedinMessage struct {
	// Most sends of this step type across the whole sequence in any rolling 24 hours,
	// or null when the sequence sets no daily cap. Workspace and sender limits still
	// apply.
	DailyLimit param.Opt[int64] `json:"dailyLimit,omitzero" api:"required"`
	paramObj
}

func (r SequenceNewParamsDefinitionPacingLinkedinMessage) MarshalJSON() (data []byte, err error) {
	type shadow SequenceNewParamsDefinitionPacingLinkedinMessage
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceNewParamsDefinitionPacingLinkedinMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// When the sequence may send. Omitted fields take the default: 9:00–17:00, Monday
// to Friday, UTC.
type SequenceNewParamsDefinitionSendWindow struct {
	// Local hour sends stop, exclusive (1–24).
	EndHour param.Opt[int64] `json:"endHour,omitzero"`
	// First local hour sends may go out (0–23).
	StartHour param.Opt[int64] `json:"startHour,omitzero"`
	// IANA timezone of the window.
	Timezone param.Opt[string] `json:"timezone,omitzero"`
	// Days sends may go out, 0 = Sunday.
	DaysOfWeek []int64 `json:"daysOfWeek,omitzero"`
	paramObj
}

func (r SequenceNewParamsDefinitionSendWindow) MarshalJSON() (data []byte, err error) {
	type shadow SequenceNewParamsDefinitionSendWindow
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceNewParamsDefinitionSendWindow) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceListParams struct {
	// Maximum number of records to return. Defaults to 25, maximum 25.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Number of records to skip for pagination. Defaults to 0.
	Offset param.Opt[int64] `query:"offset,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [SequenceListParams]'s query parameters as `url.Values`.
func (r SequenceListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type SequenceActivateParams struct {
	Body SequenceActivateParamsBody
	paramObj
}

func (r SequenceActivateParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.Body)
}
func (r *SequenceActivateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceActivateParamsBody struct {
	paramObj
}

func (r SequenceActivateParamsBody) MarshalJSON() (data []byte, err error) {
	type shadow SequenceActivateParamsBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceActivateParamsBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceDeactivateParams struct {
	Body SequenceDeactivateParamsBody
	paramObj
}

func (r SequenceDeactivateParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.Body)
}
func (r *SequenceDeactivateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceDeactivateParamsBody struct {
	paramObj
}

func (r SequenceDeactivateParamsBody) MarshalJSON() (data []byte, err error) {
	type shadow SequenceDeactivateParamsBody
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceDeactivateParamsBody) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceDiscardDraftParams struct {
	// The open draft’s `version` as last read.
	ExpectedVersion string `json:"expectedVersion" api:"required"`
	paramObj
}

func (r SequenceDiscardDraftParams) MarshalJSON() (data []byte, err error) {
	type shadow SequenceDiscardDraftParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceDiscardDraftParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceListEnrollmentsParams struct {
	// Maximum number of records to return. Defaults to 25, maximum 25.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Number of records to skip for pagination. Defaults to 0.
	Offset param.Opt[int64] `query:"offset,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [SequenceListEnrollmentsParams]'s query parameters as
// `url.Values`.
func (r SequenceListEnrollmentsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type SequenceListMessagesParams struct {
	// Maximum number of records to return. Defaults to 25, maximum 25.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Number of records to skip for pagination. Defaults to 0.
	Offset param.Opt[int64] `query:"offset,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [SequenceListMessagesParams]'s query parameters as
// `url.Values`.
func (r SequenceListMessagesParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type SequencePublishDraftParams struct {
	// The open draft’s `version` as last read.
	ExpectedVersion string `json:"expectedVersion" api:"required"`
	paramObj
}

func (r SequencePublishDraftParams) MarshalJSON() (data []byte, err error) {
	type shadow SequencePublishDraftParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequencePublishDraftParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceGetEnrollmentParams struct {
	// Unique identifier of the sequence.
	ID string `path:"id" api:"required" json:"-"`
	paramObj
}

type SequenceGetMessageParams struct {
	// Unique identifier of the sequence.
	ID string `path:"id" api:"required" json:"-"`
	paramObj
}

type SequenceGetTestParams struct {
	// Unique identifier of the sequence.
	ID string `path:"id" api:"required" json:"-"`
	paramObj
}

type SequenceStartTestParams struct {
	// ID of the contact to test the sequence on. The test composes each message from
	// this contact’s real data and sends nothing.
	ContactID string `json:"contactId" api:"required"`
	// The open draft’s `version` as last read. When sent, the test runs exactly that
	// draft, and is refused with 409 if the draft has changed or none is open. Omit it
	// to test whatever is open now.
	ExpectedVersion param.Opt[string] `json:"expectedVersion,omitzero"`
	paramObj
}

func (r SequenceStartTestParams) MarshalJSON() (data []byte, err error) {
	type shadow SequenceStartTestParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceStartTestParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceUpdateDraftParams struct {
	// The open draft’s `version` as last read. Required when a draft is open; omit it
	// only when none is, to start one from the published version.
	ExpectedVersion param.Opt[string] `json:"expectedVersion,omitzero"`
	// Name of the sequence.
	Name param.Opt[string] `json:"name,omitzero"`
	// Fields to change. Omitted fields are unchanged.
	Definition SequenceUpdateDraftParamsDefinition `json:"definition,omitzero"`
	// Extra members who may approve this sequence’s `FOR_REVIEW` messages before they
	// send. The sending member and the sequence’s creator always review, whether or
	// not they are listed. Changes the list by adding and removing members; omit to
	// keep it.
	Reviewers SequenceUpdateDraftParamsReviewers `json:"reviewers,omitzero"`
	// The senders this sequence sends from; new contacts rotate across them. Changes
	// the list by adding and removing senders; omit to keep it.
	Senders SequenceUpdateDraftParamsSenders `json:"senders,omitzero"`
	paramObj
}

func (r SequenceUpdateDraftParams) MarshalJSON() (data []byte, err error) {
	type shadow SequenceUpdateDraftParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceUpdateDraftParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Fields to change. Omitted fields are unchanged.
type SequenceUpdateDraftParamsDefinition struct {
	// What this version of the sequence is for.
	Description param.Opt[string] `json:"description,omitzero"`
	// Messaging inputs that frame every step. Omitted fields are unchanged; null
	// clears a field.
	Messaging SequenceUpdateDraftParamsDefinitionMessaging `json:"messaging,omitzero"`
	// How the whole sequence paces each step type it sends, keyed by sequence step
	// type. Omitted step types are unchanged.
	Pacing SequenceUpdateDraftParamsDefinitionPacing `json:"pacing,omitzero"`
	// Send priority relative to other sequences.
	//
	// Any of "HIGH", "NORMAL".
	Priority string `json:"priority,omitzero"`
	// When the sequence may send. Omitted fields are unchanged.
	SendWindow SequenceUpdateDraftParamsDefinitionSendWindow `json:"sendWindow,omitzero"`
	// The complete ordered step list, replacing the current one. Keep a step by
	// sending its `id`; omit `id` for a new step.
	Steps []SequenceUpdateDraftParamsDefinitionStepUnion `json:"steps,omitzero"`
	paramObj
}

func (r SequenceUpdateDraftParamsDefinition) MarshalJSON() (data []byte, err error) {
	type shadow SequenceUpdateDraftParamsDefinition
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceUpdateDraftParamsDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[SequenceUpdateDraftParamsDefinition](
		"priority", "HIGH", "NORMAL",
	)
}

// Messaging inputs that frame every step. Omitted fields are unchanged; null
// clears a field.
type SequenceUpdateDraftParamsDefinitionMessaging struct {
	// What the recipient is asked to do.
	CallToAction param.Opt[string] `json:"callToAction,omitzero"`
	// Who the sequence targets.
	Persona param.Opt[string] `json:"persona,omitzero"`
	// Why the outreach is timely.
	Trigger param.Opt[string] `json:"trigger,omitzero"`
	// The value proposition.
	ValueProp param.Opt[string] `json:"valueProp,omitzero"`
	paramObj
}

func (r SequenceUpdateDraftParamsDefinitionMessaging) MarshalJSON() (data []byte, err error) {
	type shadow SequenceUpdateDraftParamsDefinitionMessaging
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceUpdateDraftParamsDefinitionMessaging) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How the whole sequence paces each step type it sends, keyed by sequence step
// type. Omitted step types are unchanged.
type SequenceUpdateDraftParamsDefinitionPacing struct {
	// Email steps.
	Email SequenceUpdateDraftParamsDefinitionPacingEmail `json:"EMAIL,omitzero"`
	// LinkedIn connection requests.
	LinkedinInvite SequenceUpdateDraftParamsDefinitionPacingLinkedinInvite `json:"LINKEDIN_INVITE,omitzero"`
	// LinkedIn messages.
	LinkedinMessage SequenceUpdateDraftParamsDefinitionPacingLinkedinMessage `json:"LINKEDIN_MESSAGE,omitzero"`
	paramObj
}

func (r SequenceUpdateDraftParamsDefinitionPacing) MarshalJSON() (data []byte, err error) {
	type shadow SequenceUpdateDraftParamsDefinitionPacing
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceUpdateDraftParamsDefinitionPacing) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Email steps.
//
// The property DailyLimit is required.
type SequenceUpdateDraftParamsDefinitionPacingEmail struct {
	// Most sends of this step type across the whole sequence in any rolling 24 hours,
	// or null when the sequence sets no daily cap. Workspace and sender limits still
	// apply.
	DailyLimit param.Opt[int64] `json:"dailyLimit,omitzero" api:"required"`
	paramObj
}

func (r SequenceUpdateDraftParamsDefinitionPacingEmail) MarshalJSON() (data []byte, err error) {
	type shadow SequenceUpdateDraftParamsDefinitionPacingEmail
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceUpdateDraftParamsDefinitionPacingEmail) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// LinkedIn connection requests.
//
// The property DailyLimit is required.
type SequenceUpdateDraftParamsDefinitionPacingLinkedinInvite struct {
	// Most sends of this step type across the whole sequence in any rolling 24 hours,
	// or null when the sequence sets no daily cap. Workspace and sender limits still
	// apply.
	DailyLimit param.Opt[int64] `json:"dailyLimit,omitzero" api:"required"`
	paramObj
}

func (r SequenceUpdateDraftParamsDefinitionPacingLinkedinInvite) MarshalJSON() (data []byte, err error) {
	type shadow SequenceUpdateDraftParamsDefinitionPacingLinkedinInvite
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceUpdateDraftParamsDefinitionPacingLinkedinInvite) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// LinkedIn messages.
//
// The property DailyLimit is required.
type SequenceUpdateDraftParamsDefinitionPacingLinkedinMessage struct {
	// Most sends of this step type across the whole sequence in any rolling 24 hours,
	// or null when the sequence sets no daily cap. Workspace and sender limits still
	// apply.
	DailyLimit param.Opt[int64] `json:"dailyLimit,omitzero" api:"required"`
	paramObj
}

func (r SequenceUpdateDraftParamsDefinitionPacingLinkedinMessage) MarshalJSON() (data []byte, err error) {
	type shadow SequenceUpdateDraftParamsDefinitionPacingLinkedinMessage
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceUpdateDraftParamsDefinitionPacingLinkedinMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// When the sequence may send. Omitted fields are unchanged.
type SequenceUpdateDraftParamsDefinitionSendWindow struct {
	// Local hour sends stop, exclusive (1–24).
	EndHour param.Opt[int64] `json:"endHour,omitzero"`
	// First local hour sends may go out (0–23).
	StartHour param.Opt[int64] `json:"startHour,omitzero"`
	// IANA timezone of the window.
	Timezone param.Opt[string] `json:"timezone,omitzero"`
	// Days sends may go out, 0 = Sunday.
	DaysOfWeek []int64 `json:"daysOfWeek,omitzero"`
	paramObj
}

func (r SequenceUpdateDraftParamsDefinitionSendWindow) MarshalJSON() (data []byte, err error) {
	type shadow SequenceUpdateDraftParamsDefinitionSendWindow
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceUpdateDraftParamsDefinitionSendWindow) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type SequenceUpdateDraftParamsDefinitionStepUnion struct {
	OfSequenceUpdateDraftsDefinitionStepObject  *SequenceUpdateDraftParamsDefinitionStepObject  `json:",omitzero,inline"`
	OfSequenceUpdateDraftsDefinitionStepObject2 *SequenceUpdateDraftParamsDefinitionStepObject2 `json:",omitzero,inline"`
	OfSequenceUpdateDraftsDefinitionStepObject3 *SequenceUpdateDraftParamsDefinitionStepObject3 `json:",omitzero,inline"`
	OfSequenceUpdateDraftsDefinitionStepObject4 *SequenceUpdateDraftParamsDefinitionStepObject4 `json:",omitzero,inline"`
	OfSequenceUpdateDraftsDefinitionStepObject5 *SequenceUpdateDraftParamsDefinitionStepObject5 `json:",omitzero,inline"`
	OfSequenceUpdateDraftsDefinitionStepObject6 *SequenceUpdateDraftParamsDefinitionStepObject6 `json:",omitzero,inline"`
	paramUnion
}

func (u SequenceUpdateDraftParamsDefinitionStepUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfSequenceUpdateDraftsDefinitionStepObject,
		u.OfSequenceUpdateDraftsDefinitionStepObject2,
		u.OfSequenceUpdateDraftsDefinitionStepObject3,
		u.OfSequenceUpdateDraftsDefinitionStepObject4,
		u.OfSequenceUpdateDraftsDefinitionStepObject5,
		u.OfSequenceUpdateDraftsDefinitionStepObject6)
}
func (u *SequenceUpdateDraftParamsDefinitionStepUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// The properties DeliveryMode, Name, Prompt, Type are required.
type SequenceUpdateDraftParamsDefinitionStepObject struct {
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode,omitzero" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// Instructions the agent follows when composing this message.
	Prompt string `json:"prompt" api:"required"`
	// Step type.
	//
	// Any of "EMAIL", "LINKEDIN_MESSAGE".
	Type string `json:"type,omitzero" api:"required"`
	// ID of a step in the current draft to keep. Omit for a new step. Kept steps must
	// stay in their relative order and keep their type.
	ID param.Opt[string] `json:"id,omitzero"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in. Optional: the content
	// decides, a `prompt` for `AGENT` and a `template` for `TEMPLATE`. A kept template
	// step sent with a `prompt` is refused unless `mode` is `AGENT`, so its template
	// is never dropped by accident.
	//
	// Any of "AGENT".
	Mode string `json:"mode,omitzero"`
	// Email steps only. `REPLY` sends the email as a reply in the thread of the email
	// sent just before it, under that thread's subject; `NEW_THREAD` sends it as a new
	// email with its own subject. The first email always starts a thread. Omit to keep
	// the current setting; a new step replies. A `NEW_THREAD` step's subject is its
	// template's, or one the agent writes.
	//
	// Any of "REPLY", "NEW_THREAD".
	Threading string `json:"threading,omitzero"`
	paramObj
}

func (r SequenceUpdateDraftParamsDefinitionStepObject) MarshalJSON() (data []byte, err error) {
	type shadow SequenceUpdateDraftParamsDefinitionStepObject
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceUpdateDraftParamsDefinitionStepObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[SequenceUpdateDraftParamsDefinitionStepObject](
		"deliveryMode", "AUTO", "FOR_REVIEW",
	)
	apijson.RegisterFieldValidator[SequenceUpdateDraftParamsDefinitionStepObject](
		"type", "EMAIL", "LINKEDIN_MESSAGE",
	)
	apijson.RegisterFieldValidator[SequenceUpdateDraftParamsDefinitionStepObject](
		"mode", "AGENT",
	)
	apijson.RegisterFieldValidator[SequenceUpdateDraftParamsDefinitionStepObject](
		"threading", "REPLY", "NEW_THREAD",
	)
}

// The properties DeliveryMode, Name, Prompt, Type are required.
type SequenceUpdateDraftParamsDefinitionStepObject2 struct {
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode,omitzero" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// Instructions the agent follows when composing this message.
	Prompt string `json:"prompt" api:"required"`
	// Step type.
	//
	// Any of "LINKEDIN_INVITE".
	Type string `json:"type,omitzero" api:"required"`
	// ID of a step in the current draft to keep. Omit for a new step. Kept steps must
	// stay in their relative order and keep their type.
	ID param.Opt[string] `json:"id,omitzero"`
	// Whether the connection request carries a note. Omit to keep the current setting;
	// a new step defaults to false.
	IncludeNote param.Opt[bool] `json:"includeNote,omitzero"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in. Optional: the content
	// decides, a `prompt` for `AGENT` and a `template` for `TEMPLATE`. A kept template
	// step sent with a `prompt` is refused unless `mode` is `AGENT`, so its template
	// is never dropped by accident.
	//
	// Any of "AGENT".
	Mode string `json:"mode,omitzero"`
	paramObj
}

func (r SequenceUpdateDraftParamsDefinitionStepObject2) MarshalJSON() (data []byte, err error) {
	type shadow SequenceUpdateDraftParamsDefinitionStepObject2
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceUpdateDraftParamsDefinitionStepObject2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[SequenceUpdateDraftParamsDefinitionStepObject2](
		"deliveryMode", "AUTO", "FOR_REVIEW",
	)
	apijson.RegisterFieldValidator[SequenceUpdateDraftParamsDefinitionStepObject2](
		"type", "LINKEDIN_INVITE",
	)
	apijson.RegisterFieldValidator[SequenceUpdateDraftParamsDefinitionStepObject2](
		"mode", "AGENT",
	)
}

// The properties DeliveryMode, Name, Template, Type are required.
type SequenceUpdateDraftParamsDefinitionStepObject3 struct {
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode,omitzero" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// The email every contact receives. Requires template steps for the workspace.
	Template SequenceUpdateDraftParamsDefinitionStepObject3Template `json:"template,omitzero" api:"required"`
	// Step type.
	//
	// Any of "EMAIL".
	Type string `json:"type,omitzero" api:"required"`
	// ID of a step in the current draft to keep. Omit for a new step. Kept steps must
	// stay in their relative order and keep their type.
	ID param.Opt[string] `json:"id,omitzero"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in. Optional: the content
	// decides, a `prompt` for `AGENT` and a `template` for `TEMPLATE`. A kept template
	// step sent with a `prompt` is refused unless `mode` is `AGENT`, so its template
	// is never dropped by accident.
	//
	// Any of "TEMPLATE".
	Mode string `json:"mode,omitzero"`
	// Email steps only. `REPLY` sends the email as a reply in the thread of the email
	// sent just before it, under that thread's subject; `NEW_THREAD` sends it as a new
	// email with its own subject. The first email always starts a thread. Omit to keep
	// the current setting; a new step replies. A `NEW_THREAD` step's subject is its
	// template's, or one the agent writes.
	//
	// Any of "REPLY", "NEW_THREAD".
	Threading string `json:"threading,omitzero"`
	paramObj
}

func (r SequenceUpdateDraftParamsDefinitionStepObject3) MarshalJSON() (data []byte, err error) {
	type shadow SequenceUpdateDraftParamsDefinitionStepObject3
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceUpdateDraftParamsDefinitionStepObject3) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[SequenceUpdateDraftParamsDefinitionStepObject3](
		"deliveryMode", "AUTO", "FOR_REVIEW",
	)
	apijson.RegisterFieldValidator[SequenceUpdateDraftParamsDefinitionStepObject3](
		"type", "EMAIL",
	)
	apijson.RegisterFieldValidator[SequenceUpdateDraftParamsDefinitionStepObject3](
		"mode", "TEMPLATE",
	)
	apijson.RegisterFieldValidator[SequenceUpdateDraftParamsDefinitionStepObject3](
		"threading", "REPLY", "NEW_THREAD",
	)
}

// The email every contact receives. Requires template steps for the workspace.
//
// The properties Body, Subject are required.
type SequenceUpdateDraftParamsDefinitionStepObject3Template struct {
	// Email body as Markdown using only paragraphs, bold, italics, underline (<u>),
	// links and lists; any other formatting, such as a heading, quote, code, table,
	// image or strikethrough, is refused. Leave out the sign-off and signature, which
	// are added when the message is written. A variable cannot be part of a link
	// address. Write each variable as {{ coalesce(<variable>, "fallback") }}, with a
	// fallback for contacts missing the value. A variable reads a contact field as
	// {attr:<id>}, the contact's first or last name as {col:firstName} or
	// {col:lastName}, the contact's first account's field as {rel:account.<id>}, that
	// account's name as {rel:account.col:name}, and the sender's name or email as
	// {rel:sender.col:name} or {rel:sender.col:email}; a SINGLE*SELECT field reads its
	// option's label, as {attr:<id>.label} or {rel:account.<id>.label}. <id> is the
	// literal id of a CrmContact or CrmAccount field in the CRM schema whose type is
	// one of TEXT, NUMBER, CURRENCY, DATE, DATETIME, SINGLE_SELECT, FULL_NAME, EMAIL,
	// URL; never a slug, a name, or an id starting with \_\_synthetic*. Nothing else
	// is a variable: leave such a value out rather than reading a different field. A
	// {{ }} that is not a variable would send as written, so it is refused. A field's
	// <id> may be the `ad_` ID the field-definitions endpoints list.
	Body string `json:"body" api:"required"`
	// Plain-text subject line. Write each variable as
	// {{ coalesce(<variable>, "fallback") }}, with a fallback for contacts missing the
	// value. A variable reads a contact field as {attr:<id>}, the contact's first or
	// last name as {col:firstName} or {col:lastName}, the contact's first account's
	// field as {rel:account.<id>}, that account's name as {rel:account.col:name}, and
	// the sender's name or email as {rel:sender.col:name} or {rel:sender.col:email}; a
	// SINGLE*SELECT field reads its option's label, as {attr:<id>.label} or
	// {rel:account.<id>.label}. <id> is the literal id of a CrmContact or CrmAccount
	// field in the CRM schema whose type is one of TEXT, NUMBER, CURRENCY, DATE,
	// DATETIME, SINGLE_SELECT, FULL_NAME, EMAIL, URL; never a slug, a name, or an id
	// starting with \_\_synthetic*. Nothing else is a variable: leave such a value out
	// rather than reading a different field. A {{ }} that is not a variable would send
	// as written, so it is refused. A field's <id> may be the `ad_` ID the
	// field-definitions endpoints list.
	Subject string `json:"subject" api:"required"`
	paramObj
}

func (r SequenceUpdateDraftParamsDefinitionStepObject3Template) MarshalJSON() (data []byte, err error) {
	type shadow SequenceUpdateDraftParamsDefinitionStepObject3Template
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceUpdateDraftParamsDefinitionStepObject3Template) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties DeliveryMode, Name, Template, Type are required.
type SequenceUpdateDraftParamsDefinitionStepObject4 struct {
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode,omitzero" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// The message every contact receives; for an invite, its connection note, sent
	// only with `includeNote` and otherwise left empty. Requires template steps for
	// the workspace.
	Template SequenceUpdateDraftParamsDefinitionStepObject4Template `json:"template,omitzero" api:"required"`
	// Step type.
	//
	// Any of "LINKEDIN_MESSAGE".
	Type string `json:"type,omitzero" api:"required"`
	// ID of a step in the current draft to keep. Omit for a new step. Kept steps must
	// stay in their relative order and keep their type.
	ID param.Opt[string] `json:"id,omitzero"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in. Optional: the content
	// decides, a `prompt` for `AGENT` and a `template` for `TEMPLATE`. A kept template
	// step sent with a `prompt` is refused unless `mode` is `AGENT`, so its template
	// is never dropped by accident.
	//
	// Any of "TEMPLATE".
	Mode string `json:"mode,omitzero"`
	paramObj
}

func (r SequenceUpdateDraftParamsDefinitionStepObject4) MarshalJSON() (data []byte, err error) {
	type shadow SequenceUpdateDraftParamsDefinitionStepObject4
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceUpdateDraftParamsDefinitionStepObject4) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[SequenceUpdateDraftParamsDefinitionStepObject4](
		"deliveryMode", "AUTO", "FOR_REVIEW",
	)
	apijson.RegisterFieldValidator[SequenceUpdateDraftParamsDefinitionStepObject4](
		"type", "LINKEDIN_MESSAGE",
	)
	apijson.RegisterFieldValidator[SequenceUpdateDraftParamsDefinitionStepObject4](
		"mode", "TEMPLATE",
	)
}

// The message every contact receives; for an invite, its connection note, sent
// only with `includeNote` and otherwise left empty. Requires template steps for
// the workspace.
//
// The property Body is required.
type SequenceUpdateDraftParamsDefinitionStepObject4Template struct {
	// Plain-text message. Write each variable as
	// {{ coalesce(<variable>, "fallback") }}, with a fallback for contacts missing the
	// value. A variable reads a contact field as {attr:<id>}, the contact's first or
	// last name as {col:firstName} or {col:lastName}, the contact's first account's
	// field as {rel:account.<id>}, that account's name as {rel:account.col:name}, and
	// the sender's name or email as {rel:sender.col:name} or {rel:sender.col:email}; a
	// SINGLE*SELECT field reads its option's label, as {attr:<id>.label} or
	// {rel:account.<id>.label}. <id> is the literal id of a CrmContact or CrmAccount
	// field in the CRM schema whose type is one of TEXT, NUMBER, CURRENCY, DATE,
	// DATETIME, SINGLE_SELECT, FULL_NAME, EMAIL, URL; never a slug, a name, or an id
	// starting with \_\_synthetic*. Nothing else is a variable: leave such a value out
	// rather than reading a different field. A {{ }} that is not a variable would send
	// as written, so it is refused. A field's <id> may be the `ad_` ID the
	// field-definitions endpoints list.
	Body string `json:"body" api:"required"`
	paramObj
}

func (r SequenceUpdateDraftParamsDefinitionStepObject4Template) MarshalJSON() (data []byte, err error) {
	type shadow SequenceUpdateDraftParamsDefinitionStepObject4Template
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceUpdateDraftParamsDefinitionStepObject4Template) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties DeliveryMode, Name, Template, Type are required.
type SequenceUpdateDraftParamsDefinitionStepObject5 struct {
	// `AUTO` sends without manual approval, subject to the send window and limits;
	// `FOR_REVIEW` requires a person to approve the draft before sending.
	//
	// Any of "AUTO", "FOR_REVIEW".
	DeliveryMode string `json:"deliveryMode,omitzero" api:"required"`
	// Display name of the step.
	Name string `json:"name" api:"required"`
	// The message every contact receives; for an invite, its connection note, sent
	// only with `includeNote` and otherwise left empty. Requires template steps for
	// the workspace.
	Template SequenceUpdateDraftParamsDefinitionStepObject5Template `json:"template,omitzero" api:"required"`
	// Step type.
	//
	// Any of "LINKEDIN_INVITE".
	Type string `json:"type,omitzero" api:"required"`
	// ID of a step in the current draft to keep. Omit for a new step. Kept steps must
	// stay in their relative order and keep their type.
	ID param.Opt[string] `json:"id,omitzero"`
	// Whether the connection request carries a note. Omit to keep the current setting;
	// a new step defaults to false.
	IncludeNote param.Opt[bool] `json:"includeNote,omitzero"`
	// How each message is written: `AGENT` composes it from `prompt`; `TEMPLATE` sends
	// `template` to every contact, with its variables filled in. Optional: the content
	// decides, a `prompt` for `AGENT` and a `template` for `TEMPLATE`. A kept template
	// step sent with a `prompt` is refused unless `mode` is `AGENT`, so its template
	// is never dropped by accident.
	//
	// Any of "TEMPLATE".
	Mode string `json:"mode,omitzero"`
	paramObj
}

func (r SequenceUpdateDraftParamsDefinitionStepObject5) MarshalJSON() (data []byte, err error) {
	type shadow SequenceUpdateDraftParamsDefinitionStepObject5
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceUpdateDraftParamsDefinitionStepObject5) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[SequenceUpdateDraftParamsDefinitionStepObject5](
		"deliveryMode", "AUTO", "FOR_REVIEW",
	)
	apijson.RegisterFieldValidator[SequenceUpdateDraftParamsDefinitionStepObject5](
		"type", "LINKEDIN_INVITE",
	)
	apijson.RegisterFieldValidator[SequenceUpdateDraftParamsDefinitionStepObject5](
		"mode", "TEMPLATE",
	)
}

// The message every contact receives; for an invite, its connection note, sent
// only with `includeNote` and otherwise left empty. Requires template steps for
// the workspace.
//
// The property Body is required.
type SequenceUpdateDraftParamsDefinitionStepObject5Template struct {
	// Plain-text message. Write each variable as
	// {{ coalesce(<variable>, "fallback") }}, with a fallback for contacts missing the
	// value. A variable reads a contact field as {attr:<id>}, the contact's first or
	// last name as {col:firstName} or {col:lastName}, the contact's first account's
	// field as {rel:account.<id>}, that account's name as {rel:account.col:name}, and
	// the sender's name or email as {rel:sender.col:name} or {rel:sender.col:email}; a
	// SINGLE*SELECT field reads its option's label, as {attr:<id>.label} or
	// {rel:account.<id>.label}. <id> is the literal id of a CrmContact or CrmAccount
	// field in the CRM schema whose type is one of TEXT, NUMBER, CURRENCY, DATE,
	// DATETIME, SINGLE_SELECT, FULL_NAME, EMAIL, URL; never a slug, a name, or an id
	// starting with \_\_synthetic*. Nothing else is a variable: leave such a value out
	// rather than reading a different field. A {{ }} that is not a variable would send
	// as written, so it is refused. A field's <id> may be the `ad_` ID the
	// field-definitions endpoints list.
	Body string `json:"body" api:"required"`
	paramObj
}

func (r SequenceUpdateDraftParamsDefinitionStepObject5Template) MarshalJSON() (data []byte, err error) {
	type shadow SequenceUpdateDraftParamsDefinitionStepObject5Template
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceUpdateDraftParamsDefinitionStepObject5Template) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Duration, Type, Unit are required.
type SequenceUpdateDraftParamsDefinitionStepObject6 struct {
	// Length of the wait.
	Duration int64 `json:"duration" api:"required"`
	// `WAIT` pauses for a fixed time; `WAIT_FOR_CONNECTION` waits up to that long for
	// a LinkedIn invite to be accepted.
	//
	// Any of "WAIT", "WAIT_FOR_CONNECTION".
	Type string `json:"type,omitzero" api:"required"`
	// Unit of `duration`.
	//
	// Any of "DAY", "MINUTE".
	Unit string `json:"unit,omitzero" api:"required"`
	// ID of a step in the current draft to keep. Omit for a new step. Kept steps must
	// stay in their relative order and keep their type.
	ID param.Opt[string] `json:"id,omitzero"`
	paramObj
}

func (r SequenceUpdateDraftParamsDefinitionStepObject6) MarshalJSON() (data []byte, err error) {
	type shadow SequenceUpdateDraftParamsDefinitionStepObject6
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceUpdateDraftParamsDefinitionStepObject6) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[SequenceUpdateDraftParamsDefinitionStepObject6](
		"type", "WAIT", "WAIT_FOR_CONNECTION",
	)
	apijson.RegisterFieldValidator[SequenceUpdateDraftParamsDefinitionStepObject6](
		"unit", "DAY", "MINUTE",
	)
}

// Extra members who may approve this sequence’s `FOR_REVIEW` messages before they
// send. The sending member and the sequence’s creator always review, whether or
// not they are listed. Changes the list by adding and removing members; omit to
// keep it.
type SequenceUpdateDraftParamsReviewers struct {
	// Member IDs of active members to add. A member already listed is unchanged.
	Add []string `json:"add,omitzero"`
	// Member IDs to remove, including members who have left the workspace. A member
	// not listed is unchanged.
	Remove []string `json:"remove,omitzero"`
	paramObj
}

func (r SequenceUpdateDraftParamsReviewers) MarshalJSON() (data []byte, err error) {
	type shadow SequenceUpdateDraftParamsReviewers
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceUpdateDraftParamsReviewers) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The senders this sequence sends from; new contacts rotate across them. Changes
// the list by adding and removing senders; omit to keep it.
type SequenceUpdateDraftParamsSenders struct {
	// Sender IDs of unarchived senders to add. A sender already listed is unchanged.
	Add []string `json:"add,omitzero"`
	// Sender IDs to remove, including archived senders. A sender not listed is
	// unchanged.
	Remove []string `json:"remove,omitzero"`
	paramObj
}

func (r SequenceUpdateDraftParamsSenders) MarshalJSON() (data []byte, err error) {
	type shadow SequenceUpdateDraftParamsSenders
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceUpdateDraftParamsSenders) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SequenceUpdateEnrollmentsParams struct {
	// Contact IDs to enroll. Open enrollments are unchanged; contacts whose prior
	// enrollment ended are enrolled again.
	Add []string `json:"add,omitzero"`
	// Contact IDs to unenroll. Cancels open enrollments and preserves their history.
	Remove []string `json:"remove,omitzero"`
	// Who the contacts in `add` hear from on every channel. Omit to send as the member
	// the API key belongs to. Contacts already enrolled keep their sender.
	SendAs SequenceUpdateEnrollmentsParamsSendAsUnion `json:"sendAs,omitzero"`
	paramObj
}

func (r SequenceUpdateEnrollmentsParams) MarshalJSON() (data []byte, err error) {
	type shadow SequenceUpdateEnrollmentsParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceUpdateEnrollmentsParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type SequenceUpdateEnrollmentsParamsSendAsUnion struct {
	OfSequenceUpdateEnrollmentssSendAsObject *SequenceUpdateEnrollmentsParamsSendAsObject `json:",omitzero,inline"`
	OfSequenceUpdateEnrollmentssSendAsType   *SequenceUpdateEnrollmentsParamsSendAsType   `json:",omitzero,inline"`
	paramUnion
}

func (u SequenceUpdateEnrollmentsParamsSendAsUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfSequenceUpdateEnrollmentssSendAsObject, u.OfSequenceUpdateEnrollmentssSendAsType)
}
func (u *SequenceUpdateEnrollmentsParamsSendAsUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// The properties MemberID, Type are required.
type SequenceUpdateEnrollmentsParamsSendAsObject struct {
	// Active member to send as. They need a healthy sender on the sequence for every
	// channel its steps use.
	MemberID string `json:"memberId" api:"required"`
	// Any of "MEMBER".
	Type string `json:"type,omitzero" api:"required"`
	paramObj
}

func (r SequenceUpdateEnrollmentsParamsSendAsObject) MarshalJSON() (data []byte, err error) {
	type shadow SequenceUpdateEnrollmentsParamsSendAsObject
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceUpdateEnrollmentsParamsSendAsObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[SequenceUpdateEnrollmentsParamsSendAsObject](
		"type", "MEMBER",
	)
}

// Rotates across the sequence’s senders. Someone on the sequence needs a healthy
// sender for every channel its steps use.
//
// The property Type is required.
type SequenceUpdateEnrollmentsParamsSendAsType struct {
	// Any of "ANY".
	Type string `json:"type,omitzero" api:"required"`
	paramObj
}

func (r SequenceUpdateEnrollmentsParamsSendAsType) MarshalJSON() (data []byte, err error) {
	type shadow SequenceUpdateEnrollmentsParamsSendAsType
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SequenceUpdateEnrollmentsParamsSendAsType) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[SequenceUpdateEnrollmentsParamsSendAsType](
		"type", "ANY",
	)
}
