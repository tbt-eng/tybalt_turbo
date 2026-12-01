package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
	"tybalt/internal/testutils"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/tests"
)

// Owner self-approval: the owner of a Capital PO with no job, or of a Project
// PO with a job, whose amount is under the no-PO limit ($100 in the fixtures)
// may approve it without the po_approver claim, when they hold the time claim
// and have an active admin profile. A Computer PO is excluded with or without
// a job.
//
// Fixtures (app/test_seed_data/data):
//   - self.approve@example.com (selfapprove0001) holds only the time claim.
//   - self.approve.notime@example.com (selfapprnotime1) has no claims.
//   - selfapprpo00001: Unapproved Capital PO of 50, owner and approver selfapprove0001.
//   - selfapprpo00002: the same at 100, the no-PO limit.
//   - selfapprpo00003: Capital PO of 50 owned by time@test.com, approver selfapprove0001.
//   - selfapprpo00004: Capital PO of 50, owner and approver selfapprnotime1.
//   - selfapprpo00008: Unapproved Project PO of 50 on job cjf0kt0defhq480,
//     owner and approver selfapprove0001.
//   - selfapprpo00009: the same at 100, the no-PO limit.
//   - selfapprpo00010: Computer PO of 50 on the same job, owner and approver
//     selfapprove0001.
func TestPurchaseOrdersOwnerSelfApproval(t *testing.T) {
	const (
		selfUser   = "selfapprove0001"
		noTimeUser = "selfapprnotime1"
		otherOwner = "rzr98oadsp9qc11" // time@test.com
		division   = "vccd5fo56ctbigh"
		vendor     = "2zqxtsmymf670ha"
		projectJob = "cjf0kt0defhq480"
	)

	selfToken, err := testutils.GenerateRecordToken("users", "self.approve@example.com")
	if err != nil {
		t.Fatal(err)
	}
	noTimeToken, err := testutils.GenerateRecordToken("users", "self.approve.notime@example.com")
	if err != nil {
		t.Fatal(err)
	}
	otherOwnerToken, err := testutils.GenerateRecordToken("users", "time@test.com")
	if err != nil {
		t.Fatal(err)
	}
	poApproverToken, err := testutils.GenerateRecordToken("users", "fatt@mac.com")
	if err != nil {
		t.Fatal(err)
	}

	app := testutils.SetupTestApp(t)
	t.Cleanup(app.Cleanup)
	kindID := func(name string) string {
		kind, err := app.FindFirstRecordByFilter("expenditure_kinds", "name = {:name}", dbx.Params{"name": name})
		if err != nil {
			t.Fatalf("failed to load %s expenditure kind: %v", name, err)
		}
		return kind.Id
	}
	capitalKindID := kindID("capital")
	projectKindID := kindID("project")
	sponsorshipKindID := kindID("sponsorship")
	computerKindID := kindID("computer")

	approversURL := func(amount string, kind string, hasJob bool, extra url.Values) string {
		params := url.Values{}
		params.Set("division", division)
		params.Set("amount", amount)
		params.Set("kind", kind)
		params.Set("has_job", fmt.Sprintf("%t", hasJob))
		for k, v := range extra {
			params[k] = v
		}
		return "/api/purchase_orders/approvers?" + params.Encode()
	}
	recurring := url.Values{
		"type":       {"Recurring"},
		"start_date": {"2026-01-01"},
		"end_date":   {"2026-04-30"},
		"frequency":  {"Monthly"},
	}

	// poBody builds a multipart create body with a tiny PNG attachment.
	poBody := func(fields map[string]any) (*bytes.Buffer, string) {
		m := map[string]any{
			"uid":          selfUser,
			"date":         "2026-01-01",
			"division":     division,
			"description":  "owner self-approval test",
			"payment_type": "OnAccount",
			"total":        50,
			"vendor":       vendor,
			"approver":     selfUser,
			"status":       "Unapproved",
			"type":         "One-Time",
			"kind":         capitalKindID,
		}
		for k, v := range fields {
			m[k] = v
		}
		raw, _ := json.Marshal(m)
		decoded := map[string]any{}
		_ = json.Unmarshal(raw, &decoded)
		buf := &bytes.Buffer{}
		w := multipart.NewWriter(buf)
		for k, v := range decoded {
			if err := w.WriteField(k, fmt.Sprint(v)); err != nil {
				t.Fatal(err)
			}
		}
		fw, err := w.CreateFormFile("attachment", "receipt.png")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fw.Write([]byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		return buf, w.FormDataContentType()
	}
	createScenario := func(name string, token string, fields map[string]any, status int, content []string) tests.ApiScenario {
		body, contentType := poBody(fields)
		return tests.ApiScenario{
			Name:            name,
			Method:          http.MethodPost,
			URL:             "/api/collections/purchase_orders/records",
			Body:            body,
			Headers:         map[string]string{"Authorization": token, "Content-Type": contentType},
			ExpectedStatus:  status,
			ExpectedContent: content,
			TestAppFactory:  testutils.SetupTestApp,
		}
	}
	invalidApprover := []string{`"approver":{"code":"invalid_approver_for_stage"`}

	currentDate := time.Now().UTC().Format("2006-01-02")

	scenarios := []tests.ApiScenario{
		// The Primary Approver list.
		{
			Name:           "approvers offer a qualifying owner themself for a small Capital PO",
			Method:         http.MethodGet,
			URL:            approversURL("50", capitalKindID, false, nil),
			Headers:        map[string]string{"Authorization": selfToken},
			ExpectedStatus: http.StatusOK,
			ExpectedContent: []string{
				`"id":"selfapprove0001","given_name":"Selma","surname":"Selfapprove","self_approval":true`,
				`"id":"wegviunlyr2jjjv"`, // the usual pool is still offered
			},
			TestAppFactory: testutils.SetupTestApp,
		},
		{
			Name:               "approvers do not offer the owner at the no-PO limit",
			Method:             http.MethodGet,
			URL:                approversURL("100", capitalKindID, false, nil),
			Headers:            map[string]string{"Authorization": selfToken},
			ExpectedStatus:     http.StatusOK,
			NotExpectedContent: []string{selfUser, `"self_approval"`},
			TestAppFactory:     testutils.SetupTestApp,
		},
		{
			Name:           "approvers offer a qualifying owner themself for a small Project PO on a job",
			Method:         http.MethodGet,
			URL:            approversURL("50", projectKindID, true, nil),
			Headers:        map[string]string{"Authorization": selfToken},
			ExpectedStatus: http.StatusOK,
			ExpectedContent: []string{
				`"id":"selfapprove0001","given_name":"Selma","surname":"Selfapprove","self_approval":true`,
			},
			TestAppFactory: testutils.SetupTestApp,
		},
		{
			Name:               "approvers do not offer the owner for a Project PO on a job at the no-PO limit",
			Method:             http.MethodGet,
			URL:                approversURL("100", projectKindID, true, nil),
			Headers:            map[string]string{"Authorization": selfToken},
			ExpectedStatus:     http.StatusOK,
			NotExpectedContent: []string{selfUser, `"self_approval"`},
			TestAppFactory:     testutils.SetupTestApp,
		},
		{
			Name:               "approvers do not offer the owner for a Computer PO with a job",
			Method:             http.MethodGet,
			URL:                approversURL("50", computerKindID, true, nil),
			Headers:            map[string]string{"Authorization": selfToken},
			ExpectedStatus:     http.StatusOK,
			NotExpectedContent: []string{selfUser, `"self_approval"`},
			TestAppFactory:     testutils.SetupTestApp,
		},
		{
			Name:            "approvers offer the owner for a recurring Project PO on a job whose total value is under the limit",
			Method:          http.MethodGet,
			URL:             approversURL("20", projectKindID, true, recurring), // 20 x 4 = 80
			Headers:         map[string]string{"Authorization": selfToken},
			ExpectedStatus:  http.StatusOK,
			ExpectedContent: []string{`"id":"selfapprove0001"`},
			TestAppFactory:  testutils.SetupTestApp,
		},
		{
			Name:               "approvers do not offer the owner for a recurring Project PO on a job whose total value is over the limit",
			Method:             http.MethodGet,
			URL:                approversURL("30", projectKindID, true, recurring), // 30 x 4 = 120
			Headers:            map[string]string{"Authorization": selfToken},
			ExpectedStatus:     http.StatusOK,
			NotExpectedContent: []string{selfUser},
			TestAppFactory:     testutils.SetupTestApp,
		},
		{
			Name:               "approvers do not offer the owner for a non-capital kind",
			Method:             http.MethodGet,
			URL:                approversURL("50", sponsorshipKindID, false, nil),
			Headers:            map[string]string{"Authorization": selfToken},
			ExpectedStatus:     http.StatusOK,
			NotExpectedContent: []string{selfUser},
			TestAppFactory:     testutils.SetupTestApp,
		},
		{
			Name:            "approvers offer the owner for a recurring PO whose total value is under the limit",
			Method:          http.MethodGet,
			URL:             approversURL("20", capitalKindID, false, recurring), // 20 x 4 = 80
			Headers:         map[string]string{"Authorization": selfToken},
			ExpectedStatus:  http.StatusOK,
			ExpectedContent: []string{`"id":"selfapprove0001"`},
			TestAppFactory:  testutils.SetupTestApp,
		},
		{
			Name:               "approvers do not offer the owner for a recurring PO whose total value is over the limit",
			Method:             http.MethodGet,
			URL:                approversURL("30", capitalKindID, false, recurring), // 30 x 4 = 120
			Headers:            map[string]string{"Authorization": selfToken},
			ExpectedStatus:     http.StatusOK,
			NotExpectedContent: []string{selfUser},
			TestAppFactory:     testutils.SetupTestApp,
		},
		{
			Name:               "approvers do not offer an owner without the time claim",
			Method:             http.MethodGet,
			URL:                approversURL("50", capitalKindID, false, nil),
			Headers:            map[string]string{"Authorization": noTimeToken},
			ExpectedStatus:     http.StatusOK,
			NotExpectedContent: []string{noTimeUser, `"self_approval"`},
			TestAppFactory:     testutils.SetupTestApp,
		},
		{
			Name:               "owner self-approval adds nobody to the approvers of another requester",
			Method:             http.MethodGet,
			URL:                approversURL("50", capitalKindID, false, nil),
			Headers:            map[string]string{"Authorization": poApproverToken},
			ExpectedStatus:     http.StatusOK,
			NotExpectedContent: []string{selfUser, `"self_approval"`},
			TestAppFactory:     testutils.SetupTestApp,
		},

		// Saving with the owner as the approver.
		createScenario("owner without po_approver saves a small Capital PO with self as approver",
			selfToken, nil, http.StatusOK,
			[]string{`"approver":"selfapprove0001"`, `"uid":"selfapprove0001"`, `"status":"Unapproved"`, `"approved":""`}),
		createScenario("owner cannot be the approver at the no-PO limit",
			selfToken, map[string]any{"total": 100}, http.StatusBadRequest, invalidApprover),
		createScenario("owner cannot be the approver of a non-capital kind",
			selfToken, map[string]any{"kind": sponsorshipKindID}, http.StatusBadRequest, invalidApprover),
		createScenario("owner without po_approver saves a small Project PO on a job with self as approver",
			selfToken, map[string]any{"kind": projectKindID, "job": projectJob}, http.StatusOK,
			[]string{`"approver":"selfapprove0001"`, `"job":"cjf0kt0defhq480"`, `"status":"Unapproved"`, `"approved":""`}),
		createScenario("owner cannot be the approver of a Project PO on a job at the no-PO limit",
			selfToken, map[string]any{"kind": projectKindID, "job": projectJob, "total": 100}, http.StatusBadRequest, invalidApprover),
		createScenario("owner cannot be the approver of a Computer PO with a job",
			selfToken, map[string]any{"kind": computerKindID, "job": projectJob}, http.StatusBadRequest, invalidApprover),
		createScenario("owner cannot be the approver of a Computer PO without a job",
			selfToken, map[string]any{"kind": computerKindID}, http.StatusBadRequest, invalidApprover),
		createScenario("owner saves a recurring Project PO on a job whose total value is under the limit",
			selfToken, map[string]any{"kind": projectKindID, "job": projectJob, "type": "Recurring", "total": 20, "end_date": "2026-04-30", "frequency": "Monthly"},
			http.StatusOK, []string{`"approver":"selfapprove0001"`, `"approval_total":80`}),
		createScenario("owner cannot be the approver of a recurring Project PO on a job whose total value is over the limit",
			selfToken, map[string]any{"kind": projectKindID, "job": projectJob, "type": "Recurring", "total": 30, "end_date": "2026-04-30", "frequency": "Monthly"},
			http.StatusBadRequest, invalidApprover),
		createScenario("owner saves a recurring Capital PO whose total value is under the limit",
			selfToken, map[string]any{"type": "Recurring", "total": 20, "end_date": "2026-04-30", "frequency": "Monthly"},
			http.StatusOK, []string{`"approver":"selfapprove0001"`, `"approval_total":80`}),
		createScenario("owner cannot be the approver of a recurring PO whose total value is over the limit",
			selfToken, map[string]any{"type": "Recurring", "total": 30, "end_date": "2026-04-30", "frequency": "Monthly"},
			http.StatusBadRequest, invalidApprover),
		createScenario("owner without the time claim cannot be the approver",
			noTimeToken, map[string]any{"uid": noTimeUser, "approver": noTimeUser}, http.StatusBadRequest, invalidApprover),
		createScenario("a different approver without po_approver is still refused",
			selfToken, map[string]any{"approver": noTimeUser}, http.StatusBadRequest, invalidApprover),

		// The pending queue and the details page read it.
		{
			Name:               "the owner sees their small Capital PO pending their approval",
			Method:             http.MethodGet,
			URL:                "/api/purchase_orders/pending",
			Headers:            map[string]string{"Authorization": selfToken},
			ExpectedStatus:     http.StatusOK,
			ExpectedContent:    []string{`"id":"selfapprpo00001"`},
			NotExpectedContent: []string{`"id":"selfapprpo00002"`, `"id":"selfapprpo00003"`},
			TestAppFactory:     testutils.SetupTestApp,
		},
		{
			Name:               "the owner sees their small Project PO on a job pending their approval",
			Method:             http.MethodGet,
			URL:                "/api/purchase_orders/pending",
			Headers:            map[string]string{"Authorization": selfToken},
			ExpectedStatus:     http.StatusOK,
			ExpectedContent:    []string{`"id":"selfapprpo00008"`},
			NotExpectedContent: []string{`"id":"selfapprpo00009"`, `"id":"selfapprpo00010"`},
			TestAppFactory:     testutils.SetupTestApp,
		},
		{
			Name:            "the pending endpoint returns the owner's Project PO on a job by id",
			Method:          http.MethodGet,
			URL:             "/api/purchase_orders/pending/selfapprpo00008",
			Headers:         map[string]string{"Authorization": selfToken},
			ExpectedStatus:  http.StatusOK,
			ExpectedContent: []string{`"id":"selfapprpo00008"`},
			TestAppFactory:  testutils.SetupTestApp,
		},
		{
			Name:            "the pending endpoint returns the owner's PO by id",
			Method:          http.MethodGet,
			URL:             "/api/purchase_orders/pending/selfapprpo00001",
			Headers:         map[string]string{"Authorization": selfToken},
			ExpectedStatus:  http.StatusOK,
			ExpectedContent: []string{`"id":"selfapprpo00001"`},
			TestAppFactory:  testutils.SetupTestApp,
		},
		{
			Name:               "an owner without the time claim does not see their PO pending",
			Method:             http.MethodGet,
			URL:                "/api/purchase_orders/pending",
			Headers:            map[string]string{"Authorization": noTimeToken},
			ExpectedStatus:     http.StatusOK,
			NotExpectedContent: []string{`"id":"selfapprpo00004"`},
			TestAppFactory:     testutils.SetupTestApp,
		},

		// Approving.
		{
			Name:           "owner without po_approver approves their small Capital PO",
			Method:         http.MethodPost,
			URL:            "/api/purchase_orders/selfapprpo00001/approve",
			Body:           strings.NewReader(`{}`),
			Headers:        map[string]string{"Authorization": selfToken},
			ExpectedStatus: http.StatusOK,
			ExpectedContent: []string{
				`"status":"Active"`,
				`"approver":"selfapprove0001"`,
				fmt.Sprintf(`"approved":"%s`, currentDate),
				`"second_approval":""`,
			},
			TestAppFactory: testutils.SetupTestApp,
		},
		{
			Name:           "owner without po_approver approves their small Project PO on a job",
			Method:         http.MethodPost,
			URL:            "/api/purchase_orders/selfapprpo00008/approve",
			Body:           strings.NewReader(`{}`),
			Headers:        map[string]string{"Authorization": selfToken},
			ExpectedStatus: http.StatusOK,
			ExpectedContent: []string{
				`"status":"Active"`,
				`"approver":"selfapprove0001"`,
				`"job":"cjf0kt0defhq480"`,
				fmt.Sprintf(`"approved":"%s`, currentDate),
				`"second_approval":""`,
			},
			TestAppFactory: testutils.SetupTestApp,
		},
		{
			Name:            "owner cannot approve their Project PO on a job at the no-PO limit",
			Method:          http.MethodPost,
			URL:             "/api/purchase_orders/selfapprpo00009/approve",
			Body:            strings.NewReader(`{}`),
			Headers:         map[string]string{"Authorization": selfToken},
			ExpectedStatus:  http.StatusBadRequest,
			ExpectedContent: []string{`"code":"invalid_approver_for_stage"`},
			TestAppFactory:  testutils.SetupTestApp,
		},
		{
			Name:            "owner cannot approve their small Computer PO on a job",
			Method:          http.MethodPost,
			URL:             "/api/purchase_orders/selfapprpo00010/approve",
			Body:            strings.NewReader(`{}`),
			Headers:         map[string]string{"Authorization": selfToken},
			ExpectedStatus:  http.StatusBadRequest,
			ExpectedContent: []string{`"code":"invalid_approver_for_stage"`},
			TestAppFactory:  testutils.SetupTestApp,
		},
		{
			Name:            "owner cannot approve their Capital PO at the no-PO limit",
			Method:          http.MethodPost,
			URL:             "/api/purchase_orders/selfapprpo00002/approve",
			Body:            strings.NewReader(`{}`),
			Headers:         map[string]string{"Authorization": selfToken},
			ExpectedStatus:  http.StatusBadRequest,
			ExpectedContent: []string{`"code":"invalid_approver_for_stage"`},
			TestAppFactory:  testutils.SetupTestApp,
		},
		{
			Name:            "a user without po_approver cannot approve the small Capital PO of someone else",
			Method:          http.MethodPost,
			URL:             "/api/purchase_orders/selfapprpo00003/approve",
			Body:            strings.NewReader(`{}`),
			Headers:         map[string]string{"Authorization": selfToken},
			ExpectedStatus:  http.StatusBadRequest,
			ExpectedContent: []string{`"code":"invalid_approver_for_stage"`},
			TestAppFactory:  testutils.SetupTestApp,
		},
		{
			Name:            "the owner cannot approve their PO when another person is its approver",
			Method:          http.MethodPost,
			URL:             "/api/purchase_orders/selfapprpo00003/approve",
			Body:            strings.NewReader(`{}`),
			Headers:         map[string]string{"Authorization": otherOwnerToken},
			ExpectedStatus:  http.StatusForbidden,
			ExpectedContent: []string{`"code":"unauthorized_approval"`},
			TestAppFactory:  testutils.SetupTestApp,
		},
		{
			Name:            "an owner without the time claim cannot approve their small Capital PO",
			Method:          http.MethodPost,
			URL:             "/api/purchase_orders/selfapprpo00004/approve",
			Body:            strings.NewReader(`{}`),
			Headers:         map[string]string{"Authorization": noTimeToken},
			ExpectedStatus:  http.StatusBadRequest,
			ExpectedContent: []string{`"code":"invalid_approver_for_stage"`},
			TestAppFactory:  testutils.SetupTestApp,
		},

		// Rejecting.
		{
			Name:            "the owner can reject their small Capital PO",
			Method:          http.MethodPost,
			URL:             "/api/purchase_orders/selfapprpo00001/reject",
			Body:            strings.NewReader(`{"rejection_reason":"not needed after all"}`),
			Headers:         map[string]string{"Authorization": selfToken, "Content-Type": "application/json"},
			ExpectedStatus:  http.StatusOK,
			ExpectedContent: []string{`"rejector":"selfapprove0001"`},
			TestAppFactory:  testutils.SetupTestApp,
		},
		{
			Name:            "the owner can reject their small Project PO on a job",
			Method:          http.MethodPost,
			URL:             "/api/purchase_orders/selfapprpo00008/reject",
			Body:            strings.NewReader(`{"rejection_reason":"not needed after all"}`),
			Headers:         map[string]string{"Authorization": selfToken, "Content-Type": "application/json"},
			ExpectedStatus:  http.StatusOK,
			ExpectedContent: []string{`"rejector":"selfapprove0001"`},
			TestAppFactory:  testutils.SetupTestApp,
		},
		{
			Name:            "the owner cannot reject their Capital PO at the no-PO limit",
			Method:          http.MethodPost,
			URL:             "/api/purchase_orders/selfapprpo00002/reject",
			Body:            strings.NewReader(`{"rejection_reason":"not needed after all"}`),
			Headers:         map[string]string{"Authorization": selfToken, "Content-Type": "application/json"},
			ExpectedStatus:  http.StatusForbidden,
			ExpectedContent: []string{`"code":"unauthorized_rejection"`},
			TestAppFactory:  testutils.SetupTestApp,
		},
	}

	for _, scenario := range scenarios {
		scenario.Test(t)
	}
}
