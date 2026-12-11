package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
	"tybalt/internal/testutils"
	"tybalt/notifications"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"
)

// Fixtures for the submission block (issue 143), all appended for these
// tests (ids start with sb):
//   - Alice Blocker (sbalice00000001, tapr): manages Carol and Bob. Her
//     alternate_manager is Bob. Her own manager is author@soup.com.
//   - Bob Cover (sbbob0000000001, tapr): manages Bea.
//   - Carol Staff (sbcarol00000001): Alice's staff.
//   - Dave Cover (sbdave000000001, tapr): no alternate_manager.
//   - Erin Gone (sberin000000001, tapr): inactive.
//   - Frank Plain (sbfrank00000001): active, no tapr.
//   - Gina Away (sbgina000000001, tapr): blocked, cover Dave.
//   - Mona Stuck (sbmona000000001, tapr): blocked, cover Erin
//     (inactive), so her staff's submissions are refused.
//   - Mike Staff (sbmonastaff0001): Mona's staff.
//   - Bea Staff (sbbobstaff00001): Bob's staff.
//   - Hana Resources (sbhr00000000001): hr.
//
// Carol, Bob and Mike each have an unbundled 8-hour entry in the week ending
// 2024-09-14. Alice approves Carol's pending, approved, rejected and
// committed time sheets (sbtscarol*) and Bob's pending one; Bob approves
// Bea's. Expenses: Carol's pending, draft, approved and bookkeeper-entered
// ones and Bob's pending and draft ones wait on Alice; Bea's pending one on
// Bob; Mike's draft on Mona.
const (
	sbAlice = "sbalice00000001"
	sbBob   = "sbbob0000000001"
	sbCarol = "sbcarol00000001"
	sbDave  = "sbdave000000001"
	sbErin  = "sberin000000001"
	sbFrank = "sbfrank00000001"
	sbGina  = "sbgina000000001"
	sbMona  = "sbmona000000001"
	sbMike  = "sbmonastaff0001"
	sbBea   = "sbbobstaff00001"
	sbHana  = "sbhr00000000001"

	sbAdminEmail = "admin.only@example.com"

	sbTSCarolPending   = "sbtscarolpend01"
	sbTSCarolApproved  = "sbtscarolappr01"
	sbTSCarolRejected  = "sbtscarolrej001"
	sbTSCarolCommitted = "sbtscarolcomm01"
	sbTSBobPending     = "sbtsbobpend0001"
	sbTSBeaPending     = "sbtsbeapend0001"

	sbExCarolPending    = "sbexcarolpend01"
	sbExCarolDraft      = "sbexcaroldraft1"
	sbExCarolApproved   = "sbexcarolappr01"
	sbExCarolBookkeeper = "sbexcarolbook01"
	sbExBobPending      = "sbexbobpend0001"
	sbExBobDraft        = "sbexbobdraft001"
	sbExBeaPending      = "sbexbeapend0001"
	sbExMikeDraft       = "sbexmikedraft01"

	sbWeek          = "2024-09-14"
	sbNoticeCode    = "submission_cover_unavailable"
	sbRefusedCode   = "manager_blocked_cover_unavailable"
	sbBlockEndpoint = "/api/submission_block/"
)

var sbEmails = map[string]string{
	sbAlice: "sb_alice@test.com",
	sbBob:   "sb_bob@test.com",
	sbCarol: "sb_carol@test.com",
	sbDave:  "sb_dave@test.com",
	sbMona:  "sb_mona@test.com",
	sbMike:  "sb_mike@test.com",
	sbHana:  "sb_hr@test.com",
}

var (
	sbTokensMu sync.Mutex
	sbTokens   = map[string]string{}
)

func sbToken(t testing.TB, email string) string {
	t.Helper()
	sbTokensMu.Lock()
	defer sbTokensMu.Unlock()
	if token, ok := sbTokens[email]; ok {
		return token
	}
	token, err := testutils.GenerateRecordToken("users", email)
	if err != nil {
		t.Fatalf("token for %s: %v", email, err)
	}
	sbTokens[email] = token
	return token
}

// sbAs sends a request as the user with email.
func sbAs(t testing.TB, app *tests.TestApp, email string, method string, path string, body string) *httptest.ResponseRecorder {
	t.Helper()
	var reader *strings.Reader
	if body != "" {
		reader = strings.NewReader(body)
	} else {
		reader = strings.NewReader("{}")
	}
	return performTestAPIRequest(t, app, method, path, reader, map[string]string{"Authorization": sbToken(t, email)})
}

func sbJSON(t testing.TB, res *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	out := map[string]any{}
	if err := json.Unmarshal(res.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode %s: %v", res.Body.String(), err)
	}
	return out
}

// sbSetBlock saves uid's block as the user with email and expects success.
func sbSetBlock(t testing.TB, app *tests.TestApp, email string, uid string, on bool, cover string) map[string]any {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"do_not_accept_submissions": on, "cover": cover})
	res := sbAs(t, app, email, http.MethodPost, sbBlockEndpoint+uid, string(body))
	mustStatus(t, res, http.StatusOK)
	return sbJSON(t, res)
}

func sbProfile(t testing.TB, app *tests.TestApp, uid string) *core.Record {
	t.Helper()
	profile, err := app.FindFirstRecordByData("profiles", "uid", uid)
	if err != nil {
		t.Fatalf("profile of %s: %v", uid, err)
	}
	return profile
}

func sbRecord(t testing.TB, app *tests.TestApp, collection string, id string) *core.Record {
	t.Helper()
	record, err := app.FindRecordById(collection, id)
	if err != nil {
		t.Fatalf("%s %s: %v", collection, id, err)
	}
	return record
}

// sbExpectApprover checks an item's approver and reassigned_from.
func sbExpectApprover(t testing.TB, app *tests.TestApp, collection string, id string, approver string, reassignedFrom string) {
	t.Helper()
	record := sbRecord(t, app, collection, id)
	if got := record.GetString("approver"); got != approver {
		t.Fatalf("%s %s approver = %q, want %q", collection, id, got, approver)
	}
	if got := record.GetString("reassigned_from"); got != reassignedFrom {
		t.Fatalf("%s %s reassigned_from = %q, want %q", collection, id, got, reassignedFrom)
	}
}

func sbCounts(t testing.TB, response map[string]any, key string) (float64, float64) {
	t.Helper()
	counts, ok := response[key].(map[string]any)
	if !ok {
		t.Fatalf("response has no %s: %v", key, response)
	}
	return counts["time_sheets"].(float64), counts["expenses"].(float64)
}

func sbBundledSheet(t testing.TB, app *tests.TestApp, uid string) *core.Record {
	t.Helper()
	sheet, err := app.FindFirstRecordByFilter("time_sheets", "uid = {:uid} && week_ending = {:week}", dbx.Params{"uid": uid, "week": sbWeek})
	if err != nil {
		t.Fatalf("time sheet of %s: %v", uid, err)
	}
	return sheet
}

func sbExpectRecent(t testing.TB, record *core.Record, field string) {
	t.Helper()
	value := record.GetDateTime(field)
	if value.IsZero() || time.Since(value.Time()) > time.Minute {
		t.Fatalf("%s = %q, want the time of the request", field, value.String())
	}
}

func TestSubmissionBlockProfileSave(t *testing.T) {
	t.Run("turning the block on copies alternate_manager into cover", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		response := sbSetBlock(t, app, sbEmails[sbAlice], sbAlice, true, "")

		profile := sbProfile(t, app, sbAlice)
		if !profile.GetBool("do_not_accept_submissions") {
			t.Fatal("expected the block to be on")
		}
		if got := profile.GetString("cover"); got != sbBob {
			t.Fatalf("cover = %q, want Bob", got)
		}
		// Who set the block and cover is recorded.
		if got := profile.GetString("block_set_by"); got != sbAlice {
			t.Fatalf("block_set_by = %q, want Alice", got)
		}
		if got := profile.GetString("cover_set_by"); got != sbAlice {
			t.Fatalf("cover_set_by = %q, want Alice", got)
		}
		sbExpectRecent(t, profile, "block_set")
		sbExpectRecent(t, profile, "cover_set")
		state := response["state"].(map[string]any)
		if state["cover"].(map[string]any)["name"] != "Bob Cover" {
			t.Fatalf("state cover = %v", state["cover"])
		}
	})

	t.Run("with no alternate_manager a chosen cover is required and stored", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		res := sbAs(t, app, sbEmails[sbDave], http.MethodPost, sbBlockEndpoint+sbDave, `{"do_not_accept_submissions":true}`)
		mustStatus(t, res, http.StatusBadRequest)
		if !strings.Contains(res.Body.String(), `"cover":{"code":"required"`) {
			t.Fatalf("expected a required cover error, got %s", res.Body.String())
		}
		if sbProfile(t, app, sbDave).GetBool("do_not_accept_submissions") {
			t.Fatal("a refused save must not turn the block on")
		}

		sbSetBlock(t, app, sbEmails[sbDave], sbDave, true, sbBob)
		if got := sbProfile(t, app, sbDave).GetString("cover"); got != sbBob {
			t.Fatalf("cover = %q, want Bob", got)
		}
	})

	t.Run("turning the block off clears cover", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		sbSetBlock(t, app, sbEmails[sbAlice], sbAlice, true, "")
		sbSetBlock(t, app, sbEmails[sbAlice], sbAlice, false, "")

		profile := sbProfile(t, app, sbAlice)
		if profile.GetBool("do_not_accept_submissions") {
			t.Fatal("expected the block to be off")
		}
		for _, field := range []string{"cover", "cover_set_by", "cover_set", "block_notice_sent"} {
			if got := profile.GetString(field); got != "" {
				t.Fatalf("%s = %q, want blank", field, got)
			}
		}
		if got := profile.GetString("block_set_by"); got != sbAlice {
			t.Fatalf("block_set_by = %q, want Alice, who turned it off", got)
		}
	})

	t.Run("changing alternate_manager while blocked leaves cover unchanged", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		sbSetBlock(t, app, sbEmails[sbAlice], sbAlice, true, "")
		profile := sbProfile(t, app, sbAlice)

		res := sbAs(t, app, sbEmails[sbAlice], http.MethodPatch, "/api/collections/profiles/records/"+profile.Id, `{"alternate_manager":"`+sbDave+`"}`)
		mustStatus(t, res, http.StatusOK)

		profile = sbProfile(t, app, sbAlice)
		if got := profile.GetString("alternate_manager"); got != sbDave {
			t.Fatalf("alternate_manager = %q, want Dave", got)
		}
		if got := profile.GetString("cover"); got != sbBob {
			t.Fatalf("cover = %q, want Bob", got)
		}
	})

	t.Run("cover is rejected when the block is off", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		res := sbAs(t, app, sbEmails[sbAlice], http.MethodPost, sbBlockEndpoint+sbAlice, `{"do_not_accept_submissions":false,"cover":"`+sbBob+`"}`)
		mustStatus(t, res, http.StatusBadRequest)
		if !strings.Contains(res.Body.String(), `"code":"cover_without_block"`) {
			t.Fatalf("unexpected body %s", res.Body.String())
		}
		if got := sbProfile(t, app, sbAlice).GetString("cover"); got != "" {
			t.Fatalf("cover = %q, want blank", got)
		}
	})

	t.Run("cover is rejected if it is the user, inactive, lacks tapr or is blocked", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		cases := map[string]string{
			sbAlice: "cover_self",
			sbErin:  "cover_not_active",
			sbFrank: "cover_not_approver",
			sbGina:  "cover_blocked",
		}
		for cover, code := range cases {
			res := sbAs(t, app, sbEmails[sbAlice], http.MethodPost, sbBlockEndpoint+sbAlice, `{"do_not_accept_submissions":true,"cover":"`+cover+`"}`)
			mustStatus(t, res, http.StatusBadRequest)
			if !strings.Contains(res.Body.String(), `"code":"`+code+`"`) {
				t.Fatalf("cover %s: want %s, got %s", cover, code, res.Body.String())
			}
		}
		if sbProfile(t, app, sbAlice).GetBool("do_not_accept_submissions") {
			t.Fatal("refused saves must not turn the block on")
		}
	})

	t.Run("the owner can't write the block fields through the collection API", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		profile := sbProfile(t, app, sbAlice)
		// do_not_accept_submissions is refused. The other block fields are
		// hidden, so PocketBase drops them from the request: the update may
		// succeed, but it must change none of them (checked below).
		for body, refused := range map[string]bool{
			`{"do_not_accept_submissions":true}`:                         true,
			`{"cover":"` + sbBob + `"}`:                                  false,
			`{"block_set_by":"` + sbBob + `"}`:                           false,
			`{"do_not_accept_submissions":true,"cover":"` + sbBob + `"}`: true,
		} {
			res := sbAs(t, app, sbEmails[sbAlice], http.MethodPatch, "/api/collections/profiles/records/"+profile.Id, body)
			if refused && res.Code == http.StatusOK {
				t.Fatalf("collection update %s was allowed", body)
			}
		}
		profile = sbProfile(t, app, sbAlice)
		if profile.GetBool("do_not_accept_submissions") || profile.GetString("cover") != "" || profile.GetString("block_set_by") != "" {
			t.Fatal("a collection update changed a block field")
		}
	})
}

func TestSubmissionBlockPermissions(t *testing.T) {
	for _, email := range []string{sbEmails[sbHana], sbAdminEmail} {
		t.Run(email+" turns the block on and off for another user", func(t *testing.T) {
			app := testutils.SetupTestApp(t)
			actor, err := app.FindAuthRecordByEmail("users", email)
			if err != nil {
				t.Fatal(err)
			}
			actorBlockedBefore := sbProfileBlocked(t, app, actor.Id)

			sbSetBlock(t, app, email, sbAlice, true, sbDave)
			profile := sbProfile(t, app, sbAlice)
			if !profile.GetBool("do_not_accept_submissions") || profile.GetString("cover") != sbDave {
				t.Fatal("expected Alice's block on, with Dave")
			}
			if profile.GetString("block_set_by") != actor.Id || profile.GetString("cover_set_by") != actor.Id {
				t.Fatal("expected the HR or admin user to be recorded as who set the block")
			}
			if sbProfileBlocked(t, app, actor.Id) != actorBlockedBefore {
				t.Fatal("the actor's own profile changed")
			}

			sbSetBlock(t, app, email, sbAlice, true, sbBob)
			if got := sbProfile(t, app, sbAlice).GetString("cover"); got != sbBob {
				t.Fatalf("cover = %q, want Bob", got)
			}

			sbSetBlock(t, app, email, sbAlice, false, "")
			if sbProfile(t, app, sbAlice).GetBool("do_not_accept_submissions") {
				t.Fatal("expected Alice's block off")
			}
		})
	}

	t.Run("HR and admin can't change any other profiles field", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		profile := sbProfile(t, app, sbAlice)
		for _, email := range []string{sbEmails[sbHana], sbAdminEmail} {
			res := sbAs(t, app, email, http.MethodPatch, "/api/collections/profiles/records/"+profile.Id, `{"given_name":"Changed","manager":"`+sbDave+`"}`)
			if res.Code == http.StatusOK {
				t.Fatalf("%s changed another user's profile through the collection API", email)
			}
			// The route reads only the block fields.
			res = sbAs(t, app, email, http.MethodPost, sbBlockEndpoint+sbAlice, `{"do_not_accept_submissions":true,"cover":"`+sbBob+`","given_name":"Changed","manager":"`+sbDave+`","alternate_manager":"`+sbDave+`"}`)
			mustStatus(t, res, http.StatusOK)
		}
		profile = sbProfile(t, app, sbAlice)
		if profile.GetString("given_name") != "Alice" || profile.GetString("manager") != "f2j5a8vk006baub" || profile.GetString("alternate_manager") != sbBob {
			t.Fatalf("HR or admin changed another profile field: %v", profile.FieldsData())
		}
	})

	t.Run("other users can't read or set the block", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		res := sbAs(t, app, sbEmails[sbCarol], http.MethodGet, sbBlockEndpoint+sbAlice, "")
		mustStatus(t, res, http.StatusForbidden)
		res = sbAs(t, app, sbEmails[sbCarol], http.MethodPost, sbBlockEndpoint+sbAlice, `{"do_not_accept_submissions":true}`)
		mustStatus(t, res, http.StatusForbidden)
		// A manager is not HR: Bob can't block Alice either.
		res = sbAs(t, app, sbEmails[sbBob], http.MethodPost, sbBlockEndpoint+sbAlice, `{"do_not_accept_submissions":true}`)
		mustStatus(t, res, http.StatusForbidden)
		if sbProfile(t, app, sbAlice).GetBool("do_not_accept_submissions") {
			t.Fatal("a refused request turned the block on")
		}
	})
}

func sbProfileBlocked(t testing.TB, app *tests.TestApp, uid string) bool {
	t.Helper()
	profile, err := app.FindFirstRecordByData("profiles", "uid", uid)
	if err != nil {
		return false
	}
	return profile.GetBool("do_not_accept_submissions")
}

func TestSubmissionBlockMovesPendingItems(t *testing.T) {
	for _, email := range []string{sbEmails[sbAlice], sbEmails[sbHana]} {
		t.Run("turning the block on moves only pending items, saved by "+email, func(t *testing.T) {
			app := testutils.SetupTestApp(t)
			response := sbSetBlock(t, app, email, sbAlice, true, "")

			// Moved, with Alice recorded as the original approver.
			sbExpectApprover(t, app, "time_sheets", sbTSCarolPending, sbBob, sbAlice)
			sbExpectApprover(t, app, "expenses", sbExCarolPending, sbBob, sbAlice)
			// Approved, rejected, committed and draft items stay.
			sbExpectApprover(t, app, "time_sheets", sbTSCarolApproved, sbAlice, "")
			sbExpectApprover(t, app, "time_sheets", sbTSCarolRejected, sbAlice, "")
			sbExpectApprover(t, app, "time_sheets", sbTSCarolCommitted, sbAlice, "")
			sbExpectApprover(t, app, "expenses", sbExCarolApproved, sbAlice, "")
			sbExpectApprover(t, app, "expenses", sbExCarolDraft, sbAlice, "")
			// A bookkeeper-entered expense goes to its creator and never moves.
			sbExpectApprover(t, app, "expenses", sbExCarolBookkeeper, sbAlice, "")
			// cover's own submissions stay with Alice.
			sbExpectApprover(t, app, "time_sheets", sbTSBobPending, sbAlice, "")
			sbExpectApprover(t, app, "expenses", sbExBobPending, sbAlice, "")

			// The save reports what it moved and left behind.
			if ts, ex := sbCounts(t, response, "moved"); ts != 1 || ex != 1 {
				t.Fatalf("moved = %v time sheets, %v expenses; want 1 and 1", ts, ex)
			}
			if ts, ex := sbCounts(t, response, "kept"); ts != 1 || ex != 1 {
				t.Fatalf("kept = %v time sheets, %v expenses; want 1 and 1", ts, ex)
			}
		})
	}

	t.Run("changing cover moves items redirected from Alice and leaves Bob's other items", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		sbSetBlock(t, app, sbEmails[sbAlice], sbAlice, true, "")
		// Carol submits a time sheet while Alice is blocked: it goes to Bob.
		mustStatus(t, sbAs(t, app, sbEmails[sbCarol], http.MethodPost, "/api/time_sheets/"+sbWeek+"/bundle", ""), http.StatusOK)
		redirected := sbBundledSheet(t, app, sbCarol)

		response := sbSetBlock(t, app, sbEmails[sbHana], sbAlice, true, sbDave)

		sbExpectApprover(t, app, "time_sheets", sbTSCarolPending, sbDave, sbAlice)
		sbExpectApprover(t, app, "time_sheets", redirected.Id, sbDave, sbAlice)
		sbExpectApprover(t, app, "expenses", sbExCarolPending, sbDave, sbAlice)
		// Bob's own items waited on Alice. Bob no longer covers, so they go
		// to Dave too.
		sbExpectApprover(t, app, "time_sheets", sbTSBobPending, sbDave, sbAlice)
		sbExpectApprover(t, app, "expenses", sbExBobPending, sbDave, sbAlice)
		// Bea's items are Bob's for another reason and stay.
		sbExpectApprover(t, app, "time_sheets", sbTSBeaPending, sbBob, "")
		sbExpectApprover(t, app, "expenses", sbExBeaPending, sbBob, "")

		if ts, ex := sbCounts(t, response, "moved"); ts != 3 || ex != 2 {
			t.Fatalf("moved = %v time sheets, %v expenses; want 3 and 2", ts, ex)
		}
	})

	t.Run("the new cover's own items stay with the previous cover", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		sbSetBlock(t, app, sbEmails[sbAlice], sbAlice, true, sbDave)
		// Bob's pending items moved to Dave. Making Bob the cover leaves
		// them with Dave, who can approve them: nobody approves their own
		// work, and Alice is away.
		sbExpectApprover(t, app, "time_sheets", sbTSBobPending, sbDave, sbAlice)
		response := sbSetBlock(t, app, sbEmails[sbAlice], sbAlice, true, sbBob)
		sbExpectApprover(t, app, "time_sheets", sbTSBobPending, sbDave, sbAlice)
		sbExpectApprover(t, app, "expenses", sbExBobPending, sbDave, sbAlice)
		sbExpectApprover(t, app, "time_sheets", sbTSCarolPending, sbBob, sbAlice)
		if ts, ex := sbCounts(t, response, "kept"); ts != 0 || ex != 0 {
			t.Fatalf("kept = %v time sheets, %v expenses; want none", ts, ex)
		}
		if ts, ex := sbCounts(t, response, "moved"); ts != 1 || ex != 1 {
			t.Fatalf("moved = %v time sheets, %v expenses; want 1 and 1", ts, ex)
		}
	})

	t.Run("turning the block off moves nothing", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		sbSetBlock(t, app, sbEmails[sbAlice], sbAlice, true, "")
		response := sbSetBlock(t, app, sbEmails[sbAlice], sbAlice, false, "")

		sbExpectApprover(t, app, "time_sheets", sbTSCarolPending, sbBob, sbAlice)
		sbExpectApprover(t, app, "expenses", sbExCarolPending, sbBob, sbAlice)
		if ts, ex := sbCounts(t, response, "moved"); ts != 0 || ex != 0 {
			t.Fatalf("moved = %v time sheets, %v expenses; want none", ts, ex)
		}
	})
}

func TestSubmissionBlockSubmitting(t *testing.T) {
	t.Run("a time sheet goes to cover when the manager is blocked", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		sbSetBlock(t, app, sbEmails[sbAlice], sbAlice, true, "")

		res := sbAs(t, app, sbEmails[sbCarol], http.MethodPost, "/api/time_sheets/"+sbWeek+"/bundle", "")
		mustStatus(t, res, http.StatusOK)
		body := sbJSON(t, res)
		if body["approver"] != sbBob || body["redirected"] != true || body["approver_name"] != "Bob Cover" || body["manager_name"] != "Alice Blocker" {
			t.Fatalf("unexpected bundle response %v", body)
		}
		sheet := sbBundledSheet(t, app, sbCarol)
		sbExpectApprover(t, app, "time_sheets", sheet.Id, sbBob, sbAlice)
	})

	t.Run("a time sheet goes to the manager when the manager isn't blocked", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		res := sbAs(t, app, sbEmails[sbCarol], http.MethodPost, "/api/time_sheets/"+sbWeek+"/bundle", "")
		mustStatus(t, res, http.StatusOK)
		body := sbJSON(t, res)
		if body["approver"] != sbAlice || body["redirected"] != false {
			t.Fatalf("unexpected bundle response %v", body)
		}
		sbExpectApprover(t, app, "time_sheets", sbBundledSheet(t, app, sbCarol).Id, sbAlice, "")
	})

	t.Run("an expense draft saved before the block and submitted after it goes to cover", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		// The draft was saved with Alice as approver, before the block.
		sbExpectApprover(t, app, "expenses", sbExCarolDraft, sbAlice, "")
		sbSetBlock(t, app, sbEmails[sbAlice], sbAlice, true, "")

		res := sbAs(t, app, sbEmails[sbCarol], http.MethodPost, "/api/expenses/"+sbExCarolDraft+"/submit", "")
		mustStatus(t, res, http.StatusOK)
		body := sbJSON(t, res)
		if body["approver"] != sbBob || body["redirected"] != true || body["manager_name"] != "Alice Blocker" {
			t.Fatalf("unexpected submit response %v", body)
		}
		sbExpectApprover(t, app, "expenses", sbExCarolDraft, sbBob, sbAlice)
		if !sbRecord(t, app, "expenses", sbExCarolDraft).GetDateTime("approved").IsZero() {
			t.Fatal("a redirected expense must not be approved on submit")
		}
	})

	t.Run("an expense goes to the manager when the manager isn't blocked", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		res := sbAs(t, app, sbEmails[sbCarol], http.MethodPost, "/api/expenses/"+sbExCarolDraft+"/submit", "")
		mustStatus(t, res, http.StatusOK)
		body := sbJSON(t, res)
		if body["approver"] != sbAlice || body["redirected"] != false {
			t.Fatalf("unexpected submit response %v", body)
		}
		sbExpectApprover(t, app, "expenses", sbExCarolDraft, sbAlice, "")
	})

	t.Run("a submission from cover stays with the manager", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		sbSetBlock(t, app, sbEmails[sbAlice], sbAlice, true, "")

		res := sbAs(t, app, sbEmails[sbBob], http.MethodPost, "/api/time_sheets/"+sbWeek+"/bundle", "")
		mustStatus(t, res, http.StatusOK)
		if body := sbJSON(t, res); body["approver"] != sbAlice || body["redirected"] != false {
			t.Fatalf("unexpected bundle response %v", body)
		}
		sbExpectApprover(t, app, "time_sheets", sbBundledSheet(t, app, sbBob).Id, sbAlice, "")

		res = sbAs(t, app, sbEmails[sbBob], http.MethodPost, "/api/expenses/"+sbExBobDraft+"/submit", "")
		mustStatus(t, res, http.StatusOK)
		if body := sbJSON(t, res); body["approver"] != sbAlice || body["redirected"] != false {
			t.Fatalf("unexpected submit response %v", body)
		}
		sbExpectApprover(t, app, "expenses", sbExBobDraft, sbAlice, "")
	})
}

// sbCountNotices counts the refused-submission notices sent to uid.
func sbCountNotices(t testing.TB, app *tests.TestApp, uid string) int {
	t.Helper()
	var result struct {
		Count int `db:"count"`
	}
	if err := app.DB().NewQuery(`
		SELECT COUNT(*) AS count
		FROM notifications n
		JOIN notification_templates t ON n.template = t.id
		WHERE t.code = {:code} AND n.recipient = {:uid}
	`).Bind(dbx.Params{"code": sbNoticeCode, "uid": uid}).One(&result); err != nil {
		t.Fatal(err)
	}
	return result.Count
}

// sbExpectRefused submits Mike's time sheet and expense and expects both to
// be refused with the distinct code, leaving the entries unbundled and the
// expense a draft.
func sbExpectRefused(t testing.TB, app *tests.TestApp) {
	t.Helper()
	res := sbAs(t, app, sbEmails[sbMike], http.MethodPost, "/api/time_sheets/"+sbWeek+"/bundle", "")
	mustStatus(t, res, http.StatusBadRequest)
	if !strings.Contains(res.Body.String(), `"code":"`+sbRefusedCode+`"`) || !strings.Contains(res.Body.String(), "Mona Stuck isn't accepting submissions") {
		t.Fatalf("unexpected bundle refusal %s", res.Body.String())
	}
	if _, err := app.FindFirstRecordByFilter("time_sheets", "uid = {:uid} && week_ending = {:week}", dbx.Params{"uid": sbMike, "week": sbWeek}); err == nil {
		t.Fatal("a refused bundle created a time sheet")
	}
	entry := sbRecord(t, app, "time_entries", "e"+sbMike[1:])
	if entry.GetString("tsid") != "" {
		t.Fatal("a refused bundle bundled the time entry")
	}

	res = sbAs(t, app, sbEmails[sbMike], http.MethodPost, "/api/expenses/"+sbExMikeDraft+"/submit", "")
	mustStatus(t, res, http.StatusBadRequest)
	if !strings.Contains(res.Body.String(), `"code":"`+sbRefusedCode+`"`) {
		t.Fatalf("unexpected expense refusal %s", res.Body.String())
	}
	expense := sbRecord(t, app, "expenses", sbExMikeDraft)
	if expense.GetBool("submitted") || expense.GetString("approver") != sbMona {
		t.Fatal("a refused expense must stay a draft that waits on Mona")
	}
}

func TestSubmissionBlockRefusing(t *testing.T) {
	t.Run("submissions are refused when cover is inactive", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		sbExpectRefused(t, app)
	})

	t.Run("submissions are refused when cover lacks tapr", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		// Test-time change to fixture data: Mona's cover becomes
		// Frank, who has no tapr. The route refuses such a choice, so the
		// test writes the profile directly to model Frank losing tapr.
		mona := sbProfile(t, app, sbMona)
		mona.Set("cover", sbFrank)
		if err := app.SaveNoValidate(mona); err != nil {
			t.Fatal(err)
		}
		sbExpectRefused(t, app)
	})

	t.Run("submissions are refused when cover is blocked, and never chain", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		// Test-time change to fixture data: Mona's cover becomes
		// Gina, who is blocked herself with Dave covering. Dave can approve,
		// but Turbo must not follow Gina's block on to him.
		mona := sbProfile(t, app, sbMona)
		mona.Set("cover", sbGina)
		if err := app.SaveNoValidate(mona); err != nil {
			t.Fatal(err)
		}
		sbExpectRefused(t, app)
	})

	t.Run("HR and the blocked manager are told once, and again after a new problem", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		// Two refused submissions send one notice to HR and one to Mona.
		sbExpectRefused(t, app)
		if hr, mona := sbCountNotices(t, app, sbHana), sbCountNotices(t, app, sbMona); hr != 1 || mona != 1 {
			t.Fatalf("notices: hr %d, mona %d; want 1 each", hr, mona)
		}
		// Staff are not notified.
		if got := sbCountNotices(t, app, sbMike); got != 0 {
			t.Fatalf("Mike got %d notices", got)
		}
		if sbProfile(t, app, sbMona).GetDateTime("block_notice_sent").IsZero() {
			t.Fatal("expected block_notice_sent to be set")
		}

		// HR chooses Dave. Submissions go through to Dave.
		sbSetBlock(t, app, sbEmails[sbHana], sbMona, true, sbDave)
		if !sbProfile(t, app, sbMona).GetDateTime("block_notice_sent").IsZero() {
			t.Fatal("a new cover must clear block_notice_sent")
		}
		res := sbAs(t, app, sbEmails[sbMike], http.MethodPost, "/api/time_sheets/"+sbWeek+"/bundle", "")
		mustStatus(t, res, http.StatusOK)
		sbExpectApprover(t, app, "time_sheets", sbBundledSheet(t, app, sbMike).Id, sbDave, sbMona)

		// Test-time change to fixture data: Dave becomes inactive, a new
		// problem, so the next refused submission sends a new notice.
		daveAdmin, err := app.FindFirstRecordByData("admin_profiles", "uid", sbDave)
		if err != nil {
			t.Fatal(err)
		}
		daveAdmin.Set("active", false)
		if err := app.SaveNoValidate(daveAdmin); err != nil {
			t.Fatal(err)
		}
		res = sbAs(t, app, sbEmails[sbMike], http.MethodPost, "/api/expenses/"+sbExMikeDraft+"/submit", "")
		mustStatus(t, res, http.StatusBadRequest)
		if hr, mona := sbCountNotices(t, app, sbHana), sbCountNotices(t, app, sbMona); hr != 2 || mona != 2 {
			t.Fatalf("notices: hr %d, mona %d; want 2 each", hr, mona)
		}
	})

	t.Run("the block state warns when cover can no longer approve", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		res := sbAs(t, app, sbEmails[sbHana], http.MethodGet, sbBlockEndpoint+sbMona, "")
		mustStatus(t, res, http.StatusOK)
		state := sbJSON(t, res)
		if state["cover_problem"] != "inactive" {
			t.Fatalf("cover_problem = %v, want inactive", state["cover_problem"])
		}
		for _, candidate := range state["candidates"].([]any) {
			id := candidate.(map[string]any)["id"]
			if id == sbMona || id == sbErin || id == sbFrank || id == sbGina {
				t.Fatalf("candidate %v can't receive submissions", id)
			}
		}
	})
}

func TestSubmissionBlockApprovalAndCounts(t *testing.T) {
	t.Run("the cover can approve and reject moved and redirected items, and the manager can't", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		sbSetBlock(t, app, sbEmails[sbAlice], sbAlice, true, "")
		mustStatus(t, sbAs(t, app, sbEmails[sbCarol], http.MethodPost, "/api/time_sheets/"+sbWeek+"/bundle", ""), http.StatusOK)
		redirected := sbBundledSheet(t, app, sbCarol)
		reject := `{"rejection_reason":"wrong job"}`

		// Moved time sheet: Alice can't approve, Bob can.
		res := sbAs(t, app, sbEmails[sbAlice], http.MethodPost, "/api/time_sheets/"+sbTSCarolPending+"/approve", "")
		mustStatus(t, res, http.StatusForbidden)
		mustStatus(t, sbAs(t, app, sbEmails[sbBob], http.MethodPost, "/api/time_sheets/"+sbTSCarolPending+"/approve", ""), http.StatusOK)

		// Redirected time sheet: Alice can't reject, Bob can.
		res = sbAs(t, app, sbEmails[sbAlice], http.MethodPost, "/api/time_sheets/"+redirected.Id+"/reject", reject)
		if res.Code == http.StatusOK {
			t.Fatal("the blocked manager rejected a redirected time sheet")
		}
		mustStatus(t, sbAs(t, app, sbEmails[sbBob], http.MethodPost, "/api/time_sheets/"+redirected.Id+"/reject", reject), http.StatusOK)

		// Moved expense: Alice can't approve or reject, Bob rejects.
		mustStatus(t, sbAs(t, app, sbEmails[sbAlice], http.MethodPost, "/api/expenses/"+sbExCarolPending+"/approve", ""), http.StatusForbidden)
		res = sbAs(t, app, sbEmails[sbAlice], http.MethodPost, "/api/expenses/"+sbExCarolPending+"/reject", reject)
		if res.Code == http.StatusOK {
			t.Fatal("the blocked manager rejected a moved expense")
		}
		mustStatus(t, sbAs(t, app, sbEmails[sbBob], http.MethodPost, "/api/expenses/"+sbExCarolPending+"/reject", reject), http.StatusOK)

		// Redirected expense: Bob approves.
		mustStatus(t, sbAs(t, app, sbEmails[sbCarol], http.MethodPost, "/api/expenses/"+sbExCarolDraft+"/submit", ""), http.StatusOK)
		mustStatus(t, sbAs(t, app, sbEmails[sbAlice], http.MethodPost, "/api/expenses/"+sbExCarolDraft+"/approve", ""), http.StatusForbidden)
		mustStatus(t, sbAs(t, app, sbEmails[sbBob], http.MethodPost, "/api/expenses/"+sbExCarolDraft+"/approve", ""), http.StatusOK)
	})

	t.Run("reminders and nav badges count moved items for the cover", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		badges := func(email string) map[string]any {
			res := sbAs(t, app, email, http.MethodGet, "/api/nav/badges", "")
			mustStatus(t, res, http.StatusOK)
			return sbJSON(t, res)
		}
		before := badges(sbEmails[sbDave])
		if before["/time/sheets/pending"] != float64(0) || before["/expenses/pending"] != float64(0) {
			t.Fatalf("Dave starts with pending items: %v", before)
		}

		// Dave covers. Carol's and Bob's pending items move to him.
		sbSetBlock(t, app, sbEmails[sbAlice], sbAlice, true, sbDave)

		after := badges(sbEmails[sbDave])
		if after["/time/sheets/pending"] != float64(1) || after["/expenses/pending"] != float64(2) {
			t.Fatalf("Dave's badges after the move: %v", after)
		}

		if err := notifications.QueueTimesheetApprovalReminders(app, false); err != nil {
			t.Fatal(err)
		}
		if err := notifications.QueueExpenseApprovalReminders(app, false); err != nil {
			t.Fatal(err)
		}
		for _, code := range []string{"timesheet_approval_reminder", "expense_approval_reminder"} {
			var result struct {
				Count int `db:"count"`
			}
			if err := app.DB().NewQuery(`
				SELECT COUNT(*) AS count
				FROM notifications n
				JOIN notification_templates t ON n.template = t.id
				WHERE t.code = {:code} AND n.recipient = {:uid}
			`).Bind(dbx.Params{"code": code, "uid": sbDave}).One(&result); err != nil {
				t.Fatal(err)
			}
			if result.Count != 1 {
				t.Fatalf("%s reminders for Dave = %d, want 1", code, result.Count)
			}
		}
	})
}

// sbCountCode counts the notifications with a template code sent to uid.
func sbCountCode(t testing.TB, app *tests.TestApp, code string, uid string) int {
	t.Helper()
	var result struct {
		Count int `db:"count"`
	}
	if err := app.DB().NewQuery(`
		SELECT COUNT(*) AS count
		FROM notifications n
		JOIN notification_templates t ON n.template = t.id
		WHERE t.code = {:code} AND n.recipient = {:uid}
	`).Bind(dbx.Params{"code": code, "uid": uid}).One(&result); err != nil {
		t.Fatal(err)
	}
	return result.Count
}

// sbSetActive is a test-time change to fixture data: it makes uid active or
// inactive on their admin profile.
func sbSetActive(t testing.TB, app *tests.TestApp, uid string, active bool) {
	t.Helper()
	adminProfile, err := app.FindFirstRecordByData("admin_profiles", "uid", uid)
	if err != nil {
		t.Fatal(err)
	}
	adminProfile.Set("active", active)
	if err := app.SaveNoValidate(adminProfile); err != nil {
		t.Fatal(err)
	}
}

func TestSubmissionBlockEdgeCases(t *testing.T) {
	t.Run("a cover who blocks tells HR and the manager they cover for", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		sbSetBlock(t, app, sbEmails[sbAlice], sbAlice, true, "")
		sbExpectApprover(t, app, "time_sheets", sbTSCarolPending, sbBob, sbAlice)

		// Bob covers for Alice and now blocks too.
		response := sbSetBlock(t, app, sbEmails[sbBob], sbBob, true, sbDave)
		state := response["state"].(map[string]any)
		coveringFor := state["covering_for"].([]any)
		if len(coveringFor) != 1 || coveringFor[0].(map[string]any)["id"] != sbAlice {
			t.Fatalf("covering_for = %v, want Alice", coveringFor)
		}
		// HR and Alice are told at once, before any submission is refused.
		if hr, alice := sbCountNotices(t, app, sbHana), sbCountNotices(t, app, sbAlice); hr != 1 || alice != 1 {
			t.Fatalf("notices: hr %d, alice %d; want 1 each", hr, alice)
		}
		// Turbo never follows a second block: the items that Bob holds for
		// Alice stay with Bob, and Bob's own staff's items go to Dave.
		sbExpectApprover(t, app, "time_sheets", sbTSCarolPending, sbBob, sbAlice)
		sbExpectApprover(t, app, "time_sheets", sbTSBeaPending, sbDave, sbBob)

		// Carol is refused, and the notice is not sent a second time.
		res := sbAs(t, app, sbEmails[sbCarol], http.MethodPost, "/api/time_sheets/"+sbWeek+"/bundle", "")
		mustStatus(t, res, http.StatusBadRequest)
		if hr := sbCountNotices(t, app, sbHana); hr != 1 {
			t.Fatalf("hr got %d notices, want 1", hr)
		}

		// HR chooses Dave for Alice: the items that Bob held for her move.
		sbSetBlock(t, app, sbEmails[sbHana], sbAlice, true, sbDave)
		sbExpectApprover(t, app, "time_sheets", sbTSCarolPending, sbDave, sbAlice)
	})

	t.Run("items left by a block that has ended move when the former cover blocks", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		// Alice blocks with Bob as cover, then stops. Carol's items stay
		// with Bob.
		sbSetBlock(t, app, sbEmails[sbAlice], sbAlice, true, "")
		sbSetBlock(t, app, sbEmails[sbAlice], sbAlice, false, "")
		sbExpectApprover(t, app, "time_sheets", sbTSCarolPending, sbBob, sbAlice)
		sbExpectApprover(t, app, "expenses", sbExCarolPending, sbBob, sbAlice)

		// Bob now blocks with Dave as cover. Bob no longer covers for
		// Alice, so the items are his to pass on, and they go to Dave.
		response := sbSetBlock(t, app, sbEmails[sbBob], sbBob, true, sbDave)
		sbExpectApprover(t, app, "time_sheets", sbTSCarolPending, sbDave, sbBob)
		sbExpectApprover(t, app, "expenses", sbExCarolPending, sbDave, sbBob)
		sbExpectApprover(t, app, "time_sheets", sbTSBeaPending, sbDave, sbBob)
		if ts, ex := sbCounts(t, response, "moved"); ts != 2 || ex != 2 {
			t.Fatalf("moved = %v time sheets, %v expenses; want 2 and 2", ts, ex)
		}
		if covering := response["state"].(map[string]any)["covering_for"].([]any); len(covering) != 0 {
			t.Fatalf("covering_for = %v, want none", covering)
		}
	})

	t.Run("other users can't read the cover or who set the block from a profile", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		sbSetBlock(t, app, sbEmails[sbAlice], sbAlice, true, "")
		profile := sbProfile(t, app, sbAlice)
		for _, email := range []string{sbEmails[sbCarol], sbEmails[sbAlice]} {
			res := sbAs(t, app, email, http.MethodGet, "/api/collections/profiles/records/"+profile.Id, "")
			mustStatus(t, res, http.StatusOK)
			body := sbJSON(t, res)
			for _, field := range []string{"cover", "cover_set_by", "cover_set", "block_set_by", "block_set", "block_notice_sent"} {
				if _, ok := body[field]; ok {
					t.Fatalf("%s can read %s from the profile record: %v", email, field, body[field])
				}
			}
		}
		// The person still reads them through the block route.
		res := sbAs(t, app, sbEmails[sbAlice], http.MethodGet, sbBlockEndpoint+sbAlice, "")
		mustStatus(t, res, http.StatusOK)
		if cover := sbJSON(t, res)["cover"].(map[string]any); cover["id"] != sbBob {
			t.Fatalf("block route cover = %v, want Bob", cover)
		}
	})

	t.Run("a stored alternate_manager who can no longer approve doesn't stop a profile save", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		// Test-time change to fixture data: Carol's alternate_manager is
		// Erin, who is inactive. The profile hook refuses that choice, so the
		// test writes it directly to model Erin going inactive afterwards.
		carol := sbProfile(t, app, sbCarol)
		carol.Set("alternate_manager", sbErin)
		if err := app.SaveNoValidate(carol); err != nil {
			t.Fatal(err)
		}
		path := "/api/collections/profiles/records/" + carol.Id
		res := sbAs(t, app, sbEmails[sbCarol], http.MethodPatch, path, `{"manager":"`+sbDave+`","alternate_manager":"`+sbErin+`"}`)
		mustStatus(t, res, http.StatusOK)
		if got := sbProfile(t, app, sbCarol).GetString("manager"); got != sbDave {
			t.Fatalf("manager = %q, want Dave", got)
		}
		// Choosing such a person is still refused.
		res = sbAs(t, app, sbEmails[sbCarol], http.MethodPatch, path, `{"alternate_manager":"`+sbFrank+`"}`)
		mustStatus(t, res, http.StatusBadRequest)
	})

	t.Run("an expense draft saved under an earlier manager goes to the current manager", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		// Test-time change to fixture data: Carol's manager becomes Dave
		// after she saved a draft that waits on Alice.
		carol := sbProfile(t, app, sbCarol)
		carol.Set("manager", sbDave)
		if err := app.SaveNoValidate(carol); err != nil {
			t.Fatal(err)
		}
		sbSetBlock(t, app, sbEmails[sbAlice], sbAlice, true, "")

		res := sbAs(t, app, sbEmails[sbCarol], http.MethodPost, "/api/expenses/"+sbExCarolDraft+"/submit", "")
		mustStatus(t, res, http.StatusOK)
		if body := sbJSON(t, res); body["approver"] != sbDave || body["redirected"] != false {
			t.Fatalf("unexpected submit response %v", body)
		}
		sbExpectApprover(t, app, "expenses", sbExCarolDraft, sbDave, "")
	})

	t.Run("a rejection tells the cover who holds the item, not the blocked manager", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		sbSetBlock(t, app, sbEmails[sbAlice], sbAlice, true, "")
		// Hana stands in for a committer who rejects the items that Bob
		// now holds for Alice.
		expense := sbRecord(t, app, "expenses", sbExCarolPending)
		if err := notifications.QueueExpenseRejectedNotifications(app, expense, sbHana, "wrong job"); err != nil {
			t.Fatal(err)
		}
		sheet := sbRecord(t, app, "time_sheets", sbTSCarolPending)
		if err := notifications.QueueTimesheetRejectedNotifications(app, sheet, sbHana, "wrong job"); err != nil {
			t.Fatal(err)
		}
		for _, code := range []string{"expense_rejected", "timesheet_rejected"} {
			if got := sbCountCode(t, app, code, sbBob); got != 1 {
				t.Fatalf("%s: Bob got %d notices, want 1", code, got)
			}
			if got := sbCountCode(t, app, code, sbCarol); got != 1 {
				t.Fatalf("%s: Carol got %d notices, want 1", code, got)
			}
			if got := sbCountCode(t, app, code, sbAlice); got != 0 {
				t.Fatalf("%s: Alice got %d notices, want none", code, got)
			}
		}
	})

	t.Run("HR and the manager are told again when the same cover's problem comes back", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		sbExpectRefused(t, app)
		if hr := sbCountNotices(t, app, sbHana); hr != 1 {
			t.Fatalf("hr got %d notices, want 1", hr)
		}
		// Erin is active again: Mike's time sheet goes to her, and the
		// mark is cleared.
		sbSetActive(t, app, sbErin, true)
		res := sbAs(t, app, sbEmails[sbMike], http.MethodPost, "/api/time_sheets/"+sbWeek+"/bundle", "")
		mustStatus(t, res, http.StatusOK)
		sbExpectApprover(t, app, "time_sheets", sbBundledSheet(t, app, sbMike).Id, sbErin, sbMona)
		if !sbProfile(t, app, sbMona).GetDateTime("block_notice_sent").IsZero() {
			t.Fatal("a submission that the cover receives must clear block_notice_sent")
		}
		// Erin goes inactive again: the next refusal sends a new notice.
		sbSetActive(t, app, sbErin, false)
		res = sbAs(t, app, sbEmails[sbMike], http.MethodPost, "/api/expenses/"+sbExMikeDraft+"/submit", "")
		mustStatus(t, res, http.StatusBadRequest)
		if hr, mona := sbCountNotices(t, app, sbHana), sbCountNotices(t, app, sbMona); hr != 2 || mona != 2 {
			t.Fatalf("notices: hr %d, mona %d; want 2 each", hr, mona)
		}
	})

	t.Run("a notice that could not be sent is tried again at the next refusal", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		// Test-time change to fixture data: the notice is turned off in
		// app_config, so nothing is sent.
		if _, err := app.DB().NewQuery(`UPDATE app_config SET value=json_set(value, '$.` + sbNoticeCode + `', json('false')) WHERE key='notifications'`).Execute(); err != nil {
			t.Fatal(err)
		}
		sbExpectRefused(t, app)
		if got := sbCountNotices(t, app, sbHana); got != 0 {
			t.Fatalf("hr got %d notices with the notice turned off", got)
		}
		if !sbProfile(t, app, sbMona).GetDateTime("block_notice_sent").IsZero() {
			t.Fatal("block_notice_sent must stay blank when nothing was sent")
		}
		// Turned on again, the next refusal sends it.
		if _, err := app.DB().NewQuery(`UPDATE app_config SET value=json_set(value, '$.` + sbNoticeCode + `', json('true')) WHERE key='notifications'`).Execute(); err != nil {
			t.Fatal(err)
		}
		res := sbAs(t, app, sbEmails[sbMike], http.MethodPost, "/api/expenses/"+sbExMikeDraft+"/submit", "")
		mustStatus(t, res, http.StatusBadRequest)
		if got := sbCountNotices(t, app, sbHana); got != 1 {
			t.Fatalf("hr got %d notices, want 1", got)
		}
	})
}

func TestSubmissionBlockUserDefaults(t *testing.T) {
	app := testutils.SetupTestApp(t)
	// Gina blocks submissions and Dave covers: the banner reads this.
	res := sbAs(t, app, "sb_gina@test.com", http.MethodGet, "/api/users/defaults", "")
	mustStatus(t, res, http.StatusOK)
	if body := sbJSON(t, res); body["do_not_accept_submissions"] != true || body["cover"] != sbDave || body["cover_name"] != "Dave Cover" {
		t.Fatalf("unexpected defaults for Gina: %v", body)
	}
	if body := sbJSON(t, res); body["cover_problem"] != "" {
		t.Fatalf("Dave can approve, but cover_problem = %v", body["cover_problem"])
	}
	// Mona's cover is inactive: the banner warns.
	res = sbAs(t, app, sbEmails[sbMona], http.MethodGet, "/api/users/defaults", "")
	mustStatus(t, res, http.StatusOK)
	if body := sbJSON(t, res); body["cover_problem"] != "they are no longer active" {
		t.Fatalf("cover_problem for Mona = %v", body["cover_problem"])
	}
	// Carol does not block.
	res = sbAs(t, app, sbEmails[sbCarol], http.MethodGet, "/api/users/defaults", "")
	mustStatus(t, res, http.StatusOK)
	if body := sbJSON(t, res); body["do_not_accept_submissions"] != false || body["cover"] != "" || body["cover_name"] != "" {
		t.Fatalf("unexpected defaults for Carol: %v", body)
	}
}
