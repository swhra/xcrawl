package main

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func testDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestResumeAndThrottle(t *testing.T) {
	db := testDB(t)
	if _, err := db.Exec("INSERT INTO seeds VALUES('seed')"); err != nil {
		t.Fatal(err)
	}
	if err := expand(db, 1); err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse("https://api.x.com/graphql/id/UserRepliesTimeline")
	templates := map[string]template{"UserRepliesTimeline": {
		u: u, vars: object{"screenName": "old", "cursor": "old-cursor"},
		headers: http.Header{"Authorization": {"test"}, "Cookie": {"test"}, "X-Csrf-Token": {"test"}},
	}}
	previous := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = previous })
	lastCursor := ""
	throttled := false
	http.DefaultTransport = transportFunc(func(req *http.Request) (*http.Response, error) {
		var vars object
		if err := decode(strings.NewReader(req.URL.Query().Get("variables")), &vars); err != nil {
			t.Fatal(err)
		}
		if at(vars, "screenName") != "seed" || at(vars, "cursor") != lastCursor {
			t.Fatalf("incorrect request variables: %v", vars)
		}
		if throttled {
			return &http.Response{StatusCode: 429, Header: http.Header{"Retry-After": {"60"}}, Body: http.NoBody}, nil
		}
		body := `{"data":{"timeline":{"instructions":[{"entries":[{"content":{"cursor_type":"Bottom","value":"next"}}]}]}}}`
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	d := dispatcher{}
	client := &http.Client{}
	op := "UserRepliesTimeline"
	first, err := pending(db, []string{op}, 1, 2, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.fetch(context.Background(), db, client, templates[op], first, 1); err != nil {
		t.Fatal(err)
	}
	lastCursor, throttled = "next", true
	second, err := pending(db, []string{op}, 1, 2, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.fetch(context.Background(), db, client, templates[op], second, 1); err != nil {
		t.Fatal(err)
	}
	next, err := pending(db, []string{"UserRepliesTimeline"}, 1, 2, false)
	if err != nil || next.cursor != "next" || next.pages != 1 {
		t.Fatalf("queue after 429: %+v, %v", next, err)
	}
	var until int64
	if err := db.QueryRow("SELECT until_unix FROM cooldown").Scan(&until); err != nil || until < time.Now().Add(55*time.Second).Unix() {
		t.Fatalf("cooldown after 429: %d, %v", until, err)
	}
}

func TestFollowAndReplyDirections(t *testing.T) {
	db := testDB(t)
	var data object
	payload := `{"timeline":{"instructions":[{"entries":[{"content":{"itemContent":{"itemType":"TimelineUser","user_results":{"result":{"__typename":"User","rest_id":"2","core":{"screen_name":"neighbour"}}}}}}]}]}}`
	if err := decode(strings.NewReader(payload), &data); err != nil {
		t.Fatal(err)
	}
	for _, op := range []string{"Following", "Follows"} {
		if _, _, err := page(db, data, op, "1", "fixture"); err != nil {
			t.Fatal(err)
		}
	}
	var n int
	if err := db.QueryRow("SELECT count(*) FROM follow_edges WHERE (follower_id='1' AND followed_id='2') OR (follower_id='2' AND followed_id='1')").Scan(&n); err != nil || n != 2 {
		t.Fatalf("follow directions: %d, %v", n, err)
	}
	payload = `{"__typename":"Tweet","rest_id":"3","details":{"full_text":"test"},"core":{"user_results":{"result":{"rest_id":"1","core":{"screen_name":"seed"}}}},"reply_to_user_results":{"rest_id":"2","result":{"rest_id":"2","core":{"screen_name":"neighbour"}}},"reply_to_results":{"rest_id":"4"}}`
	if err := decode(strings.NewReader(payload), &data); err != nil {
		t.Fatal(err)
	}
	if err := tweet(db, data, "fixture"); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow("SELECT count(*) FROM reply_edges WHERE replier_id='1' AND recipient_id='2' AND parent_id='4'").Scan(&n); err != nil || n != 1 {
		t.Fatalf("reply direction: %d, %v", n, err)
	}
}

func TestSteerPrioritisesDeeperMatch(t *testing.T) {
	db := testDB(t)
	_, err := db.Exec(`
	 INSERT INTO accounts VALUES ('1','seed','','','',0),('2','neighbour','','Accra','🇬🇭',0);
	 INSERT INTO frontier VALUES ('1','seed',0),('2','neighbour',1)`)
	if err != nil {
		t.Fatal(err)
	}
	check := func(want string) {
		t.Helper()
		next, err := pending(db, []string{"UserRepliesTimeline"}, 1, 2, false)
		if err != nil || next.handle != want {
			t.Fatalf("next account = %q, want %q (%v)", next.handle, want, err)
		}
	}
	check("seed")
	if _, err := db.Exec(`INSERT INTO steer_rules VALUES ('location',8,'["accra"]')`); err != nil {
		t.Fatal(err)
	}
	check("neighbour")
	if _, err := db.Exec(`INSERT INTO steer_rules VALUES('bio',-20,'["🇬🇭"]')`); err != nil {
		t.Fatal(err)
	}
	check("seed")
}

func TestWorldFavoursLessSampledLocations(t *testing.T) {
	db := testDB(t)
	_, err := db.Exec(`
	  INSERT INTO accounts VALUES
	   ('1','visited','','Havana','',0),('2','near','',' havana ','',0),
	   ('3','far','','Accra','',0),('4','unknown','','','',0);
	  INSERT INTO frontier VALUES ('1','visited',0),('2','near',0),('3','far',2),('4','unknown',0);
	  INSERT INTO jobs VALUES ('1','UserRepliesTimeline','',1,1)`)
	if err != nil {
		t.Fatal(err)
	}
	ops := []string{"UserRepliesTimeline"}
	for _, tc := range []struct {
		world bool
		want  string
	}{{false, "near"}, {true, "far"}} {
		next, err := pending(db, ops, 3, 1, tc.world)
		if err != nil || next.handle != tc.want {
			t.Fatalf("world=%v: next = %q, want %q (%v)", tc.world, next.handle, tc.want, err)
		}
	}
}

func TestRepliesTemplateUsesCapturedSession(t *testing.T) {
	u, _ := url.Parse("https://api.x.com/graphql/search/SearchByRawQuery")
	templates := map[string]template{"SearchByRawQuery": {
		u: u, headers: http.Header{"Authorization": {"test"}, "Cookie": {"test"}, "X-Csrf-Token": {"test"}},
	}}
	if err := addRepliesTemplate(templates); err != nil {
		t.Fatal(err)
	}
	req, err := request(context.Background(), templates["UserRepliesTimeline"], job{handle: "seed", operation: "UserRepliesTimeline"})
	if err != nil {
		t.Fatal(err)
	}
	if req.URL.Host != u.Host || !strings.HasSuffix(req.URL.Path, "/UserRepliesTimeline") || req.Header.Get("Cookie") != "test" {
		t.Fatal("replies request did not use the local template and same-host session")
	}
}

func TestSessionsClaimDifferentJobs(t *testing.T) {
	db := testDB(t)
	if _, err := db.Exec("INSERT INTO frontier VALUES ('1','first',0),('2','second',0),('3','third',0)"); err != nil {
		t.Fatal(err)
	}

	sessions := make(map[string]map[string]template)
	for _, token := range []string{"one", "two"} {
		headers := http.Header{"Authorization": {"test"}, "Cookie": {"auth_token=" + token}, "X-Csrf-Token": {"test"}}
		key := sessionKey("api.x.com", headers)
		rotated := headers.Clone()
		rotated.Set("X-Csrf-Token", "rotated")
		rotated.Set("Cookie", "auth_token="+token+"; ct0=rotated")
		if sessionKey("api.x.com", rotated) != key {
			t.Fatal("same login split into separate workers")
		}
		sessions[key] = map[string]template{"UserRepliesTimeline": {
			u:       &url.URL{Scheme: "https", Host: "api.x.com", Path: "/graphql/test/UserRepliesTimeline"},
			headers: headers,
		}}
	}
	calls := make(chan string, 3)
	release := make(chan struct{})
	previous := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = previous })
	http.DefaultTransport = transportFunc(func(req *http.Request) (*http.Response, error) {
		calls <- req.URL.Query().Get("variables")
		select {
		case <-release:
		case <-req.Context().Done():
			return nil, req.Context().Err()
		}
		body := `{"data":{"timeline":{"instructions":[]}}}`
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
	})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- run(ctx, db, sessions, false, true, 0, 1, time.Second) }()
	seen := map[string]bool{}
	for range 2 {
		select {
		case request := <-calls:
			seen[request] = true
		case <-ctx.Done():
			<-done
			t.Fatal("both requests did not run concurrently")
		}
	}
	close(release)
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("workers did not stop on cancellation: %v", err)
	}
	if len(seen) != 2 {
		t.Fatal("workers claimed the same job")
	}
}

func TestPlaceQualifierAndAmbiguity(t *testing.T) {
	matches := map[string][]place{
		"Paris":  {{"Q90", "Q142", "Q13917"}, {"Q830149", "Q30", "Q1439"}},
		"France": {{"Q142", "Q142", ""}},
	}
	if _, status := pickPlace(placeParts("Paris"), matches); status != "ambiguous" {
		t.Fatalf("bare Paris: %s", status)
	}
	if p, status := pickPlace(placeParts("Paris, France"), matches); p.id != "Q90" || status != "resolved" {
		t.Fatalf("qualified Paris: %+v, %s", p, status)
	}
	if parts := placeParts("12 Example Street, Paris"); parts != nil {
		t.Fatal("a street address was accepted")
	}
}

func TestQueueBalancesResolvedCountries(t *testing.T) {
	db := testDB(t)
	_, err := db.Exec(`
	 INSERT INTO accounts VALUES
	  ('1','sampled','','Accra','',0),('2','near','','Greater Accra','',0),
	  ('3','far','','Lagos','',0);
	 INSERT INTO location_countries VALUES
	  ('accra',117,'resolved',0),
	  ('greater accra',117,'resolved',0),
	  ('lagos',1033,'resolved',0);
	 INSERT INTO frontier VALUES ('1','sampled',0),('2','near',0),('3','far',1);
	 INSERT INTO jobs VALUES ('1','UserRepliesTimeline','',1,1)`)
	if err != nil {
		t.Fatal(err)
	}
	next, err := pending(db, []string{"UserRepliesTimeline"}, 1, 1, true)
	if err != nil || next.handle != "far" {
		t.Fatalf("next = %q, want far (%v)", next.handle, err)
	}
}

func TestQueueGrowsPastFinishedFrontier(t *testing.T) {
	db := testDB(t)
	if _, err := db.Exec(`
	 INSERT INTO seeds VALUES ('seed');
	 INSERT INTO accounts VALUES ('1','seed','','','',0),('2','near','','','',0),('3','far','','','',0);
	 INSERT INTO tweets VALUES ('4','1','','','','','','2',''),('5','2','','','','','','3','');
	 INSERT INTO jobs VALUES ('1','UserRepliesTimeline','',1,1),('2','UserRepliesTimeline','',1,1);
	`); err != nil {
		t.Fatal(err)
	}
	if err := expand(db, 1); err != nil {
		t.Fatal(err)
	}
	d := dispatcher{depth: 1, autoDepth: true}
	next, wait, err := d.claim(db, []string{"UserRepliesTimeline"}, 1, true)
	if err != nil || !wait.IsZero() || next.handle != "far" || next.depthLimit != 2 {
		t.Fatalf("next = %+v, wait = %v, err = %v", next, wait, err)
	}
}

func TestProfileStubEnrichesByID(t *testing.T) {
	db := testDB(t)
	data := object{
		"timeline": object{"instructions": []any{object{"entries": []any{
			object{"itemType": "TimelineUser", "user_results": object{"rest_id": "42"}},
		}}}},
	}
	if _, _, err := page(db, data, "Following", "1", "fixture"); err != nil {
		t.Fatal(err)
	}
	if _, err := account(db, object{"rest_id": "42", "screen_name": "neighbour", "description": "later bio"}); err != nil {
		t.Fatal(err)
	}
	var n int
	err := db.QueryRow(`SELECT count(*) FROM follow_edges e JOIN accounts a ON a.id=e.followed_id
	 WHERE e.follower_id='1' AND e.followed_id='42' AND a.handle='neighbour' AND a.bio='later bio'`).Scan(&n)
	if err != nil || n != 1 {
		t.Fatalf("stub was not linked and enriched: %d, %v", n, err)
	}
}

func TestCountryAliasesAndPostalQualifiers(t *testing.T) {
	matches := map[string][]place{
		"France":        {{"Q142", "Q142", ""}, {"Q1234", "Q30", ""}},
		"United States": {{"Q30", "Q30", ""}},
		"Los Angeles":   {{"Q65", "Q30", ""}, {"Q1235", "Q298", ""}},
		"Georgia":       {{"Q230", "Q230", ""}, {"Q1428", "Q30", ""}},
	}
	for raw, want := range map[string]string{
		"France": "Q142", "USA": "Q30", "Los Angeles, CA": "Q30",
		"Georgia": "", "Earth": "", "Los Angeles, France": "",
	} {
		got, _ := pickPlace(placeParts(raw), matches)
		if got.country != want {
			t.Errorf("%q: got %q, want %q", raw, got.country, want)
		}
	}
}

func TestFocusedSearchUsesWholeIndexAndFeedsFrontier(t *testing.T) {
	db := testDB(t)
	if _, err := db.Exec(`
	 INSERT INTO accounts VALUES ('1','paris','','Paris, France','',0),
	  ('2','lyon','','Lyon, France','',0),('3','paristexas','','Paris, TX','',0);
	 INSERT INTO location_countries VALUES ('paris, france',142,'resolved',0),
	  ('lyon, france',142,'resolved',0),('paris, tx',30,'resolved',0);
	 INSERT INTO frontier VALUES ('3','paristexas',0)`); err != nil {
		t.Fatal(err)
	}
	if err := setPlaceScope(db, "Q142", "Paris"); err != nil {
		t.Fatal(err)
	}
	j, err := pending(db, []string{searchFrom}, 0, 1, true)
	if err != nil || j.handle != "paris" {
		t.Fatalf("scope chose %+v: %v", j, err)
	}
	u, _ := url.Parse("https://api.x.com/graphql/test/SearchByRawQuery")
	req, err := request(context.Background(), template{u: u, vars: object{"rawQuery": "old", "cursor": "old"}}, j)
	if err != nil {
		t.Fatal(err)
	}
	var vars object
	if err := decode(strings.NewReader(req.URL.Query().Get("variables")), &vars); err != nil {
		t.Fatal(err)
	}
	if at(vars, "rawQuery") != "from:paris" || at(vars, "product") != "Latest" || at(vars, "cursor") != "" {
		t.Fatalf("incorrect focused request: %v", vars)
	}
	var data object
	payload := `{"timeline":{"instructions":[{"entries":[{"content":{"__typename":"Tweet","rest_id":"123","details":{"full_text":"hello"},"core":{"user_results":{"result":{"rest_id":"1","core":{"screen_name":"paris"}}}},"reply_to_user_results":{"rest_id":"4","result":{"rest_id":"4","core":{"screen_name":"replytarget"}}}}}]}]}}`
	if err := decode(strings.NewReader(payload), &data); err != nil {
		t.Fatal(err)
	}
	if err := savePage(db, j, data, 0); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM frontier f JOIN reply_edges r ON r.recipient_id=f.account_key
	 JOIN sightings s ON s.tweet_id=r.reply_id WHERE f.handle='replytarget' AND s.source='live:SearchFrom'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("search did not feed the broader queue: %d %v", n, err)
	}
	if _, err := pending(db, []string{searchFrom}, 0, 1, true); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("finished scope should have no further jobs: %v", err)
	}
}

func TestLocalCountryReference(t *testing.T) {
	for _, tc := range []struct {
		raw    string
		id     int64
		status string
	}{
		{"SALVADOR, BRASIL", 155, "resolved"},
		{"Bogotá, D.C., Colombia", 739, "resolved"},
		{"ASUNCION - PARAGUAY", 733, "resolved"},
		{"Vaduz, Liechtenstein", 347, "resolved"},
		{"ישראל", 801, "resolved"},
		{"Botswana 🇧🇼", 963, "resolved"},
		{"Botswana 🇧🇷", 0, "ambiguous"},
		{"🇧🇷", 0, "flag_hint"},
		{"World", 0, "ignored"},
		{"Universe", 0, "ignored"},
		{"Madrid - Granada", 0, ""},
		{"Georgia", 0, ""},
		{"Jersey", 0, ""},
		{"20.779897,-103.464494", 0, ""},
	} {
		id, status := localCountry(tc.raw)
		if id != tc.id || status != tc.status {
			t.Errorf("%q got %d/%s, want %d/%s", tc.raw, id, status, tc.id, tc.status)
		}
	}
}

func TestWorldQueueLeavesRoomForUnresolvedLead(t *testing.T) {
	db := testDB(t)
	if _, err := db.Exec(`
	 INSERT INTO accounts VALUES ('1','known','','Botswana','',0),('2','lessclear','','A city','',0),('3','noise','','World','',0);
	 INSERT INTO frontier VALUES ('1','known',0),('2','lessclear',0),('3','noise',0);
	 INSERT INTO location_countries VALUES ('botswana',963,'resolved',0),('world',NULL,'ignored',0);
	`); err != nil {
		t.Fatal(err)
	}
	d := dispatcher{assigned: 7}
	j, _, err := d.claim(db, []string{"UserRepliesTimeline"}, 1, true)
	if err != nil || j.handle != "lessclear" {
		t.Fatalf("exploration chose %+v: %v", j, err)
	}
	j, _, err = d.claim(db, []string{"UserRepliesTimeline"}, 1, true)
	if err != nil || j.handle != "known" {
		t.Fatalf("ordinary choice was %+v: %v", j, err)
	}
}

func TestHARAuthorsMergeIntoWorldSeeds(t *testing.T) {
	db := testDB(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "world.har")
	capture := `{"log":{"entries":[{"request":{"method":"GET","url":"https://api.x.com/graphql/id/UserByScreenName?variables=%7B%7D"},"response":{"status":200,"content":{"text":"{\"data\":{\"public\":{\"__typename\":\"User\",\"rest_id\":\"23\",\"core\":{\"screen_name\":\"NewPublic\"}},\"protected\":{\"__typename\":\"User\",\"rest_id\":\"24\",\"legacy\":{\"screen_name\":\"Protected\",\"protected\":true}}}}"}}}]}}`
	if err := os.WriteFile(path, []byte(capture), 0600); err != nil {
		t.Fatal(err)
	}
	_, handles, err := importHAR(context.Background(), db, path, make(map[string]map[string]template))
	if err != nil || len(handles) != 1 || handles[0] != "newpublic" {
		t.Fatalf("captured handles: %v, error: %v", handles, err)
	}
	seeds := filepath.Join(dir, worldSeedFile)
	if err := os.WriteFile(seeds, []byte("existing\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if n, err := appendSeedFile(seeds, handles); err != nil || n != 1 {
		t.Fatalf("first append: %d %v", n, err)
	}
	if n, err := appendSeedFile(seeds, []string{"NEWPUBLIC", "Existing"}); err != nil || n != 0 {
		t.Fatalf("second append: %d %v", n, err)
	}
	data, err := os.ReadFile(seeds)
	if err != nil || string(data) != "existing\nnewpublic\n" {
		t.Fatalf("roster: %q %v", data, err)
	}
	if err := enqueueHARSeeds(db, handles, 1); err != nil {
		t.Fatal(err)
	}
	var depth int
	if err := db.QueryRow("SELECT depth FROM frontier WHERE account_key='23'").Scan(&depth); err != nil || depth != 0 {
		t.Fatalf("queued account depth: %d %v", depth, err)
	}
}
