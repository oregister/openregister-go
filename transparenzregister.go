// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package openregister

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/oregister/openregister-go/v2/internal/apijson"
	"github.com/oregister/openregister-go/v2/internal/requestconfig"
	"github.com/oregister/openregister-go/v2/option"
	"github.com/oregister/openregister-go/v2/packages/param"
	"github.com/oregister/openregister-go/v2/packages/respjson"
)

// TransparenzregisterService contains methods and other services that help with
// interacting with the openregister API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewTransparenzregisterService] method instead.
type TransparenzregisterService struct {
	Options []option.RequestOption
	Extract TransparenzregisterExtractService
}

// NewTransparenzregisterService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewTransparenzregisterService(opts ...option.RequestOption) (r TransparenzregisterService) {
	r = TransparenzregisterService{}
	r.Options = opts
	r.Extract = NewTransparenzregisterExtractService(opts...)
	return
}

// Permanently delete a stored Transparenzregister credential set. The freed slot
// counts toward the account's credential limit again. Completed extracts stay
// retrievable. Polling an extract that is still processing under this name returns
// `409` until credentials are stored under the same name again.
func (r *TransparenzregisterService) DeleteCredentialsV1(ctx context.Context, name string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if name == "" {
		err = errors.New("missing required name parameter")
		return err
	}
	path := fmt.Sprintf("v1/transparenzregister/credentials/%s", name)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// List the Transparenzregister credential sets stored for this account, ordered by
// name. Passwords are never returned.
func (r *TransparenzregisterService) ListCredentialsV1(ctx context.Context, opts ...option.RequestOption) (res *TransparenzregisterListCredentialsV1Response, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/transparenzregister/credentials"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Store username and password credentials for accessing the Transparenzregister
// API. These credentials will be used for subsequent requests to retrieve company
// documents. Credential names are user-scoped; the reserved name `sandbox` cannot
// be used. Credentials are validated against Transparenzregister before they are
// persisted.
func (r *TransparenzregisterService) SetCredentialsV1(ctx context.Context, body TransparenzregisterSetCredentialsV1Params, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	path := "v1/transparenzregister/credentials"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, nil, opts...)
	return err
}

type TransparenzregisterListCredentialsV1Response struct {
	Items []TransparenzregisterListCredentialsV1ResponseItem `json:"items" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TransparenzregisterListCredentialsV1Response) RawJSON() string { return r.JSON.raw }
func (r *TransparenzregisterListCredentialsV1Response) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A stored Transparenzregister credential set. The password is never returned.
type TransparenzregisterListCredentialsV1ResponseItem struct {
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Name of the credential set, used in `X-Credential-Name`. Example: "client_a"
	Name string `json:"name" api:"required"`
	// When the credentials were last stored under this name.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// Transparenzregister username. Example: "compliance@example.com"
	Username string `json:"username" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreatedAt   respjson.Field
		Name        respjson.Field
		UpdatedAt   respjson.Field
		Username    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TransparenzregisterListCredentialsV1ResponseItem) RawJSON() string { return r.JSON.raw }
func (r *TransparenzregisterListCredentialsV1ResponseItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TransparenzregisterSetCredentialsV1Params struct {
	// Password for Transparenzregister API access.
	Password string `json:"password" api:"required" format:"password"`
	// Username for Transparenzregister API access. Example: "compliance@example.com"
	Username string `json:"username" api:"required"`
	// Name to identify this set of credentials. Allows storing multiple
	// Transparenzregister credentials per user (e.g., for different accounts or
	// clients). Defaults to 'default' if not provided. Cannot be `sandbox` because
	// that name is reserved for test-mode extracts. Letters, digits, `_` and `-` only,
	// at most 64 characters. Example: "client_a"
	Name param.Opt[string] `json:"name,omitzero"`
	paramObj
}

func (r TransparenzregisterSetCredentialsV1Params) MarshalJSON() (data []byte, err error) {
	type shadow TransparenzregisterSetCredentialsV1Params
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TransparenzregisterSetCredentialsV1Params) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
