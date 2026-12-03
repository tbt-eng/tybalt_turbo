package main

import (
	"net/http"
	"strings"
	"testing"
	"time"
	"tybalt/internal/testutils"

	"github.com/pocketbase/pocketbase/tests"
)

// Fixtures for a vendor's default currency (issue 223):
//   - vdcusdvendor001 (Yankee Supply Co): default USD, set by
//     f2j5a8vk006baub (author@soup.com) on 2026-11-20 15:00
//   - vdcnodefault001 (Unpinned Supplies): no default
//   - vdcbackfill0001 (Overseas Parts Ltd): no default
//   - ctswqva5onxj75q: an Inactive vendor
//   - usdcurr00000001 is USD; wipcurr00000001 is CHF with no rate yet
//   - noclaims@example.com (4ssj9f1yg250o9y) holds no claims, so it can
//     create a PO or an expense but can't edit vendors
//   - book@keeper.com (tqqf7q0f3378rvp) holds payables_admin and absorb

const (
	vdcUSDVendor   = "vdcusdvendor001"
	vdcBlankVendor = "vdcnodefault001"
	vdcUSD         = "usdcurr00000001"
	vdcNoClaimsUID = "4ssj9f1yg250o9y"
	vdcBookkeeper  = "tqqf7q0f3378rvp"
	vdcFixtureUID  = "f2j5a8vk006baub"
	vdcFixtureSet  = "2026-11-20 15:00:00.000Z"
)

// expectVendorDefault checks a vendor's default currency and who set it.
// A non-empty wantSet is compared exactly; "now" means within the last minute.
func expectVendorDefault(vendorID, wantCurrency, wantSetBy, wantSet string) func(testing.TB, *tests.TestApp, *http.Response) {
	return func(tb testing.TB, app *tests.TestApp, _ *http.Response) {
		vendor, err := app.FindRecordById("vendors", vendorID)
		if err != nil {
			tb.Fatal(err)
		}
		if got := vendor.GetString("default_currency"); got != wantCurrency {
			tb.Fatalf("default_currency = %q, want %q", got, wantCurrency)
		}
		if got := vendor.GetString("default_currency_set_by"); got != wantSetBy {
			tb.Fatalf("default_currency_set_by = %q, want %q", got, wantSetBy)
		}
		set := vendor.GetDateTime("default_currency_set")
		switch wantSet {
		case "":
			if !set.IsZero() {
				tb.Fatalf("default_currency_set = %q, want blank", set.String())
			}
		case "now":
			if set.IsZero() || time.Since(set.Time()) > time.Minute {
				tb.Fatalf("default_currency_set = %q, want the time of the request", set.String())
			}
		default:
			if set.String() != wantSet {
				tb.Fatalf("default_currency_set = %q, want %q", set.String(), wantSet)
			}
		}
	}
}

func TestVendorDefaultCurrencyPin(t *testing.T) {
	noClaimsToken, err := testutils.GenerateRecordToken("users", "noclaims@example.com")
	if err != nil {
		t.Fatal(err)
	}
	pin := func(vendorID, body string) (string, *strings.Reader) {
		return "/api/vendors/" + vendorID + "/default_currency", strings.NewReader(body)
	}

	type pinCase struct {
		name     string
		vendor   string
		body     string
		headers  map[string]string
		factory  func(testing.TB) *tests.TestApp
		status   int
		contains []string
		after    func(testing.TB, *tests.TestApp, *http.Response)
	}
	auth := map[string]string{"Authorization": noClaimsToken}
	cases := []pinCase{
		{
			name:     "a user who cannot edit vendors pins a default and is recorded",
			vendor:   vdcBlankVendor,
			body:     `{"currency":"` + vdcUSD + `"}`,
			headers:  auth,
			status:   200,
			contains: []string{`"default_currency":"` + vdcUSD + `"`, `"default_currency_set_by":"` + vdcNoClaimsUID + `"`},
			after:    expectVendorDefault(vdcBlankVendor, vdcUSD, vdcNoClaimsUID, "now"),
		},
		{
			name:     "pinning a different currency replaces the default and the record of who set it",
			vendor:   vdcUSDVendor,
			body:     `{"currency":"cadcurr00000001"}`,
			headers:  auth,
			status:   200,
			contains: []string{`"default_currency":"cadcurr00000001"`},
			after:    expectVendorDefault(vdcUSDVendor, "cadcurr00000001", vdcNoClaimsUID, "now"),
		},
		{
			name:     "pinning the current default changes nothing",
			vendor:   vdcUSDVendor,
			body:     `{"currency":"` + vdcUSD + `"}`,
			headers:  auth,
			status:   200,
			contains: []string{`"default_currency_set_by":"` + vdcFixtureUID + `"`},
			after:    expectVendorDefault(vdcUSDVendor, vdcUSD, vdcFixtureUID, vdcFixtureSet),
		},
		{
			name:     "an inactive vendor is refused",
			vendor:   "ctswqva5onxj75q",
			body:     `{"currency":"` + vdcUSD + `"}`,
			headers:  auth,
			status:   400,
			contains: []string{`"inactive_vendor"`},
			after:    expectVendorDefault("ctswqva5onxj75q", "", "", ""),
		},
		{
			name:     "a currency with no rate is refused",
			vendor:   vdcBlankVendor,
			body:     `{"currency":"wipcurr00000001"}`,
			headers:  auth,
			status:   400,
			contains: []string{`"missing_rate"`},
			after:    expectVendorDefault(vdcBlankVendor, "", "", ""),
		},
		{
			name:     "an unknown currency is refused",
			vendor:   vdcBlankVendor,
			body:     `{"currency":"nosuchcurrency1"}`,
			headers:  auth,
			status:   400,
			contains: []string{`"not_found"`},
		},
		{
			name:     "a blank currency is refused, so the pin never clears a default",
			vendor:   vdcUSDVendor,
			body:     `{"currency":""}`,
			headers:  auth,
			status:   400,
			contains: []string{`"required"`},
			after:    expectVendorDefault(vdcUSDVendor, vdcUSD, vdcFixtureUID, vdcFixtureSet),
		},
		{
			name:     "an unknown vendor is not found",
			vendor:   "nosuchvendor001",
			body:     `{"currency":"` + vdcUSD + `"}`,
			headers:  auth,
			status:   404,
			contains: []string{`"vendor not found"`},
		},
		{
			name:   "a caller who is not signed in is refused",
			vendor: vdcBlankVendor,
			body:   `{"currency":"` + vdcUSD + `"}`,
			status: 401,
			after:  expectVendorDefault(vdcBlankVendor, "", "", ""),
		},
		{
			name:     "the pin is refused while expense editing is off",
			vendor:   vdcBlankVendor,
			body:     `{"currency":"` + vdcUSD + `"}`,
			headers:  auth,
			factory:  setupExpensesEditingDisabledApp,
			status:   403,
			contains: []string{`"expenses_editing_disabled"`},
			after:    expectVendorDefault(vdcBlankVendor, "", "", ""),
		},
	}

	for _, c := range cases {
		url, body := pin(c.vendor, c.body)
		factory := c.factory
		if factory == nil {
			factory = testutils.SetupTestApp
		}
		scenario := tests.ApiScenario{
			Name:            c.name,
			Method:          http.MethodPost,
			URL:             url,
			Body:            body,
			Headers:         c.headers,
			ExpectedStatus:  c.status,
			ExpectedContent: c.contains,
			TestAppFactory:  factory,
			AfterTestFunc:   c.after,
		}
		if len(c.contains) == 0 {
			scenario.ExpectedContent = []string{`"`}
		}
		scenario.Test(t)
	}

	// The pin route does not loosen the vendors update rule: the same user
	// still can't edit the vendor directly.
	scenario := tests.ApiScenario{
		Name:            "a user who cannot edit vendors still can't update one directly",
		Method:          http.MethodPatch,
		URL:             "/api/collections/vendors/records/" + vdcBlankVendor,
		Body:            strings.NewReader(`{"default_currency":"` + vdcUSD + `"}`),
		Headers:         auth,
		ExpectedStatus:  404,
		ExpectedContent: []string{`"data":{}`},
		TestAppFactory:  testutils.SetupTestApp,
		AfterTestFunc:   expectVendorDefault(vdcBlankVendor, "", "", ""),
	}
	scenario.Test(t)
}

// The vendor editor saves through the vendors collection. The hooks record who
// changed the default and when, and ignore any values the client sends.
func TestVendorDefaultCurrencyVendorEditor(t *testing.T) {
	token, err := testutils.GenerateRecordToken("users", "book@keeper.com")
	if err != nil {
		t.Fatal(err)
	}
	auth := map[string]string{"Authorization": token}

	scenarios := []tests.ApiScenario{
		{
			Name:   "setting a default records the editor, not the values the client sends",
			Method: http.MethodPatch,
			URL:    "/api/collections/vendors/records/" + vdcBlankVendor,
			Body: strings.NewReader(`{"default_currency":"` + vdcUSD + `",` +
				`"default_currency_set_by":"` + vdcFixtureUID + `","default_currency_set":"2020-01-01 00:00:00.000Z"}`),
			Headers:         auth,
			ExpectedStatus:  200,
			ExpectedContent: []string{`"default_currency":"` + vdcUSD + `"`, `"default_currency_set_by":"` + vdcBookkeeper + `"`},
			TestAppFactory:  testutils.SetupTestApp,
			AfterTestFunc:   expectVendorDefault(vdcBlankVendor, vdcUSD, vdcBookkeeper, "now"),
		},
		{
			Name:   "another change keeps who set the default, whatever the client sends",
			Method: http.MethodPatch,
			URL:    "/api/collections/vendors/records/" + vdcUSDVendor,
			Body: strings.NewReader(`{"alias":"Yankee","default_currency":"` + vdcUSD + `",` +
				`"default_currency_set_by":"` + vdcBookkeeper + `","default_currency_set":""}`),
			Headers:         auth,
			ExpectedStatus:  200,
			ExpectedContent: []string{`"alias":"Yankee"`},
			TestAppFactory:  testutils.SetupTestApp,
			AfterTestFunc:   expectVendorDefault(vdcUSDVendor, vdcUSD, vdcFixtureUID, vdcFixtureSet),
		},
		{
			Name:            "clearing the default records who cleared it",
			Method:          http.MethodPatch,
			URL:             "/api/collections/vendors/records/" + vdcUSDVendor,
			Body:            strings.NewReader(`{"default_currency":""}`),
			Headers:         auth,
			ExpectedStatus:  200,
			ExpectedContent: []string{`"default_currency":""`},
			TestAppFactory:  testutils.SetupTestApp,
			AfterTestFunc:   expectVendorDefault(vdcUSDVendor, "", vdcBookkeeper, "now"),
		},
		{
			Name:            "a currency with no rate is refused",
			Method:          http.MethodPatch,
			URL:             "/api/collections/vendors/records/" + vdcBlankVendor,
			Body:            strings.NewReader(`{"default_currency":"wipcurr00000001"}`),
			Headers:         auth,
			ExpectedStatus:  400,
			ExpectedContent: []string{`"missing_rate"`},
			TestAppFactory:  testutils.SetupTestApp,
			AfterTestFunc:   expectVendorDefault(vdcBlankVendor, "", "", ""),
		},
		{
			Name:   "a new vendor with a default records its creator",
			Method: http.MethodPost,
			URL:    "/api/collections/vendors/records",
			Body: strings.NewReader(`{"name":"Brand New Vendor","status":"Active","default_currency":"` + vdcUSD + `",` +
				`"default_currency_set_by":"` + vdcFixtureUID + `"}`),
			Headers:         auth,
			ExpectedStatus:  200,
			ExpectedContent: []string{`"default_currency_set_by":"` + vdcBookkeeper + `"`},
			TestAppFactory:  testutils.SetupTestApp,
		},
		{
			Name:   "a new vendor with no default records nobody",
			Method: http.MethodPost,
			URL:    "/api/collections/vendors/records",
			Body: strings.NewReader(`{"name":"Another New Vendor","status":"Active",` +
				`"default_currency_set_by":"` + vdcFixtureUID + `","default_currency_set":"2020-01-01 00:00:00.000Z"}`),
			Headers:         auth,
			ExpectedStatus:  200,
			ExpectedContent: []string{`"default_currency_set_by":""`, `"default_currency_set":""`},
			TestAppFactory:  testutils.SetupTestApp,
		},
		{
			Name:           "the vendors API returns the default and who set it",
			Method:         http.MethodGet,
			URL:            "/api/vendors/" + vdcUSDVendor,
			Headers:        auth,
			ExpectedStatus: 200,
			ExpectedContent: []string{
				`"default_currency":"` + vdcUSD + `"`,
				`"default_currency_set_by":"` + vdcFixtureUID + `"`,
				`"default_currency_set":"` + vdcFixtureSet + `"`,
				`"default_currency_set_by_name":"`,
			},
			NotExpectedContent: []string{`"default_currency_set_by_name":""`},
			TestAppFactory:     testutils.SetupTestApp,
		},
	}
	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}

// Absorb moves only the references to the absorbed vendors (absorb/config.go
// lists purchase_orders.vendor and expenses.vendor) and doesn't change the
// surviving vendor's own fields, so the survivor keeps its default currency
// and the record of who set it, blank or not.
func TestVendorDefaultCurrencyAbsorbKeepsSurvivor(t *testing.T) {
	token, err := testutils.GenerateRecordToken("users", "book@keeper.com")
	if err != nil {
		t.Fatal(err)
	}
	scenarios := []tests.ApiScenario{
		{
			Name:            "a survivor with no default stays blank when it absorbs a vendor with one",
			Method:          http.MethodPost,
			URL:             "/api/vendors/" + vdcBlankVendor + "/absorb",
			Body:            strings.NewReader(`{"ids_to_absorb": ["` + vdcUSDVendor + `"]}`),
			Headers:         map[string]string{"Authorization": token},
			ExpectedStatus:  200,
			ExpectedContent: []string{`"message":"Successfully absorbed 1 records into ` + vdcBlankVendor + `"`},
			TestAppFactory:  testutils.SetupTestApp,
			AfterTestFunc:   expectVendorDefault(vdcBlankVendor, "", "", ""),
		},
		{
			Name:            "a survivor with a default keeps it and who set it",
			Method:          http.MethodPost,
			URL:             "/api/vendors/" + vdcUSDVendor + "/absorb",
			Body:            strings.NewReader(`{"ids_to_absorb": ["vdcbackfill0001"]}`),
			Headers:         map[string]string{"Authorization": token},
			ExpectedStatus:  200,
			ExpectedContent: []string{`"message":"Successfully absorbed 1 records into ` + vdcUSDVendor + `"`},
			TestAppFactory:  testutils.SetupTestApp,
			AfterTestFunc:   expectVendorDefault(vdcUSDVendor, vdcUSD, vdcFixtureUID, vdcFixtureSet),
		},
	}
	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}
