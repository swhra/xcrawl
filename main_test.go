package main

import (
	"context"
	"database/sql"
	"encoding/json"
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
	go func() { done <- run(ctx, db, sessions, false, true, 0, 1, time.Second, 0, 0, false) }()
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
		{"KSA", 851, "resolved"},
		{"Riyadh, Ksa", 851, "resolved"},
		{"here", 0, "ignored"},
		{"CABA", 414, "resolved"},
		{"caba", 414, "resolved"},
		{"Caba", 0, "ambiguous"},
		{"CABA 🇵🇭", 0, "ambiguous"},
		{"RJ", 0, "ambiguous"},
		{"Rio de Janeiro, Brasil", 155, "resolved"},
		{"The Netherlands", 55, "resolved"},
		{"Moon", 0, "ignored"},
		{"BANGKOK", 869, "resolved"},
		{"Riyadh", 851, "resolved"},
		{"London", 145, "resolved"},
		{"Madrid", 29, "resolved"},
		{"New York", 30, "resolved"},
		{"PARIS", 142, "resolved"},
		{"Toronto", 16, "resolved"},
		{"London, Ontario, Canada", 16, "resolved"},
		{"Paris, Texas, USA", 30, "resolved"},
		{"Niger, Nigeria", 1033, "resolved"},
		{"Puerto Rico, USA", 1183, "resolved"},
		{"Lagos, Portugal", 45, "resolved"},
		{"Lagos 🇵🇹", 0, "ambiguous"},
		{"MARS", 0, "ignored"},
		{"CABA, Argentina", 414, "resolved"},
		{"Caba, La Union, Philippines", 928, "resolved"},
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

func TestRecurringSeedSearchAlternatesWithGraphJobs(t *testing.T) {
	db := testDB(t)
	if _, err := db.Exec(`INSERT INTO accounts VALUES ('1','lead','','','',0);
	 INSERT INTO frontier VALUES ('1','lead',0)`); err != nil {
		t.Fatal(err)
	}
	d := dispatcher{seedEvery: 2}
	ops := []string{"UserRepliesTimeline", "Following", seedSearch}
	for _, want := range ops {
		got, wait, err := d.claim(db, ops, 1, true)
		if err != nil || !wait.IsZero() || got.operation != want {
			t.Fatalf("got %+v %v %v, want %s", got, wait, err, want)
		}
	}
}

func TestSeedSearchKeepsPostsAndQueuesAuthors(t *testing.T) {
	db := testDB(t)
	roster := filepath.Join(t.TempDir(), worldSeedFile)
	u, _ := url.Parse("https://api.x.com/graphql/test/SearchByRawQuery")
	req, err := request(context.Background(), template{u: u, vars: object{"cursor": "old", "rawQuery": "old"}}, job{operation: seedSearch})
	if err != nil {
		t.Fatal(err)
	}
	var vars object
	if err := decode(strings.NewReader(req.URL.Query().Get("variables")), &vars); err != nil {
		t.Fatal(err)
	}
	if at(vars, "rawQuery") != "-filter:retweets" || at(vars, "product") != "Latest" || at(vars, "cursor") != "" {
		t.Fatalf("incorrect live seed search: %v", vars)
	}
	var data object
	payload := `{"timeline":{"instructions":[{"entries":[{"content":{"__typename":"Tweet","rest_id":"101","details":{"full_text":"new post"},"core":{"user_results":{"result":{"__typename":"User","rest_id":"42","core":{"screen_name":"newauthor"}}}}}}]}]}}`
	if err := decode(strings.NewReader(payload), &data); err != nil {
		t.Fatal(err)
	}
	for _, want := range []int{1, 0} {
		n, err := saveSeedSearch(db, data, 1, true, roster)
		if err != nil || n != want {
			t.Fatalf("new seeds: %d %v, want %d", n, err, want)
		}
	}
	var pages, n, jobs int
	err = db.QueryRow(`SELECT (SELECT pages FROM seed_search), 
	  (SELECT count(*) FROM frontier f JOIN tweets t ON t.author_id=f.account_key WHERE f.handle='newauthor'),
	  (SELECT count(*) FROM jobs)`).Scan(&pages, &n, &jobs)
	if err != nil || pages != 2 || n != 1 || jobs != 0 {
		t.Fatalf("saved pages, linked accounts, account jobs: %d %d %d %v", pages, n, jobs, err)
	}
}

func TestGraphQLErrorsKeepPartialRecordsWithoutCompletingPage(t *testing.T) {
	db := testDB(t)
	server := &http.Client{Transport: transportFunc(func(req *http.Request) (*http.Response, error) {
		body := `{"errors":[{"message":"Temporary internal service error","extensions":{"code":"SERVER_ERROR"}}],"data":{"result":{"__typename":"User","rest_id":"42","core":{"screen_name":"cacheduser"}}}}`
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	j := job{key: "42", handle: "cacheduser", operation: "UserRepliesTimeline"}
	u, _ := url.Parse("https://api.x.com/graphql/test/UserRepliesTimeline")
	err := (&dispatcher{}).fetch(context.Background(), db, server, template{u: u}, j, 1)
	if err == nil || !strings.Contains(err.Error(), "SERVER_ERROR: service error") {
		t.Fatalf("missing safe GraphQL diagnostics: %v", err)
	}
	var cached, jobs int
	err = db.QueryRow(`SELECT (SELECT count(*) FROM accounts WHERE id='42'),(SELECT count(*) FROM jobs)`).Scan(&cached, &jobs)
	if err != nil || cached != 1 || jobs != 0 {
		t.Fatalf("partial account and job state: %d %d %v", cached, jobs, err)
	}
}

func TestGraphQLRateLimitUsesSharedCooldown(t *testing.T) {
	db := testDB(t)
	server := &http.Client{Transport: transportFunc(func(req *http.Request) (*http.Response, error) {
		body := `{"errors":[{"extensions":{"code":88}}]}`
		return &http.Response{StatusCode: 200, Header: http.Header{"Retry-After": {"60"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	u, _ := url.Parse("https://api.x.com/graphql/test/UserRepliesTimeline")
	if err := (&dispatcher{}).fetch(context.Background(), db, server, template{u: u}, job{handle: "test", operation: "UserRepliesTimeline"}, 1); err != nil {
		t.Fatal(err)
	}
	var until int64
	if err := db.QueryRow("SELECT until_unix FROM cooldown").Scan(&until); err != nil || until < time.Now().Add(55*time.Second).Unix() {
		t.Fatalf("missing shared cooldown: %d %v", until, err)
	}
}

func TestCapturedFollowQueriesKeepDirectionsAndNullCursor(t *testing.T) {
	db := testDB(t)
	dir := t.TempDir()
	var entries []entry
	for _, name := range []string{"followingQuery", "followersQuery", "verifiedFollowersQuery"} {
		var e entry
		e.Request.Method = "GET"
		u := url.URL{Scheme: "https", Host: "api.x.com", Path: "/graphql/id/" + name}
		q := u.Query()
		q.Set("variables", `{"screenName":"owner","cursor":null,"count":20}`)
		u.RawQuery = q.Encode()
		e.Request.URL = u.String()
		e.Request.Headers = []header{{"Authorization", "test"}, {"Cookie", "auth_token=test"}, {"X-Csrf-Token", "test"}}
		e.Response.Status = 200
		e.Response.Content.Text = `{"data":{"user_result_by_screen_name":{"result":{"__typename":"User","id":"VXNlcjox","following_timeline":{"timeline":{"instructions":[{"entries":[{"content":{"itemContent":{"__typename":"TimelineUser","user_results":{"rest_id":"2","result":{"__typename":"User","rest_id":"2","core":{"screen_name":"member"}}}}}}]}]}}}}}}`
		entries = append(entries, e)
	}
	raw, err := json.Marshal(object{"log": object{"entries": entries}})
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "follows.har")
	if err := os.WriteFile(file, raw, 0600); err != nil {
		t.Fatal(err)
	}
	sessions := make(map[string]map[string]template)
	if _, _, err := importHAR(context.Background(), db, file, sessions); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM follow_edges WHERE (follower_id='1' AND followed_id='2') OR (follower_id='2' AND followed_id='1')`).Scan(&n); err != nil || n != 2 {
		t.Fatalf("expected both directed relationships, got %d: %v", n, err)
	}
	for _, ops := range sessions {
		for _, op := range []string{"Following", "Followers"} {
			req, err := request(context.Background(), ops[op], job{key: "1", handle: "owner", operation: op})
			if err != nil {
				t.Fatal(err)
			}
			var vars object
			if err := decode(strings.NewReader(req.URL.Query().Get("variables")), &vars); err != nil {
				t.Fatal(err)
			}
			if cursor, exists := vars["cursor"]; !exists || cursor != nil {
				t.Fatalf("first cursor must be null: %v", vars)
			}
			if strings.HasSuffix(req.URL.Path, "verifiedFollowersQuery") {
				t.Fatal("filtered list replaced full followers template")
			}
		}
	}
}

func TestCabaCaseKeepsSeparateCacheEntries(t *testing.T) {
	db := testDB(t)
	if _, err := db.Exec(`INSERT INTO accounts VALUES ('1','acronym','','CABA','',0),
	 ('2','titlecase','','Caba','',0),('3','lowercase','','caba','',0)`); err != nil {
		t.Fatal(err)
	}
	if _, err := localGeocode(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	if err := setPlaceScope(db, "Q414", ""); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := db.QueryRow("SELECT count(*) FROM focused_accounts").Scan(&n); err != nil || n != 2 {
		t.Fatalf("Argentine candidates: %d %v", n, err)
	}
}

func TestReadingAndFollowCoverageAreSeparate(t *testing.T) {
	db := testDB(t)
	_, err := db.Exec(`
	 INSERT INTO accounts VALUES ('1','aowner','','Canada','',0),('2','bowner','','France','',0),
	  ('3','canadian','','Canada','',0),('4','french','','France','',0);
	 INSERT INTO location_countries VALUES ('canada',16,'resolved',0),('france',142,'resolved',0);
	 INSERT INTO frontier VALUES ('3','canadian',0),('4','french',0);
	 INSERT INTO jobs VALUES ('1','Following','',1,1),('2','UserRepliesTimeline','',1,1);`)
	if err != nil {
		t.Fatal(err)
	}
	for op, want := range map[string]string{"UserRepliesTimeline": "canadian", "Following": "french"} {
		j, err := pending(db, []string{op}, 1, 1, true)
		if err != nil || j.handle != want {
			t.Errorf("%s scheduled %+v, want %s: %v", op, j, want, err)
		}
	}
}

func TestProfileEnrichmentTakesAFollowSlot(t *testing.T) {
	db := testDB(t)
	_, err := db.Exec(`
	  INSERT INTO accounts VALUES ('1','seed','','France','',0),('2','connected','','','old bio',0),('3','unlinked','','','',0);
	  INSERT INTO frontier VALUES ('1','seed',0),('2','connected',1),('3','unlinked',0);
	  INSERT INTO follow_edges VALUES ('1','2');`)
	if err != nil {
		t.Fatal(err)
	}
	d := dispatcher{depth: 1, assigned: 5, profileEvery: 6}
	j, _, err := d.claim(db, []string{"UserRepliesTimeline", "Following", profileLookup}, 1, true)
	if err != nil || j.operation != profileLookup || j.handle != "connected" {
		t.Fatalf("enrichment turn: %+v %v", j, err)
	}
	data := object{"user_result_by_screen_name": object{"result": object{
		"__typename": "User", "rest_id": "2", "core": object{"screen_name": "connected"},
		"location": object{"location": "Rwanda"},
	}}}
	if err := savePage(db, j, data, 1); err != nil {
		t.Fatal(err)
	}
	var loc, bio string
	var finished bool
	err = db.QueryRow("SELECT a.location,a.bio,j.finished FROM accounts a JOIN jobs j ON j.account_key=a.id WHERE a.id='2' AND j.operation=?", profileLookup).Scan(&loc, &bio, &finished)
	if err != nil || loc != "Rwanda" || bio != "old bio" || !finished {
		t.Fatalf("saved profile: %q, %q, %v, %v", loc, bio, finished, err)
	}
}

func TestExploresSecondHopWhileShallowQueueHasWork(t *testing.T) {
	db := testDB(t)
	_, err := db.Exec(`
	  INSERT INTO accounts VALUES ('1','seed','','Canada','',0),('2','near','','France','',0),('3','deep','','Rwanda','',0);
	  INSERT INTO seeds VALUES ('seed');
	  INSERT INTO follow_edges VALUES ('1','2'),('2','3');`)
	if err != nil {
		t.Fatal(err)
	}
	if err := expand(db, 1); err != nil {
		t.Fatal(err)
	}
	d := dispatcher{depth: 1, autoDepth: true, assigned: 3}
	j, _, err := d.claim(db, []string{"UserRepliesTimeline"}, 1, true)
	if err != nil || j.handle != "deep" || d.depth != 1 {
		t.Fatalf("deep exploration: %+v, depth %d %v", j, d.depth, err)
	}
	j, _, err = d.claim(db, []string{"UserRepliesTimeline"}, 1, true)
	if err != nil || j.handle == "deep" {
		t.Fatalf("ordinary next job: %+v %v", j, err)
	}
}

func TestQLeverGatewayBacksOffAndRecovers(t *testing.T) {
	now := time.Unix(1000, 0)
	backoff := geoBackoff{batch: maxGeoBatch}
	for _, step := range []struct {
		batch int
		wait  time.Duration
	}{{24, time.Minute}, {12, 2 * time.Minute}, {8, 4 * time.Minute}, {8, 5 * time.Minute}} {
		got := backoff.next(qleverGateway{status: 502}, now)
		if got != step.wait || backoff.batch != step.batch {
			t.Fatalf("gateway failure: wait %v, batch %d; want %v, %d", got, backoff.batch, step.wait, step.batch)
		}
	}
	if got := backoff.next(qleverThrottle{until: now.Add(9 * time.Minute)}, now); got != 9*time.Minute || backoff.batch != 8 {
		t.Fatalf("rate limit: wait %v, batch %d", got, backoff.batch)
	}
	if got := backoff.next(nil, now); got != time.Minute || backoff.batch != 16 || backoff.wait != 0 {
		t.Fatalf("recovery: wait %v, batch %d, saved backoff %v", got, backoff.batch, backoff.wait)
	}
}
