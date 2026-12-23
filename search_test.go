// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package openregister_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/oregister/openregister-go/v2"
	"github.com/oregister/openregister-go/v2/internal/testutil"
	"github.com/oregister/openregister-go/v2/option"
)

func TestSearchAutocompleteCompaniesV1(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := openregister.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Search.AutocompleteCompaniesV1(context.TODO(), openregister.SearchAutocompleteCompaniesV1Params{
		Query: "query",
	})
	if err != nil {
		var apierr *openregister.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestSearchFindCompaniesV1WithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := openregister.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Search.FindCompaniesV1(context.TODO(), openregister.SearchFindCompaniesV1Params{
		Filters: []openregister.SearchFindCompaniesV1ParamsFilter{{
			SearchFilterBaseParam: openregister.SearchFilterBaseParam{
				Keywords: []string{"string"},
				Max:      openregister.String("max"),
				Min:      openregister.String("min"),
				Value:    openregister.String("value"),
				Values:   []string{"string"},
			},
			Field: "status",
		}},
		Location: openregister.SearchFindCompaniesV1ParamsLocation{
			Latitude:  0,
			Longitude: 0,
			Radius:    openregister.Float(0),
		},
		Pagination: openregister.SearchRequestPaginationParam{
			Page:    openregister.Int(0),
			PerPage: openregister.Int(0),
		},
		Query: openregister.SearchFindCompaniesV1ParamsQuery{
			Value: "value",
		},
	})
	if err != nil {
		var apierr *openregister.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestSearchFindInsolvenciesV1WithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := openregister.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Search.FindInsolvenciesV1(context.TODO(), openregister.SearchFindInsolvenciesV1Params{
		Filters: []openregister.SearchFindInsolvenciesV1ParamsFilter{{
			SearchFilterBaseParam: openregister.SearchFilterBaseParam{
				Keywords: []string{"string"},
				Max:      openregister.String("max"),
				Min:      openregister.String("min"),
				Value:    openregister.String("value"),
				Values:   []string{"string"},
			},
			Field: "debtor_kind",
		}},
		Pagination: openregister.SearchRequestPaginationParam{
			Page:    openregister.Int(0),
			PerPage: openregister.Int(0),
		},
		Query: openregister.SearchFindInsolvenciesV1ParamsQuery{
			Value: "value",
		},
	})
	if err != nil {
		var apierr *openregister.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestSearchFindPersonV1WithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := openregister.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Search.FindPersonV1(context.TODO(), openregister.SearchFindPersonV1Params{
		Filters: []openregister.SearchFindPersonV1ParamsFilter{{
			SearchFilterBaseParam: openregister.SearchFilterBaseParam{
				Keywords: []string{"string"},
				Max:      openregister.String("max"),
				Min:      openregister.String("min"),
				Value:    openregister.String("value"),
				Values:   []string{"string"},
			},
			Field: "date_of_birth",
		}},
		Pagination: openregister.SearchRequestPaginationParam{
			Page:    openregister.Int(0),
			PerPage: openregister.Int(0),
		},
		Query: openregister.SearchFindPersonV1ParamsQuery{
			Value: "value",
		},
	})
	if err != nil {
		var apierr *openregister.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestSearchLookupCompanyByURL(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := openregister.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Search.LookupCompanyByURL(context.TODO(), openregister.SearchLookupCompanyByURLParams{
		URL: "https://example.com",
	})
	if err != nil {
		var apierr *openregister.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestSearchMatchCompanyV1WithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := openregister.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Search.MatchCompanyV1(context.TODO(), openregister.SearchMatchCompanyV1Params{
		Address: openregister.SearchMatchCompanyV1ParamsAddress{
			City:   openregister.String("city"),
			Street: openregister.String("street"),
			Text:   openregister.String("text"),
			Zip:    openregister.String("zip"),
		},
		City: openregister.String("city"),
		Lei:  openregister.String("lei"),
		Name: openregister.String("name"),
		Options: openregister.SearchMatchCompanyV1ParamsOptions{
			Limit: openregister.Int(0),
		},
		Register: openregister.SearchMatchCompanyV1ParamsRegister{
			Court:  openregister.String("court"),
			Number: openregister.String("number"),
			Text:   openregister.String("text"),
			Type:   openregister.CompanyRegisterTypeHrb,
		},
		VatID: openregister.String("vat_id"),
	})
	if err != nil {
		var apierr *openregister.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
