// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package githubcomlightfldlightfieldgo

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"

	"github.com/Lightfld/lightfield-go/internal/apijson"
	"github.com/Lightfld/lightfield-go/internal/requestconfig"
	"github.com/Lightfld/lightfield-go/option"
	"github.com/Lightfld/lightfield-go/packages/param"
	"github.com/Lightfld/lightfield-go/packages/respjson"
)

// Rules the workspace sets on itself. The config lock decides which access (the
// app, agents, API keys) may change the workspace’s configuration. Role limits can
// be set on root access, an area, or an agent channel; the one on the most
// specific access that sets a status applies. Reading needs a workspace owner or
// admin; changing the policy needs the workspace owner’s API key.
//
// WorkspacePolicyService contains methods and other services that help with
// interacting with the Lightfield API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewWorkspacePolicyService] method instead.
type WorkspacePolicyService struct {
	Options []option.RequestOption
}

// NewWorkspacePolicyService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewWorkspacePolicyService(opts ...option.RequestOption) (r WorkspacePolicyService) {
	r = WorkspacePolicyService{}
	r.Options = opts
	return
}

// Returns the rules the workspace sets on itself. `config` is the config lock:
// which access (the app, agents, API keys) may change configuration.
// `config.areas.<area>.edit` overrides `config.edit` for the data model or
// automations; an area not listed, or an access an area leaves out, follows the
// root rule. `config.areas.connectedAccounts.edit`,
// `config.areas.connections.edit` are stored and returned but not enforced yet. A
// change to the lock itself, connected account settings included, always follows
// `config.edit`. `config.areas.connectedAccounts.settings` sets, per mail and
// calendar setting, the loosest value a member may choose (`limit`) and the value
// a newly connected account starts with (`defaultValue`). A workspace that never
// set it returns every access `ALLOWED` to owners and admins
// (`role.limit: ADMIN`), with `updatedAt` and `updatedBy` null. The response's
// `config` can be sent back as the POST body's `config`. With a plan that includes
// workspace policies, the workspace owner can also change the lock in the app;
// without one, the policy can be read here but not changed.
//
// A stored policy this release can’t read returns 409
// `workspace_policy.unreadable`; the workspace owner resets it in the app, with or
// without a plan that includes workspace policies. Returns 404 while workspace
// policies aren’t available to the workspace yet. Requires a workspace owner or
// admin.
//
// **[Required scope](/using-the-api/scopes/):** `config:read`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Read
func (r *WorkspacePolicyService) Get(ctx context.Context, opts ...option.RequestOption) (res *WorkspacePolicyRetrieveResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/workspace/policies"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Updates the workspace’s policies. Each access sent in `edit` (`ui`, `agent`,
// `api`) replaces the current one whole, including `agent.channels`, where a
// channel left out is removed; an access left out keeps its current value, so a
// request can’t open an access it doesn’t mention. Each area sent in `areas`
// replaces that area’s overrides whole; `null` removes them, and an area left out
// keeps its current value. `areas.connectedAccounts.edit`,
// `areas.connections.edit` are stored but not enforced yet. Sending every access
// `ALLOWED` with no `role` is refused (400), since nothing may open past the
// default. UI, Agent and API role limits can be `OWNER` or `ADMIN` at root or in
// an area, including per-agent-channel limits; the limit on the most specific
// access that sets a status applies (a role set without a status only narrows it),
// so an access that sets `ALLOWED` needs its own role. Sending what is already set
// changes nothing and returns an empty `diff`. When two requests arrive at once,
// the last one wins for each access both send. Returns the policies as GET does,
// plus `diff`, a JSON Patch (RFC 6902) that turns the old policies into the new
// ones.
//
// Only the workspace owner’s API key can call this: an admin’s key gets 403
// `workspace_policy.owner_required`, as does a workspace key not created by an
// owner or whose creator is no longer an active owner, and a workspace key created
// before keys recorded their creator’s role (the owner needs to create a new key),
// and agents and MCP clients get 403 `workspace_policy.api_key_required`. The
// owner’s key may block any access, `config.edit.api` included. While API access
// is `BLOCKED`, every API write is refused with 403
// `workspace_policy.config.locked`, including this one, and only the workspace
// owner, in the app, can change the policy. Every change needs a plan with
// workspace policies: without it, any request is refused with 403
// `workspace_policy.not_entitled`, unlocking (a Terraform destroy) and loosening
// included, and the stored policy keeps applying. Returns 400 for an unknown
// field, channel, area or setting, a `defaultValue` looser than its `limit`, a
// setting value the app doesn’t offer the workspace (an option it hasn’t turned
// on, such as `SELECTED` visibility without Access control, a `backfillMonths`
// count outside the listed values, or account and contact record creation set
// apart; a value the setting already holds, as its `limit` or `defaultValue`,
// stays accepted), or an access opened past the default limit (every access, in
// every area, must keep a role limit of `ADMIN` or `OWNER`, whatever the plan);
// nothing changes when a request is refused.
//
// A stored policy this release can’t read returns 409
// `workspace_policy.unreadable`; the workspace owner resets it in the app, with or
// without a plan that includes workspace policies. Returns 404 while workspace
// policies aren’t available to the workspace yet. Requires the workspace owner.
//
// **[Required scope](/using-the-api/scopes/):** `config:update`
//
// **[Rate limit category](/using-the-api/rate-limits/):** Write
func (r *WorkspacePolicyService) Update(ctx context.Context, body WorkspacePolicyUpdateParams, opts ...option.RequestOption) (res *WorkspacePolicyUpdateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/workspace/policies"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

type WorkspacePolicyRetrieveResponse struct {
	// The config lock: which access may change the workspace’s configuration. With
	// none stored, every access is `ALLOWED` to owners and admins
	// (`role.limit: ADMIN`).
	Config WorkspacePolicyRetrieveResponseConfig `json:"config" api:"required"`
	// When the policies last changed (ISO 8601); null if never set.
	UpdatedAt string `json:"updatedAt" api:"required"`
	// Who made the change.
	UpdatedBy WorkspacePolicyRetrieveResponseUpdatedByUnion `json:"updatedBy" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Config      respjson.Field
		UpdatedAt   respjson.Field
		UpdatedBy   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponse) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyRetrieveResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The config lock: which access may change the workspace’s configuration. With
// none stored, every access is `ALLOWED` to owners and admins
// (`role.limit: ADMIN`).
type WorkspacePolicyRetrieveResponseConfig struct {
	// Who may change configuration. Every access is required. Covers all configuration
	// the API can change: data model (objects, fields, relationships, pipelines,
	// validation rules, permissions), automations (except a member’s own personal
	// automations, created or edited through their Assistant) and connected account
	// settings.
	Edit WorkspacePolicyRetrieveResponseConfigEdit `json:"edit" api:"required"`
	// Overrides of root `edit` for one area of configuration. An area left out, or set
	// to `{}`, follows root `edit`; an access an area leaves out follows the same
	// access in root `edit`. `connectedAccounts.edit`, `connections.edit` are stored
	// and returned but not enforced yet.
	Areas WorkspacePolicyRetrieveResponseConfigAreas `json:"areas"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Edit        respjson.Field
		Areas       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfig) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyRetrieveResponseConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who may change configuration. Every access is required. Covers all configuration
// the API can change: data model (objects, fields, relationships, pipelines,
// validation rules, permissions), automations (except a member’s own personal
// automations, created or edited through their Assistant) and connected account
// settings.
type WorkspacePolicyRetrieveResponseConfigEdit struct {
	// Lightfield agents, automations and outside AI tools over MCP. Limits use the
	// workspace role of the member they act for; a run without a member passes only
	// when there is no role limit.
	Agent WorkspacePolicyRetrieveResponseConfigEditAgent `json:"agent" api:"required"`
	// API keys, including the SDKs. User keys use their member’s current role.
	// Workspace keys use their creator’s current role, capped at creation; a pre-cap
	// key cannot pass a role limit.
	API WorkspacePolicyRetrieveResponseConfigEditAPI `json:"api" api:"required"`
	// Members changing configuration in the Lightfield app. `BLOCKED` refuses every
	// member, owners included; the owner can still change this lock in the app.
	Ui WorkspacePolicyRetrieveResponseConfigEditUi `json:"ui" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Agent       respjson.Field
		API         respjson.Field
		Ui          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigEdit) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyRetrieveResponseConfigEdit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield agents, automations and outside AI tools over MCP. Limits use the
// workspace role of the member they act for; a run without a member passes only
// when there is no role limit.
type WorkspacePolicyRetrieveResponseConfigEditAgent struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Exceptions to `agent.status`, by channel. A channel with no status inherits it.
	// A channel that sets a status uses its own role limit instead of the agent’s, so
	// an `ALLOWED` channel needs its own `role` (400 otherwise); a role alone only
	// narrows the agent’s.
	Channels WorkspacePolicyRetrieveResponseConfigEditAgentChannels `json:"channels"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigEditAgentRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Channels    respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigEditAgent) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyRetrieveResponseConfigEditAgent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Exceptions to `agent.status`, by channel. A channel with no status inherits it.
// A channel that sets a status uses its own role limit instead of the agent’s, so
// an `ALLOWED` channel needs its own `role` (400 otherwise); a role alone only
// narrows the agent’s.
type WorkspacePolicyRetrieveResponseConfigEditAgentChannels struct {
	// Automations.
	Automation WorkspacePolicyRetrieveResponseConfigEditAgentChannelsAutomation `json:"automation"`
	// The Lightfield agent over iMessage.
	Imessage WorkspacePolicyRetrieveResponseConfigEditAgentChannelsImessage `json:"imessage"`
	// Outside AI tools connected over MCP.
	Mcp WorkspacePolicyRetrieveResponseConfigEditAgentChannelsMcp `json:"mcp"`
	// The Lightfield agent in Slack.
	Slack WorkspacePolicyRetrieveResponseConfigEditAgentChannelsSlack `json:"slack"`
	// The Lightfield agent in Telegram.
	Telegram WorkspacePolicyRetrieveResponseConfigEditAgentChannelsTelegram `json:"telegram"`
	// Lightfield chat in the web app.
	Web WorkspacePolicyRetrieveResponseConfigEditAgentChannelsWeb `json:"web"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Automation  respjson.Field
		Imessage    respjson.Field
		Mcp         respjson.Field
		Slack       respjson.Field
		Telegram    respjson.Field
		Web         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigEditAgentChannels) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyRetrieveResponseConfigEditAgentChannels) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Automations.
type WorkspacePolicyRetrieveResponseConfigEditAgentChannelsAutomation struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigEditAgentChannelsAutomationRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigEditAgentChannelsAutomation) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigEditAgentChannelsAutomation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigEditAgentChannelsAutomationRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigEditAgentChannelsAutomationRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigEditAgentChannelsAutomationRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent over iMessage.
type WorkspacePolicyRetrieveResponseConfigEditAgentChannelsImessage struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigEditAgentChannelsImessageRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigEditAgentChannelsImessage) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigEditAgentChannelsImessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigEditAgentChannelsImessageRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigEditAgentChannelsImessageRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigEditAgentChannelsImessageRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Outside AI tools connected over MCP.
type WorkspacePolicyRetrieveResponseConfigEditAgentChannelsMcp struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigEditAgentChannelsMcpRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigEditAgentChannelsMcp) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigEditAgentChannelsMcp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigEditAgentChannelsMcpRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigEditAgentChannelsMcpRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigEditAgentChannelsMcpRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Slack.
type WorkspacePolicyRetrieveResponseConfigEditAgentChannelsSlack struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigEditAgentChannelsSlackRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigEditAgentChannelsSlack) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigEditAgentChannelsSlack) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigEditAgentChannelsSlackRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigEditAgentChannelsSlackRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigEditAgentChannelsSlackRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Telegram.
type WorkspacePolicyRetrieveResponseConfigEditAgentChannelsTelegram struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigEditAgentChannelsTelegramRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigEditAgentChannelsTelegram) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigEditAgentChannelsTelegram) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigEditAgentChannelsTelegramRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigEditAgentChannelsTelegramRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigEditAgentChannelsTelegramRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield chat in the web app.
type WorkspacePolicyRetrieveResponseConfigEditAgentChannelsWeb struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigEditAgentChannelsWebRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigEditAgentChannelsWeb) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigEditAgentChannelsWeb) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigEditAgentChannelsWebRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigEditAgentChannelsWebRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigEditAgentChannelsWebRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigEditAgentRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigEditAgentRole) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyRetrieveResponseConfigEditAgentRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// API keys, including the SDKs. User keys use their member’s current role.
// Workspace keys use their creator’s current role, capped at creation; a pre-cap
// key cannot pass a role limit.
type WorkspacePolicyRetrieveResponseConfigEditAPI struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigEditAPIRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigEditAPI) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyRetrieveResponseConfigEditAPI) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigEditAPIRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigEditAPIRole) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyRetrieveResponseConfigEditAPIRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Members changing configuration in the Lightfield app. `BLOCKED` refuses every
// member, owners included; the owner can still change this lock in the app.
type WorkspacePolicyRetrieveResponseConfigEditUi struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigEditUiRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigEditUi) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyRetrieveResponseConfigEditUi) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigEditUiRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigEditUiRole) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyRetrieveResponseConfigEditUiRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Overrides of root `edit` for one area of configuration. An area left out, or set
// to `{}`, follows root `edit`; an access an area leaves out follows the same
// access in root `edit`. `connectedAccounts.edit`, `connections.edit` are stored
// and returned but not enforced yet.
type WorkspacePolicyRetrieveResponseConfigAreas struct {
	// Automations. A member’s own personal automations aren’t covered when they create
	// or edit them through their Assistant; edits from the app are.
	Automations WorkspacePolicyRetrieveResponseConfigAreasAutomations `json:"automations"`
	// Connected accounts: the starting value and limit of members’ mail and calendar
	// settings.
	ConnectedAccounts WorkspacePolicyRetrieveResponseConfigAreasConnectedAccounts `json:"connectedAccounts"`
	// Connections: which MCP servers members may install and use.
	Connections WorkspacePolicyRetrieveResponseConfigAreasConnections `json:"connections"`
	// Data model: objects, fields, relationships, pipelines, validation rules and
	// permissions (groups and object-level rules).
	DataModel WorkspacePolicyRetrieveResponseConfigAreasDataModel `json:"dataModel"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Automations       respjson.Field
		ConnectedAccounts respjson.Field
		Connections       respjson.Field
		DataModel         respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreas) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyRetrieveResponseConfigAreas) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Automations. A member’s own personal automations aren’t covered when they create
// or edit them through their Assistant; edits from the app are.
type WorkspacePolicyRetrieveResponseConfigAreasAutomations struct {
	// Who may change this area, restating only what differs from root `edit`. Leave
	// out to follow root `edit`.
	Edit WorkspacePolicyRetrieveResponseConfigAreasAutomationsEdit `json:"edit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Edit        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasAutomations) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyRetrieveResponseConfigAreasAutomations) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who may change this area, restating only what differs from root `edit`. Leave
// out to follow root `edit`.
type WorkspacePolicyRetrieveResponseConfigAreasAutomationsEdit struct {
	// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
	// follow root `edit.agent`.
	Agent WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgent `json:"agent"`
	// API keys in this area. Leave out to inherit root API access. When set, its own
	// role limit applies instead of the root limit, so an `ALLOWED` access here needs
	// its own `role` (400 otherwise).
	API WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAPI `json:"api"`
	// Members changing this area in the app. Leave out to follow root `edit.ui`. When
	// set, its own role limit applies instead of the root limit, so an `ALLOWED`
	// access here needs its own `role` (400 otherwise).
	Ui WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditUi `json:"ui"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Agent       respjson.Field
		API         respjson.Field
		Ui          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasAutomationsEdit) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasAutomationsEdit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
// follow root `edit.agent`.
type WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgent struct {
	// Channel statuses in this area take precedence over the area agent status, then
	// root channel status, then root agent status. The role limit comes from the first
	// of them, in the same order, that sets a status; a role set without a status on
	// the way only narrows it.
	Channels WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannels `json:"channels"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentRole `json:"role"`
	// Leave out to follow root `edit.agent`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Channels    respjson.Field
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgent) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Channel statuses in this area take precedence over the area agent status, then
// root channel status, then root agent status. The role limit comes from the first
// of them, in the same order, that sets a status; a role set without a status on
// the way only narrows it.
type WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannels struct {
	// Automations.
	Automation WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsAutomation `json:"automation"`
	// The Lightfield agent over iMessage.
	Imessage WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsImessage `json:"imessage"`
	// Outside AI tools connected over MCP.
	Mcp WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsMcp `json:"mcp"`
	// The Lightfield agent in Slack.
	Slack WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsSlack `json:"slack"`
	// The Lightfield agent in Telegram.
	Telegram WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsTelegram `json:"telegram"`
	// Lightfield chat in the web app.
	Web WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsWeb `json:"web"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Automation  respjson.Field
		Imessage    respjson.Field
		Mcp         respjson.Field
		Slack       respjson.Field
		Telegram    respjson.Field
		Web         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannels) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannels) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Automations.
type WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsAutomation struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsAutomationRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsAutomation) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsAutomation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsAutomationRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsAutomationRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsAutomationRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent over iMessage.
type WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsImessage struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsImessageRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsImessage) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsImessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsImessageRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsImessageRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsImessageRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Outside AI tools connected over MCP.
type WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsMcp struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsMcpRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsMcp) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsMcp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsMcpRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsMcpRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsMcpRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Slack.
type WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsSlack struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsSlackRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsSlack) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsSlack) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsSlackRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsSlackRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsSlackRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Telegram.
type WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsTelegram struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsTelegramRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsTelegram) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsTelegram) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsTelegramRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsTelegramRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsTelegramRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield chat in the web app.
type WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsWeb struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsWebRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsWeb) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsWeb) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsWebRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsWebRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentChannelsWebRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAgentRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// API keys in this area. Leave out to inherit root API access. When set, its own
// role limit applies instead of the root limit, so an `ALLOWED` access here needs
// its own `role` (400 otherwise).
type WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAPI struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAPIRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAPI) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAPI) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAPIRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAPIRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditAPIRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Members changing this area in the app. Leave out to follow root `edit.ui`. When
// set, its own role limit applies instead of the root limit, so an `ALLOWED`
// access here needs its own `role` (400 otherwise).
type WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditUi struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditUiRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditUi) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditUi) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditUiRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditUiRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasAutomationsEditUiRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Connected accounts: the starting value and limit of members’ mail and calendar
// settings.
type WorkspacePolicyRetrieveResponseConfigAreasConnectedAccounts struct {
	// Who may change this area, restating only what differs from root `edit`. Leave
	// out to follow root `edit`.
	Edit WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEdit `json:"edit"`
	// Bounds on members’ own connected account settings, by setting. A setting left
	// out has no limit and starts at the product default.
	Settings WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsSettings `json:"settings"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Edit        respjson.Field
		Settings    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectedAccounts) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectedAccounts) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who may change this area, restating only what differs from root `edit`. Leave
// out to follow root `edit`.
type WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEdit struct {
	// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
	// follow root `edit.agent`.
	Agent WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgent `json:"agent"`
	// API keys in this area. Leave out to inherit root API access. When set, its own
	// role limit applies instead of the root limit, so an `ALLOWED` access here needs
	// its own `role` (400 otherwise).
	API WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAPI `json:"api"`
	// Members changing this area in the app. Leave out to follow root `edit.ui`. When
	// set, its own role limit applies instead of the root limit, so an `ALLOWED`
	// access here needs its own `role` (400 otherwise).
	Ui WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditUi `json:"ui"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Agent       respjson.Field
		API         respjson.Field
		Ui          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEdit) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEdit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
// follow root `edit.agent`.
type WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgent struct {
	// Channel statuses in this area take precedence over the area agent status, then
	// root channel status, then root agent status. The role limit comes from the first
	// of them, in the same order, that sets a status; a role set without a status on
	// the way only narrows it.
	Channels WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannels `json:"channels"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentRole `json:"role"`
	// Leave out to follow root `edit.agent`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Channels    respjson.Field
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgent) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Channel statuses in this area take precedence over the area agent status, then
// root channel status, then root agent status. The role limit comes from the first
// of them, in the same order, that sets a status; a role set without a status on
// the way only narrows it.
type WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannels struct {
	// Automations.
	Automation WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsAutomation `json:"automation"`
	// The Lightfield agent over iMessage.
	Imessage WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsImessage `json:"imessage"`
	// Outside AI tools connected over MCP.
	Mcp WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsMcp `json:"mcp"`
	// The Lightfield agent in Slack.
	Slack WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsSlack `json:"slack"`
	// The Lightfield agent in Telegram.
	Telegram WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsTelegram `json:"telegram"`
	// Lightfield chat in the web app.
	Web WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsWeb `json:"web"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Automation  respjson.Field
		Imessage    respjson.Field
		Mcp         respjson.Field
		Slack       respjson.Field
		Telegram    respjson.Field
		Web         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannels) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannels) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Automations.
type WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsAutomation struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsAutomationRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsAutomation) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsAutomation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsAutomationRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsAutomationRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsAutomationRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent over iMessage.
type WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsImessage struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsImessageRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsImessage) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsImessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsImessageRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsImessageRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsImessageRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Outside AI tools connected over MCP.
type WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsMcp struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsMcpRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsMcp) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsMcp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsMcpRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsMcpRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsMcpRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Slack.
type WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsSlack struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsSlackRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsSlack) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsSlack) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsSlackRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsSlackRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsSlackRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Telegram.
type WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsTelegram struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsTelegramRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsTelegram) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsTelegram) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsTelegramRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsTelegramRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsTelegramRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield chat in the web app.
type WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsWeb struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsWebRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsWeb) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsWeb) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsWebRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsWebRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentChannelsWebRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAgentRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// API keys in this area. Leave out to inherit root API access. When set, its own
// role limit applies instead of the root limit, so an `ALLOWED` access here needs
// its own `role` (400 otherwise).
type WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAPI struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAPIRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAPI) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAPI) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAPIRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAPIRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditAPIRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Members changing this area in the app. Leave out to follow root `edit.ui`. When
// set, its own role limit applies instead of the root limit, so an `ALLOWED`
// access here needs its own `role` (400 otherwise).
type WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditUi struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditUiRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditUi) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditUi) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditUiRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditUiRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsEditUiRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Bounds on members’ own connected account settings, by setting. A setting left
// out has no limit and starts at the product default.
type WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsSettings struct {
	// Whether mail and meetings create account and contact records or suggest them for
	// review.
	AccountContactRecordCreationAction WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsSettingsAccountContactRecordCreationAction `json:"accountContactRecordCreationAction"`
	// Whether mail and meetings create account records. Send the same `limit` and
	// `defaultValue` for `accountRecordCreation` and `contactRecordCreation` (400
	// otherwise): the app sets both with one control.
	AccountRecordCreation WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsSettingsAccountRecordCreation `json:"accountRecordCreation"`
	// How many months of past mail and meetings to sync when an account connects, and
	// how far back a member may extend it.
	BackfillMonths WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsSettingsBackfillMonths `json:"backfillMonths"`
	// Whether mail and meetings create contact records. Send the same `limit` and
	// `defaultValue` for `accountRecordCreation` and `contactRecordCreation` (400
	// otherwise): the app sets both with one control.
	ContactRecordCreation WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsSettingsContactRecordCreation `json:"contactRecordCreation"`
	// Default visibility of synced mail and meetings. `SELECTED` (Inherit record
	// access) is accepted only where Access control is on for mail and meetings (400
	// otherwise).
	DefaultInteractionPrivacySettings WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsSettingsDefaultInteractionPrivacySettings `json:"defaultInteractionPrivacySettings"`
	// Whether meetings with only internal teammates are synced.
	IncludeInternalMeetings WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsSettingsIncludeInternalMeetings `json:"includeInternalMeetings"`
	// Whether mail and meetings from public email domains are synced.
	SalesInteractionDomains WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsSettingsSalesInteractionDomains `json:"salesInteractionDomains"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AccountContactRecordCreationAction respjson.Field
		AccountRecordCreation              respjson.Field
		BackfillMonths                     respjson.Field
		ContactRecordCreation              respjson.Field
		DefaultInteractionPrivacySettings  respjson.Field
		IncludeInternalMeetings            respjson.Field
		SalesInteractionDomains            respjson.Field
		ExtraFields                        map[string]respjson.Field
		raw                                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsSettings) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether mail and meetings create account and contact records or suggest them for
// review.
type WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsSettingsAccountContactRecordCreationAction struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start at `CREATE`; sync still applies `limit`.
	//
	// Any of "SUGGEST", "CREATE".
	DefaultValue string `json:"defaultValue"`
	// The loosest value any account in the workspace acts on. Leave out for no limit.
	// Applies to every account when mail and meetings sync, including accounts already
	// above it.
	//
	// Any of "SUGGEST", "CREATE".
	Limit string `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsSettingsAccountContactRecordCreationAction) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsSettingsAccountContactRecordCreationAction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether mail and meetings create account records. Send the same `limit` and
// `defaultValue` for `accountRecordCreation` and `contactRecordCreation` (400
// otherwise): the app sets both with one control.
type WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsSettingsAccountRecordCreation struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app, `SELECTIVE`,
	// lowered to `limit` when `limit` is stricter. Existing accounts above `limit` act
	// as this value too, or as `limit` when it is left out.
	//
	// Any of "OFF", "BIDIRECTIONAL", "SELECTIVE", "AUTO".
	DefaultValue string `json:"defaultValue"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	//
	// Any of "OFF", "BIDIRECTIONAL", "SELECTIVE", "AUTO".
	Limit string `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsSettingsAccountRecordCreation) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsSettingsAccountRecordCreation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How many months of past mail and meetings to sync when an account connects, and
// how far back a member may extend it.
type WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsSettingsBackfillMonths struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app, `1`, lowered
	// to `limit` when `limit` is stricter. Existing accounts above `limit` act as this
	// value too, or as `limit` when it is left out.
	DefaultValue int64 `json:"defaultValue"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	Limit int64 `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsSettingsBackfillMonths) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsSettingsBackfillMonths) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether mail and meetings create contact records. Send the same `limit` and
// `defaultValue` for `accountRecordCreation` and `contactRecordCreation` (400
// otherwise): the app sets both with one control.
type WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsSettingsContactRecordCreation struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app, `SELECTIVE`,
	// lowered to `limit` when `limit` is stricter. Existing accounts above `limit` act
	// as this value too, or as `limit` when it is left out.
	//
	// Any of "OFF", "BIDIRECTIONAL", "SELECTIVE", "AUTO".
	DefaultValue string `json:"defaultValue"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	//
	// Any of "OFF", "BIDIRECTIONAL", "SELECTIVE", "AUTO".
	Limit string `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsSettingsContactRecordCreation) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsSettingsContactRecordCreation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Default visibility of synced mail and meetings. `SELECTED` (Inherit record
// access) is accepted only where Access control is on for mail and meetings (400
// otherwise).
type WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsSettingsDefaultInteractionPrivacySettings struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app, `FULL`,
	// lowered to `limit` when `limit` is stricter. Existing accounts above `limit` act
	// as this value too, or as `limit` when it is left out.
	//
	// Any of "METADATA", "SELECTED", "FULL".
	DefaultValue string `json:"defaultValue"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	//
	// Any of "METADATA", "SELECTED", "FULL".
	Limit string `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsSettingsDefaultInteractionPrivacySettings) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsSettingsDefaultInteractionPrivacySettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether meetings with only internal teammates are synced.
type WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsSettingsIncludeInternalMeetings struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app, `false`,
	// lowered to `limit` when `limit` is stricter. Existing accounts above `limit` act
	// as this value too, or as `limit` when it is left out.
	DefaultValue bool `json:"defaultValue"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	Limit bool `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsSettingsIncludeInternalMeetings) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsSettingsIncludeInternalMeetings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether mail and meetings from public email domains are synced.
type WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsSettingsSalesInteractionDomains struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app,
	// `NON_PUBLIC_ONLY` (not the setting’s stored default, `NON_PUBLIC_AND_PUBLIC`),
	// lowered to `limit` when `limit` is stricter. Existing accounts above `limit` act
	// as this value too, or as `limit` when it is left out.
	//
	// Any of "NON_PUBLIC_ONLY", "NON_PUBLIC_AND_PUBLIC".
	DefaultValue string `json:"defaultValue"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	//
	// Any of "NON_PUBLIC_ONLY", "NON_PUBLIC_AND_PUBLIC".
	Limit string `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsSettingsSalesInteractionDomains) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectedAccountsSettingsSalesInteractionDomains) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Connections: which MCP servers members may install and use.
type WorkspacePolicyRetrieveResponseConfigAreasConnections struct {
	// Who may change this area, restating only what differs from root `edit`. Leave
	// out to follow root `edit`.
	Edit WorkspacePolicyRetrieveResponseConfigAreasConnectionsEdit `json:"edit"`
	// What members may connect and use, by setting.
	Settings WorkspacePolicyRetrieveResponseConfigAreasConnectionsSettings `json:"settings"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Edit        respjson.Field
		Settings    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnections) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who may change this area, restating only what differs from root `edit`. Leave
// out to follow root `edit`.
type WorkspacePolicyRetrieveResponseConfigAreasConnectionsEdit struct {
	// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
	// follow root `edit.agent`.
	Agent WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgent `json:"agent"`
	// API keys in this area. Leave out to inherit root API access. When set, its own
	// role limit applies instead of the root limit, so an `ALLOWED` access here needs
	// its own `role` (400 otherwise).
	API WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAPI `json:"api"`
	// Members changing this area in the app. Leave out to follow root `edit.ui`. When
	// set, its own role limit applies instead of the root limit, so an `ALLOWED`
	// access here needs its own `role` (400 otherwise).
	Ui WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditUi `json:"ui"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Agent       respjson.Field
		API         respjson.Field
		Ui          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectionsEdit) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectionsEdit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
// follow root `edit.agent`.
type WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgent struct {
	// Channel statuses in this area take precedence over the area agent status, then
	// root channel status, then root agent status. The role limit comes from the first
	// of them, in the same order, that sets a status; a role set without a status on
	// the way only narrows it.
	Channels WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannels `json:"channels"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentRole `json:"role"`
	// Leave out to follow root `edit.agent`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Channels    respjson.Field
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgent) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Channel statuses in this area take precedence over the area agent status, then
// root channel status, then root agent status. The role limit comes from the first
// of them, in the same order, that sets a status; a role set without a status on
// the way only narrows it.
type WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannels struct {
	// Automations.
	Automation WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsAutomation `json:"automation"`
	// The Lightfield agent over iMessage.
	Imessage WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsImessage `json:"imessage"`
	// Outside AI tools connected over MCP.
	Mcp WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsMcp `json:"mcp"`
	// The Lightfield agent in Slack.
	Slack WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsSlack `json:"slack"`
	// The Lightfield agent in Telegram.
	Telegram WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsTelegram `json:"telegram"`
	// Lightfield chat in the web app.
	Web WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsWeb `json:"web"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Automation  respjson.Field
		Imessage    respjson.Field
		Mcp         respjson.Field
		Slack       respjson.Field
		Telegram    respjson.Field
		Web         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannels) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannels) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Automations.
type WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsAutomation struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsAutomationRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsAutomation) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsAutomation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsAutomationRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsAutomationRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsAutomationRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent over iMessage.
type WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsImessage struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsImessageRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsImessage) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsImessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsImessageRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsImessageRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsImessageRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Outside AI tools connected over MCP.
type WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsMcp struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsMcpRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsMcp) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsMcp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsMcpRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsMcpRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsMcpRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Slack.
type WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsSlack struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsSlackRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsSlack) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsSlack) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsSlackRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsSlackRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsSlackRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Telegram.
type WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsTelegram struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsTelegramRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsTelegram) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsTelegram) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsTelegramRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsTelegramRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsTelegramRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield chat in the web app.
type WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsWeb struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsWebRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsWeb) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsWeb) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsWebRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsWebRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentChannelsWebRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAgentRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// API keys in this area. Leave out to inherit root API access. When set, its own
// role limit applies instead of the root limit, so an `ALLOWED` access here needs
// its own `role` (400 otherwise).
type WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAPI struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAPIRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAPI) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAPI) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAPIRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAPIRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditAPIRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Members changing this area in the app. Leave out to follow root `edit.ui`. When
// set, its own role limit applies instead of the root limit, so an `ALLOWED`
// access here needs its own `role` (400 otherwise).
type WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditUi struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditUiRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditUi) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditUi) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditUiRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditUiRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectionsEditUiRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// What members may connect and use, by setting.
type WorkspacePolicyRetrieveResponseConfigAreasConnectionsSettings struct {
	// Which MCP servers members may install and use. Leave out to allow every MCP
	// server. Checked when a member installs a catalog connector, when an admin adds a
	// custom MCP server, when a member connects to one, and each time chat or an
	// automation uses a connection, so blocking a server also stops connections made
	// before.
	Mcp WorkspacePolicyRetrieveResponseConfigAreasConnectionsSettingsMcp `json:"mcp"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Mcp         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectionsSettings) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectionsSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Which MCP servers members may install and use. Leave out to allow every MCP
// server. Checked when a member installs a catalog connector, when an admin adds a
// custom MCP server, when a member connects to one, and each time chat or an
// automation uses a connection, so blocking a server also stops connections made
// before.
type WorkspacePolicyRetrieveResponseConfigAreasConnectionsSettingsMcp struct {
	// Lightfield’s built-in connector catalog.
	Catalog WorkspacePolicyRetrieveResponseConfigAreasConnectionsSettingsMcpCatalog `json:"catalog"`
	// MCP servers added by URL, including admin-defined connectors.
	Custom WorkspacePolicyRetrieveResponseConfigAreasConnectionsSettingsMcpCustom `json:"custom"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Catalog     respjson.Field
		Custom      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectionsSettingsMcp) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectionsSettingsMcp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield’s built-in connector catalog.
type WorkspacePolicyRetrieveResponseConfigAreasConnectionsSettingsMcpCatalog struct {
	// Exceptions by connector id, e.g. `LINEAR`. A connector not listed follows
	// `catalog.status`.
	Servers map[string]WorkspacePolicyRetrieveResponseConfigAreasConnectionsSettingsMcpCatalogServer `json:"servers"`
	// The default for catalog connectors: `BLOCKED` makes `servers` an allowlist,
	// `ALLOWED` a blocklist. Leave out for `ALLOWED`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Servers     respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectionsSettingsMcpCatalog) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectionsSettingsMcpCatalog) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyRetrieveResponseConfigAreasConnectionsSettingsMcpCatalogServer struct {
	// Leave out to follow its group.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectionsSettingsMcpCatalogServer) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectionsSettingsMcpCatalogServer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// MCP servers added by URL, including admin-defined connectors.
type WorkspacePolicyRetrieveResponseConfigAreasConnectionsSettingsMcpCustom struct {
	// Exceptions by lowercase hostname, e.g. `mcp.example.com`. A host not listed
	// follows `custom.status`. An entry matches the hostname in the server URL, not
	// the server behind it, so blocking a host doesn’t block another name or IP
	// address for the same server; to control which servers members reach, set
	// `custom.status` to `BLOCKED` and list the allowed hosts.
	Servers map[string]WorkspacePolicyRetrieveResponseConfigAreasConnectionsSettingsMcpCustomServer `json:"servers"`
	// The default for custom MCP servers: `BLOCKED` makes `servers` an allowlist,
	// `ALLOWED` a blocklist. Leave out for `ALLOWED`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Servers     respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectionsSettingsMcpCustom) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectionsSettingsMcpCustom) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyRetrieveResponseConfigAreasConnectionsSettingsMcpCustomServer struct {
	// Leave out to follow its group.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasConnectionsSettingsMcpCustomServer) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasConnectionsSettingsMcpCustomServer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Data model: objects, fields, relationships, pipelines, validation rules and
// permissions (groups and object-level rules).
type WorkspacePolicyRetrieveResponseConfigAreasDataModel struct {
	// Who may change this area, restating only what differs from root `edit`. Leave
	// out to follow root `edit`.
	Edit WorkspacePolicyRetrieveResponseConfigAreasDataModelEdit `json:"edit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Edit        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasDataModel) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyRetrieveResponseConfigAreasDataModel) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who may change this area, restating only what differs from root `edit`. Leave
// out to follow root `edit`.
type WorkspacePolicyRetrieveResponseConfigAreasDataModelEdit struct {
	// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
	// follow root `edit.agent`.
	Agent WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgent `json:"agent"`
	// API keys in this area. Leave out to inherit root API access. When set, its own
	// role limit applies instead of the root limit, so an `ALLOWED` access here needs
	// its own `role` (400 otherwise).
	API WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAPI `json:"api"`
	// Members changing this area in the app. Leave out to follow root `edit.ui`. When
	// set, its own role limit applies instead of the root limit, so an `ALLOWED`
	// access here needs its own `role` (400 otherwise).
	Ui WorkspacePolicyRetrieveResponseConfigAreasDataModelEditUi `json:"ui"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Agent       respjson.Field
		API         respjson.Field
		Ui          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasDataModelEdit) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyRetrieveResponseConfigAreasDataModelEdit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
// follow root `edit.agent`.
type WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgent struct {
	// Channel statuses in this area take precedence over the area agent status, then
	// root channel status, then root agent status. The role limit comes from the first
	// of them, in the same order, that sets a status; a role set without a status on
	// the way only narrows it.
	Channels WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannels `json:"channels"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentRole `json:"role"`
	// Leave out to follow root `edit.agent`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Channels    respjson.Field
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgent) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Channel statuses in this area take precedence over the area agent status, then
// root channel status, then root agent status. The role limit comes from the first
// of them, in the same order, that sets a status; a role set without a status on
// the way only narrows it.
type WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannels struct {
	// Automations.
	Automation WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsAutomation `json:"automation"`
	// The Lightfield agent over iMessage.
	Imessage WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsImessage `json:"imessage"`
	// Outside AI tools connected over MCP.
	Mcp WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsMcp `json:"mcp"`
	// The Lightfield agent in Slack.
	Slack WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsSlack `json:"slack"`
	// The Lightfield agent in Telegram.
	Telegram WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsTelegram `json:"telegram"`
	// Lightfield chat in the web app.
	Web WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsWeb `json:"web"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Automation  respjson.Field
		Imessage    respjson.Field
		Mcp         respjson.Field
		Slack       respjson.Field
		Telegram    respjson.Field
		Web         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannels) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannels) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Automations.
type WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsAutomation struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsAutomationRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsAutomation) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsAutomation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsAutomationRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsAutomationRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsAutomationRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent over iMessage.
type WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsImessage struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsImessageRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsImessage) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsImessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsImessageRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsImessageRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsImessageRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Outside AI tools connected over MCP.
type WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsMcp struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsMcpRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsMcp) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsMcp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsMcpRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsMcpRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsMcpRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Slack.
type WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsSlack struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsSlackRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsSlack) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsSlack) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsSlackRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsSlackRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsSlackRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Telegram.
type WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsTelegram struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsTelegramRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsTelegram) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsTelegram) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsTelegramRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsTelegramRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsTelegramRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield chat in the web app.
type WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsWeb struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsWebRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsWeb) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsWeb) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsWebRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsWebRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentChannelsWebRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAgentRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// API keys in this area. Leave out to inherit root API access. When set, its own
// role limit applies instead of the root limit, so an `ALLOWED` access here needs
// its own `role` (400 otherwise).
type WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAPI struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAPIRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAPI) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAPI) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAPIRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAPIRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasDataModelEditAPIRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Members changing this area in the app. Leave out to follow root `edit.ui`. When
// set, its own role limit applies instead of the root limit, so an `ALLOWED`
// access here needs its own `role` (400 otherwise).
type WorkspacePolicyRetrieveResponseConfigAreasDataModelEditUi struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyRetrieveResponseConfigAreasDataModelEditUiRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasDataModelEditUi) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasDataModelEditUi) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyRetrieveResponseConfigAreasDataModelEditUiRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseConfigAreasDataModelEditUiRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyRetrieveResponseConfigAreasDataModelEditUiRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WorkspacePolicyRetrieveResponseUpdatedByUnion contains all possible properties
// and values from [WorkspacePolicyRetrieveResponseUpdatedByObject],
// [WorkspacePolicyRetrieveResponseUpdatedByObject2],
// [WorkspacePolicyRetrieveResponseUpdatedByKind].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type WorkspacePolicyRetrieveResponseUpdatedByUnion struct {
	// This field is from variant [WorkspacePolicyRetrieveResponseUpdatedByObject].
	KeyHint  string `json:"keyHint"`
	Kind     string `json:"kind"`
	MemberID string `json:"memberId"`
	JSON     struct {
		KeyHint  respjson.Field
		Kind     respjson.Field
		MemberID respjson.Field
		raw      string
	} `json:"-"`
}

func (u WorkspacePolicyRetrieveResponseUpdatedByUnion) AsWorkspacePolicyRetrieveResponseUpdatedByObject() (v WorkspacePolicyRetrieveResponseUpdatedByObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WorkspacePolicyRetrieveResponseUpdatedByUnion) AsWorkspacePolicyRetrieveResponseUpdatedByObject2() (v WorkspacePolicyRetrieveResponseUpdatedByObject2) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WorkspacePolicyRetrieveResponseUpdatedByUnion) AsWorkspacePolicyRetrieveResponseUpdatedByKind() (v WorkspacePolicyRetrieveResponseUpdatedByKind) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u WorkspacePolicyRetrieveResponseUpdatedByUnion) RawJSON() string { return u.JSON.raw }

func (r *WorkspacePolicyRetrieveResponseUpdatedByUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyRetrieveResponseUpdatedByObject struct {
	// The API key’s hint; null when unknown, such as after the key was deleted.
	KeyHint string `json:"keyHint" api:"required"`
	// Any of "apiKey".
	Kind string `json:"kind" api:"required"`
	// For a member’s own API key, the member ID with a mem\_ prefix; null for a
	// workspace key or when unknown, such as after they left the workspace.
	MemberID string `json:"memberId" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		KeyHint     respjson.Field
		Kind        respjson.Field
		MemberID    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseUpdatedByObject) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyRetrieveResponseUpdatedByObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyRetrieveResponseUpdatedByObject2 struct {
	// A member in the app.
	//
	// Any of "member".
	Kind string `json:"kind" api:"required"`
	// The member ID with a mem\_ prefix; null when unknown, such as after they left
	// the workspace.
	MemberID string `json:"memberId" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Kind        respjson.Field
		MemberID    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseUpdatedByObject2) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyRetrieveResponseUpdatedByObject2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyRetrieveResponseUpdatedByKind struct {
	// Anything else.
	//
	// Any of "system".
	Kind string `json:"kind" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Kind        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyRetrieveResponseUpdatedByKind) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyRetrieveResponseUpdatedByKind) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyUpdateResponse struct {
	// The config lock: which access may change the workspace’s configuration. With
	// none stored, every access is `ALLOWED` to owners and admins
	// (`role.limit: ADMIN`).
	Config WorkspacePolicyUpdateResponseConfig `json:"config" api:"required"`
	// A JSON Patch (RFC 6902) from the policies before this request to the ones
	// returned. Empty when they already matched; nothing was written.
	Diff []WorkspacePolicyUpdateResponseDiffUnion `json:"diff" api:"required"`
	// When the policies last changed (ISO 8601); null if never set.
	UpdatedAt string `json:"updatedAt" api:"required"`
	// Who made the change.
	UpdatedBy WorkspacePolicyUpdateResponseUpdatedByUnion `json:"updatedBy" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Config      respjson.Field
		Diff        respjson.Field
		UpdatedAt   respjson.Field
		UpdatedBy   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The config lock: which access may change the workspace’s configuration. With
// none stored, every access is `ALLOWED` to owners and admins
// (`role.limit: ADMIN`).
type WorkspacePolicyUpdateResponseConfig struct {
	// Who may change configuration. Every access is required. Covers all configuration
	// the API can change: data model (objects, fields, relationships, pipelines,
	// validation rules, permissions), automations (except a member’s own personal
	// automations, created or edited through their Assistant) and connected account
	// settings.
	Edit WorkspacePolicyUpdateResponseConfigEdit `json:"edit" api:"required"`
	// Overrides of root `edit` for one area of configuration. An area left out, or set
	// to `{}`, follows root `edit`; an access an area leaves out follows the same
	// access in root `edit`. `connectedAccounts.edit`, `connections.edit` are stored
	// and returned but not enforced yet.
	Areas WorkspacePolicyUpdateResponseConfigAreas `json:"areas"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Edit        respjson.Field
		Areas       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfig) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who may change configuration. Every access is required. Covers all configuration
// the API can change: data model (objects, fields, relationships, pipelines,
// validation rules, permissions), automations (except a member’s own personal
// automations, created or edited through their Assistant) and connected account
// settings.
type WorkspacePolicyUpdateResponseConfigEdit struct {
	// Lightfield agents, automations and outside AI tools over MCP. Limits use the
	// workspace role of the member they act for; a run without a member passes only
	// when there is no role limit.
	Agent WorkspacePolicyUpdateResponseConfigEditAgent `json:"agent" api:"required"`
	// API keys, including the SDKs. User keys use their member’s current role.
	// Workspace keys use their creator’s current role, capped at creation; a pre-cap
	// key cannot pass a role limit.
	API WorkspacePolicyUpdateResponseConfigEditAPI `json:"api" api:"required"`
	// Members changing configuration in the Lightfield app. `BLOCKED` refuses every
	// member, owners included; the owner can still change this lock in the app.
	Ui WorkspacePolicyUpdateResponseConfigEditUi `json:"ui" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Agent       respjson.Field
		API         respjson.Field
		Ui          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigEdit) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseConfigEdit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield agents, automations and outside AI tools over MCP. Limits use the
// workspace role of the member they act for; a run without a member passes only
// when there is no role limit.
type WorkspacePolicyUpdateResponseConfigEditAgent struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Exceptions to `agent.status`, by channel. A channel with no status inherits it.
	// A channel that sets a status uses its own role limit instead of the agent’s, so
	// an `ALLOWED` channel needs its own `role` (400 otherwise); a role alone only
	// narrows the agent’s.
	Channels WorkspacePolicyUpdateResponseConfigEditAgentChannels `json:"channels"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigEditAgentRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Channels    respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigEditAgent) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseConfigEditAgent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Exceptions to `agent.status`, by channel. A channel with no status inherits it.
// A channel that sets a status uses its own role limit instead of the agent’s, so
// an `ALLOWED` channel needs its own `role` (400 otherwise); a role alone only
// narrows the agent’s.
type WorkspacePolicyUpdateResponseConfigEditAgentChannels struct {
	// Automations.
	Automation WorkspacePolicyUpdateResponseConfigEditAgentChannelsAutomation `json:"automation"`
	// The Lightfield agent over iMessage.
	Imessage WorkspacePolicyUpdateResponseConfigEditAgentChannelsImessage `json:"imessage"`
	// Outside AI tools connected over MCP.
	Mcp WorkspacePolicyUpdateResponseConfigEditAgentChannelsMcp `json:"mcp"`
	// The Lightfield agent in Slack.
	Slack WorkspacePolicyUpdateResponseConfigEditAgentChannelsSlack `json:"slack"`
	// The Lightfield agent in Telegram.
	Telegram WorkspacePolicyUpdateResponseConfigEditAgentChannelsTelegram `json:"telegram"`
	// Lightfield chat in the web app.
	Web WorkspacePolicyUpdateResponseConfigEditAgentChannelsWeb `json:"web"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Automation  respjson.Field
		Imessage    respjson.Field
		Mcp         respjson.Field
		Slack       respjson.Field
		Telegram    respjson.Field
		Web         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigEditAgentChannels) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseConfigEditAgentChannels) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Automations.
type WorkspacePolicyUpdateResponseConfigEditAgentChannelsAutomation struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigEditAgentChannelsAutomationRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigEditAgentChannelsAutomation) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigEditAgentChannelsAutomation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigEditAgentChannelsAutomationRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigEditAgentChannelsAutomationRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigEditAgentChannelsAutomationRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent over iMessage.
type WorkspacePolicyUpdateResponseConfigEditAgentChannelsImessage struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigEditAgentChannelsImessageRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigEditAgentChannelsImessage) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigEditAgentChannelsImessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigEditAgentChannelsImessageRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigEditAgentChannelsImessageRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigEditAgentChannelsImessageRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Outside AI tools connected over MCP.
type WorkspacePolicyUpdateResponseConfigEditAgentChannelsMcp struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigEditAgentChannelsMcpRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigEditAgentChannelsMcp) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseConfigEditAgentChannelsMcp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigEditAgentChannelsMcpRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigEditAgentChannelsMcpRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigEditAgentChannelsMcpRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Slack.
type WorkspacePolicyUpdateResponseConfigEditAgentChannelsSlack struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigEditAgentChannelsSlackRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigEditAgentChannelsSlack) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigEditAgentChannelsSlack) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigEditAgentChannelsSlackRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigEditAgentChannelsSlackRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigEditAgentChannelsSlackRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Telegram.
type WorkspacePolicyUpdateResponseConfigEditAgentChannelsTelegram struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigEditAgentChannelsTelegramRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigEditAgentChannelsTelegram) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigEditAgentChannelsTelegram) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigEditAgentChannelsTelegramRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigEditAgentChannelsTelegramRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigEditAgentChannelsTelegramRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield chat in the web app.
type WorkspacePolicyUpdateResponseConfigEditAgentChannelsWeb struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigEditAgentChannelsWebRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigEditAgentChannelsWeb) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseConfigEditAgentChannelsWeb) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigEditAgentChannelsWebRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigEditAgentChannelsWebRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigEditAgentChannelsWebRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigEditAgentRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigEditAgentRole) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseConfigEditAgentRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// API keys, including the SDKs. User keys use their member’s current role.
// Workspace keys use their creator’s current role, capped at creation; a pre-cap
// key cannot pass a role limit.
type WorkspacePolicyUpdateResponseConfigEditAPI struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigEditAPIRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigEditAPI) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseConfigEditAPI) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigEditAPIRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigEditAPIRole) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseConfigEditAPIRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Members changing configuration in the Lightfield app. `BLOCKED` refuses every
// member, owners included; the owner can still change this lock in the app.
type WorkspacePolicyUpdateResponseConfigEditUi struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigEditUiRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigEditUi) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseConfigEditUi) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigEditUiRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigEditUiRole) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseConfigEditUiRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Overrides of root `edit` for one area of configuration. An area left out, or set
// to `{}`, follows root `edit`; an access an area leaves out follows the same
// access in root `edit`. `connectedAccounts.edit`, `connections.edit` are stored
// and returned but not enforced yet.
type WorkspacePolicyUpdateResponseConfigAreas struct {
	// Automations. A member’s own personal automations aren’t covered when they create
	// or edit them through their Assistant; edits from the app are.
	Automations WorkspacePolicyUpdateResponseConfigAreasAutomations `json:"automations"`
	// Connected accounts: the starting value and limit of members’ mail and calendar
	// settings.
	ConnectedAccounts WorkspacePolicyUpdateResponseConfigAreasConnectedAccounts `json:"connectedAccounts"`
	// Connections: which MCP servers members may install and use.
	Connections WorkspacePolicyUpdateResponseConfigAreasConnections `json:"connections"`
	// Data model: objects, fields, relationships, pipelines, validation rules and
	// permissions (groups and object-level rules).
	DataModel WorkspacePolicyUpdateResponseConfigAreasDataModel `json:"dataModel"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Automations       respjson.Field
		ConnectedAccounts respjson.Field
		Connections       respjson.Field
		DataModel         respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreas) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseConfigAreas) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Automations. A member’s own personal automations aren’t covered when they create
// or edit them through their Assistant; edits from the app are.
type WorkspacePolicyUpdateResponseConfigAreasAutomations struct {
	// Who may change this area, restating only what differs from root `edit`. Leave
	// out to follow root `edit`.
	Edit WorkspacePolicyUpdateResponseConfigAreasAutomationsEdit `json:"edit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Edit        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasAutomations) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseConfigAreasAutomations) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who may change this area, restating only what differs from root `edit`. Leave
// out to follow root `edit`.
type WorkspacePolicyUpdateResponseConfigAreasAutomationsEdit struct {
	// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
	// follow root `edit.agent`.
	Agent WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgent `json:"agent"`
	// API keys in this area. Leave out to inherit root API access. When set, its own
	// role limit applies instead of the root limit, so an `ALLOWED` access here needs
	// its own `role` (400 otherwise).
	API WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAPI `json:"api"`
	// Members changing this area in the app. Leave out to follow root `edit.ui`. When
	// set, its own role limit applies instead of the root limit, so an `ALLOWED`
	// access here needs its own `role` (400 otherwise).
	Ui WorkspacePolicyUpdateResponseConfigAreasAutomationsEditUi `json:"ui"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Agent       respjson.Field
		API         respjson.Field
		Ui          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasAutomationsEdit) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseConfigAreasAutomationsEdit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
// follow root `edit.agent`.
type WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgent struct {
	// Channel statuses in this area take precedence over the area agent status, then
	// root channel status, then root agent status. The role limit comes from the first
	// of them, in the same order, that sets a status; a role set without a status on
	// the way only narrows it.
	Channels WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannels `json:"channels"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentRole `json:"role"`
	// Leave out to follow root `edit.agent`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Channels    respjson.Field
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgent) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Channel statuses in this area take precedence over the area agent status, then
// root channel status, then root agent status. The role limit comes from the first
// of them, in the same order, that sets a status; a role set without a status on
// the way only narrows it.
type WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannels struct {
	// Automations.
	Automation WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsAutomation `json:"automation"`
	// The Lightfield agent over iMessage.
	Imessage WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsImessage `json:"imessage"`
	// Outside AI tools connected over MCP.
	Mcp WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsMcp `json:"mcp"`
	// The Lightfield agent in Slack.
	Slack WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsSlack `json:"slack"`
	// The Lightfield agent in Telegram.
	Telegram WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsTelegram `json:"telegram"`
	// Lightfield chat in the web app.
	Web WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsWeb `json:"web"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Automation  respjson.Field
		Imessage    respjson.Field
		Mcp         respjson.Field
		Slack       respjson.Field
		Telegram    respjson.Field
		Web         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannels) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannels) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Automations.
type WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsAutomation struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsAutomationRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsAutomation) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsAutomation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsAutomationRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsAutomationRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsAutomationRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent over iMessage.
type WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsImessage struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsImessageRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsImessage) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsImessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsImessageRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsImessageRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsImessageRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Outside AI tools connected over MCP.
type WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsMcp struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsMcpRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsMcp) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsMcp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsMcpRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsMcpRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsMcpRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Slack.
type WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsSlack struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsSlackRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsSlack) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsSlack) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsSlackRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsSlackRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsSlackRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Telegram.
type WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsTelegram struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsTelegramRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsTelegram) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsTelegram) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsTelegramRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsTelegramRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsTelegramRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield chat in the web app.
type WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsWeb struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsWebRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsWeb) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsWeb) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsWebRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsWebRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentChannelsWebRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAgentRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// API keys in this area. Leave out to inherit root API access. When set, its own
// role limit applies instead of the root limit, so an `ALLOWED` access here needs
// its own `role` (400 otherwise).
type WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAPI struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAPIRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAPI) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAPI) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAPIRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAPIRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasAutomationsEditAPIRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Members changing this area in the app. Leave out to follow root `edit.ui`. When
// set, its own role limit applies instead of the root limit, so an `ALLOWED`
// access here needs its own `role` (400 otherwise).
type WorkspacePolicyUpdateResponseConfigAreasAutomationsEditUi struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigAreasAutomationsEditUiRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasAutomationsEditUi) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasAutomationsEditUi) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigAreasAutomationsEditUiRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasAutomationsEditUiRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasAutomationsEditUiRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Connected accounts: the starting value and limit of members’ mail and calendar
// settings.
type WorkspacePolicyUpdateResponseConfigAreasConnectedAccounts struct {
	// Who may change this area, restating only what differs from root `edit`. Leave
	// out to follow root `edit`.
	Edit WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEdit `json:"edit"`
	// Bounds on members’ own connected account settings, by setting. A setting left
	// out has no limit and starts at the product default.
	Settings WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsSettings `json:"settings"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Edit        respjson.Field
		Settings    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectedAccounts) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectedAccounts) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who may change this area, restating only what differs from root `edit`. Leave
// out to follow root `edit`.
type WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEdit struct {
	// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
	// follow root `edit.agent`.
	Agent WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgent `json:"agent"`
	// API keys in this area. Leave out to inherit root API access. When set, its own
	// role limit applies instead of the root limit, so an `ALLOWED` access here needs
	// its own `role` (400 otherwise).
	API WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAPI `json:"api"`
	// Members changing this area in the app. Leave out to follow root `edit.ui`. When
	// set, its own role limit applies instead of the root limit, so an `ALLOWED`
	// access here needs its own `role` (400 otherwise).
	Ui WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditUi `json:"ui"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Agent       respjson.Field
		API         respjson.Field
		Ui          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEdit) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEdit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
// follow root `edit.agent`.
type WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgent struct {
	// Channel statuses in this area take precedence over the area agent status, then
	// root channel status, then root agent status. The role limit comes from the first
	// of them, in the same order, that sets a status; a role set without a status on
	// the way only narrows it.
	Channels WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannels `json:"channels"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentRole `json:"role"`
	// Leave out to follow root `edit.agent`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Channels    respjson.Field
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgent) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Channel statuses in this area take precedence over the area agent status, then
// root channel status, then root agent status. The role limit comes from the first
// of them, in the same order, that sets a status; a role set without a status on
// the way only narrows it.
type WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannels struct {
	// Automations.
	Automation WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsAutomation `json:"automation"`
	// The Lightfield agent over iMessage.
	Imessage WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsImessage `json:"imessage"`
	// Outside AI tools connected over MCP.
	Mcp WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsMcp `json:"mcp"`
	// The Lightfield agent in Slack.
	Slack WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsSlack `json:"slack"`
	// The Lightfield agent in Telegram.
	Telegram WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsTelegram `json:"telegram"`
	// Lightfield chat in the web app.
	Web WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsWeb `json:"web"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Automation  respjson.Field
		Imessage    respjson.Field
		Mcp         respjson.Field
		Slack       respjson.Field
		Telegram    respjson.Field
		Web         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannels) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannels) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Automations.
type WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsAutomation struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsAutomationRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsAutomation) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsAutomation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsAutomationRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsAutomationRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsAutomationRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent over iMessage.
type WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsImessage struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsImessageRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsImessage) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsImessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsImessageRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsImessageRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsImessageRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Outside AI tools connected over MCP.
type WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsMcp struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsMcpRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsMcp) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsMcp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsMcpRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsMcpRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsMcpRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Slack.
type WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsSlack struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsSlackRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsSlack) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsSlack) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsSlackRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsSlackRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsSlackRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Telegram.
type WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsTelegram struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsTelegramRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsTelegram) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsTelegram) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsTelegramRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsTelegramRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsTelegramRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield chat in the web app.
type WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsWeb struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsWebRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsWeb) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsWeb) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsWebRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsWebRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentChannelsWebRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAgentRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// API keys in this area. Leave out to inherit root API access. When set, its own
// role limit applies instead of the root limit, so an `ALLOWED` access here needs
// its own `role` (400 otherwise).
type WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAPI struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAPIRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAPI) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAPI) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAPIRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAPIRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditAPIRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Members changing this area in the app. Leave out to follow root `edit.ui`. When
// set, its own role limit applies instead of the root limit, so an `ALLOWED`
// access here needs its own `role` (400 otherwise).
type WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditUi struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditUiRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditUi) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditUi) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditUiRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditUiRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsEditUiRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Bounds on members’ own connected account settings, by setting. A setting left
// out has no limit and starts at the product default.
type WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsSettings struct {
	// Whether mail and meetings create account and contact records or suggest them for
	// review.
	AccountContactRecordCreationAction WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsSettingsAccountContactRecordCreationAction `json:"accountContactRecordCreationAction"`
	// Whether mail and meetings create account records. Send the same `limit` and
	// `defaultValue` for `accountRecordCreation` and `contactRecordCreation` (400
	// otherwise): the app sets both with one control.
	AccountRecordCreation WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsSettingsAccountRecordCreation `json:"accountRecordCreation"`
	// How many months of past mail and meetings to sync when an account connects, and
	// how far back a member may extend it.
	BackfillMonths WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsSettingsBackfillMonths `json:"backfillMonths"`
	// Whether mail and meetings create contact records. Send the same `limit` and
	// `defaultValue` for `accountRecordCreation` and `contactRecordCreation` (400
	// otherwise): the app sets both with one control.
	ContactRecordCreation WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsSettingsContactRecordCreation `json:"contactRecordCreation"`
	// Default visibility of synced mail and meetings. `SELECTED` (Inherit record
	// access) is accepted only where Access control is on for mail and meetings (400
	// otherwise).
	DefaultInteractionPrivacySettings WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsSettingsDefaultInteractionPrivacySettings `json:"defaultInteractionPrivacySettings"`
	// Whether meetings with only internal teammates are synced.
	IncludeInternalMeetings WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsSettingsIncludeInternalMeetings `json:"includeInternalMeetings"`
	// Whether mail and meetings from public email domains are synced.
	SalesInteractionDomains WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsSettingsSalesInteractionDomains `json:"salesInteractionDomains"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AccountContactRecordCreationAction respjson.Field
		AccountRecordCreation              respjson.Field
		BackfillMonths                     respjson.Field
		ContactRecordCreation              respjson.Field
		DefaultInteractionPrivacySettings  respjson.Field
		IncludeInternalMeetings            respjson.Field
		SalesInteractionDomains            respjson.Field
		ExtraFields                        map[string]respjson.Field
		raw                                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsSettings) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether mail and meetings create account and contact records or suggest them for
// review.
type WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsSettingsAccountContactRecordCreationAction struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start at `CREATE`; sync still applies `limit`.
	//
	// Any of "SUGGEST", "CREATE".
	DefaultValue string `json:"defaultValue"`
	// The loosest value any account in the workspace acts on. Leave out for no limit.
	// Applies to every account when mail and meetings sync, including accounts already
	// above it.
	//
	// Any of "SUGGEST", "CREATE".
	Limit string `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsSettingsAccountContactRecordCreationAction) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsSettingsAccountContactRecordCreationAction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether mail and meetings create account records. Send the same `limit` and
// `defaultValue` for `accountRecordCreation` and `contactRecordCreation` (400
// otherwise): the app sets both with one control.
type WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsSettingsAccountRecordCreation struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app, `SELECTIVE`,
	// lowered to `limit` when `limit` is stricter. Existing accounts above `limit` act
	// as this value too, or as `limit` when it is left out.
	//
	// Any of "OFF", "BIDIRECTIONAL", "SELECTIVE", "AUTO".
	DefaultValue string `json:"defaultValue"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	//
	// Any of "OFF", "BIDIRECTIONAL", "SELECTIVE", "AUTO".
	Limit string `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsSettingsAccountRecordCreation) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsSettingsAccountRecordCreation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How many months of past mail and meetings to sync when an account connects, and
// how far back a member may extend it.
type WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsSettingsBackfillMonths struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app, `1`, lowered
	// to `limit` when `limit` is stricter. Existing accounts above `limit` act as this
	// value too, or as `limit` when it is left out.
	DefaultValue int64 `json:"defaultValue"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	Limit int64 `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsSettingsBackfillMonths) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsSettingsBackfillMonths) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether mail and meetings create contact records. Send the same `limit` and
// `defaultValue` for `accountRecordCreation` and `contactRecordCreation` (400
// otherwise): the app sets both with one control.
type WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsSettingsContactRecordCreation struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app, `SELECTIVE`,
	// lowered to `limit` when `limit` is stricter. Existing accounts above `limit` act
	// as this value too, or as `limit` when it is left out.
	//
	// Any of "OFF", "BIDIRECTIONAL", "SELECTIVE", "AUTO".
	DefaultValue string `json:"defaultValue"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	//
	// Any of "OFF", "BIDIRECTIONAL", "SELECTIVE", "AUTO".
	Limit string `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsSettingsContactRecordCreation) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsSettingsContactRecordCreation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Default visibility of synced mail and meetings. `SELECTED` (Inherit record
// access) is accepted only where Access control is on for mail and meetings (400
// otherwise).
type WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsSettingsDefaultInteractionPrivacySettings struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app, `FULL`,
	// lowered to `limit` when `limit` is stricter. Existing accounts above `limit` act
	// as this value too, or as `limit` when it is left out.
	//
	// Any of "METADATA", "SELECTED", "FULL".
	DefaultValue string `json:"defaultValue"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	//
	// Any of "METADATA", "SELECTED", "FULL".
	Limit string `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsSettingsDefaultInteractionPrivacySettings) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsSettingsDefaultInteractionPrivacySettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether meetings with only internal teammates are synced.
type WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsSettingsIncludeInternalMeetings struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app, `false`,
	// lowered to `limit` when `limit` is stricter. Existing accounts above `limit` act
	// as this value too, or as `limit` when it is left out.
	DefaultValue bool `json:"defaultValue"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	Limit bool `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsSettingsIncludeInternalMeetings) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsSettingsIncludeInternalMeetings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether mail and meetings from public email domains are synced.
type WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsSettingsSalesInteractionDomains struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app,
	// `NON_PUBLIC_ONLY` (not the setting’s stored default, `NON_PUBLIC_AND_PUBLIC`),
	// lowered to `limit` when `limit` is stricter. Existing accounts above `limit` act
	// as this value too, or as `limit` when it is left out.
	//
	// Any of "NON_PUBLIC_ONLY", "NON_PUBLIC_AND_PUBLIC".
	DefaultValue string `json:"defaultValue"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	//
	// Any of "NON_PUBLIC_ONLY", "NON_PUBLIC_AND_PUBLIC".
	Limit string `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsSettingsSalesInteractionDomains) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectedAccountsSettingsSalesInteractionDomains) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Connections: which MCP servers members may install and use.
type WorkspacePolicyUpdateResponseConfigAreasConnections struct {
	// Who may change this area, restating only what differs from root `edit`. Leave
	// out to follow root `edit`.
	Edit WorkspacePolicyUpdateResponseConfigAreasConnectionsEdit `json:"edit"`
	// What members may connect and use, by setting.
	Settings WorkspacePolicyUpdateResponseConfigAreasConnectionsSettings `json:"settings"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Edit        respjson.Field
		Settings    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnections) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseConfigAreasConnections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who may change this area, restating only what differs from root `edit`. Leave
// out to follow root `edit`.
type WorkspacePolicyUpdateResponseConfigAreasConnectionsEdit struct {
	// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
	// follow root `edit.agent`.
	Agent WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgent `json:"agent"`
	// API keys in this area. Leave out to inherit root API access. When set, its own
	// role limit applies instead of the root limit, so an `ALLOWED` access here needs
	// its own `role` (400 otherwise).
	API WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAPI `json:"api"`
	// Members changing this area in the app. Leave out to follow root `edit.ui`. When
	// set, its own role limit applies instead of the root limit, so an `ALLOWED`
	// access here needs its own `role` (400 otherwise).
	Ui WorkspacePolicyUpdateResponseConfigAreasConnectionsEditUi `json:"ui"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Agent       respjson.Field
		API         respjson.Field
		Ui          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectionsEdit) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectionsEdit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
// follow root `edit.agent`.
type WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgent struct {
	// Channel statuses in this area take precedence over the area agent status, then
	// root channel status, then root agent status. The role limit comes from the first
	// of them, in the same order, that sets a status; a role set without a status on
	// the way only narrows it.
	Channels WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannels `json:"channels"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentRole `json:"role"`
	// Leave out to follow root `edit.agent`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Channels    respjson.Field
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgent) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Channel statuses in this area take precedence over the area agent status, then
// root channel status, then root agent status. The role limit comes from the first
// of them, in the same order, that sets a status; a role set without a status on
// the way only narrows it.
type WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannels struct {
	// Automations.
	Automation WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsAutomation `json:"automation"`
	// The Lightfield agent over iMessage.
	Imessage WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsImessage `json:"imessage"`
	// Outside AI tools connected over MCP.
	Mcp WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsMcp `json:"mcp"`
	// The Lightfield agent in Slack.
	Slack WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsSlack `json:"slack"`
	// The Lightfield agent in Telegram.
	Telegram WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsTelegram `json:"telegram"`
	// Lightfield chat in the web app.
	Web WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsWeb `json:"web"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Automation  respjson.Field
		Imessage    respjson.Field
		Mcp         respjson.Field
		Slack       respjson.Field
		Telegram    respjson.Field
		Web         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannels) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannels) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Automations.
type WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsAutomation struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsAutomationRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsAutomation) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsAutomation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsAutomationRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsAutomationRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsAutomationRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent over iMessage.
type WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsImessage struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsImessageRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsImessage) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsImessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsImessageRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsImessageRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsImessageRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Outside AI tools connected over MCP.
type WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsMcp struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsMcpRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsMcp) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsMcp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsMcpRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsMcpRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsMcpRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Slack.
type WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsSlack struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsSlackRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsSlack) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsSlack) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsSlackRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsSlackRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsSlackRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Telegram.
type WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsTelegram struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsTelegramRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsTelegram) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsTelegram) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsTelegramRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsTelegramRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsTelegramRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield chat in the web app.
type WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsWeb struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsWebRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsWeb) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsWeb) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsWebRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsWebRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentChannelsWebRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAgentRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// API keys in this area. Leave out to inherit root API access. When set, its own
// role limit applies instead of the root limit, so an `ALLOWED` access here needs
// its own `role` (400 otherwise).
type WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAPI struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAPIRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAPI) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAPI) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAPIRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAPIRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectionsEditAPIRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Members changing this area in the app. Leave out to follow root `edit.ui`. When
// set, its own role limit applies instead of the root limit, so an `ALLOWED`
// access here needs its own `role` (400 otherwise).
type WorkspacePolicyUpdateResponseConfigAreasConnectionsEditUi struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigAreasConnectionsEditUiRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectionsEditUi) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectionsEditUi) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigAreasConnectionsEditUiRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectionsEditUiRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectionsEditUiRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// What members may connect and use, by setting.
type WorkspacePolicyUpdateResponseConfigAreasConnectionsSettings struct {
	// Which MCP servers members may install and use. Leave out to allow every MCP
	// server. Checked when a member installs a catalog connector, when an admin adds a
	// custom MCP server, when a member connects to one, and each time chat or an
	// automation uses a connection, so blocking a server also stops connections made
	// before.
	Mcp WorkspacePolicyUpdateResponseConfigAreasConnectionsSettingsMcp `json:"mcp"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Mcp         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectionsSettings) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectionsSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Which MCP servers members may install and use. Leave out to allow every MCP
// server. Checked when a member installs a catalog connector, when an admin adds a
// custom MCP server, when a member connects to one, and each time chat or an
// automation uses a connection, so blocking a server also stops connections made
// before.
type WorkspacePolicyUpdateResponseConfigAreasConnectionsSettingsMcp struct {
	// Lightfield’s built-in connector catalog.
	Catalog WorkspacePolicyUpdateResponseConfigAreasConnectionsSettingsMcpCatalog `json:"catalog"`
	// MCP servers added by URL, including admin-defined connectors.
	Custom WorkspacePolicyUpdateResponseConfigAreasConnectionsSettingsMcpCustom `json:"custom"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Catalog     respjson.Field
		Custom      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectionsSettingsMcp) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectionsSettingsMcp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield’s built-in connector catalog.
type WorkspacePolicyUpdateResponseConfigAreasConnectionsSettingsMcpCatalog struct {
	// Exceptions by connector id, e.g. `LINEAR`. A connector not listed follows
	// `catalog.status`.
	Servers map[string]WorkspacePolicyUpdateResponseConfigAreasConnectionsSettingsMcpCatalogServer `json:"servers"`
	// The default for catalog connectors: `BLOCKED` makes `servers` an allowlist,
	// `ALLOWED` a blocklist. Leave out for `ALLOWED`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Servers     respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectionsSettingsMcpCatalog) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectionsSettingsMcpCatalog) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyUpdateResponseConfigAreasConnectionsSettingsMcpCatalogServer struct {
	// Leave out to follow its group.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectionsSettingsMcpCatalogServer) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectionsSettingsMcpCatalogServer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// MCP servers added by URL, including admin-defined connectors.
type WorkspacePolicyUpdateResponseConfigAreasConnectionsSettingsMcpCustom struct {
	// Exceptions by lowercase hostname, e.g. `mcp.example.com`. A host not listed
	// follows `custom.status`. An entry matches the hostname in the server URL, not
	// the server behind it, so blocking a host doesn’t block another name or IP
	// address for the same server; to control which servers members reach, set
	// `custom.status` to `BLOCKED` and list the allowed hosts.
	Servers map[string]WorkspacePolicyUpdateResponseConfigAreasConnectionsSettingsMcpCustomServer `json:"servers"`
	// The default for custom MCP servers: `BLOCKED` makes `servers` an allowlist,
	// `ALLOWED` a blocklist. Leave out for `ALLOWED`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Servers     respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectionsSettingsMcpCustom) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectionsSettingsMcpCustom) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyUpdateResponseConfigAreasConnectionsSettingsMcpCustomServer struct {
	// Leave out to follow its group.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasConnectionsSettingsMcpCustomServer) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasConnectionsSettingsMcpCustomServer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Data model: objects, fields, relationships, pipelines, validation rules and
// permissions (groups and object-level rules).
type WorkspacePolicyUpdateResponseConfigAreasDataModel struct {
	// Who may change this area, restating only what differs from root `edit`. Leave
	// out to follow root `edit`.
	Edit WorkspacePolicyUpdateResponseConfigAreasDataModelEdit `json:"edit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Edit        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasDataModel) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseConfigAreasDataModel) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who may change this area, restating only what differs from root `edit`. Leave
// out to follow root `edit`.
type WorkspacePolicyUpdateResponseConfigAreasDataModelEdit struct {
	// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
	// follow root `edit.agent`.
	Agent WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgent `json:"agent"`
	// API keys in this area. Leave out to inherit root API access. When set, its own
	// role limit applies instead of the root limit, so an `ALLOWED` access here needs
	// its own `role` (400 otherwise).
	API WorkspacePolicyUpdateResponseConfigAreasDataModelEditAPI `json:"api"`
	// Members changing this area in the app. Leave out to follow root `edit.ui`. When
	// set, its own role limit applies instead of the root limit, so an `ALLOWED`
	// access here needs its own `role` (400 otherwise).
	Ui WorkspacePolicyUpdateResponseConfigAreasDataModelEditUi `json:"ui"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Agent       respjson.Field
		API         respjson.Field
		Ui          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasDataModelEdit) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseConfigAreasDataModelEdit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
// follow root `edit.agent`.
type WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgent struct {
	// Channel statuses in this area take precedence over the area agent status, then
	// root channel status, then root agent status. The role limit comes from the first
	// of them, in the same order, that sets a status; a role set without a status on
	// the way only narrows it.
	Channels WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannels `json:"channels"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentRole `json:"role"`
	// Leave out to follow root `edit.agent`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Channels    respjson.Field
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgent) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Channel statuses in this area take precedence over the area agent status, then
// root channel status, then root agent status. The role limit comes from the first
// of them, in the same order, that sets a status; a role set without a status on
// the way only narrows it.
type WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannels struct {
	// Automations.
	Automation WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsAutomation `json:"automation"`
	// The Lightfield agent over iMessage.
	Imessage WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsImessage `json:"imessage"`
	// Outside AI tools connected over MCP.
	Mcp WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsMcp `json:"mcp"`
	// The Lightfield agent in Slack.
	Slack WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsSlack `json:"slack"`
	// The Lightfield agent in Telegram.
	Telegram WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsTelegram `json:"telegram"`
	// Lightfield chat in the web app.
	Web WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsWeb `json:"web"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Automation  respjson.Field
		Imessage    respjson.Field
		Mcp         respjson.Field
		Slack       respjson.Field
		Telegram    respjson.Field
		Web         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannels) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannels) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Automations.
type WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsAutomation struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsAutomationRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsAutomation) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsAutomation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsAutomationRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsAutomationRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsAutomationRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent over iMessage.
type WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsImessage struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsImessageRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsImessage) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsImessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsImessageRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsImessageRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsImessageRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Outside AI tools connected over MCP.
type WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsMcp struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsMcpRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsMcp) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsMcp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsMcpRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsMcpRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsMcpRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Slack.
type WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsSlack struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsSlackRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsSlack) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsSlack) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsSlackRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsSlackRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsSlackRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Telegram.
type WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsTelegram struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsTelegramRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsTelegram) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsTelegram) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsTelegramRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsTelegramRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsTelegramRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield chat in the web app.
type WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsWeb struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsWebRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsWeb) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsWeb) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsWebRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsWebRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentChannelsWebRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasDataModelEditAgentRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// API keys in this area. Leave out to inherit root API access. When set, its own
// role limit applies instead of the root limit, so an `ALLOWED` access here needs
// its own `role` (400 otherwise).
type WorkspacePolicyUpdateResponseConfigAreasDataModelEditAPI struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigAreasDataModelEditAPIRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasDataModelEditAPI) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseConfigAreasDataModelEditAPI) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigAreasDataModelEditAPIRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasDataModelEditAPIRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasDataModelEditAPIRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Members changing this area in the app. Leave out to follow root `edit.ui`. When
// set, its own role limit applies instead of the root limit, so an `ALLOWED`
// access here needs its own `role` (400 otherwise).
type WorkspacePolicyUpdateResponseConfigAreasDataModelEditUi struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseConfigAreasDataModelEditUiRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasDataModelEditUi) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseConfigAreasDataModelEditUi) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseConfigAreasDataModelEditUiRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseConfigAreasDataModelEditUiRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseConfigAreasDataModelEditUiRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WorkspacePolicyUpdateResponseDiffUnion contains all possible properties and
// values from [WorkspacePolicyUpdateResponseDiffObject],
// [WorkspacePolicyUpdateResponseDiffObject2].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type WorkspacePolicyUpdateResponseDiffUnion struct {
	Op   string `json:"op"`
	Path string `json:"path"`
	// This field is from variant [WorkspacePolicyUpdateResponseDiffObject].
	Value WorkspacePolicyUpdateResponseDiffObjectValueUnion `json:"value"`
	JSON  struct {
		Op    respjson.Field
		Path  respjson.Field
		Value respjson.Field
		raw   string
	} `json:"-"`
}

func (u WorkspacePolicyUpdateResponseDiffUnion) AsWorkspacePolicyUpdateResponseDiffObject() (v WorkspacePolicyUpdateResponseDiffObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WorkspacePolicyUpdateResponseDiffUnion) AsWorkspacePolicyUpdateResponseDiffObject2() (v WorkspacePolicyUpdateResponseDiffObject2) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u WorkspacePolicyUpdateResponseDiffUnion) RawJSON() string { return u.JSON.raw }

func (r *WorkspacePolicyUpdateResponseDiffUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyUpdateResponseDiffObject struct {
	// Any of "add", "replace".
	Op string `json:"op" api:"required"`
	// A JSON Pointer into the response body, e.g. `/config/edit/ui/status`.
	Path string `json:"path" api:"required"`
	// The new value: a status, a role limit, the `role` object, one channel’s
	// override, the whole `channels` object, a connected account setting’s value or
	// bound, part or all of the `mcp` setting, or part or all of `areas`.
	Value WorkspacePolicyUpdateResponseDiffObjectValueUnion `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Op          respjson.Field
		Path        respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObject) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseDiffObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WorkspacePolicyUpdateResponseDiffObjectValueUnion contains all possible
// properties and values from [WorkspacePolicyUpdateResponseDiffObjectValueString],
// [WorkspacePolicyUpdateResponseDiffObjectValueLimit],
// [WorkspacePolicyUpdateResponseDiffObjectValueObject],
// [WorkspacePolicyUpdateResponseDiffObjectValueObject2],
// [WorkspacePolicyUpdateResponseDiffObjectValueObject3],
// [WorkspacePolicyUpdateResponseDiffObjectValueObject4],
// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyArea],
// [WorkspacePolicyUpdateResponseDiffObjectValueObject5],
// [WorkspacePolicyUpdateResponseDiffObjectValueObject6],
// [WorkspacePolicyUpdateResponseDiffObjectValueObject7], [bool],
// [WorkspacePolicyUpdateResponseDiffObjectValueObject8], [int64],
// [WorkspacePolicyUpdateResponseDiffObjectValueObject9],
// [WorkspacePolicyUpdateResponseDiffObjectValueObject10],
// [WorkspacePolicyUpdateResponseDiffObjectValueObject11],
// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsArea],
// [WorkspacePolicyUpdateResponseDiffObjectValueStatus],
// [map[string]WorkspacePolicyUpdateResponseDiffObjectValueMapItem],
// [WorkspacePolicyUpdateResponseDiffObjectValueObject12],
// [WorkspacePolicyUpdateResponseDiffObjectValueObject13],
// [WorkspacePolicyUpdateResponseDiffObjectValueObject14],
// [WorkspacePolicyUpdateResponseDiffObjectValueMcp],
// [WorkspacePolicyUpdateResponseDiffObjectValueObject15],
// [WorkspacePolicyUpdateResponseDiffObjectValueObject16].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfWorkspacePolicyUpdateResponseDiffObjectValueString OfBool
// OfInt]
type WorkspacePolicyUpdateResponseDiffObjectValueUnion struct {
	// This field will be present if the value is a
	// [WorkspacePolicyUpdateResponseDiffObjectValueString] instead of an object.
	OfWorkspacePolicyUpdateResponseDiffObjectValueString WorkspacePolicyUpdateResponseDiffObjectValueString `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [int64] instead of an object.
	OfInt int64 `json:",inline"`
	// This field is a union of [string], [string], [string], [string], [bool],
	// [int64], [string]
	Limit WorkspacePolicyUpdateResponseDiffObjectValueUnionLimit `json:"limit"`
	// This field is a union of
	// [WorkspacePolicyUpdateResponseDiffObjectValueObjectRole],
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject3Role]
	Role   WorkspacePolicyUpdateResponseDiffObjectValueUnionRole `json:"role"`
	Status string                                                `json:"status"`
	// This field is from variant
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject2].
	Automation WorkspacePolicyUpdateResponseDiffObjectValueObject2Automation `json:"automation"`
	// This field is from variant
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject2].
	Imessage WorkspacePolicyUpdateResponseDiffObjectValueObject2Imessage `json:"imessage"`
	// This field is a union of
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject2Mcp],
	// [WorkspacePolicyUpdateResponseDiffObjectValueMcpMcp]
	Mcp WorkspacePolicyUpdateResponseDiffObjectValueUnionMcp `json:"mcp"`
	// This field is from variant
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject2].
	Slack WorkspacePolicyUpdateResponseDiffObjectValueObject2Slack `json:"slack"`
	// This field is from variant
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject2].
	Telegram WorkspacePolicyUpdateResponseDiffObjectValueObject2Telegram `json:"telegram"`
	// This field is from variant
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject2].
	Web WorkspacePolicyUpdateResponseDiffObjectValueObject2Web `json:"web"`
	// This field is from variant
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject3].
	Channels WorkspacePolicyUpdateResponseDiffObjectValueObject3Channels `json:"channels"`
	// This field is from variant
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject4].
	Agent WorkspacePolicyUpdateResponseDiffObjectValueObject4Agent `json:"agent"`
	// This field is from variant
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject4].
	API WorkspacePolicyUpdateResponseDiffObjectValueObject4API `json:"api"`
	// This field is from variant
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject4].
	Ui WorkspacePolicyUpdateResponseDiffObjectValueObject4Ui `json:"ui"`
	// This field is a union of
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEdit],
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEdit],
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject15Edit]
	Edit WorkspacePolicyUpdateResponseDiffObjectValueUnionEdit `json:"edit"`
	// This field is a union of [string], [string], [string], [bool], [int64], [string]
	DefaultValue WorkspacePolicyUpdateResponseDiffObjectValueUnionDefaultValue `json:"defaultValue"`
	// This field is from variant
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject11].
	AccountContactRecordCreationAction WorkspacePolicyUpdateResponseDiffObjectValueObject11AccountContactRecordCreationAction `json:"accountContactRecordCreationAction"`
	// This field is from variant
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject11].
	AccountRecordCreation WorkspacePolicyUpdateResponseDiffObjectValueObject11AccountRecordCreation `json:"accountRecordCreation"`
	// This field is from variant
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject11].
	BackfillMonths WorkspacePolicyUpdateResponseDiffObjectValueObject11BackfillMonths `json:"backfillMonths"`
	// This field is from variant
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject11].
	ContactRecordCreation WorkspacePolicyUpdateResponseDiffObjectValueObject11ContactRecordCreation `json:"contactRecordCreation"`
	// This field is from variant
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject11].
	DefaultInteractionPrivacySettings WorkspacePolicyUpdateResponseDiffObjectValueObject11DefaultInteractionPrivacySettings `json:"defaultInteractionPrivacySettings"`
	// This field is from variant
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject11].
	IncludeInternalMeetings WorkspacePolicyUpdateResponseDiffObjectValueObject11IncludeInternalMeetings `json:"includeInternalMeetings"`
	// This field is from variant
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject11].
	SalesInteractionDomains WorkspacePolicyUpdateResponseDiffObjectValueObject11SalesInteractionDomains `json:"salesInteractionDomains"`
	// This field is a union of
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettings],
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject15Settings]
	Settings WorkspacePolicyUpdateResponseDiffObjectValueUnionSettings `json:"settings"`
	// This field is a union of
	// [map[string]WorkspacePolicyUpdateResponseDiffObjectValueObject12Server],
	// [map[string]WorkspacePolicyUpdateResponseDiffObjectValueObject13Server]
	Servers WorkspacePolicyUpdateResponseDiffObjectValueUnionServers `json:"servers"`
	// This field is from variant
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject14].
	Catalog WorkspacePolicyUpdateResponseDiffObjectValueObject14Catalog `json:"catalog"`
	// This field is from variant
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject14].
	Custom WorkspacePolicyUpdateResponseDiffObjectValueObject14Custom `json:"custom"`
	// This field is from variant
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject16].
	Automations WorkspacePolicyUpdateResponseDiffObjectValueObject16Automations `json:"automations"`
	// This field is from variant
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject16].
	ConnectedAccounts WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccounts `json:"connectedAccounts"`
	// This field is from variant
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject16].
	Connections WorkspacePolicyUpdateResponseDiffObjectValueObject16Connections `json:"connections"`
	// This field is from variant
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject16].
	DataModel WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModel `json:"dataModel"`
	JSON      struct {
		OfWorkspacePolicyUpdateResponseDiffObjectValueString respjson.Field
		OfBool                                               respjson.Field
		OfInt                                                respjson.Field
		Limit                                                respjson.Field
		Role                                                 respjson.Field
		Status                                               respjson.Field
		Automation                                           respjson.Field
		Imessage                                             respjson.Field
		Mcp                                                  respjson.Field
		Slack                                                respjson.Field
		Telegram                                             respjson.Field
		Web                                                  respjson.Field
		Channels                                             respjson.Field
		Agent                                                respjson.Field
		API                                                  respjson.Field
		Ui                                                   respjson.Field
		Edit                                                 respjson.Field
		DefaultValue                                         respjson.Field
		AccountContactRecordCreationAction                   respjson.Field
		AccountRecordCreation                                respjson.Field
		BackfillMonths                                       respjson.Field
		ContactRecordCreation                                respjson.Field
		DefaultInteractionPrivacySettings                    respjson.Field
		IncludeInternalMeetings                              respjson.Field
		SalesInteractionDomains                              respjson.Field
		Settings                                             respjson.Field
		Servers                                              respjson.Field
		Catalog                                              respjson.Field
		Custom                                               respjson.Field
		Automations                                          respjson.Field
		ConnectedAccounts                                    respjson.Field
		Connections                                          respjson.Field
		DataModel                                            respjson.Field
		raw                                                  string
	} `json:"-"`
}

func (u WorkspacePolicyUpdateResponseDiffObjectValueUnion) AsWorkspacePolicyUpdateResponseDiffObjectValueString() (v WorkspacePolicyUpdateResponseDiffObjectValueString) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WorkspacePolicyUpdateResponseDiffObjectValueUnion) AsWorkspacePolicyUpdateResponseDiffObjectValueLimit() (v WorkspacePolicyUpdateResponseDiffObjectValueLimit) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WorkspacePolicyUpdateResponseDiffObjectValueUnion) AsWorkspacePolicyUpdateResponseDiffObjectValueObject() (v WorkspacePolicyUpdateResponseDiffObjectValueObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WorkspacePolicyUpdateResponseDiffObjectValueUnion) AsWorkspacePolicyUpdateResponseDiffObjectValueObject2() (v WorkspacePolicyUpdateResponseDiffObjectValueObject2) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WorkspacePolicyUpdateResponseDiffObjectValueUnion) AsWorkspacePolicyUpdateResponseDiffObjectValueObject3() (v WorkspacePolicyUpdateResponseDiffObjectValueObject3) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WorkspacePolicyUpdateResponseDiffObjectValueUnion) AsWorkspacePolicyUpdateResponseDiffObjectValueObject4() (v WorkspacePolicyUpdateResponseDiffObjectValueObject4) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WorkspacePolicyUpdateResponseDiffObjectValueUnion) AsWorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyArea() (v WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyArea) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WorkspacePolicyUpdateResponseDiffObjectValueUnion) AsWorkspacePolicyUpdateResponseDiffObjectValueObject5() (v WorkspacePolicyUpdateResponseDiffObjectValueObject5) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WorkspacePolicyUpdateResponseDiffObjectValueUnion) AsWorkspacePolicyUpdateResponseDiffObjectValueObject6() (v WorkspacePolicyUpdateResponseDiffObjectValueObject6) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WorkspacePolicyUpdateResponseDiffObjectValueUnion) AsWorkspacePolicyUpdateResponseDiffObjectValueObject7() (v WorkspacePolicyUpdateResponseDiffObjectValueObject7) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WorkspacePolicyUpdateResponseDiffObjectValueUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WorkspacePolicyUpdateResponseDiffObjectValueUnion) AsWorkspacePolicyUpdateResponseDiffObjectValueObject8() (v WorkspacePolicyUpdateResponseDiffObjectValueObject8) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WorkspacePolicyUpdateResponseDiffObjectValueUnion) AsInt() (v int64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WorkspacePolicyUpdateResponseDiffObjectValueUnion) AsWorkspacePolicyUpdateResponseDiffObjectValueObject9() (v WorkspacePolicyUpdateResponseDiffObjectValueObject9) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WorkspacePolicyUpdateResponseDiffObjectValueUnion) AsWorkspacePolicyUpdateResponseDiffObjectValueObject10() (v WorkspacePolicyUpdateResponseDiffObjectValueObject10) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WorkspacePolicyUpdateResponseDiffObjectValueUnion) AsWorkspacePolicyUpdateResponseDiffObjectValueObject11() (v WorkspacePolicyUpdateResponseDiffObjectValueObject11) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WorkspacePolicyUpdateResponseDiffObjectValueUnion) AsWorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsArea() (v WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsArea) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WorkspacePolicyUpdateResponseDiffObjectValueUnion) AsWorkspacePolicyUpdateResponseDiffObjectValueStatus() (v WorkspacePolicyUpdateResponseDiffObjectValueStatus) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WorkspacePolicyUpdateResponseDiffObjectValueUnion) AsWorkspacePolicyUpdateResponseDiffObjectValueMapMap() (v map[string]WorkspacePolicyUpdateResponseDiffObjectValueMapItem) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WorkspacePolicyUpdateResponseDiffObjectValueUnion) AsWorkspacePolicyUpdateResponseDiffObjectValueObject12() (v WorkspacePolicyUpdateResponseDiffObjectValueObject12) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WorkspacePolicyUpdateResponseDiffObjectValueUnion) AsWorkspacePolicyUpdateResponseDiffObjectValueObject13() (v WorkspacePolicyUpdateResponseDiffObjectValueObject13) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WorkspacePolicyUpdateResponseDiffObjectValueUnion) AsWorkspacePolicyUpdateResponseDiffObjectValueObject14() (v WorkspacePolicyUpdateResponseDiffObjectValueObject14) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WorkspacePolicyUpdateResponseDiffObjectValueUnion) AsWorkspacePolicyUpdateResponseDiffObjectValueMcp() (v WorkspacePolicyUpdateResponseDiffObjectValueMcp) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WorkspacePolicyUpdateResponseDiffObjectValueUnion) AsWorkspacePolicyUpdateResponseDiffObjectValueObject15() (v WorkspacePolicyUpdateResponseDiffObjectValueObject15) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WorkspacePolicyUpdateResponseDiffObjectValueUnion) AsWorkspacePolicyUpdateResponseDiffObjectValueObject16() (v WorkspacePolicyUpdateResponseDiffObjectValueObject16) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u WorkspacePolicyUpdateResponseDiffObjectValueUnion) RawJSON() string { return u.JSON.raw }

func (r *WorkspacePolicyUpdateResponseDiffObjectValueUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WorkspacePolicyUpdateResponseDiffObjectValueUnionLimit is an implicit subunion
// of [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
// WorkspacePolicyUpdateResponseDiffObjectValueUnionLimit provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfWorkspacePolicyUpdateResponseDiffObjectValueObject10Limit
// OfBool OfInt]
type WorkspacePolicyUpdateResponseDiffObjectValueUnionLimit struct {
	// This field will be present if the value is a [string] instead of an object.
	OfWorkspacePolicyUpdateResponseDiffObjectValueObject10Limit string `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [int64] instead of an object.
	OfInt int64 `json:",inline"`
	JSON  struct {
		OfWorkspacePolicyUpdateResponseDiffObjectValueObject10Limit respjson.Field
		OfBool                                                      respjson.Field
		OfInt                                                       respjson.Field
		raw                                                         string
	} `json:"-"`
}

func (r *WorkspacePolicyUpdateResponseDiffObjectValueUnionLimit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WorkspacePolicyUpdateResponseDiffObjectValueUnionRole is an implicit subunion of
// [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
// WorkspacePolicyUpdateResponseDiffObjectValueUnionRole provides convenient access
// to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
type WorkspacePolicyUpdateResponseDiffObjectValueUnionRole struct {
	Limit string `json:"limit"`
	JSON  struct {
		Limit respjson.Field
		raw   string
	} `json:"-"`
}

func (r *WorkspacePolicyUpdateResponseDiffObjectValueUnionRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WorkspacePolicyUpdateResponseDiffObjectValueUnionMcp is an implicit subunion of
// [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
// WorkspacePolicyUpdateResponseDiffObjectValueUnionMcp provides convenient access
// to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
type WorkspacePolicyUpdateResponseDiffObjectValueUnionMcp struct {
	// This field is from variant
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject2Mcp].
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject2McpRole `json:"role"`
	// This field is from variant
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject2Mcp].
	Status string `json:"status"`
	// This field is from variant [WorkspacePolicyUpdateResponseDiffObjectValueMcpMcp].
	Catalog WorkspacePolicyUpdateResponseDiffObjectValueMcpMcpCatalog `json:"catalog"`
	// This field is from variant [WorkspacePolicyUpdateResponseDiffObjectValueMcpMcp].
	Custom WorkspacePolicyUpdateResponseDiffObjectValueMcpMcpCustom `json:"custom"`
	JSON   struct {
		Role    respjson.Field
		Status  respjson.Field
		Catalog respjson.Field
		Custom  respjson.Field
		raw     string
	} `json:"-"`
}

func (r *WorkspacePolicyUpdateResponseDiffObjectValueUnionMcp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WorkspacePolicyUpdateResponseDiffObjectValueUnionEdit is an implicit subunion of
// [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
// WorkspacePolicyUpdateResponseDiffObjectValueUnionEdit provides convenient access
// to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
type WorkspacePolicyUpdateResponseDiffObjectValueUnionEdit struct {
	// This field is a union of
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgent],
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgent],
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgent]
	Agent WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgent `json:"agent"`
	// This field is a union of
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAPI],
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAPI],
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAPI]
	API WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAPI `json:"api"`
	// This field is a union of
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditUi],
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditUi],
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject15EditUi]
	Ui   WorkspacePolicyUpdateResponseDiffObjectValueUnionEditUi `json:"ui"`
	JSON struct {
		Agent respjson.Field
		API   respjson.Field
		Ui    respjson.Field
		raw   string
	} `json:"-"`
}

func (r *WorkspacePolicyUpdateResponseDiffObjectValueUnionEdit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgent is an implicit
// subunion of [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgent provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
type WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgent struct {
	// This field is a union of
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannels],
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannels],
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannels]
	Channels WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannels `json:"channels"`
	// This field is a union of
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentRole],
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentRole],
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentRole]
	Role   WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentRole `json:"role"`
	Status string                                                         `json:"status"`
	JSON   struct {
		Channels respjson.Field
		Role     respjson.Field
		Status   respjson.Field
		raw      string
	} `json:"-"`
}

func (r *WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannels is an
// implicit subunion of [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannels provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
type WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannels struct {
	// This field is a union of
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsAutomation],
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsAutomation],
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsAutomation]
	Automation WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsAutomation `json:"automation"`
	// This field is a union of
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsImessage],
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsImessage],
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsImessage]
	Imessage WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsImessage `json:"imessage"`
	// This field is a union of
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsMcp],
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsMcp],
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsMcp]
	Mcp WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsMcp `json:"mcp"`
	// This field is a union of
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsSlack],
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsSlack],
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsSlack]
	Slack WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsSlack `json:"slack"`
	// This field is a union of
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsTelegram],
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsTelegram],
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsTelegram]
	Telegram WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsTelegram `json:"telegram"`
	// This field is a union of
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsWeb],
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsWeb],
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsWeb]
	Web  WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsWeb `json:"web"`
	JSON struct {
		Automation respjson.Field
		Imessage   respjson.Field
		Mcp        respjson.Field
		Slack      respjson.Field
		Telegram   respjson.Field
		Web        respjson.Field
		raw        string
	} `json:"-"`
}

func (r *WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannels) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsAutomation is
// an implicit subunion of [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsAutomation
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
type WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsAutomation struct {
	// This field is a union of
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsAutomationRole],
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsAutomationRole],
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsAutomationRole]
	Role   WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsAutomationRole `json:"role"`
	Status string                                                                           `json:"status"`
	JSON   struct {
		Role   respjson.Field
		Status respjson.Field
		raw    string
	} `json:"-"`
}

func (r *WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsAutomation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsAutomationRole
// is an implicit subunion of [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsAutomationRole
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
type WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsAutomationRole struct {
	Limit string `json:"limit"`
	JSON  struct {
		Limit respjson.Field
		raw   string
	} `json:"-"`
}

func (r *WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsAutomationRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsImessage is an
// implicit subunion of [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsImessage
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
type WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsImessage struct {
	// This field is a union of
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsImessageRole],
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsImessageRole],
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsImessageRole]
	Role   WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsImessageRole `json:"role"`
	Status string                                                                         `json:"status"`
	JSON   struct {
		Role   respjson.Field
		Status respjson.Field
		raw    string
	} `json:"-"`
}

func (r *WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsImessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsImessageRole
// is an implicit subunion of [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsImessageRole
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
type WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsImessageRole struct {
	Limit string `json:"limit"`
	JSON  struct {
		Limit respjson.Field
		raw   string
	} `json:"-"`
}

func (r *WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsImessageRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsMcp is an
// implicit subunion of [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsMcp provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
type WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsMcp struct {
	// This field is a union of
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsMcpRole],
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsMcpRole],
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsMcpRole]
	Role   WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsMcpRole `json:"role"`
	Status string                                                                    `json:"status"`
	JSON   struct {
		Role   respjson.Field
		Status respjson.Field
		raw    string
	} `json:"-"`
}

func (r *WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsMcp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsMcpRole is an
// implicit subunion of [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsMcpRole
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
type WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsMcpRole struct {
	Limit string `json:"limit"`
	JSON  struct {
		Limit respjson.Field
		raw   string
	} `json:"-"`
}

func (r *WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsMcpRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsSlack is an
// implicit subunion of [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsSlack provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
type WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsSlack struct {
	// This field is a union of
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsSlackRole],
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsSlackRole],
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsSlackRole]
	Role   WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsSlackRole `json:"role"`
	Status string                                                                      `json:"status"`
	JSON   struct {
		Role   respjson.Field
		Status respjson.Field
		raw    string
	} `json:"-"`
}

func (r *WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsSlack) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsSlackRole is
// an implicit subunion of [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsSlackRole
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
type WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsSlackRole struct {
	Limit string `json:"limit"`
	JSON  struct {
		Limit respjson.Field
		raw   string
	} `json:"-"`
}

func (r *WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsSlackRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsTelegram is an
// implicit subunion of [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsTelegram
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
type WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsTelegram struct {
	// This field is a union of
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsTelegramRole],
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsTelegramRole],
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsTelegramRole]
	Role   WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsTelegramRole `json:"role"`
	Status string                                                                         `json:"status"`
	JSON   struct {
		Role   respjson.Field
		Status respjson.Field
		raw    string
	} `json:"-"`
}

func (r *WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsTelegram) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsTelegramRole
// is an implicit subunion of [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsTelegramRole
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
type WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsTelegramRole struct {
	Limit string `json:"limit"`
	JSON  struct {
		Limit respjson.Field
		raw   string
	} `json:"-"`
}

func (r *WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsTelegramRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsWeb is an
// implicit subunion of [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsWeb provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
type WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsWeb struct {
	// This field is a union of
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsWebRole],
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsWebRole],
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsWebRole]
	Role   WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsWebRole `json:"role"`
	Status string                                                                    `json:"status"`
	JSON   struct {
		Role   respjson.Field
		Status respjson.Field
		raw    string
	} `json:"-"`
}

func (r *WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsWeb) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsWebRole is an
// implicit subunion of [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsWebRole
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
type WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsWebRole struct {
	Limit string `json:"limit"`
	JSON  struct {
		Limit respjson.Field
		raw   string
	} `json:"-"`
}

func (r *WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentChannelsWebRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentRole is an implicit
// subunion of [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentRole provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
type WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentRole struct {
	Limit string `json:"limit"`
	JSON  struct {
		Limit respjson.Field
		raw   string
	} `json:"-"`
}

func (r *WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAgentRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAPI is an implicit subunion
// of [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAPI provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
type WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAPI struct {
	Status string `json:"status"`
	// This field is a union of
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAPIRole],
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAPIRole],
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAPIRole]
	Role WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAPIRole `json:"role"`
	JSON struct {
		Status respjson.Field
		Role   respjson.Field
		raw    string
	} `json:"-"`
}

func (r *WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAPI) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAPIRole is an implicit
// subunion of [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAPIRole provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
type WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAPIRole struct {
	Limit string `json:"limit"`
	JSON  struct {
		Limit respjson.Field
		raw   string
	} `json:"-"`
}

func (r *WorkspacePolicyUpdateResponseDiffObjectValueUnionEditAPIRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditUi is an implicit subunion
// of [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditUi provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
type WorkspacePolicyUpdateResponseDiffObjectValueUnionEditUi struct {
	Status string `json:"status"`
	// This field is a union of
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditUiRole],
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditUiRole],
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject15EditUiRole]
	Role WorkspacePolicyUpdateResponseDiffObjectValueUnionEditUiRole `json:"role"`
	JSON struct {
		Status respjson.Field
		Role   respjson.Field
		raw    string
	} `json:"-"`
}

func (r *WorkspacePolicyUpdateResponseDiffObjectValueUnionEditUi) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditUiRole is an implicit
// subunion of [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
// WorkspacePolicyUpdateResponseDiffObjectValueUnionEditUiRole provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
type WorkspacePolicyUpdateResponseDiffObjectValueUnionEditUiRole struct {
	Limit string `json:"limit"`
	JSON  struct {
		Limit respjson.Field
		raw   string
	} `json:"-"`
}

func (r *WorkspacePolicyUpdateResponseDiffObjectValueUnionEditUiRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WorkspacePolicyUpdateResponseDiffObjectValueUnionDefaultValue is an implicit
// subunion of [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
// WorkspacePolicyUpdateResponseDiffObjectValueUnionDefaultValue provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid:
// OfWorkspacePolicyUpdateResponseDiffObjectValueObject10DefaultValue OfBool OfInt]
type WorkspacePolicyUpdateResponseDiffObjectValueUnionDefaultValue struct {
	// This field will be present if the value is a [string] instead of an object.
	OfWorkspacePolicyUpdateResponseDiffObjectValueObject10DefaultValue string `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [int64] instead of an object.
	OfInt int64 `json:",inline"`
	JSON  struct {
		OfWorkspacePolicyUpdateResponseDiffObjectValueObject10DefaultValue respjson.Field
		OfBool                                                             respjson.Field
		OfInt                                                              respjson.Field
		raw                                                                string
	} `json:"-"`
}

func (r *WorkspacePolicyUpdateResponseDiffObjectValueUnionDefaultValue) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WorkspacePolicyUpdateResponseDiffObjectValueUnionSettings is an implicit
// subunion of [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
// WorkspacePolicyUpdateResponseDiffObjectValueUnionSettings provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
type WorkspacePolicyUpdateResponseDiffObjectValueUnionSettings struct {
	// This field is from variant
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettings].
	AccountContactRecordCreationAction WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettingsAccountContactRecordCreationAction `json:"accountContactRecordCreationAction"`
	// This field is from variant
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettings].
	AccountRecordCreation WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettingsAccountRecordCreation `json:"accountRecordCreation"`
	// This field is from variant
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettings].
	BackfillMonths WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettingsBackfillMonths `json:"backfillMonths"`
	// This field is from variant
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettings].
	ContactRecordCreation WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettingsContactRecordCreation `json:"contactRecordCreation"`
	// This field is from variant
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettings].
	DefaultInteractionPrivacySettings WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettingsDefaultInteractionPrivacySettings `json:"defaultInteractionPrivacySettings"`
	// This field is from variant
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettings].
	IncludeInternalMeetings WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettingsIncludeInternalMeetings `json:"includeInternalMeetings"`
	// This field is from variant
	// [WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettings].
	SalesInteractionDomains WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettingsSalesInteractionDomains `json:"salesInteractionDomains"`
	// This field is from variant
	// [WorkspacePolicyUpdateResponseDiffObjectValueObject15Settings].
	Mcp  WorkspacePolicyUpdateResponseDiffObjectValueObject15SettingsMcp `json:"mcp"`
	JSON struct {
		AccountContactRecordCreationAction respjson.Field
		AccountRecordCreation              respjson.Field
		BackfillMonths                     respjson.Field
		ContactRecordCreation              respjson.Field
		DefaultInteractionPrivacySettings  respjson.Field
		IncludeInternalMeetings            respjson.Field
		SalesInteractionDomains            respjson.Field
		Mcp                                respjson.Field
		raw                                string
	} `json:"-"`
}

func (r *WorkspacePolicyUpdateResponseDiffObjectValueUnionSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WorkspacePolicyUpdateResponseDiffObjectValueUnionServers is an implicit subunion
// of [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
// WorkspacePolicyUpdateResponseDiffObjectValueUnionServers provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WorkspacePolicyUpdateResponseDiffObjectValueUnion].
type WorkspacePolicyUpdateResponseDiffObjectValueUnionServers struct {
	Status string `json:"status"`
	JSON   struct {
		Status respjson.Field
		raw    string
	} `json:"-"`
}

func (r *WorkspacePolicyUpdateResponseDiffObjectValueUnionServers) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyUpdateResponseDiffObjectValueString string

const (
	WorkspacePolicyUpdateResponseDiffObjectValueStringAllowed            WorkspacePolicyUpdateResponseDiffObjectValueString = "ALLOWED"
	WorkspacePolicyUpdateResponseDiffObjectValueStringBlocked            WorkspacePolicyUpdateResponseDiffObjectValueString = "BLOCKED"
	WorkspacePolicyUpdateResponseDiffObjectValueStringOwner              WorkspacePolicyUpdateResponseDiffObjectValueString = "OWNER"
	WorkspacePolicyUpdateResponseDiffObjectValueStringAdmin              WorkspacePolicyUpdateResponseDiffObjectValueString = "ADMIN"
	WorkspacePolicyUpdateResponseDiffObjectValueStringMember             WorkspacePolicyUpdateResponseDiffObjectValueString = "MEMBER"
	WorkspacePolicyUpdateResponseDiffObjectValueStringOff                WorkspacePolicyUpdateResponseDiffObjectValueString = "OFF"
	WorkspacePolicyUpdateResponseDiffObjectValueStringBidirectional      WorkspacePolicyUpdateResponseDiffObjectValueString = "BIDIRECTIONAL"
	WorkspacePolicyUpdateResponseDiffObjectValueStringSelective          WorkspacePolicyUpdateResponseDiffObjectValueString = "SELECTIVE"
	WorkspacePolicyUpdateResponseDiffObjectValueStringAuto               WorkspacePolicyUpdateResponseDiffObjectValueString = "AUTO"
	WorkspacePolicyUpdateResponseDiffObjectValueStringMetadata           WorkspacePolicyUpdateResponseDiffObjectValueString = "METADATA"
	WorkspacePolicyUpdateResponseDiffObjectValueStringSelected           WorkspacePolicyUpdateResponseDiffObjectValueString = "SELECTED"
	WorkspacePolicyUpdateResponseDiffObjectValueStringFull               WorkspacePolicyUpdateResponseDiffObjectValueString = "FULL"
	WorkspacePolicyUpdateResponseDiffObjectValueStringNonPublicOnly      WorkspacePolicyUpdateResponseDiffObjectValueString = "NON_PUBLIC_ONLY"
	WorkspacePolicyUpdateResponseDiffObjectValueStringNonPublicAndPublic WorkspacePolicyUpdateResponseDiffObjectValueString = "NON_PUBLIC_AND_PUBLIC"
	WorkspacePolicyUpdateResponseDiffObjectValueStringSuggest            WorkspacePolicyUpdateResponseDiffObjectValueString = "SUGGEST"
	WorkspacePolicyUpdateResponseDiffObjectValueStringCreate             WorkspacePolicyUpdateResponseDiffObjectValueString = "CREATE"
)

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueLimit struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueLimit) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseDiffObjectValueLimit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyUpdateResponseDiffObjectValueObject struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObjectRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObjectRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObjectRole) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObjectRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Exceptions to `agent.status`, by channel. A channel with no status inherits it.
// A channel that sets a status uses its own role limit instead of the agent’s, so
// an `ALLOWED` channel needs its own `role` (400 otherwise); a role alone only
// narrows the agent’s.
type WorkspacePolicyUpdateResponseDiffObjectValueObject2 struct {
	// Automations.
	Automation WorkspacePolicyUpdateResponseDiffObjectValueObject2Automation `json:"automation"`
	// The Lightfield agent over iMessage.
	Imessage WorkspacePolicyUpdateResponseDiffObjectValueObject2Imessage `json:"imessage"`
	// Outside AI tools connected over MCP.
	Mcp WorkspacePolicyUpdateResponseDiffObjectValueObject2Mcp `json:"mcp"`
	// The Lightfield agent in Slack.
	Slack WorkspacePolicyUpdateResponseDiffObjectValueObject2Slack `json:"slack"`
	// The Lightfield agent in Telegram.
	Telegram WorkspacePolicyUpdateResponseDiffObjectValueObject2Telegram `json:"telegram"`
	// Lightfield chat in the web app.
	Web WorkspacePolicyUpdateResponseDiffObjectValueObject2Web `json:"web"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Automation  respjson.Field
		Imessage    respjson.Field
		Mcp         respjson.Field
		Slack       respjson.Field
		Telegram    respjson.Field
		Web         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject2) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Automations.
type WorkspacePolicyUpdateResponseDiffObjectValueObject2Automation struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject2AutomationRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject2Automation) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject2Automation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject2AutomationRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject2AutomationRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject2AutomationRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent over iMessage.
type WorkspacePolicyUpdateResponseDiffObjectValueObject2Imessage struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject2ImessageRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject2Imessage) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject2Imessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject2ImessageRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject2ImessageRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject2ImessageRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Outside AI tools connected over MCP.
type WorkspacePolicyUpdateResponseDiffObjectValueObject2Mcp struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject2McpRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject2Mcp) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject2Mcp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject2McpRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject2McpRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject2McpRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Slack.
type WorkspacePolicyUpdateResponseDiffObjectValueObject2Slack struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject2SlackRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject2Slack) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject2Slack) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject2SlackRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject2SlackRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject2SlackRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Telegram.
type WorkspacePolicyUpdateResponseDiffObjectValueObject2Telegram struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject2TelegramRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject2Telegram) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject2Telegram) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject2TelegramRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject2TelegramRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject2TelegramRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield chat in the web app.
type WorkspacePolicyUpdateResponseDiffObjectValueObject2Web struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject2WebRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject2Web) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject2Web) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject2WebRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject2WebRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject2WebRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
// follow root `edit.agent`.
type WorkspacePolicyUpdateResponseDiffObjectValueObject3 struct {
	// Channel statuses in this area take precedence over the area agent status, then
	// root channel status, then root agent status. The role limit comes from the first
	// of them, in the same order, that sets a status; a role set without a status on
	// the way only narrows it.
	Channels WorkspacePolicyUpdateResponseDiffObjectValueObject3Channels `json:"channels"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject3Role `json:"role"`
	// Leave out to follow root `edit.agent`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Channels    respjson.Field
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject3) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject3) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Channel statuses in this area take precedence over the area agent status, then
// root channel status, then root agent status. The role limit comes from the first
// of them, in the same order, that sets a status; a role set without a status on
// the way only narrows it.
type WorkspacePolicyUpdateResponseDiffObjectValueObject3Channels struct {
	// Automations.
	Automation WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsAutomation `json:"automation"`
	// The Lightfield agent over iMessage.
	Imessage WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsImessage `json:"imessage"`
	// Outside AI tools connected over MCP.
	Mcp WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsMcp `json:"mcp"`
	// The Lightfield agent in Slack.
	Slack WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsSlack `json:"slack"`
	// The Lightfield agent in Telegram.
	Telegram WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsTelegram `json:"telegram"`
	// Lightfield chat in the web app.
	Web WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsWeb `json:"web"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Automation  respjson.Field
		Imessage    respjson.Field
		Mcp         respjson.Field
		Slack       respjson.Field
		Telegram    respjson.Field
		Web         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject3Channels) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject3Channels) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Automations.
type WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsAutomation struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsAutomationRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsAutomation) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsAutomation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsAutomationRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsAutomationRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsAutomationRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent over iMessage.
type WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsImessage struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsImessageRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsImessage) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsImessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsImessageRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsImessageRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsImessageRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Outside AI tools connected over MCP.
type WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsMcp struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsMcpRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsMcp) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsMcp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsMcpRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsMcpRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsMcpRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Slack.
type WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsSlack struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsSlackRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsSlack) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsSlack) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsSlackRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsSlackRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsSlackRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Telegram.
type WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsTelegram struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsTelegramRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsTelegram) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsTelegram) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsTelegramRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsTelegramRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsTelegramRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield chat in the web app.
type WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsWeb struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsWebRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsWeb) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsWeb) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsWebRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsWebRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject3ChannelsWebRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject3Role struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject3Role) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject3Role) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who may change this area, restating only what differs from root `edit`. Leave
// out to follow root `edit`.
type WorkspacePolicyUpdateResponseDiffObjectValueObject4 struct {
	// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
	// follow root `edit.agent`.
	Agent WorkspacePolicyUpdateResponseDiffObjectValueObject4Agent `json:"agent"`
	// API keys in this area. Leave out to inherit root API access. When set, its own
	// role limit applies instead of the root limit, so an `ALLOWED` access here needs
	// its own `role` (400 otherwise).
	API WorkspacePolicyUpdateResponseDiffObjectValueObject4API `json:"api"`
	// Members changing this area in the app. Leave out to follow root `edit.ui`. When
	// set, its own role limit applies instead of the root limit, so an `ALLOWED`
	// access here needs its own `role` (400 otherwise).
	Ui WorkspacePolicyUpdateResponseDiffObjectValueObject4Ui `json:"ui"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Agent       respjson.Field
		API         respjson.Field
		Ui          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject4) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject4) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
// follow root `edit.agent`.
type WorkspacePolicyUpdateResponseDiffObjectValueObject4Agent struct {
	// Channel statuses in this area take precedence over the area agent status, then
	// root channel status, then root agent status. The role limit comes from the first
	// of them, in the same order, that sets a status; a role set without a status on
	// the way only narrows it.
	Channels WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannels `json:"channels"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentRole `json:"role"`
	// Leave out to follow root `edit.agent`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Channels    respjson.Field
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject4Agent) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject4Agent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Channel statuses in this area take precedence over the area agent status, then
// root channel status, then root agent status. The role limit comes from the first
// of them, in the same order, that sets a status; a role set without a status on
// the way only narrows it.
type WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannels struct {
	// Automations.
	Automation WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsAutomation `json:"automation"`
	// The Lightfield agent over iMessage.
	Imessage WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsImessage `json:"imessage"`
	// Outside AI tools connected over MCP.
	Mcp WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsMcp `json:"mcp"`
	// The Lightfield agent in Slack.
	Slack WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsSlack `json:"slack"`
	// The Lightfield agent in Telegram.
	Telegram WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsTelegram `json:"telegram"`
	// Lightfield chat in the web app.
	Web WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsWeb `json:"web"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Automation  respjson.Field
		Imessage    respjson.Field
		Mcp         respjson.Field
		Slack       respjson.Field
		Telegram    respjson.Field
		Web         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannels) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannels) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Automations.
type WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsAutomation struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsAutomationRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsAutomation) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsAutomation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsAutomationRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsAutomationRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsAutomationRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent over iMessage.
type WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsImessage struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsImessageRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsImessage) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsImessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsImessageRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsImessageRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsImessageRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Outside AI tools connected over MCP.
type WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsMcp struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsMcpRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsMcp) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsMcp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsMcpRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsMcpRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsMcpRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Slack.
type WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsSlack struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsSlackRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsSlack) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsSlack) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsSlackRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsSlackRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsSlackRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Telegram.
type WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsTelegram struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsTelegramRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsTelegram) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsTelegram) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsTelegramRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsTelegramRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsTelegramRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield chat in the web app.
type WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsWeb struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsWebRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsWeb) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsWeb) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsWebRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsWebRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentChannelsWebRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject4AgentRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// API keys in this area. Leave out to inherit root API access. When set, its own
// role limit applies instead of the root limit, so an `ALLOWED` access here needs
// its own `role` (400 otherwise).
type WorkspacePolicyUpdateResponseDiffObjectValueObject4API struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject4APIRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject4API) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject4API) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject4APIRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject4APIRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject4APIRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Members changing this area in the app. Leave out to follow root `edit.ui`. When
// set, its own role limit applies instead of the root limit, so an `ALLOWED`
// access here needs its own `role` (400 otherwise).
type WorkspacePolicyUpdateResponseDiffObjectValueObject4Ui struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject4UiRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject4Ui) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject4Ui) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject4UiRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject4UiRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject4UiRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyArea struct {
	// Who may change this area, restating only what differs from root `edit`. Leave
	// out to follow root `edit`.
	Edit WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEdit `json:"edit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Edit        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyArea) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyArea) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who may change this area, restating only what differs from root `edit`. Leave
// out to follow root `edit`.
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEdit struct {
	// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
	// follow root `edit.agent`.
	Agent WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgent `json:"agent"`
	// API keys in this area. Leave out to inherit root API access. When set, its own
	// role limit applies instead of the root limit, so an `ALLOWED` access here needs
	// its own `role` (400 otherwise).
	API WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAPI `json:"api"`
	// Members changing this area in the app. Leave out to follow root `edit.ui`. When
	// set, its own role limit applies instead of the root limit, so an `ALLOWED`
	// access here needs its own `role` (400 otherwise).
	Ui WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditUi `json:"ui"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Agent       respjson.Field
		API         respjson.Field
		Ui          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEdit) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEdit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
// follow root `edit.agent`.
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgent struct {
	// Channel statuses in this area take precedence over the area agent status, then
	// root channel status, then root agent status. The role limit comes from the first
	// of them, in the same order, that sets a status; a role set without a status on
	// the way only narrows it.
	Channels WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannels `json:"channels"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentRole `json:"role"`
	// Leave out to follow root `edit.agent`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Channels    respjson.Field
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgent) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Channel statuses in this area take precedence over the area agent status, then
// root channel status, then root agent status. The role limit comes from the first
// of them, in the same order, that sets a status; a role set without a status on
// the way only narrows it.
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannels struct {
	// Automations.
	Automation WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsAutomation `json:"automation"`
	// The Lightfield agent over iMessage.
	Imessage WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsImessage `json:"imessage"`
	// Outside AI tools connected over MCP.
	Mcp WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsMcp `json:"mcp"`
	// The Lightfield agent in Slack.
	Slack WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsSlack `json:"slack"`
	// The Lightfield agent in Telegram.
	Telegram WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsTelegram `json:"telegram"`
	// Lightfield chat in the web app.
	Web WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsWeb `json:"web"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Automation  respjson.Field
		Imessage    respjson.Field
		Mcp         respjson.Field
		Slack       respjson.Field
		Telegram    respjson.Field
		Web         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannels) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannels) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Automations.
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsAutomation struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsAutomationRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsAutomation) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsAutomation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsAutomationRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsAutomationRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsAutomationRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent over iMessage.
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsImessage struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsImessageRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsImessage) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsImessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsImessageRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsImessageRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsImessageRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Outside AI tools connected over MCP.
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsMcp struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsMcpRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsMcp) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsMcp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsMcpRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsMcpRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsMcpRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Slack.
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsSlack struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsSlackRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsSlack) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsSlack) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsSlackRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsSlackRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsSlackRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Telegram.
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsTelegram struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsTelegramRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsTelegram) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsTelegram) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsTelegramRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsTelegramRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsTelegramRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield chat in the web app.
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsWeb struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsWebRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsWeb) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsWeb) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsWebRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsWebRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentChannelsWebRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAgentRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// API keys in this area. Leave out to inherit root API access. When set, its own
// role limit applies instead of the root limit, so an `ALLOWED` access here needs
// its own `role` (400 otherwise).
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAPI struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAPIRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAPI) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAPI) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAPIRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAPIRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditAPIRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Members changing this area in the app. Leave out to follow root `edit.ui`. When
// set, its own role limit applies instead of the root limit, so an `ALLOWED`
// access here needs its own `role` (400 otherwise).
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditUi struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditUiRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditUi) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditUi) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditUiRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditUiRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyAreaEditUiRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyUpdateResponseDiffObjectValueObject5 struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app, `SELECTIVE`,
	// lowered to `limit` when `limit` is stricter. Existing accounts above `limit` act
	// as this value too, or as `limit` when it is left out.
	//
	// Any of "OFF", "BIDIRECTIONAL", "SELECTIVE", "AUTO".
	DefaultValue string `json:"defaultValue"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	//
	// Any of "OFF", "BIDIRECTIONAL", "SELECTIVE", "AUTO".
	Limit string `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject5) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject5) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyUpdateResponseDiffObjectValueObject6 struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app, `FULL`,
	// lowered to `limit` when `limit` is stricter. Existing accounts above `limit` act
	// as this value too, or as `limit` when it is left out.
	//
	// Any of "METADATA", "SELECTED", "FULL".
	DefaultValue string `json:"defaultValue"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	//
	// Any of "METADATA", "SELECTED", "FULL".
	Limit string `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject6) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject6) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyUpdateResponseDiffObjectValueObject7 struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app,
	// `NON_PUBLIC_ONLY` (not the setting’s stored default, `NON_PUBLIC_AND_PUBLIC`),
	// lowered to `limit` when `limit` is stricter. Existing accounts above `limit` act
	// as this value too, or as `limit` when it is left out.
	//
	// Any of "NON_PUBLIC_ONLY", "NON_PUBLIC_AND_PUBLIC".
	DefaultValue string `json:"defaultValue"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	//
	// Any of "NON_PUBLIC_ONLY", "NON_PUBLIC_AND_PUBLIC".
	Limit string `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject7) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject7) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyUpdateResponseDiffObjectValueObject8 struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app, `false`,
	// lowered to `limit` when `limit` is stricter. Existing accounts above `limit` act
	// as this value too, or as `limit` when it is left out.
	DefaultValue bool `json:"defaultValue"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	Limit bool `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject8) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject8) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyUpdateResponseDiffObjectValueObject9 struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app, `1`, lowered
	// to `limit` when `limit` is stricter. Existing accounts above `limit` act as this
	// value too, or as `limit` when it is left out.
	DefaultValue int64 `json:"defaultValue"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	Limit int64 `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject9) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject9) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyUpdateResponseDiffObjectValueObject10 struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start at `CREATE`; sync still applies `limit`.
	//
	// Any of "SUGGEST", "CREATE".
	DefaultValue string `json:"defaultValue"`
	// The loosest value any account in the workspace acts on. Leave out for no limit.
	// Applies to every account when mail and meetings sync, including accounts already
	// above it.
	//
	// Any of "SUGGEST", "CREATE".
	Limit string `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject10) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject10) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Bounds on members’ own connected account settings, by setting. A setting left
// out has no limit and starts at the product default.
type WorkspacePolicyUpdateResponseDiffObjectValueObject11 struct {
	// Whether mail and meetings create account and contact records or suggest them for
	// review.
	AccountContactRecordCreationAction WorkspacePolicyUpdateResponseDiffObjectValueObject11AccountContactRecordCreationAction `json:"accountContactRecordCreationAction"`
	// Whether mail and meetings create account records. Send the same `limit` and
	// `defaultValue` for `accountRecordCreation` and `contactRecordCreation` (400
	// otherwise): the app sets both with one control.
	AccountRecordCreation WorkspacePolicyUpdateResponseDiffObjectValueObject11AccountRecordCreation `json:"accountRecordCreation"`
	// How many months of past mail and meetings to sync when an account connects, and
	// how far back a member may extend it.
	BackfillMonths WorkspacePolicyUpdateResponseDiffObjectValueObject11BackfillMonths `json:"backfillMonths"`
	// Whether mail and meetings create contact records. Send the same `limit` and
	// `defaultValue` for `accountRecordCreation` and `contactRecordCreation` (400
	// otherwise): the app sets both with one control.
	ContactRecordCreation WorkspacePolicyUpdateResponseDiffObjectValueObject11ContactRecordCreation `json:"contactRecordCreation"`
	// Default visibility of synced mail and meetings. `SELECTED` (Inherit record
	// access) is accepted only where Access control is on for mail and meetings (400
	// otherwise).
	DefaultInteractionPrivacySettings WorkspacePolicyUpdateResponseDiffObjectValueObject11DefaultInteractionPrivacySettings `json:"defaultInteractionPrivacySettings"`
	// Whether meetings with only internal teammates are synced.
	IncludeInternalMeetings WorkspacePolicyUpdateResponseDiffObjectValueObject11IncludeInternalMeetings `json:"includeInternalMeetings"`
	// Whether mail and meetings from public email domains are synced.
	SalesInteractionDomains WorkspacePolicyUpdateResponseDiffObjectValueObject11SalesInteractionDomains `json:"salesInteractionDomains"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AccountContactRecordCreationAction respjson.Field
		AccountRecordCreation              respjson.Field
		BackfillMonths                     respjson.Field
		ContactRecordCreation              respjson.Field
		DefaultInteractionPrivacySettings  respjson.Field
		IncludeInternalMeetings            respjson.Field
		SalesInteractionDomains            respjson.Field
		ExtraFields                        map[string]respjson.Field
		raw                                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject11) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject11) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether mail and meetings create account and contact records or suggest them for
// review.
type WorkspacePolicyUpdateResponseDiffObjectValueObject11AccountContactRecordCreationAction struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start at `CREATE`; sync still applies `limit`.
	//
	// Any of "SUGGEST", "CREATE".
	DefaultValue string `json:"defaultValue"`
	// The loosest value any account in the workspace acts on. Leave out for no limit.
	// Applies to every account when mail and meetings sync, including accounts already
	// above it.
	//
	// Any of "SUGGEST", "CREATE".
	Limit string `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject11AccountContactRecordCreationAction) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject11AccountContactRecordCreationAction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether mail and meetings create account records. Send the same `limit` and
// `defaultValue` for `accountRecordCreation` and `contactRecordCreation` (400
// otherwise): the app sets both with one control.
type WorkspacePolicyUpdateResponseDiffObjectValueObject11AccountRecordCreation struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app, `SELECTIVE`,
	// lowered to `limit` when `limit` is stricter. Existing accounts above `limit` act
	// as this value too, or as `limit` when it is left out.
	//
	// Any of "OFF", "BIDIRECTIONAL", "SELECTIVE", "AUTO".
	DefaultValue string `json:"defaultValue"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	//
	// Any of "OFF", "BIDIRECTIONAL", "SELECTIVE", "AUTO".
	Limit string `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject11AccountRecordCreation) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject11AccountRecordCreation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How many months of past mail and meetings to sync when an account connects, and
// how far back a member may extend it.
type WorkspacePolicyUpdateResponseDiffObjectValueObject11BackfillMonths struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app, `1`, lowered
	// to `limit` when `limit` is stricter. Existing accounts above `limit` act as this
	// value too, or as `limit` when it is left out.
	DefaultValue int64 `json:"defaultValue"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	Limit int64 `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject11BackfillMonths) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject11BackfillMonths) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether mail and meetings create contact records. Send the same `limit` and
// `defaultValue` for `accountRecordCreation` and `contactRecordCreation` (400
// otherwise): the app sets both with one control.
type WorkspacePolicyUpdateResponseDiffObjectValueObject11ContactRecordCreation struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app, `SELECTIVE`,
	// lowered to `limit` when `limit` is stricter. Existing accounts above `limit` act
	// as this value too, or as `limit` when it is left out.
	//
	// Any of "OFF", "BIDIRECTIONAL", "SELECTIVE", "AUTO".
	DefaultValue string `json:"defaultValue"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	//
	// Any of "OFF", "BIDIRECTIONAL", "SELECTIVE", "AUTO".
	Limit string `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject11ContactRecordCreation) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject11ContactRecordCreation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Default visibility of synced mail and meetings. `SELECTED` (Inherit record
// access) is accepted only where Access control is on for mail and meetings (400
// otherwise).
type WorkspacePolicyUpdateResponseDiffObjectValueObject11DefaultInteractionPrivacySettings struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app, `FULL`,
	// lowered to `limit` when `limit` is stricter. Existing accounts above `limit` act
	// as this value too, or as `limit` when it is left out.
	//
	// Any of "METADATA", "SELECTED", "FULL".
	DefaultValue string `json:"defaultValue"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	//
	// Any of "METADATA", "SELECTED", "FULL".
	Limit string `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject11DefaultInteractionPrivacySettings) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject11DefaultInteractionPrivacySettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether meetings with only internal teammates are synced.
type WorkspacePolicyUpdateResponseDiffObjectValueObject11IncludeInternalMeetings struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app, `false`,
	// lowered to `limit` when `limit` is stricter. Existing accounts above `limit` act
	// as this value too, or as `limit` when it is left out.
	DefaultValue bool `json:"defaultValue"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	Limit bool `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject11IncludeInternalMeetings) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject11IncludeInternalMeetings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether mail and meetings from public email domains are synced.
type WorkspacePolicyUpdateResponseDiffObjectValueObject11SalesInteractionDomains struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app,
	// `NON_PUBLIC_ONLY` (not the setting’s stored default, `NON_PUBLIC_AND_PUBLIC`),
	// lowered to `limit` when `limit` is stricter. Existing accounts above `limit` act
	// as this value too, or as `limit` when it is left out.
	//
	// Any of "NON_PUBLIC_ONLY", "NON_PUBLIC_AND_PUBLIC".
	DefaultValue string `json:"defaultValue"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	//
	// Any of "NON_PUBLIC_ONLY", "NON_PUBLIC_AND_PUBLIC".
	Limit string `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject11SalesInteractionDomains) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject11SalesInteractionDomains) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsArea struct {
	// Who may change this area, restating only what differs from root `edit`. Leave
	// out to follow root `edit`.
	Edit WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEdit `json:"edit"`
	// Bounds on members’ own connected account settings, by setting. A setting left
	// out has no limit and starts at the product default.
	Settings WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettings `json:"settings"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Edit        respjson.Field
		Settings    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsArea) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsArea) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who may change this area, restating only what differs from root `edit`. Leave
// out to follow root `edit`.
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEdit struct {
	// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
	// follow root `edit.agent`.
	Agent WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgent `json:"agent"`
	// API keys in this area. Leave out to inherit root API access. When set, its own
	// role limit applies instead of the root limit, so an `ALLOWED` access here needs
	// its own `role` (400 otherwise).
	API WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAPI `json:"api"`
	// Members changing this area in the app. Leave out to follow root `edit.ui`. When
	// set, its own role limit applies instead of the root limit, so an `ALLOWED`
	// access here needs its own `role` (400 otherwise).
	Ui WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditUi `json:"ui"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Agent       respjson.Field
		API         respjson.Field
		Ui          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEdit) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEdit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
// follow root `edit.agent`.
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgent struct {
	// Channel statuses in this area take precedence over the area agent status, then
	// root channel status, then root agent status. The role limit comes from the first
	// of them, in the same order, that sets a status; a role set without a status on
	// the way only narrows it.
	Channels WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannels `json:"channels"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentRole `json:"role"`
	// Leave out to follow root `edit.agent`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Channels    respjson.Field
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgent) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Channel statuses in this area take precedence over the area agent status, then
// root channel status, then root agent status. The role limit comes from the first
// of them, in the same order, that sets a status; a role set without a status on
// the way only narrows it.
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannels struct {
	// Automations.
	Automation WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsAutomation `json:"automation"`
	// The Lightfield agent over iMessage.
	Imessage WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsImessage `json:"imessage"`
	// Outside AI tools connected over MCP.
	Mcp WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsMcp `json:"mcp"`
	// The Lightfield agent in Slack.
	Slack WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsSlack `json:"slack"`
	// The Lightfield agent in Telegram.
	Telegram WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsTelegram `json:"telegram"`
	// Lightfield chat in the web app.
	Web WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsWeb `json:"web"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Automation  respjson.Field
		Imessage    respjson.Field
		Mcp         respjson.Field
		Slack       respjson.Field
		Telegram    respjson.Field
		Web         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannels) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannels) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Automations.
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsAutomation struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsAutomationRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsAutomation) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsAutomation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsAutomationRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsAutomationRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsAutomationRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent over iMessage.
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsImessage struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsImessageRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsImessage) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsImessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsImessageRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsImessageRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsImessageRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Outside AI tools connected over MCP.
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsMcp struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsMcpRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsMcp) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsMcp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsMcpRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsMcpRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsMcpRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Slack.
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsSlack struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsSlackRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsSlack) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsSlack) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsSlackRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsSlackRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsSlackRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Telegram.
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsTelegram struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsTelegramRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsTelegram) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsTelegram) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsTelegramRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsTelegramRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsTelegramRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield chat in the web app.
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsWeb struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsWebRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsWeb) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsWeb) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsWebRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsWebRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentChannelsWebRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAgentRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// API keys in this area. Leave out to inherit root API access. When set, its own
// role limit applies instead of the root limit, so an `ALLOWED` access here needs
// its own `role` (400 otherwise).
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAPI struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAPIRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAPI) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAPI) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAPIRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAPIRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditAPIRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Members changing this area in the app. Leave out to follow root `edit.ui`. When
// set, its own role limit applies instead of the root limit, so an `ALLOWED`
// access here needs its own `role` (400 otherwise).
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditUi struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditUiRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditUi) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditUi) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditUiRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditUiRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaEditUiRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Bounds on members’ own connected account settings, by setting. A setting left
// out has no limit and starts at the product default.
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettings struct {
	// Whether mail and meetings create account and contact records or suggest them for
	// review.
	AccountContactRecordCreationAction WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettingsAccountContactRecordCreationAction `json:"accountContactRecordCreationAction"`
	// Whether mail and meetings create account records. Send the same `limit` and
	// `defaultValue` for `accountRecordCreation` and `contactRecordCreation` (400
	// otherwise): the app sets both with one control.
	AccountRecordCreation WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettingsAccountRecordCreation `json:"accountRecordCreation"`
	// How many months of past mail and meetings to sync when an account connects, and
	// how far back a member may extend it.
	BackfillMonths WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettingsBackfillMonths `json:"backfillMonths"`
	// Whether mail and meetings create contact records. Send the same `limit` and
	// `defaultValue` for `accountRecordCreation` and `contactRecordCreation` (400
	// otherwise): the app sets both with one control.
	ContactRecordCreation WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettingsContactRecordCreation `json:"contactRecordCreation"`
	// Default visibility of synced mail and meetings. `SELECTED` (Inherit record
	// access) is accepted only where Access control is on for mail and meetings (400
	// otherwise).
	DefaultInteractionPrivacySettings WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettingsDefaultInteractionPrivacySettings `json:"defaultInteractionPrivacySettings"`
	// Whether meetings with only internal teammates are synced.
	IncludeInternalMeetings WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettingsIncludeInternalMeetings `json:"includeInternalMeetings"`
	// Whether mail and meetings from public email domains are synced.
	SalesInteractionDomains WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettingsSalesInteractionDomains `json:"salesInteractionDomains"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AccountContactRecordCreationAction respjson.Field
		AccountRecordCreation              respjson.Field
		BackfillMonths                     respjson.Field
		ContactRecordCreation              respjson.Field
		DefaultInteractionPrivacySettings  respjson.Field
		IncludeInternalMeetings            respjson.Field
		SalesInteractionDomains            respjson.Field
		ExtraFields                        map[string]respjson.Field
		raw                                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettings) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether mail and meetings create account and contact records or suggest them for
// review.
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettingsAccountContactRecordCreationAction struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start at `CREATE`; sync still applies `limit`.
	//
	// Any of "SUGGEST", "CREATE".
	DefaultValue string `json:"defaultValue"`
	// The loosest value any account in the workspace acts on. Leave out for no limit.
	// Applies to every account when mail and meetings sync, including accounts already
	// above it.
	//
	// Any of "SUGGEST", "CREATE".
	Limit string `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettingsAccountContactRecordCreationAction) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettingsAccountContactRecordCreationAction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether mail and meetings create account records. Send the same `limit` and
// `defaultValue` for `accountRecordCreation` and `contactRecordCreation` (400
// otherwise): the app sets both with one control.
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettingsAccountRecordCreation struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app, `SELECTIVE`,
	// lowered to `limit` when `limit` is stricter. Existing accounts above `limit` act
	// as this value too, or as `limit` when it is left out.
	//
	// Any of "OFF", "BIDIRECTIONAL", "SELECTIVE", "AUTO".
	DefaultValue string `json:"defaultValue"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	//
	// Any of "OFF", "BIDIRECTIONAL", "SELECTIVE", "AUTO".
	Limit string `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettingsAccountRecordCreation) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettingsAccountRecordCreation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How many months of past mail and meetings to sync when an account connects, and
// how far back a member may extend it.
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettingsBackfillMonths struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app, `1`, lowered
	// to `limit` when `limit` is stricter. Existing accounts above `limit` act as this
	// value too, or as `limit` when it is left out.
	DefaultValue int64 `json:"defaultValue"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	Limit int64 `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettingsBackfillMonths) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettingsBackfillMonths) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether mail and meetings create contact records. Send the same `limit` and
// `defaultValue` for `accountRecordCreation` and `contactRecordCreation` (400
// otherwise): the app sets both with one control.
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettingsContactRecordCreation struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app, `SELECTIVE`,
	// lowered to `limit` when `limit` is stricter. Existing accounts above `limit` act
	// as this value too, or as `limit` when it is left out.
	//
	// Any of "OFF", "BIDIRECTIONAL", "SELECTIVE", "AUTO".
	DefaultValue string `json:"defaultValue"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	//
	// Any of "OFF", "BIDIRECTIONAL", "SELECTIVE", "AUTO".
	Limit string `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettingsContactRecordCreation) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettingsContactRecordCreation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Default visibility of synced mail and meetings. `SELECTED` (Inherit record
// access) is accepted only where Access control is on for mail and meetings (400
// otherwise).
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettingsDefaultInteractionPrivacySettings struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app, `FULL`,
	// lowered to `limit` when `limit` is stricter. Existing accounts above `limit` act
	// as this value too, or as `limit` when it is left out.
	//
	// Any of "METADATA", "SELECTED", "FULL".
	DefaultValue string `json:"defaultValue"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	//
	// Any of "METADATA", "SELECTED", "FULL".
	Limit string `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettingsDefaultInteractionPrivacySettings) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettingsDefaultInteractionPrivacySettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether meetings with only internal teammates are synced.
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettingsIncludeInternalMeetings struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app, `false`,
	// lowered to `limit` when `limit` is stricter. Existing accounts above `limit` act
	// as this value too, or as `limit` when it is left out.
	DefaultValue bool `json:"defaultValue"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	Limit bool `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettingsIncludeInternalMeetings) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettingsIncludeInternalMeetings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether mail and meetings from public email domains are synced.
type WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettingsSalesInteractionDomains struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app,
	// `NON_PUBLIC_ONLY` (not the setting’s stored default, `NON_PUBLIC_AND_PUBLIC`),
	// lowered to `limit` when `limit` is stricter. Existing accounts above `limit` act
	// as this value too, or as `limit` when it is left out.
	//
	// Any of "NON_PUBLIC_ONLY", "NON_PUBLIC_AND_PUBLIC".
	DefaultValue string `json:"defaultValue"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	//
	// Any of "NON_PUBLIC_ONLY", "NON_PUBLIC_AND_PUBLIC".
	Limit string `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettingsSalesInteractionDomains) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueWorkspacePolicyConnectedAccountsAreaSettingsSalesInteractionDomains) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyUpdateResponseDiffObjectValueStatus struct {
	// Leave out to follow its group.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueStatus) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseDiffObjectValueStatus) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyUpdateResponseDiffObjectValueMapItem struct {
	// Leave out to follow its group.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueMapItem) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseDiffObjectValueMapItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyUpdateResponseDiffObjectValueObject12 struct {
	// Exceptions by connector id, e.g. `LINEAR`. A connector not listed follows
	// `catalog.status`.
	Servers map[string]WorkspacePolicyUpdateResponseDiffObjectValueObject12Server `json:"servers"`
	// The default for catalog connectors: `BLOCKED` makes `servers` an allowlist,
	// `ALLOWED` a blocklist. Leave out for `ALLOWED`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Servers     respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject12) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject12) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyUpdateResponseDiffObjectValueObject12Server struct {
	// Leave out to follow its group.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject12Server) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject12Server) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyUpdateResponseDiffObjectValueObject13 struct {
	// Exceptions by lowercase hostname, e.g. `mcp.example.com`. A host not listed
	// follows `custom.status`. An entry matches the hostname in the server URL, not
	// the server behind it, so blocking a host doesn’t block another name or IP
	// address for the same server; to control which servers members reach, set
	// `custom.status` to `BLOCKED` and list the allowed hosts.
	Servers map[string]WorkspacePolicyUpdateResponseDiffObjectValueObject13Server `json:"servers"`
	// The default for custom MCP servers: `BLOCKED` makes `servers` an allowlist,
	// `ALLOWED` a blocklist. Leave out for `ALLOWED`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Servers     respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject13) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject13) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyUpdateResponseDiffObjectValueObject13Server struct {
	// Leave out to follow its group.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject13Server) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject13Server) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyUpdateResponseDiffObjectValueObject14 struct {
	// Lightfield’s built-in connector catalog.
	Catalog WorkspacePolicyUpdateResponseDiffObjectValueObject14Catalog `json:"catalog"`
	// MCP servers added by URL, including admin-defined connectors.
	Custom WorkspacePolicyUpdateResponseDiffObjectValueObject14Custom `json:"custom"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Catalog     respjson.Field
		Custom      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject14) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject14) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield’s built-in connector catalog.
type WorkspacePolicyUpdateResponseDiffObjectValueObject14Catalog struct {
	// Exceptions by connector id, e.g. `LINEAR`. A connector not listed follows
	// `catalog.status`.
	Servers map[string]WorkspacePolicyUpdateResponseDiffObjectValueObject14CatalogServer `json:"servers"`
	// The default for catalog connectors: `BLOCKED` makes `servers` an allowlist,
	// `ALLOWED` a blocklist. Leave out for `ALLOWED`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Servers     respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject14Catalog) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject14Catalog) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyUpdateResponseDiffObjectValueObject14CatalogServer struct {
	// Leave out to follow its group.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject14CatalogServer) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject14CatalogServer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// MCP servers added by URL, including admin-defined connectors.
type WorkspacePolicyUpdateResponseDiffObjectValueObject14Custom struct {
	// Exceptions by lowercase hostname, e.g. `mcp.example.com`. A host not listed
	// follows `custom.status`. An entry matches the hostname in the server URL, not
	// the server behind it, so blocking a host doesn’t block another name or IP
	// address for the same server; to control which servers members reach, set
	// `custom.status` to `BLOCKED` and list the allowed hosts.
	Servers map[string]WorkspacePolicyUpdateResponseDiffObjectValueObject14CustomServer `json:"servers"`
	// The default for custom MCP servers: `BLOCKED` makes `servers` an allowlist,
	// `ALLOWED` a blocklist. Leave out for `ALLOWED`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Servers     respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject14Custom) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject14Custom) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyUpdateResponseDiffObjectValueObject14CustomServer struct {
	// Leave out to follow its group.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject14CustomServer) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject14CustomServer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// What members may connect and use, by setting.
type WorkspacePolicyUpdateResponseDiffObjectValueMcp struct {
	// Which MCP servers members may install and use. Leave out to allow every MCP
	// server. Checked when a member installs a catalog connector, when an admin adds a
	// custom MCP server, when a member connects to one, and each time chat or an
	// automation uses a connection, so blocking a server also stops connections made
	// before.
	Mcp WorkspacePolicyUpdateResponseDiffObjectValueMcpMcp `json:"mcp"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Mcp         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueMcp) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseDiffObjectValueMcp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Which MCP servers members may install and use. Leave out to allow every MCP
// server. Checked when a member installs a catalog connector, when an admin adds a
// custom MCP server, when a member connects to one, and each time chat or an
// automation uses a connection, so blocking a server also stops connections made
// before.
type WorkspacePolicyUpdateResponseDiffObjectValueMcpMcp struct {
	// Lightfield’s built-in connector catalog.
	Catalog WorkspacePolicyUpdateResponseDiffObjectValueMcpMcpCatalog `json:"catalog"`
	// MCP servers added by URL, including admin-defined connectors.
	Custom WorkspacePolicyUpdateResponseDiffObjectValueMcpMcpCustom `json:"custom"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Catalog     respjson.Field
		Custom      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueMcpMcp) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseDiffObjectValueMcpMcp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield’s built-in connector catalog.
type WorkspacePolicyUpdateResponseDiffObjectValueMcpMcpCatalog struct {
	// Exceptions by connector id, e.g. `LINEAR`. A connector not listed follows
	// `catalog.status`.
	Servers map[string]WorkspacePolicyUpdateResponseDiffObjectValueMcpMcpCatalogServer `json:"servers"`
	// The default for catalog connectors: `BLOCKED` makes `servers` an allowlist,
	// `ALLOWED` a blocklist. Leave out for `ALLOWED`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Servers     respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueMcpMcpCatalog) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueMcpMcpCatalog) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyUpdateResponseDiffObjectValueMcpMcpCatalogServer struct {
	// Leave out to follow its group.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueMcpMcpCatalogServer) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueMcpMcpCatalogServer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// MCP servers added by URL, including admin-defined connectors.
type WorkspacePolicyUpdateResponseDiffObjectValueMcpMcpCustom struct {
	// Exceptions by lowercase hostname, e.g. `mcp.example.com`. A host not listed
	// follows `custom.status`. An entry matches the hostname in the server URL, not
	// the server behind it, so blocking a host doesn’t block another name or IP
	// address for the same server; to control which servers members reach, set
	// `custom.status` to `BLOCKED` and list the allowed hosts.
	Servers map[string]WorkspacePolicyUpdateResponseDiffObjectValueMcpMcpCustomServer `json:"servers"`
	// The default for custom MCP servers: `BLOCKED` makes `servers` an allowlist,
	// `ALLOWED` a blocklist. Leave out for `ALLOWED`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Servers     respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueMcpMcpCustom) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseDiffObjectValueMcpMcpCustom) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyUpdateResponseDiffObjectValueMcpMcpCustomServer struct {
	// Leave out to follow its group.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueMcpMcpCustomServer) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueMcpMcpCustomServer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyUpdateResponseDiffObjectValueObject15 struct {
	// Who may change this area, restating only what differs from root `edit`. Leave
	// out to follow root `edit`.
	Edit WorkspacePolicyUpdateResponseDiffObjectValueObject15Edit `json:"edit"`
	// What members may connect and use, by setting.
	Settings WorkspacePolicyUpdateResponseDiffObjectValueObject15Settings `json:"settings"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Edit        respjson.Field
		Settings    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject15) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject15) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who may change this area, restating only what differs from root `edit`. Leave
// out to follow root `edit`.
type WorkspacePolicyUpdateResponseDiffObjectValueObject15Edit struct {
	// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
	// follow root `edit.agent`.
	Agent WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgent `json:"agent"`
	// API keys in this area. Leave out to inherit root API access. When set, its own
	// role limit applies instead of the root limit, so an `ALLOWED` access here needs
	// its own `role` (400 otherwise).
	API WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAPI `json:"api"`
	// Members changing this area in the app. Leave out to follow root `edit.ui`. When
	// set, its own role limit applies instead of the root limit, so an `ALLOWED`
	// access here needs its own `role` (400 otherwise).
	Ui WorkspacePolicyUpdateResponseDiffObjectValueObject15EditUi `json:"ui"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Agent       respjson.Field
		API         respjson.Field
		Ui          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject15Edit) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject15Edit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
// follow root `edit.agent`.
type WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgent struct {
	// Channel statuses in this area take precedence over the area agent status, then
	// root channel status, then root agent status. The role limit comes from the first
	// of them, in the same order, that sets a status; a role set without a status on
	// the way only narrows it.
	Channels WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannels `json:"channels"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentRole `json:"role"`
	// Leave out to follow root `edit.agent`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Channels    respjson.Field
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgent) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Channel statuses in this area take precedence over the area agent status, then
// root channel status, then root agent status. The role limit comes from the first
// of them, in the same order, that sets a status; a role set without a status on
// the way only narrows it.
type WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannels struct {
	// Automations.
	Automation WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsAutomation `json:"automation"`
	// The Lightfield agent over iMessage.
	Imessage WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsImessage `json:"imessage"`
	// Outside AI tools connected over MCP.
	Mcp WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsMcp `json:"mcp"`
	// The Lightfield agent in Slack.
	Slack WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsSlack `json:"slack"`
	// The Lightfield agent in Telegram.
	Telegram WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsTelegram `json:"telegram"`
	// Lightfield chat in the web app.
	Web WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsWeb `json:"web"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Automation  respjson.Field
		Imessage    respjson.Field
		Mcp         respjson.Field
		Slack       respjson.Field
		Telegram    respjson.Field
		Web         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannels) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannels) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Automations.
type WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsAutomation struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsAutomationRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsAutomation) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsAutomation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsAutomationRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsAutomationRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsAutomationRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent over iMessage.
type WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsImessage struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsImessageRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsImessage) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsImessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsImessageRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsImessageRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsImessageRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Outside AI tools connected over MCP.
type WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsMcp struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsMcpRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsMcp) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsMcp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsMcpRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsMcpRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsMcpRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Slack.
type WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsSlack struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsSlackRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsSlack) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsSlack) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsSlackRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsSlackRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsSlackRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Telegram.
type WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsTelegram struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsTelegramRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsTelegram) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsTelegram) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsTelegramRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsTelegramRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsTelegramRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield chat in the web app.
type WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsWeb struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsWebRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsWeb) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsWeb) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsWebRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsWebRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentChannelsWebRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAgentRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// API keys in this area. Leave out to inherit root API access. When set, its own
// role limit applies instead of the root limit, so an `ALLOWED` access here needs
// its own `role` (400 otherwise).
type WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAPI struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAPIRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAPI) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAPI) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAPIRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAPIRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject15EditAPIRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Members changing this area in the app. Leave out to follow root `edit.ui`. When
// set, its own role limit applies instead of the root limit, so an `ALLOWED`
// access here needs its own `role` (400 otherwise).
type WorkspacePolicyUpdateResponseDiffObjectValueObject15EditUi struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject15EditUiRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject15EditUi) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject15EditUi) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject15EditUiRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject15EditUiRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject15EditUiRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// What members may connect and use, by setting.
type WorkspacePolicyUpdateResponseDiffObjectValueObject15Settings struct {
	// Which MCP servers members may install and use. Leave out to allow every MCP
	// server. Checked when a member installs a catalog connector, when an admin adds a
	// custom MCP server, when a member connects to one, and each time chat or an
	// automation uses a connection, so blocking a server also stops connections made
	// before.
	Mcp WorkspacePolicyUpdateResponseDiffObjectValueObject15SettingsMcp `json:"mcp"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Mcp         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject15Settings) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject15Settings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Which MCP servers members may install and use. Leave out to allow every MCP
// server. Checked when a member installs a catalog connector, when an admin adds a
// custom MCP server, when a member connects to one, and each time chat or an
// automation uses a connection, so blocking a server also stops connections made
// before.
type WorkspacePolicyUpdateResponseDiffObjectValueObject15SettingsMcp struct {
	// Lightfield’s built-in connector catalog.
	Catalog WorkspacePolicyUpdateResponseDiffObjectValueObject15SettingsMcpCatalog `json:"catalog"`
	// MCP servers added by URL, including admin-defined connectors.
	Custom WorkspacePolicyUpdateResponseDiffObjectValueObject15SettingsMcpCustom `json:"custom"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Catalog     respjson.Field
		Custom      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject15SettingsMcp) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject15SettingsMcp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield’s built-in connector catalog.
type WorkspacePolicyUpdateResponseDiffObjectValueObject15SettingsMcpCatalog struct {
	// Exceptions by connector id, e.g. `LINEAR`. A connector not listed follows
	// `catalog.status`.
	Servers map[string]WorkspacePolicyUpdateResponseDiffObjectValueObject15SettingsMcpCatalogServer `json:"servers"`
	// The default for catalog connectors: `BLOCKED` makes `servers` an allowlist,
	// `ALLOWED` a blocklist. Leave out for `ALLOWED`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Servers     respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject15SettingsMcpCatalog) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject15SettingsMcpCatalog) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyUpdateResponseDiffObjectValueObject15SettingsMcpCatalogServer struct {
	// Leave out to follow its group.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject15SettingsMcpCatalogServer) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject15SettingsMcpCatalogServer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// MCP servers added by URL, including admin-defined connectors.
type WorkspacePolicyUpdateResponseDiffObjectValueObject15SettingsMcpCustom struct {
	// Exceptions by lowercase hostname, e.g. `mcp.example.com`. A host not listed
	// follows `custom.status`. An entry matches the hostname in the server URL, not
	// the server behind it, so blocking a host doesn’t block another name or IP
	// address for the same server; to control which servers members reach, set
	// `custom.status` to `BLOCKED` and list the allowed hosts.
	Servers map[string]WorkspacePolicyUpdateResponseDiffObjectValueObject15SettingsMcpCustomServer `json:"servers"`
	// The default for custom MCP servers: `BLOCKED` makes `servers` an allowlist,
	// `ALLOWED` a blocklist. Leave out for `ALLOWED`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Servers     respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject15SettingsMcpCustom) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject15SettingsMcpCustom) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyUpdateResponseDiffObjectValueObject15SettingsMcpCustomServer struct {
	// Leave out to follow its group.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject15SettingsMcpCustomServer) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject15SettingsMcpCustomServer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Overrides of root `edit` for one area of configuration. An area left out, or set
// to `{}`, follows root `edit`; an access an area leaves out follows the same
// access in root `edit`. `connectedAccounts.edit`, `connections.edit` are stored
// and returned but not enforced yet.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16 struct {
	// Automations. A member’s own personal automations aren’t covered when they create
	// or edit them through their Assistant; edits from the app are.
	Automations WorkspacePolicyUpdateResponseDiffObjectValueObject16Automations `json:"automations"`
	// Connected accounts: the starting value and limit of members’ mail and calendar
	// settings.
	ConnectedAccounts WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccounts `json:"connectedAccounts"`
	// Connections: which MCP servers members may install and use.
	Connections WorkspacePolicyUpdateResponseDiffObjectValueObject16Connections `json:"connections"`
	// Data model: objects, fields, relationships, pipelines, validation rules and
	// permissions (groups and object-level rules).
	DataModel WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModel `json:"dataModel"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Automations       respjson.Field
		ConnectedAccounts respjson.Field
		Connections       respjson.Field
		DataModel         respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Automations. A member’s own personal automations aren’t covered when they create
// or edit them through their Assistant; edits from the app are.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16Automations struct {
	// Who may change this area, restating only what differs from root `edit`. Leave
	// out to follow root `edit`.
	Edit WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEdit `json:"edit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Edit        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16Automations) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16Automations) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who may change this area, restating only what differs from root `edit`. Leave
// out to follow root `edit`.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEdit struct {
	// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
	// follow root `edit.agent`.
	Agent WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgent `json:"agent"`
	// API keys in this area. Leave out to inherit root API access. When set, its own
	// role limit applies instead of the root limit, so an `ALLOWED` access here needs
	// its own `role` (400 otherwise).
	API WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAPI `json:"api"`
	// Members changing this area in the app. Leave out to follow root `edit.ui`. When
	// set, its own role limit applies instead of the root limit, so an `ALLOWED`
	// access here needs its own `role` (400 otherwise).
	Ui WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditUi `json:"ui"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Agent       respjson.Field
		API         respjson.Field
		Ui          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEdit) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEdit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
// follow root `edit.agent`.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgent struct {
	// Channel statuses in this area take precedence over the area agent status, then
	// root channel status, then root agent status. The role limit comes from the first
	// of them, in the same order, that sets a status; a role set without a status on
	// the way only narrows it.
	Channels WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannels `json:"channels"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentRole `json:"role"`
	// Leave out to follow root `edit.agent`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Channels    respjson.Field
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgent) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Channel statuses in this area take precedence over the area agent status, then
// root channel status, then root agent status. The role limit comes from the first
// of them, in the same order, that sets a status; a role set without a status on
// the way only narrows it.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannels struct {
	// Automations.
	Automation WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsAutomation `json:"automation"`
	// The Lightfield agent over iMessage.
	Imessage WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsImessage `json:"imessage"`
	// Outside AI tools connected over MCP.
	Mcp WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsMcp `json:"mcp"`
	// The Lightfield agent in Slack.
	Slack WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsSlack `json:"slack"`
	// The Lightfield agent in Telegram.
	Telegram WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsTelegram `json:"telegram"`
	// Lightfield chat in the web app.
	Web WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsWeb `json:"web"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Automation  respjson.Field
		Imessage    respjson.Field
		Mcp         respjson.Field
		Slack       respjson.Field
		Telegram    respjson.Field
		Web         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannels) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannels) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Automations.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsAutomation struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsAutomationRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsAutomation) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsAutomation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsAutomationRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsAutomationRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsAutomationRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent over iMessage.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsImessage struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsImessageRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsImessage) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsImessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsImessageRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsImessageRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsImessageRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Outside AI tools connected over MCP.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsMcp struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsMcpRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsMcp) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsMcp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsMcpRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsMcpRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsMcpRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Slack.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsSlack struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsSlackRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsSlack) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsSlack) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsSlackRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsSlackRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsSlackRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Telegram.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsTelegram struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsTelegramRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsTelegram) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsTelegram) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsTelegramRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsTelegramRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsTelegramRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield chat in the web app.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsWeb struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsWebRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsWeb) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsWeb) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsWebRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsWebRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentChannelsWebRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAgentRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// API keys in this area. Leave out to inherit root API access. When set, its own
// role limit applies instead of the root limit, so an `ALLOWED` access here needs
// its own `role` (400 otherwise).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAPI struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAPIRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAPI) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAPI) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAPIRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAPIRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditAPIRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Members changing this area in the app. Leave out to follow root `edit.ui`. When
// set, its own role limit applies instead of the root limit, so an `ALLOWED`
// access here needs its own `role` (400 otherwise).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditUi struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditUiRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditUi) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditUi) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditUiRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditUiRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16AutomationsEditUiRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Connected accounts: the starting value and limit of members’ mail and calendar
// settings.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccounts struct {
	// Who may change this area, restating only what differs from root `edit`. Leave
	// out to follow root `edit`.
	Edit WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEdit `json:"edit"`
	// Bounds on members’ own connected account settings, by setting. A setting left
	// out has no limit and starts at the product default.
	Settings WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsSettings `json:"settings"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Edit        respjson.Field
		Settings    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccounts) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccounts) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who may change this area, restating only what differs from root `edit`. Leave
// out to follow root `edit`.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEdit struct {
	// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
	// follow root `edit.agent`.
	Agent WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgent `json:"agent"`
	// API keys in this area. Leave out to inherit root API access. When set, its own
	// role limit applies instead of the root limit, so an `ALLOWED` access here needs
	// its own `role` (400 otherwise).
	API WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAPI `json:"api"`
	// Members changing this area in the app. Leave out to follow root `edit.ui`. When
	// set, its own role limit applies instead of the root limit, so an `ALLOWED`
	// access here needs its own `role` (400 otherwise).
	Ui WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditUi `json:"ui"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Agent       respjson.Field
		API         respjson.Field
		Ui          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEdit) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEdit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
// follow root `edit.agent`.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgent struct {
	// Channel statuses in this area take precedence over the area agent status, then
	// root channel status, then root agent status. The role limit comes from the first
	// of them, in the same order, that sets a status; a role set without a status on
	// the way only narrows it.
	Channels WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannels `json:"channels"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentRole `json:"role"`
	// Leave out to follow root `edit.agent`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Channels    respjson.Field
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgent) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Channel statuses in this area take precedence over the area agent status, then
// root channel status, then root agent status. The role limit comes from the first
// of them, in the same order, that sets a status; a role set without a status on
// the way only narrows it.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannels struct {
	// Automations.
	Automation WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsAutomation `json:"automation"`
	// The Lightfield agent over iMessage.
	Imessage WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsImessage `json:"imessage"`
	// Outside AI tools connected over MCP.
	Mcp WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsMcp `json:"mcp"`
	// The Lightfield agent in Slack.
	Slack WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsSlack `json:"slack"`
	// The Lightfield agent in Telegram.
	Telegram WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsTelegram `json:"telegram"`
	// Lightfield chat in the web app.
	Web WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsWeb `json:"web"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Automation  respjson.Field
		Imessage    respjson.Field
		Mcp         respjson.Field
		Slack       respjson.Field
		Telegram    respjson.Field
		Web         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannels) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannels) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Automations.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsAutomation struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsAutomationRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsAutomation) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsAutomation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsAutomationRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsAutomationRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsAutomationRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent over iMessage.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsImessage struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsImessageRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsImessage) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsImessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsImessageRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsImessageRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsImessageRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Outside AI tools connected over MCP.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsMcp struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsMcpRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsMcp) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsMcp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsMcpRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsMcpRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsMcpRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Slack.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsSlack struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsSlackRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsSlack) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsSlack) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsSlackRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsSlackRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsSlackRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Telegram.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsTelegram struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsTelegramRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsTelegram) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsTelegram) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsTelegramRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsTelegramRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsTelegramRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield chat in the web app.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsWeb struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsWebRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsWeb) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsWeb) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsWebRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsWebRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentChannelsWebRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAgentRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// API keys in this area. Leave out to inherit root API access. When set, its own
// role limit applies instead of the root limit, so an `ALLOWED` access here needs
// its own `role` (400 otherwise).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAPI struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAPIRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAPI) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAPI) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAPIRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAPIRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditAPIRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Members changing this area in the app. Leave out to follow root `edit.ui`. When
// set, its own role limit applies instead of the root limit, so an `ALLOWED`
// access here needs its own `role` (400 otherwise).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditUi struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditUiRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditUi) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditUi) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditUiRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditUiRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsEditUiRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Bounds on members’ own connected account settings, by setting. A setting left
// out has no limit and starts at the product default.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsSettings struct {
	// Whether mail and meetings create account and contact records or suggest them for
	// review.
	AccountContactRecordCreationAction WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsSettingsAccountContactRecordCreationAction `json:"accountContactRecordCreationAction"`
	// Whether mail and meetings create account records. Send the same `limit` and
	// `defaultValue` for `accountRecordCreation` and `contactRecordCreation` (400
	// otherwise): the app sets both with one control.
	AccountRecordCreation WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsSettingsAccountRecordCreation `json:"accountRecordCreation"`
	// How many months of past mail and meetings to sync when an account connects, and
	// how far back a member may extend it.
	BackfillMonths WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsSettingsBackfillMonths `json:"backfillMonths"`
	// Whether mail and meetings create contact records. Send the same `limit` and
	// `defaultValue` for `accountRecordCreation` and `contactRecordCreation` (400
	// otherwise): the app sets both with one control.
	ContactRecordCreation WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsSettingsContactRecordCreation `json:"contactRecordCreation"`
	// Default visibility of synced mail and meetings. `SELECTED` (Inherit record
	// access) is accepted only where Access control is on for mail and meetings (400
	// otherwise).
	DefaultInteractionPrivacySettings WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsSettingsDefaultInteractionPrivacySettings `json:"defaultInteractionPrivacySettings"`
	// Whether meetings with only internal teammates are synced.
	IncludeInternalMeetings WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsSettingsIncludeInternalMeetings `json:"includeInternalMeetings"`
	// Whether mail and meetings from public email domains are synced.
	SalesInteractionDomains WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsSettingsSalesInteractionDomains `json:"salesInteractionDomains"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AccountContactRecordCreationAction respjson.Field
		AccountRecordCreation              respjson.Field
		BackfillMonths                     respjson.Field
		ContactRecordCreation              respjson.Field
		DefaultInteractionPrivacySettings  respjson.Field
		IncludeInternalMeetings            respjson.Field
		SalesInteractionDomains            respjson.Field
		ExtraFields                        map[string]respjson.Field
		raw                                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsSettings) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether mail and meetings create account and contact records or suggest them for
// review.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsSettingsAccountContactRecordCreationAction struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start at `CREATE`; sync still applies `limit`.
	//
	// Any of "SUGGEST", "CREATE".
	DefaultValue string `json:"defaultValue"`
	// The loosest value any account in the workspace acts on. Leave out for no limit.
	// Applies to every account when mail and meetings sync, including accounts already
	// above it.
	//
	// Any of "SUGGEST", "CREATE".
	Limit string `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsSettingsAccountContactRecordCreationAction) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsSettingsAccountContactRecordCreationAction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether mail and meetings create account records. Send the same `limit` and
// `defaultValue` for `accountRecordCreation` and `contactRecordCreation` (400
// otherwise): the app sets both with one control.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsSettingsAccountRecordCreation struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app, `SELECTIVE`,
	// lowered to `limit` when `limit` is stricter. Existing accounts above `limit` act
	// as this value too, or as `limit` when it is left out.
	//
	// Any of "OFF", "BIDIRECTIONAL", "SELECTIVE", "AUTO".
	DefaultValue string `json:"defaultValue"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	//
	// Any of "OFF", "BIDIRECTIONAL", "SELECTIVE", "AUTO".
	Limit string `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsSettingsAccountRecordCreation) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsSettingsAccountRecordCreation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How many months of past mail and meetings to sync when an account connects, and
// how far back a member may extend it.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsSettingsBackfillMonths struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app, `1`, lowered
	// to `limit` when `limit` is stricter. Existing accounts above `limit` act as this
	// value too, or as `limit` when it is left out.
	DefaultValue int64 `json:"defaultValue"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	Limit int64 `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsSettingsBackfillMonths) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsSettingsBackfillMonths) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether mail and meetings create contact records. Send the same `limit` and
// `defaultValue` for `accountRecordCreation` and `contactRecordCreation` (400
// otherwise): the app sets both with one control.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsSettingsContactRecordCreation struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app, `SELECTIVE`,
	// lowered to `limit` when `limit` is stricter. Existing accounts above `limit` act
	// as this value too, or as `limit` when it is left out.
	//
	// Any of "OFF", "BIDIRECTIONAL", "SELECTIVE", "AUTO".
	DefaultValue string `json:"defaultValue"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	//
	// Any of "OFF", "BIDIRECTIONAL", "SELECTIVE", "AUTO".
	Limit string `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsSettingsContactRecordCreation) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsSettingsContactRecordCreation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Default visibility of synced mail and meetings. `SELECTED` (Inherit record
// access) is accepted only where Access control is on for mail and meetings (400
// otherwise).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsSettingsDefaultInteractionPrivacySettings struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app, `FULL`,
	// lowered to `limit` when `limit` is stricter. Existing accounts above `limit` act
	// as this value too, or as `limit` when it is left out.
	//
	// Any of "METADATA", "SELECTED", "FULL".
	DefaultValue string `json:"defaultValue"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	//
	// Any of "METADATA", "SELECTED", "FULL".
	Limit string `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsSettingsDefaultInteractionPrivacySettings) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsSettingsDefaultInteractionPrivacySettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether meetings with only internal teammates are synced.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsSettingsIncludeInternalMeetings struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app, `false`,
	// lowered to `limit` when `limit` is stricter. Existing accounts above `limit` act
	// as this value too, or as `limit` when it is left out.
	DefaultValue bool `json:"defaultValue"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	Limit bool `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsSettingsIncludeInternalMeetings) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsSettingsIncludeInternalMeetings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether mail and meetings from public email domains are synced.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsSettingsSalesInteractionDomains struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app,
	// `NON_PUBLIC_ONLY` (not the setting’s stored default, `NON_PUBLIC_AND_PUBLIC`),
	// lowered to `limit` when `limit` is stricter. Existing accounts above `limit` act
	// as this value too, or as `limit` when it is left out.
	//
	// Any of "NON_PUBLIC_ONLY", "NON_PUBLIC_AND_PUBLIC".
	DefaultValue string `json:"defaultValue"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	//
	// Any of "NON_PUBLIC_ONLY", "NON_PUBLIC_AND_PUBLIC".
	Limit string `json:"limit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultValue respjson.Field
		Limit        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsSettingsSalesInteractionDomains) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectedAccountsSettingsSalesInteractionDomains) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Connections: which MCP servers members may install and use.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16Connections struct {
	// Who may change this area, restating only what differs from root `edit`. Leave
	// out to follow root `edit`.
	Edit WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEdit `json:"edit"`
	// What members may connect and use, by setting.
	Settings WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsSettings `json:"settings"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Edit        respjson.Field
		Settings    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16Connections) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16Connections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who may change this area, restating only what differs from root `edit`. Leave
// out to follow root `edit`.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEdit struct {
	// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
	// follow root `edit.agent`.
	Agent WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgent `json:"agent"`
	// API keys in this area. Leave out to inherit root API access. When set, its own
	// role limit applies instead of the root limit, so an `ALLOWED` access here needs
	// its own `role` (400 otherwise).
	API WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAPI `json:"api"`
	// Members changing this area in the app. Leave out to follow root `edit.ui`. When
	// set, its own role limit applies instead of the root limit, so an `ALLOWED`
	// access here needs its own `role` (400 otherwise).
	Ui WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditUi `json:"ui"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Agent       respjson.Field
		API         respjson.Field
		Ui          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEdit) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEdit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
// follow root `edit.agent`.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgent struct {
	// Channel statuses in this area take precedence over the area agent status, then
	// root channel status, then root agent status. The role limit comes from the first
	// of them, in the same order, that sets a status; a role set without a status on
	// the way only narrows it.
	Channels WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannels `json:"channels"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentRole `json:"role"`
	// Leave out to follow root `edit.agent`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Channels    respjson.Field
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgent) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Channel statuses in this area take precedence over the area agent status, then
// root channel status, then root agent status. The role limit comes from the first
// of them, in the same order, that sets a status; a role set without a status on
// the way only narrows it.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannels struct {
	// Automations.
	Automation WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsAutomation `json:"automation"`
	// The Lightfield agent over iMessage.
	Imessage WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsImessage `json:"imessage"`
	// Outside AI tools connected over MCP.
	Mcp WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsMcp `json:"mcp"`
	// The Lightfield agent in Slack.
	Slack WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsSlack `json:"slack"`
	// The Lightfield agent in Telegram.
	Telegram WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsTelegram `json:"telegram"`
	// Lightfield chat in the web app.
	Web WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsWeb `json:"web"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Automation  respjson.Field
		Imessage    respjson.Field
		Mcp         respjson.Field
		Slack       respjson.Field
		Telegram    respjson.Field
		Web         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannels) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannels) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Automations.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsAutomation struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsAutomationRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsAutomation) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsAutomation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsAutomationRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsAutomationRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsAutomationRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent over iMessage.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsImessage struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsImessageRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsImessage) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsImessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsImessageRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsImessageRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsImessageRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Outside AI tools connected over MCP.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsMcp struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsMcpRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsMcp) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsMcp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsMcpRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsMcpRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsMcpRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Slack.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsSlack struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsSlackRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsSlack) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsSlack) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsSlackRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsSlackRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsSlackRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Telegram.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsTelegram struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsTelegramRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsTelegram) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsTelegram) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsTelegramRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsTelegramRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsTelegramRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield chat in the web app.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsWeb struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsWebRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsWeb) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsWeb) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsWebRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsWebRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentChannelsWebRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAgentRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// API keys in this area. Leave out to inherit root API access. When set, its own
// role limit applies instead of the root limit, so an `ALLOWED` access here needs
// its own `role` (400 otherwise).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAPI struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAPIRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAPI) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAPI) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAPIRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAPIRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditAPIRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Members changing this area in the app. Leave out to follow root `edit.ui`. When
// set, its own role limit applies instead of the root limit, so an `ALLOWED`
// access here needs its own `role` (400 otherwise).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditUi struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditUiRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditUi) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditUi) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditUiRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditUiRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsEditUiRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// What members may connect and use, by setting.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsSettings struct {
	// Which MCP servers members may install and use. Leave out to allow every MCP
	// server. Checked when a member installs a catalog connector, when an admin adds a
	// custom MCP server, when a member connects to one, and each time chat or an
	// automation uses a connection, so blocking a server also stops connections made
	// before.
	Mcp WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsSettingsMcp `json:"mcp"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Mcp         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsSettings) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Which MCP servers members may install and use. Leave out to allow every MCP
// server. Checked when a member installs a catalog connector, when an admin adds a
// custom MCP server, when a member connects to one, and each time chat or an
// automation uses a connection, so blocking a server also stops connections made
// before.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsSettingsMcp struct {
	// Lightfield’s built-in connector catalog.
	Catalog WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsSettingsMcpCatalog `json:"catalog"`
	// MCP servers added by URL, including admin-defined connectors.
	Custom WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsSettingsMcpCustom `json:"custom"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Catalog     respjson.Field
		Custom      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsSettingsMcp) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsSettingsMcp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield’s built-in connector catalog.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsSettingsMcpCatalog struct {
	// Exceptions by connector id, e.g. `LINEAR`. A connector not listed follows
	// `catalog.status`.
	Servers map[string]WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsSettingsMcpCatalogServer `json:"servers"`
	// The default for catalog connectors: `BLOCKED` makes `servers` an allowlist,
	// `ALLOWED` a blocklist. Leave out for `ALLOWED`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Servers     respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsSettingsMcpCatalog) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsSettingsMcpCatalog) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsSettingsMcpCatalogServer struct {
	// Leave out to follow its group.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsSettingsMcpCatalogServer) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsSettingsMcpCatalogServer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// MCP servers added by URL, including admin-defined connectors.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsSettingsMcpCustom struct {
	// Exceptions by lowercase hostname, e.g. `mcp.example.com`. A host not listed
	// follows `custom.status`. An entry matches the hostname in the server URL, not
	// the server behind it, so blocking a host doesn’t block another name or IP
	// address for the same server; to control which servers members reach, set
	// `custom.status` to `BLOCKED` and list the allowed hosts.
	Servers map[string]WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsSettingsMcpCustomServer `json:"servers"`
	// The default for custom MCP servers: `BLOCKED` makes `servers` an allowlist,
	// `ALLOWED` a blocklist. Leave out for `ALLOWED`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Servers     respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsSettingsMcpCustom) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsSettingsMcpCustom) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsSettingsMcpCustomServer struct {
	// Leave out to follow its group.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsSettingsMcpCustomServer) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16ConnectionsSettingsMcpCustomServer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Data model: objects, fields, relationships, pipelines, validation rules and
// permissions (groups and object-level rules).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModel struct {
	// Who may change this area, restating only what differs from root `edit`. Leave
	// out to follow root `edit`.
	Edit WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEdit `json:"edit"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Edit        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModel) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModel) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who may change this area, restating only what differs from root `edit`. Leave
// out to follow root `edit`.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEdit struct {
	// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
	// follow root `edit.agent`.
	Agent WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgent `json:"agent"`
	// API keys in this area. Leave out to inherit root API access. When set, its own
	// role limit applies instead of the root limit, so an `ALLOWED` access here needs
	// its own `role` (400 otherwise).
	API WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAPI `json:"api"`
	// Members changing this area in the app. Leave out to follow root `edit.ui`. When
	// set, its own role limit applies instead of the root limit, so an `ALLOWED`
	// access here needs its own `role` (400 otherwise).
	Ui WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditUi `json:"ui"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Agent       respjson.Field
		API         respjson.Field
		Ui          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEdit) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEdit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
// follow root `edit.agent`.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgent struct {
	// Channel statuses in this area take precedence over the area agent status, then
	// root channel status, then root agent status. The role limit comes from the first
	// of them, in the same order, that sets a status; a role set without a status on
	// the way only narrows it.
	Channels WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannels `json:"channels"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentRole `json:"role"`
	// Leave out to follow root `edit.agent`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Channels    respjson.Field
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgent) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Channel statuses in this area take precedence over the area agent status, then
// root channel status, then root agent status. The role limit comes from the first
// of them, in the same order, that sets a status; a role set without a status on
// the way only narrows it.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannels struct {
	// Automations.
	Automation WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsAutomation `json:"automation"`
	// The Lightfield agent over iMessage.
	Imessage WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsImessage `json:"imessage"`
	// Outside AI tools connected over MCP.
	Mcp WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsMcp `json:"mcp"`
	// The Lightfield agent in Slack.
	Slack WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsSlack `json:"slack"`
	// The Lightfield agent in Telegram.
	Telegram WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsTelegram `json:"telegram"`
	// Lightfield chat in the web app.
	Web WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsWeb `json:"web"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Automation  respjson.Field
		Imessage    respjson.Field
		Mcp         respjson.Field
		Slack       respjson.Field
		Telegram    respjson.Field
		Web         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannels) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannels) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Automations.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsAutomation struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsAutomationRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsAutomation) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsAutomation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsAutomationRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsAutomationRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsAutomationRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent over iMessage.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsImessage struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsImessageRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsImessage) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsImessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsImessageRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsImessageRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsImessageRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Outside AI tools connected over MCP.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsMcp struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsMcpRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsMcp) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsMcp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsMcpRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsMcpRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsMcpRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Slack.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsSlack struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsSlackRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsSlack) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsSlack) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsSlackRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsSlackRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsSlackRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The Lightfield agent in Telegram.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsTelegram struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsTelegramRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsTelegram) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsTelegram) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsTelegramRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsTelegramRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsTelegramRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield chat in the web app.
type WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsWeb struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsWebRole `json:"role"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Role        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsWeb) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsWeb) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsWebRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsWebRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentChannelsWebRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAgentRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// API keys in this area. Leave out to inherit root API access. When set, its own
// role limit applies instead of the root limit, so an `ALLOWED` access here needs
// its own `role` (400 otherwise).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAPI struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAPIRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAPI) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAPI) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAPIRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAPIRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditAPIRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Members changing this area in the app. Leave out to follow root `edit.ui`. When
// set, its own role limit applies instead of the root limit, so an `ALLOWED`
// access here needs its own `role` (400 otherwise).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditUi struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditUiRole `json:"role"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Role        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditUi) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditUi) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
type WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditUiRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditUiRole) RawJSON() string {
	return r.JSON.raw
}
func (r *WorkspacePolicyUpdateResponseDiffObjectValueObject16DataModelEditUiRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyUpdateResponseDiffObject2 struct {
	// Any of "remove".
	Op string `json:"op" api:"required"`
	// A JSON Pointer into the response body, e.g. `/config/edit/ui/status`.
	Path string `json:"path" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Op          respjson.Field
		Path        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseDiffObject2) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseDiffObject2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WorkspacePolicyUpdateResponseUpdatedByUnion contains all possible properties and
// values from [WorkspacePolicyUpdateResponseUpdatedByObject],
// [WorkspacePolicyUpdateResponseUpdatedByObject2],
// [WorkspacePolicyUpdateResponseUpdatedByKind].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type WorkspacePolicyUpdateResponseUpdatedByUnion struct {
	// This field is from variant [WorkspacePolicyUpdateResponseUpdatedByObject].
	KeyHint  string `json:"keyHint"`
	Kind     string `json:"kind"`
	MemberID string `json:"memberId"`
	JSON     struct {
		KeyHint  respjson.Field
		Kind     respjson.Field
		MemberID respjson.Field
		raw      string
	} `json:"-"`
}

func (u WorkspacePolicyUpdateResponseUpdatedByUnion) AsWorkspacePolicyUpdateResponseUpdatedByObject() (v WorkspacePolicyUpdateResponseUpdatedByObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WorkspacePolicyUpdateResponseUpdatedByUnion) AsWorkspacePolicyUpdateResponseUpdatedByObject2() (v WorkspacePolicyUpdateResponseUpdatedByObject2) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WorkspacePolicyUpdateResponseUpdatedByUnion) AsWorkspacePolicyUpdateResponseUpdatedByKind() (v WorkspacePolicyUpdateResponseUpdatedByKind) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u WorkspacePolicyUpdateResponseUpdatedByUnion) RawJSON() string { return u.JSON.raw }

func (r *WorkspacePolicyUpdateResponseUpdatedByUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyUpdateResponseUpdatedByObject struct {
	// The API key’s hint; null when unknown, such as after the key was deleted.
	KeyHint string `json:"keyHint" api:"required"`
	// Any of "apiKey".
	Kind string `json:"kind" api:"required"`
	// For a member’s own API key, the member ID with a mem\_ prefix; null for a
	// workspace key or when unknown, such as after they left the workspace.
	MemberID string `json:"memberId" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		KeyHint     respjson.Field
		Kind        respjson.Field
		MemberID    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseUpdatedByObject) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseUpdatedByObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyUpdateResponseUpdatedByObject2 struct {
	// A member in the app.
	//
	// Any of "member".
	Kind string `json:"kind" api:"required"`
	// The member ID with a mem\_ prefix; null when unknown, such as after they left
	// the workspace.
	MemberID string `json:"memberId" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Kind        respjson.Field
		MemberID    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseUpdatedByObject2) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseUpdatedByObject2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyUpdateResponseUpdatedByKind struct {
	// Anything else.
	//
	// Any of "system".
	Kind string `json:"kind" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Kind        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkspacePolicyUpdateResponseUpdatedByKind) RawJSON() string { return r.JSON.raw }
func (r *WorkspacePolicyUpdateResponseUpdatedByKind) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkspacePolicyUpdateParams struct {
	// The accesses and areas to change. Send every access `ALLOWED`, and `null` for
	// every area, to unlock.
	Config WorkspacePolicyUpdateParamsConfig `json:"config,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The accesses and areas to change. Send every access `ALLOWED`, and `null` for
// every area, to unlock.
type WorkspacePolicyUpdateParamsConfig struct {
	// Overrides of root `edit` for one area of configuration. An area without
	// overrides follows root `edit`.
	Areas WorkspacePolicyUpdateParamsConfigAreas `json:"areas,omitzero"`
	// Who may change configuration. An access left out keeps its current value; one
	// sent replaces it whole, including `agent.channels`. Covers all configuration the
	// API can change: data model (objects, fields, relationships, pipelines,
	// validation rules, permissions), automations (except a member’s own personal
	// automations, created or edited through their Assistant) and connected account
	// settings.
	Edit WorkspacePolicyUpdateParamsConfigEdit `json:"edit,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfig) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfig
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfig) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Overrides of root `edit` for one area of configuration. An area without
// overrides follows root `edit`.
type WorkspacePolicyUpdateParamsConfigAreas struct {
	// Automations. A member’s own personal automations aren’t covered when they create
	// or edit them through their Assistant; edits from the app are. Sent: replaces
	// this area’s overrides whole. `null`: removes them, so its edit rule follows root
	// `edit`. Left out: keeps the current value.
	Automations WorkspacePolicyUpdateParamsConfigAreasAutomations `json:"automations,omitzero"`
	// Connected accounts: the starting value and limit of members’ mail and calendar
	// settings. Sent: replaces this area’s overrides whole. `null`: removes them, so
	// its edit rule follows root `edit`. Left out: keeps the current value. Its
	// `settings` are replaced whole with it.
	ConnectedAccounts WorkspacePolicyUpdateParamsConfigAreasConnectedAccounts `json:"connectedAccounts,omitzero"`
	// Connections: which MCP servers members may install and use. Sent: replaces this
	// area’s overrides whole. `null`: removes them, so its edit rule follows root
	// `edit`. Left out: keeps the current value. Its `settings` are replaced whole
	// with it.
	Connections WorkspacePolicyUpdateParamsConfigAreasConnections `json:"connections,omitzero"`
	// Data model: objects, fields, relationships, pipelines, validation rules and
	// permissions (groups and object-level rules). Sent: replaces this area’s
	// overrides whole. `null`: removes them, so its edit rule follows root `edit`.
	// Left out: keeps the current value.
	DataModel WorkspacePolicyUpdateParamsConfigAreasDataModel `json:"dataModel,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreas) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreas
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreas) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Automations. A member’s own personal automations aren’t covered when they create
// or edit them through their Assistant; edits from the app are. Sent: replaces
// this area’s overrides whole. `null`: removes them, so its edit rule follows root
// `edit`. Left out: keeps the current value.
type WorkspacePolicyUpdateParamsConfigAreasAutomations struct {
	// Who may change this area, restating only what differs from root `edit`. Leave
	// out to follow root `edit`.
	Edit WorkspacePolicyUpdateParamsConfigAreasAutomationsEdit `json:"edit,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasAutomations) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasAutomations
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasAutomations) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who may change this area, restating only what differs from root `edit`. Leave
// out to follow root `edit`.
type WorkspacePolicyUpdateParamsConfigAreasAutomationsEdit struct {
	// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
	// follow root `edit.agent`.
	Agent WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgent `json:"agent,omitzero"`
	// API keys in this area. Leave out to inherit root API access. When set, its own
	// role limit applies instead of the root limit, so an `ALLOWED` access here needs
	// its own `role` (400 otherwise).
	API WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAPI `json:"api,omitzero"`
	// Members changing this area in the app. Leave out to follow root `edit.ui`. When
	// set, its own role limit applies instead of the root limit, so an `ALLOWED`
	// access here needs its own `role` (400 otherwise).
	Ui WorkspacePolicyUpdateParamsConfigAreasAutomationsEditUi `json:"ui,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasAutomationsEdit) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasAutomationsEdit
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasAutomationsEdit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
// follow root `edit.agent`.
type WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgent struct {
	// Channel statuses in this area take precedence over the area agent status, then
	// root channel status, then root agent status. The role limit comes from the first
	// of them, in the same order, that sets a status; a role set without a status on
	// the way only narrows it.
	Channels WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannels `json:"channels,omitzero"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentRole `json:"role,omitzero"`
	// Leave out to follow root `edit.agent`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgent) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgent
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgent](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Channel statuses in this area take precedence over the area agent status, then
// root channel status, then root agent status. The role limit comes from the first
// of them, in the same order, that sets a status; a role set without a status on
// the way only narrows it.
type WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannels struct {
	// Automations.
	Automation WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsAutomation `json:"automation,omitzero"`
	// The Lightfield agent over iMessage.
	Imessage WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsImessage `json:"imessage,omitzero"`
	// Outside AI tools connected over MCP.
	Mcp WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsMcp `json:"mcp,omitzero"`
	// The Lightfield agent in Slack.
	Slack WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsSlack `json:"slack,omitzero"`
	// The Lightfield agent in Telegram.
	Telegram WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsTelegram `json:"telegram,omitzero"`
	// Lightfield chat in the web app.
	Web WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsWeb `json:"web,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannels) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannels
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannels) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Automations.
type WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsAutomation struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsAutomationRole `json:"role,omitzero"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsAutomation) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsAutomation
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsAutomation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsAutomation](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsAutomationRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsAutomationRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsAutomationRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsAutomationRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsAutomationRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// The Lightfield agent over iMessage.
type WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsImessage struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsImessageRole `json:"role,omitzero"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsImessage) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsImessage
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsImessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsImessage](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsImessageRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsImessageRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsImessageRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsImessageRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsImessageRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// Outside AI tools connected over MCP.
type WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsMcp struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsMcpRole `json:"role,omitzero"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsMcp) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsMcp
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsMcp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsMcp](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsMcpRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsMcpRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsMcpRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsMcpRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsMcpRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// The Lightfield agent in Slack.
type WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsSlack struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsSlackRole `json:"role,omitzero"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsSlack) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsSlack
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsSlack) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsSlack](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsSlackRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsSlackRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsSlackRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsSlackRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsSlackRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// The Lightfield agent in Telegram.
type WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsTelegram struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsTelegramRole `json:"role,omitzero"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsTelegram) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsTelegram
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsTelegram) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsTelegram](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsTelegramRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsTelegramRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsTelegramRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsTelegramRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsTelegramRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// Lightfield chat in the web app.
type WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsWeb struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsWebRole `json:"role,omitzero"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsWeb) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsWeb
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsWeb) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsWeb](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsWebRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsWebRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsWebRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsWebRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentChannelsWebRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAgentRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// API keys in this area. Leave out to inherit root API access. When set, its own
// role limit applies instead of the root limit, so an `ALLOWED` access here needs
// its own `role` (400 otherwise).
//
// The property Status is required.
type WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAPI struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAPIRole `json:"role,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAPI) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAPI
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAPI) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAPI](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAPIRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAPIRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAPIRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAPIRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasAutomationsEditAPIRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// Members changing this area in the app. Leave out to follow root `edit.ui`. When
// set, its own role limit applies instead of the root limit, so an `ALLOWED`
// access here needs its own `role` (400 otherwise).
//
// The property Status is required.
type WorkspacePolicyUpdateParamsConfigAreasAutomationsEditUi struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigAreasAutomationsEditUiRole `json:"role,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasAutomationsEditUi) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasAutomationsEditUi
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasAutomationsEditUi) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasAutomationsEditUi](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigAreasAutomationsEditUiRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasAutomationsEditUiRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasAutomationsEditUiRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasAutomationsEditUiRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasAutomationsEditUiRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// Connected accounts: the starting value and limit of members’ mail and calendar
// settings. Sent: replaces this area’s overrides whole. `null`: removes them, so
// its edit rule follows root `edit`. Left out: keeps the current value. Its
// `settings` are replaced whole with it.
type WorkspacePolicyUpdateParamsConfigAreasConnectedAccounts struct {
	// Who may change this area, restating only what differs from root `edit`. Leave
	// out to follow root `edit`.
	Edit WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEdit `json:"edit,omitzero"`
	// Bounds on members’ own connected account settings, by setting. A setting left
	// out has no limit and starts at the product default.
	Settings WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettings `json:"settings,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectedAccounts) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectedAccounts
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectedAccounts) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who may change this area, restating only what differs from root `edit`. Leave
// out to follow root `edit`.
type WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEdit struct {
	// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
	// follow root `edit.agent`.
	Agent WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgent `json:"agent,omitzero"`
	// API keys in this area. Leave out to inherit root API access. When set, its own
	// role limit applies instead of the root limit, so an `ALLOWED` access here needs
	// its own `role` (400 otherwise).
	API WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAPI `json:"api,omitzero"`
	// Members changing this area in the app. Leave out to follow root `edit.ui`. When
	// set, its own role limit applies instead of the root limit, so an `ALLOWED`
	// access here needs its own `role` (400 otherwise).
	Ui WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditUi `json:"ui,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEdit) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEdit
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEdit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
// follow root `edit.agent`.
type WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgent struct {
	// Channel statuses in this area take precedence over the area agent status, then
	// root channel status, then root agent status. The role limit comes from the first
	// of them, in the same order, that sets a status; a role set without a status on
	// the way only narrows it.
	Channels WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannels `json:"channels,omitzero"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentRole `json:"role,omitzero"`
	// Leave out to follow root `edit.agent`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgent) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgent
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgent](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Channel statuses in this area take precedence over the area agent status, then
// root channel status, then root agent status. The role limit comes from the first
// of them, in the same order, that sets a status; a role set without a status on
// the way only narrows it.
type WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannels struct {
	// Automations.
	Automation WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsAutomation `json:"automation,omitzero"`
	// The Lightfield agent over iMessage.
	Imessage WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsImessage `json:"imessage,omitzero"`
	// Outside AI tools connected over MCP.
	Mcp WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsMcp `json:"mcp,omitzero"`
	// The Lightfield agent in Slack.
	Slack WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsSlack `json:"slack,omitzero"`
	// The Lightfield agent in Telegram.
	Telegram WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsTelegram `json:"telegram,omitzero"`
	// Lightfield chat in the web app.
	Web WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsWeb `json:"web,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannels) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannels
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannels) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Automations.
type WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsAutomation struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsAutomationRole `json:"role,omitzero"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsAutomation) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsAutomation
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsAutomation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsAutomation](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsAutomationRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsAutomationRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsAutomationRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsAutomationRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsAutomationRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// The Lightfield agent over iMessage.
type WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsImessage struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsImessageRole `json:"role,omitzero"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsImessage) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsImessage
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsImessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsImessage](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsImessageRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsImessageRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsImessageRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsImessageRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsImessageRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// Outside AI tools connected over MCP.
type WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsMcp struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsMcpRole `json:"role,omitzero"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsMcp) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsMcp
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsMcp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsMcp](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsMcpRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsMcpRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsMcpRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsMcpRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsMcpRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// The Lightfield agent in Slack.
type WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsSlack struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsSlackRole `json:"role,omitzero"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsSlack) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsSlack
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsSlack) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsSlack](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsSlackRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsSlackRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsSlackRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsSlackRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsSlackRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// The Lightfield agent in Telegram.
type WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsTelegram struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsTelegramRole `json:"role,omitzero"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsTelegram) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsTelegram
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsTelegram) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsTelegram](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsTelegramRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsTelegramRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsTelegramRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsTelegramRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsTelegramRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// Lightfield chat in the web app.
type WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsWeb struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsWebRole `json:"role,omitzero"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsWeb) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsWeb
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsWeb) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsWeb](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsWebRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsWebRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsWebRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsWebRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentChannelsWebRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAgentRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// API keys in this area. Leave out to inherit root API access. When set, its own
// role limit applies instead of the root limit, so an `ALLOWED` access here needs
// its own `role` (400 otherwise).
//
// The property Status is required.
type WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAPI struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAPIRole `json:"role,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAPI) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAPI
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAPI) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAPI](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAPIRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAPIRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAPIRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAPIRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditAPIRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// Members changing this area in the app. Leave out to follow root `edit.ui`. When
// set, its own role limit applies instead of the root limit, so an `ALLOWED`
// access here needs its own `role` (400 otherwise).
//
// The property Status is required.
type WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditUi struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditUiRole `json:"role,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditUi) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditUi
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditUi) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditUi](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditUiRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditUiRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditUiRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditUiRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsEditUiRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// Bounds on members’ own connected account settings, by setting. A setting left
// out has no limit and starts at the product default.
type WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettings struct {
	// Whether mail and meetings create account and contact records or suggest them for
	// review.
	AccountContactRecordCreationAction WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsAccountContactRecordCreationAction `json:"accountContactRecordCreationAction,omitzero"`
	// Whether mail and meetings create account records. Send the same `limit` and
	// `defaultValue` for `accountRecordCreation` and `contactRecordCreation` (400
	// otherwise): the app sets both with one control.
	AccountRecordCreation WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsAccountRecordCreation `json:"accountRecordCreation,omitzero"`
	// How many months of past mail and meetings to sync when an account connects, and
	// how far back a member may extend it.
	BackfillMonths WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsBackfillMonths `json:"backfillMonths,omitzero"`
	// Whether mail and meetings create contact records. Send the same `limit` and
	// `defaultValue` for `accountRecordCreation` and `contactRecordCreation` (400
	// otherwise): the app sets both with one control.
	ContactRecordCreation WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsContactRecordCreation `json:"contactRecordCreation,omitzero"`
	// Default visibility of synced mail and meetings. `SELECTED` (Inherit record
	// access) is accepted only where Access control is on for mail and meetings (400
	// otherwise).
	DefaultInteractionPrivacySettings WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsDefaultInteractionPrivacySettings `json:"defaultInteractionPrivacySettings,omitzero"`
	// Whether meetings with only internal teammates are synced.
	IncludeInternalMeetings WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsIncludeInternalMeetings `json:"includeInternalMeetings,omitzero"`
	// Whether mail and meetings from public email domains are synced.
	SalesInteractionDomains WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsSalesInteractionDomains `json:"salesInteractionDomains,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettings) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettings
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether mail and meetings create account and contact records or suggest them for
// review.
type WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsAccountContactRecordCreationAction struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start at `CREATE`; sync still applies `limit`.
	//
	// Any of "SUGGEST", "CREATE".
	DefaultValue string `json:"defaultValue,omitzero"`
	// The loosest value any account in the workspace acts on. Leave out for no limit.
	// Applies to every account when mail and meetings sync, including accounts already
	// above it.
	//
	// Any of "SUGGEST", "CREATE".
	Limit string `json:"limit,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsAccountContactRecordCreationAction) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsAccountContactRecordCreationAction
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsAccountContactRecordCreationAction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsAccountContactRecordCreationAction](
		"defaultValue", "SUGGEST", "CREATE",
	)
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsAccountContactRecordCreationAction](
		"limit", "SUGGEST", "CREATE",
	)
}

// Whether mail and meetings create account records. Send the same `limit` and
// `defaultValue` for `accountRecordCreation` and `contactRecordCreation` (400
// otherwise): the app sets both with one control.
type WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsAccountRecordCreation struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app, `SELECTIVE`,
	// lowered to `limit` when `limit` is stricter. Existing accounts above `limit` act
	// as this value too, or as `limit` when it is left out.
	//
	// Any of "OFF", "BIDIRECTIONAL", "SELECTIVE", "AUTO".
	DefaultValue string `json:"defaultValue,omitzero"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	//
	// Any of "OFF", "BIDIRECTIONAL", "SELECTIVE", "AUTO".
	Limit string `json:"limit,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsAccountRecordCreation) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsAccountRecordCreation
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsAccountRecordCreation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsAccountRecordCreation](
		"defaultValue", "OFF", "BIDIRECTIONAL", "SELECTIVE", "AUTO",
	)
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsAccountRecordCreation](
		"limit", "OFF", "BIDIRECTIONAL", "SELECTIVE", "AUTO",
	)
}

// How many months of past mail and meetings to sync when an account connects, and
// how far back a member may extend it.
type WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsBackfillMonths struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app, `1`, lowered
	// to `limit` when `limit` is stricter. Existing accounts above `limit` act as this
	// value too, or as `limit` when it is left out.
	DefaultValue param.Opt[int64] `json:"defaultValue,omitzero"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	Limit param.Opt[int64] `json:"limit,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsBackfillMonths) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsBackfillMonths
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsBackfillMonths) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether mail and meetings create contact records. Send the same `limit` and
// `defaultValue` for `accountRecordCreation` and `contactRecordCreation` (400
// otherwise): the app sets both with one control.
type WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsContactRecordCreation struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app, `SELECTIVE`,
	// lowered to `limit` when `limit` is stricter. Existing accounts above `limit` act
	// as this value too, or as `limit` when it is left out.
	//
	// Any of "OFF", "BIDIRECTIONAL", "SELECTIVE", "AUTO".
	DefaultValue string `json:"defaultValue,omitzero"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	//
	// Any of "OFF", "BIDIRECTIONAL", "SELECTIVE", "AUTO".
	Limit string `json:"limit,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsContactRecordCreation) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsContactRecordCreation
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsContactRecordCreation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsContactRecordCreation](
		"defaultValue", "OFF", "BIDIRECTIONAL", "SELECTIVE", "AUTO",
	)
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsContactRecordCreation](
		"limit", "OFF", "BIDIRECTIONAL", "SELECTIVE", "AUTO",
	)
}

// Default visibility of synced mail and meetings. `SELECTED` (Inherit record
// access) is accepted only where Access control is on for mail and meetings (400
// otherwise).
type WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsDefaultInteractionPrivacySettings struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app, `FULL`,
	// lowered to `limit` when `limit` is stricter. Existing accounts above `limit` act
	// as this value too, or as `limit` when it is left out.
	//
	// Any of "METADATA", "SELECTED", "FULL".
	DefaultValue string `json:"defaultValue,omitzero"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	//
	// Any of "METADATA", "SELECTED", "FULL".
	Limit string `json:"limit,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsDefaultInteractionPrivacySettings) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsDefaultInteractionPrivacySettings
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsDefaultInteractionPrivacySettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsDefaultInteractionPrivacySettings](
		"defaultValue", "METADATA", "SELECTED", "FULL",
	)
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsDefaultInteractionPrivacySettings](
		"limit", "METADATA", "SELECTED", "FULL",
	)
}

// Whether meetings with only internal teammates are synced.
type WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsIncludeInternalMeetings struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app, `false`,
	// lowered to `limit` when `limit` is stricter. Existing accounts above `limit` act
	// as this value too, or as `limit` when it is left out.
	DefaultValue param.Opt[bool] `json:"defaultValue,omitzero"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	Limit param.Opt[bool] `json:"limit,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsIncludeInternalMeetings) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsIncludeInternalMeetings
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsIncludeInternalMeetings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether mail and meetings from public email domains are synced.
type WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsSalesInteractionDomains struct {
	// What a newly connected account starts with. Must be at or stricter than `limit`
	// (400). Leave out to start where a new connection starts in the app,
	// `NON_PUBLIC_ONLY` (not the setting’s stored default, `NON_PUBLIC_AND_PUBLIC`),
	// lowered to `limit` when `limit` is stricter. Existing accounts above `limit` act
	// as this value too, or as `limit` when it is left out.
	//
	// Any of "NON_PUBLIC_ONLY", "NON_PUBLIC_AND_PUBLIC".
	DefaultValue string `json:"defaultValue,omitzero"`
	// The loosest value a member may choose for their own accounts. Leave out for no
	// limit. Also applies to accounts already above it, wherever mail and meetings use
	// the setting: such an account acts as `defaultValue` when one is set, else as
	// `limit`. Its own value is kept, so raising or removing the limit restores it.
	//
	// Any of "NON_PUBLIC_ONLY", "NON_PUBLIC_AND_PUBLIC".
	Limit string `json:"limit,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsSalesInteractionDomains) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsSalesInteractionDomains
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsSalesInteractionDomains) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsSalesInteractionDomains](
		"defaultValue", "NON_PUBLIC_ONLY", "NON_PUBLIC_AND_PUBLIC",
	)
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectedAccountsSettingsSalesInteractionDomains](
		"limit", "NON_PUBLIC_ONLY", "NON_PUBLIC_AND_PUBLIC",
	)
}

// Connections: which MCP servers members may install and use. Sent: replaces this
// area’s overrides whole. `null`: removes them, so its edit rule follows root
// `edit`. Left out: keeps the current value. Its `settings` are replaced whole
// with it.
type WorkspacePolicyUpdateParamsConfigAreasConnections struct {
	// Who may change this area, restating only what differs from root `edit`. Leave
	// out to follow root `edit`.
	Edit WorkspacePolicyUpdateParamsConfigAreasConnectionsEdit `json:"edit,omitzero"`
	// What members may connect and use, by setting.
	Settings WorkspacePolicyUpdateParamsConfigAreasConnectionsSettings `json:"settings,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnections) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnections
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnections) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who may change this area, restating only what differs from root `edit`. Leave
// out to follow root `edit`.
type WorkspacePolicyUpdateParamsConfigAreasConnectionsEdit struct {
	// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
	// follow root `edit.agent`.
	Agent WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgent `json:"agent,omitzero"`
	// API keys in this area. Leave out to inherit root API access. When set, its own
	// role limit applies instead of the root limit, so an `ALLOWED` access here needs
	// its own `role` (400 otherwise).
	API WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAPI `json:"api,omitzero"`
	// Members changing this area in the app. Leave out to follow root `edit.ui`. When
	// set, its own role limit applies instead of the root limit, so an `ALLOWED`
	// access here needs its own `role` (400 otherwise).
	Ui WorkspacePolicyUpdateParamsConfigAreasConnectionsEditUi `json:"ui,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectionsEdit) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectionsEdit
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectionsEdit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
// follow root `edit.agent`.
type WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgent struct {
	// Channel statuses in this area take precedence over the area agent status, then
	// root channel status, then root agent status. The role limit comes from the first
	// of them, in the same order, that sets a status; a role set without a status on
	// the way only narrows it.
	Channels WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannels `json:"channels,omitzero"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentRole `json:"role,omitzero"`
	// Leave out to follow root `edit.agent`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgent) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgent
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgent](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Channel statuses in this area take precedence over the area agent status, then
// root channel status, then root agent status. The role limit comes from the first
// of them, in the same order, that sets a status; a role set without a status on
// the way only narrows it.
type WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannels struct {
	// Automations.
	Automation WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsAutomation `json:"automation,omitzero"`
	// The Lightfield agent over iMessage.
	Imessage WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsImessage `json:"imessage,omitzero"`
	// Outside AI tools connected over MCP.
	Mcp WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsMcp `json:"mcp,omitzero"`
	// The Lightfield agent in Slack.
	Slack WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsSlack `json:"slack,omitzero"`
	// The Lightfield agent in Telegram.
	Telegram WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsTelegram `json:"telegram,omitzero"`
	// Lightfield chat in the web app.
	Web WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsWeb `json:"web,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannels) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannels
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannels) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Automations.
type WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsAutomation struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsAutomationRole `json:"role,omitzero"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsAutomation) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsAutomation
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsAutomation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsAutomation](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsAutomationRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsAutomationRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsAutomationRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsAutomationRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsAutomationRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// The Lightfield agent over iMessage.
type WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsImessage struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsImessageRole `json:"role,omitzero"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsImessage) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsImessage
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsImessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsImessage](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsImessageRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsImessageRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsImessageRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsImessageRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsImessageRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// Outside AI tools connected over MCP.
type WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsMcp struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsMcpRole `json:"role,omitzero"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsMcp) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsMcp
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsMcp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsMcp](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsMcpRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsMcpRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsMcpRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsMcpRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsMcpRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// The Lightfield agent in Slack.
type WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsSlack struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsSlackRole `json:"role,omitzero"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsSlack) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsSlack
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsSlack) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsSlack](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsSlackRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsSlackRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsSlackRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsSlackRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsSlackRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// The Lightfield agent in Telegram.
type WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsTelegram struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsTelegramRole `json:"role,omitzero"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsTelegram) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsTelegram
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsTelegram) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsTelegram](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsTelegramRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsTelegramRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsTelegramRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsTelegramRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsTelegramRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// Lightfield chat in the web app.
type WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsWeb struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsWebRole `json:"role,omitzero"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsWeb) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsWeb
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsWeb) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsWeb](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsWebRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsWebRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsWebRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsWebRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentChannelsWebRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAgentRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// API keys in this area. Leave out to inherit root API access. When set, its own
// role limit applies instead of the root limit, so an `ALLOWED` access here needs
// its own `role` (400 otherwise).
//
// The property Status is required.
type WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAPI struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAPIRole `json:"role,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAPI) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAPI
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAPI) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAPI](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAPIRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAPIRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAPIRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAPIRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectionsEditAPIRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// Members changing this area in the app. Leave out to follow root `edit.ui`. When
// set, its own role limit applies instead of the root limit, so an `ALLOWED`
// access here needs its own `role` (400 otherwise).
//
// The property Status is required.
type WorkspacePolicyUpdateParamsConfigAreasConnectionsEditUi struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigAreasConnectionsEditUiRole `json:"role,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectionsEditUi) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectionsEditUi
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectionsEditUi) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectionsEditUi](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigAreasConnectionsEditUiRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectionsEditUiRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectionsEditUiRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectionsEditUiRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectionsEditUiRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// What members may connect and use, by setting.
type WorkspacePolicyUpdateParamsConfigAreasConnectionsSettings struct {
	// Which MCP servers members may install and use. Leave out to allow every MCP
	// server. Checked when a member installs a catalog connector, when an admin adds a
	// custom MCP server, when a member connects to one, and each time chat or an
	// automation uses a connection, so blocking a server also stops connections made
	// before.
	Mcp WorkspacePolicyUpdateParamsConfigAreasConnectionsSettingsMcp `json:"mcp,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectionsSettings) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectionsSettings
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectionsSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Which MCP servers members may install and use. Leave out to allow every MCP
// server. Checked when a member installs a catalog connector, when an admin adds a
// custom MCP server, when a member connects to one, and each time chat or an
// automation uses a connection, so blocking a server also stops connections made
// before.
type WorkspacePolicyUpdateParamsConfigAreasConnectionsSettingsMcp struct {
	// Lightfield’s built-in connector catalog.
	Catalog WorkspacePolicyUpdateParamsConfigAreasConnectionsSettingsMcpCatalog `json:"catalog,omitzero"`
	// MCP servers added by URL, including admin-defined connectors.
	Custom WorkspacePolicyUpdateParamsConfigAreasConnectionsSettingsMcpCustom `json:"custom,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectionsSettingsMcp) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectionsSettingsMcp
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectionsSettingsMcp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield’s built-in connector catalog.
type WorkspacePolicyUpdateParamsConfigAreasConnectionsSettingsMcpCatalog struct {
	// Exceptions by connector id, e.g. `LINEAR`. A connector not listed follows
	// `catalog.status`.
	Servers map[string]WorkspacePolicyUpdateParamsConfigAreasConnectionsSettingsMcpCatalogServer `json:"servers,omitzero"`
	// The default for catalog connectors: `BLOCKED` makes `servers` an allowlist,
	// `ALLOWED` a blocklist. Leave out for `ALLOWED`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectionsSettingsMcpCatalog) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectionsSettingsMcpCatalog
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectionsSettingsMcpCatalog) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectionsSettingsMcpCatalog](
		"status", "ALLOWED", "BLOCKED",
	)
}

type WorkspacePolicyUpdateParamsConfigAreasConnectionsSettingsMcpCatalogServer struct {
	// Leave out to follow its group.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectionsSettingsMcpCatalogServer) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectionsSettingsMcpCatalogServer
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectionsSettingsMcpCatalogServer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectionsSettingsMcpCatalogServer](
		"status", "ALLOWED", "BLOCKED",
	)
}

// MCP servers added by URL, including admin-defined connectors.
type WorkspacePolicyUpdateParamsConfigAreasConnectionsSettingsMcpCustom struct {
	// Exceptions by lowercase hostname, e.g. `mcp.example.com`. A host not listed
	// follows `custom.status`. An entry matches the hostname in the server URL, not
	// the server behind it, so blocking a host doesn’t block another name or IP
	// address for the same server; to control which servers members reach, set
	// `custom.status` to `BLOCKED` and list the allowed hosts.
	Servers map[string]WorkspacePolicyUpdateParamsConfigAreasConnectionsSettingsMcpCustomServer `json:"servers,omitzero"`
	// The default for custom MCP servers: `BLOCKED` makes `servers` an allowlist,
	// `ALLOWED` a blocklist. Leave out for `ALLOWED`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectionsSettingsMcpCustom) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectionsSettingsMcpCustom
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectionsSettingsMcpCustom) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectionsSettingsMcpCustom](
		"status", "ALLOWED", "BLOCKED",
	)
}

type WorkspacePolicyUpdateParamsConfigAreasConnectionsSettingsMcpCustomServer struct {
	// Leave out to follow its group.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasConnectionsSettingsMcpCustomServer) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasConnectionsSettingsMcpCustomServer
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasConnectionsSettingsMcpCustomServer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasConnectionsSettingsMcpCustomServer](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Data model: objects, fields, relationships, pipelines, validation rules and
// permissions (groups and object-level rules). Sent: replaces this area’s
// overrides whole. `null`: removes them, so its edit rule follows root `edit`.
// Left out: keeps the current value.
type WorkspacePolicyUpdateParamsConfigAreasDataModel struct {
	// Who may change this area, restating only what differs from root `edit`. Leave
	// out to follow root `edit`.
	Edit WorkspacePolicyUpdateParamsConfigAreasDataModelEdit `json:"edit,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasDataModel) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasDataModel
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasDataModel) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Who may change this area, restating only what differs from root `edit`. Leave
// out to follow root `edit`.
type WorkspacePolicyUpdateParamsConfigAreasDataModelEdit struct {
	// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
	// follow root `edit.agent`.
	Agent WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgent `json:"agent,omitzero"`
	// API keys in this area. Leave out to inherit root API access. When set, its own
	// role limit applies instead of the root limit, so an `ALLOWED` access here needs
	// its own `role` (400 otherwise).
	API WorkspacePolicyUpdateParamsConfigAreasDataModelEditAPI `json:"api,omitzero"`
	// Members changing this area in the app. Leave out to follow root `edit.ui`. When
	// set, its own role limit applies instead of the root limit, so an `ALLOWED`
	// access here needs its own `role` (400 otherwise).
	Ui WorkspacePolicyUpdateParamsConfigAreasDataModelEditUi `json:"ui,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasDataModelEdit) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasDataModelEdit
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasDataModelEdit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield agents and outside AI tools over MCP, in this area. Leave out to
// follow root `edit.agent`.
type WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgent struct {
	// Channel statuses in this area take precedence over the area agent status, then
	// root channel status, then root agent status. The role limit comes from the first
	// of them, in the same order, that sets a status; a role set without a status on
	// the way only narrows it.
	Channels WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannels `json:"channels,omitzero"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentRole `json:"role,omitzero"`
	// Leave out to follow root `edit.agent`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgent) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgent
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgent](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Channel statuses in this area take precedence over the area agent status, then
// root channel status, then root agent status. The role limit comes from the first
// of them, in the same order, that sets a status; a role set without a status on
// the way only narrows it.
type WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannels struct {
	// Automations.
	Automation WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsAutomation `json:"automation,omitzero"`
	// The Lightfield agent over iMessage.
	Imessage WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsImessage `json:"imessage,omitzero"`
	// Outside AI tools connected over MCP.
	Mcp WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsMcp `json:"mcp,omitzero"`
	// The Lightfield agent in Slack.
	Slack WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsSlack `json:"slack,omitzero"`
	// The Lightfield agent in Telegram.
	Telegram WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsTelegram `json:"telegram,omitzero"`
	// Lightfield chat in the web app.
	Web WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsWeb `json:"web,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannels) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannels
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannels) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Automations.
type WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsAutomation struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsAutomationRole `json:"role,omitzero"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsAutomation) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsAutomation
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsAutomation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsAutomation](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsAutomationRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsAutomationRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsAutomationRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsAutomationRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsAutomationRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// The Lightfield agent over iMessage.
type WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsImessage struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsImessageRole `json:"role,omitzero"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsImessage) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsImessage
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsImessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsImessage](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsImessageRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsImessageRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsImessageRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsImessageRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsImessageRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// Outside AI tools connected over MCP.
type WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsMcp struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsMcpRole `json:"role,omitzero"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsMcp) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsMcp
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsMcp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsMcp](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsMcpRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsMcpRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsMcpRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsMcpRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsMcpRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// The Lightfield agent in Slack.
type WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsSlack struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsSlackRole `json:"role,omitzero"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsSlack) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsSlack
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsSlack) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsSlack](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsSlackRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsSlackRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsSlackRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsSlackRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsSlackRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// The Lightfield agent in Telegram.
type WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsTelegram struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsTelegramRole `json:"role,omitzero"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsTelegram) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsTelegram
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsTelegram) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsTelegram](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsTelegramRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsTelegramRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsTelegramRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsTelegramRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsTelegramRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// Lightfield chat in the web app.
type WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsWeb struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsWebRole `json:"role,omitzero"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsWeb) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsWeb
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsWeb) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsWeb](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsWebRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsWebRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsWebRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsWebRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentChannelsWebRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasDataModelEditAgentRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// API keys in this area. Leave out to inherit root API access. When set, its own
// role limit applies instead of the root limit, so an `ALLOWED` access here needs
// its own `role` (400 otherwise).
//
// The property Status is required.
type WorkspacePolicyUpdateParamsConfigAreasDataModelEditAPI struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigAreasDataModelEditAPIRole `json:"role,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasDataModelEditAPI) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasDataModelEditAPI
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasDataModelEditAPI) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasDataModelEditAPI](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigAreasDataModelEditAPIRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasDataModelEditAPIRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasDataModelEditAPIRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasDataModelEditAPIRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasDataModelEditAPIRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// Members changing this area in the app. Leave out to follow root `edit.ui`. When
// set, its own role limit applies instead of the root limit, so an `ALLOWED`
// access here needs its own `role` (400 otherwise).
//
// The property Status is required.
type WorkspacePolicyUpdateParamsConfigAreasDataModelEditUi struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigAreasDataModelEditUiRole `json:"role,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasDataModelEditUi) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasDataModelEditUi
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasDataModelEditUi) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasDataModelEditUi](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigAreasDataModelEditUiRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigAreasDataModelEditUiRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigAreasDataModelEditUiRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigAreasDataModelEditUiRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigAreasDataModelEditUiRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// Who may change configuration. An access left out keeps its current value; one
// sent replaces it whole, including `agent.channels`. Covers all configuration the
// API can change: data model (objects, fields, relationships, pipelines,
// validation rules, permissions), automations (except a member’s own personal
// automations, created or edited through their Assistant) and connected account
// settings.
type WorkspacePolicyUpdateParamsConfigEdit struct {
	// Lightfield agents, automations and outside AI tools over MCP. Limits use the
	// workspace role of the member they act for; a run without a member passes only
	// when there is no role limit.
	Agent WorkspacePolicyUpdateParamsConfigEditAgent `json:"agent,omitzero"`
	// API keys, including the SDKs. User keys use their member’s current role.
	// Workspace keys use their creator’s current role, capped at creation; a pre-cap
	// key cannot pass a role limit.
	API WorkspacePolicyUpdateParamsConfigEditAPI `json:"api,omitzero"`
	// Members changing configuration in the Lightfield app. `BLOCKED` refuses every
	// member, owners included; the owner can still change this lock in the app.
	Ui WorkspacePolicyUpdateParamsConfigEditUi `json:"ui,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigEdit) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigEdit
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigEdit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lightfield agents, automations and outside AI tools over MCP. Limits use the
// workspace role of the member they act for; a run without a member passes only
// when there is no role limit.
//
// The property Status is required.
type WorkspacePolicyUpdateParamsConfigEditAgent struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero" api:"required"`
	// Exceptions to `agent.status`, by channel. A channel with no status inherits it.
	// A channel that sets a status uses its own role limit instead of the agent’s, so
	// an `ALLOWED` channel needs its own `role` (400 otherwise); a role alone only
	// narrows the agent’s.
	Channels WorkspacePolicyUpdateParamsConfigEditAgentChannels `json:"channels,omitzero"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigEditAgentRole `json:"role,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigEditAgent) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigEditAgent
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigEditAgent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigEditAgent](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Exceptions to `agent.status`, by channel. A channel with no status inherits it.
// A channel that sets a status uses its own role limit instead of the agent’s, so
// an `ALLOWED` channel needs its own `role` (400 otherwise); a role alone only
// narrows the agent’s.
type WorkspacePolicyUpdateParamsConfigEditAgentChannels struct {
	// Automations.
	Automation WorkspacePolicyUpdateParamsConfigEditAgentChannelsAutomation `json:"automation,omitzero"`
	// The Lightfield agent over iMessage.
	Imessage WorkspacePolicyUpdateParamsConfigEditAgentChannelsImessage `json:"imessage,omitzero"`
	// Outside AI tools connected over MCP.
	Mcp WorkspacePolicyUpdateParamsConfigEditAgentChannelsMcp `json:"mcp,omitzero"`
	// The Lightfield agent in Slack.
	Slack WorkspacePolicyUpdateParamsConfigEditAgentChannelsSlack `json:"slack,omitzero"`
	// The Lightfield agent in Telegram.
	Telegram WorkspacePolicyUpdateParamsConfigEditAgentChannelsTelegram `json:"telegram,omitzero"`
	// Lightfield chat in the web app.
	Web WorkspacePolicyUpdateParamsConfigEditAgentChannelsWeb `json:"web,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigEditAgentChannels) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigEditAgentChannels
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigEditAgentChannels) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Automations.
type WorkspacePolicyUpdateParamsConfigEditAgentChannelsAutomation struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigEditAgentChannelsAutomationRole `json:"role,omitzero"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigEditAgentChannelsAutomation) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigEditAgentChannelsAutomation
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigEditAgentChannelsAutomation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigEditAgentChannelsAutomation](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigEditAgentChannelsAutomationRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigEditAgentChannelsAutomationRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigEditAgentChannelsAutomationRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigEditAgentChannelsAutomationRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigEditAgentChannelsAutomationRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// The Lightfield agent over iMessage.
type WorkspacePolicyUpdateParamsConfigEditAgentChannelsImessage struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigEditAgentChannelsImessageRole `json:"role,omitzero"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigEditAgentChannelsImessage) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigEditAgentChannelsImessage
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigEditAgentChannelsImessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigEditAgentChannelsImessage](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigEditAgentChannelsImessageRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigEditAgentChannelsImessageRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigEditAgentChannelsImessageRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigEditAgentChannelsImessageRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigEditAgentChannelsImessageRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// Outside AI tools connected over MCP.
type WorkspacePolicyUpdateParamsConfigEditAgentChannelsMcp struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigEditAgentChannelsMcpRole `json:"role,omitzero"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigEditAgentChannelsMcp) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigEditAgentChannelsMcp
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigEditAgentChannelsMcp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigEditAgentChannelsMcp](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigEditAgentChannelsMcpRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigEditAgentChannelsMcpRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigEditAgentChannelsMcpRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigEditAgentChannelsMcpRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigEditAgentChannelsMcpRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// The Lightfield agent in Slack.
type WorkspacePolicyUpdateParamsConfigEditAgentChannelsSlack struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigEditAgentChannelsSlackRole `json:"role,omitzero"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigEditAgentChannelsSlack) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigEditAgentChannelsSlack
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigEditAgentChannelsSlack) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigEditAgentChannelsSlack](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigEditAgentChannelsSlackRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigEditAgentChannelsSlackRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigEditAgentChannelsSlackRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigEditAgentChannelsSlackRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigEditAgentChannelsSlackRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// The Lightfield agent in Telegram.
type WorkspacePolicyUpdateParamsConfigEditAgentChannelsTelegram struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigEditAgentChannelsTelegramRole `json:"role,omitzero"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigEditAgentChannelsTelegram) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigEditAgentChannelsTelegram
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigEditAgentChannelsTelegram) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigEditAgentChannelsTelegram](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigEditAgentChannelsTelegramRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigEditAgentChannelsTelegramRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigEditAgentChannelsTelegramRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigEditAgentChannelsTelegramRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigEditAgentChannelsTelegramRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// Lightfield chat in the web app.
type WorkspacePolicyUpdateParamsConfigEditAgentChannelsWeb struct {
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigEditAgentChannelsWebRole `json:"role,omitzero"`
	// Leave out to follow `agent.status`.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigEditAgentChannelsWeb) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigEditAgentChannelsWeb
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigEditAgentChannelsWeb) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigEditAgentChannelsWeb](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigEditAgentChannelsWebRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigEditAgentChannelsWebRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigEditAgentChannelsWebRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigEditAgentChannelsWebRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigEditAgentChannelsWebRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigEditAgentRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigEditAgentRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigEditAgentRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigEditAgentRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigEditAgentRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// API keys, including the SDKs. User keys use their member’s current role.
// Workspace keys use their creator’s current role, capped at creation; a pre-cap
// key cannot pass a role limit.
//
// The property Status is required.
type WorkspacePolicyUpdateParamsConfigEditAPI struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigEditAPIRole `json:"role,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigEditAPI) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigEditAPI
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigEditAPI) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigEditAPI](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigEditAPIRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigEditAPIRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigEditAPIRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigEditAPIRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigEditAPIRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}

// Members changing configuration in the Lightfield app. `BLOCKED` refuses every
// member, owners included; the owner can still change this lock in the app.
//
// The property Status is required.
type WorkspacePolicyUpdateParamsConfigEditUi struct {
	// `ALLOWED` lets this access change configuration; `BLOCKED` refuses it.
	//
	// Any of "ALLOWED", "BLOCKED".
	Status string `json:"status,omitzero" api:"required"`
	// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
	// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
	// may open past owners and admins. An access that sets `status: ALLOWED` needs its
	// own `role`: without one it would admit every member, so the request is refused
	// (400). The limit that applies is the one on the most specific access that sets a
	// `status`; a `role` set without a `status` only narrows it, and broader limits
	// apply only where nothing more specific sets a `status`. Not accepted when
	// `status` is `BLOCKED` (400).
	Role WorkspacePolicyUpdateParamsConfigEditUiRole `json:"role,omitzero"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigEditUi) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigEditUi
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigEditUi) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigEditUi](
		"status", "ALLOWED", "BLOCKED",
	)
}

// Minimum workspace role: `OWNER` (owners) or `ADMIN` (owners and admins).
// `MEMBER` (every member) is refused wherever it would apply (400), since nothing
// may open past owners and admins. An access that sets `status: ALLOWED` needs its
// own `role`: without one it would admit every member, so the request is refused
// (400). The limit that applies is the one on the most specific access that sets a
// `status`; a `role` set without a `status` only narrows it, and broader limits
// apply only where nothing more specific sets a `status`. Not accepted when
// `status` is `BLOCKED` (400).
//
// The property Limit is required.
type WorkspacePolicyUpdateParamsConfigEditUiRole struct {
	// Any of "OWNER", "ADMIN", "MEMBER".
	Limit string `json:"limit,omitzero" api:"required"`
	paramObj
}

func (r WorkspacePolicyUpdateParamsConfigEditUiRole) MarshalJSON() (data []byte, err error) {
	type shadow WorkspacePolicyUpdateParamsConfigEditUiRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkspacePolicyUpdateParamsConfigEditUiRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkspacePolicyUpdateParamsConfigEditUiRole](
		"limit", "OWNER", "ADMIN", "MEMBER",
	)
}
