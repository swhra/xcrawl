package main

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode"

	_ "github.com/mattn/go-sqlite3"
)

type object = map[string]any

var (
	handlePattern = regexp.MustCompile(`^[A-Za-z0-9_]{1,15}$`)
	idPattern     = regexp.MustCompile(`^[0-9]+$`)
)

func obj(v any) object { m, _ := v.(object); return m }
func str(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case json.Number:
		return string(x)
	}
	return ""
}

func at(m object, keys ...string) string {
	var v any = m
	for _, k := range keys {
		v = obj(v)[k]
	}
	return str(v)
}
func truth(v any) bool { b, _ := v.(bool); return b }
func first(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func decode(r io.Reader, dst any) error {
	d := json.NewDecoder(r)
	d.UseNumber()
	return d.Decode(dst)
}

const locationKeySQL = `CASE WHEN trim(a.location) COLLATE BINARY = 'Caba' THEN 'Caba' ELSE lower(trim(a.location)) END`

const schema = `
CREATE TEMP TABLE IF NOT EXISTS claims (account_key TEXT, operation TEXT, PRIMARY KEY(account_key,operation)) WITHOUT ROWID;
CREATE TEMP TABLE IF NOT EXISTS steer_rules (field TEXT, weight INTEGER, patterns TEXT);
CREATE TABLE IF NOT EXISTS accounts (
 id TEXT PRIMARY KEY, handle TEXT COLLATE NOCASE, name TEXT NOT NULL, location TEXT NOT NULL,
 bio TEXT NOT NULL, protected INTEGER NOT NULL
) WITHOUT ROWID;
CREATE INDEX IF NOT EXISTS account_handles ON accounts(handle);
CREATE TABLE IF NOT EXISTS tweets (
 id TEXT PRIMARY KEY, author_id TEXT NOT NULL, created_at TEXT NOT NULL, text TEXT NOT NULL,
 lang TEXT NOT NULL, conversation_id TEXT NOT NULL, parent_id TEXT NOT NULL,
 parent_author_id TEXT NOT NULL, parent_handle TEXT COLLATE NOCASE NOT NULL
);
CREATE INDEX IF NOT EXISTS reply_authors ON tweets(author_id);
CREATE INDEX IF NOT EXISTS parent_authors ON tweets(parent_author_id) WHERE parent_author_id<>'';
CREATE INDEX IF NOT EXISTS parent_handles ON tweets(parent_handle) WHERE parent_author_id='' AND parent_handle<>'';
CREATE INDEX IF NOT EXISTS unresolved_parents ON tweets(parent_id) WHERE parent_author_id='' AND parent_id<>'';
CREATE TABLE IF NOT EXISTS sightings (
 tweet_id TEXT, source TEXT, PRIMARY KEY(tweet_id,source)
) WITHOUT ROWID;
CREATE TABLE IF NOT EXISTS follow_edges (
 follower_id TEXT, followed_id TEXT, PRIMARY KEY(follower_id,followed_id)
) WITHOUT ROWID;
CREATE INDEX IF NOT EXISTS followed_accounts ON follow_edges(followed_id);
CREATE TABLE IF NOT EXISTS seeds (handle TEXT PRIMARY KEY COLLATE NOCASE) WITHOUT ROWID;
CREATE TABLE IF NOT EXISTS frontier (
 account_key TEXT PRIMARY KEY, handle TEXT NOT NULL COLLATE NOCASE, depth INTEGER NOT NULL
) WITHOUT ROWID;
CREATE INDEX IF NOT EXISTS frontier_depth ON frontier(depth);
CREATE INDEX IF NOT EXISTS frontier_handle ON frontier(handle);
CREATE TABLE IF NOT EXISTS jobs (
 account_key TEXT, operation TEXT, cursor TEXT NOT NULL, pages INTEGER NOT NULL,
 finished INTEGER NOT NULL, PRIMARY KEY(account_key,operation)
) WITHOUT ROWID;
CREATE TABLE IF NOT EXISTS cooldown (slot INTEGER PRIMARY KEY CHECK(slot=1), until_unix INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS location_countries (
 location TEXT PRIMARY KEY, country_qid INTEGER, status TEXT NOT NULL, checked INTEGER NOT NULL
) WITHOUT ROWID;
CREATE TABLE IF NOT EXISTS job_retry (
 account_key TEXT, operation TEXT, after_unix INTEGER NOT NULL,
 PRIMARY KEY(account_key,operation)
) WITHOUT ROWID;
CREATE TABLE IF NOT EXISTS seed_search (
 slot INTEGER PRIMARY KEY CHECK(slot=1), pages INTEGER NOT NULL, last_success INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS search_roots (account_id TEXT PRIMARY KEY) WITHOUT ROWID;
CREATE TEMP TABLE IF NOT EXISTS place_scope (country_qid INTEGER, area TEXT NOT NULL);
CREATE TEMP VIEW IF NOT EXISTS focused_accounts AS
 SELECT a.id AS account_key,a.handle,0 AS depth
 FROM place_scope s JOIN accounts a ON a.protected=0 AND a.handle<>''
 LEFT JOIN location_countries g ON g.location=` + locationKeySQL + `
 WHERE (s.country_qid IS NULL OR g.country_qid=s.country_qid)
  AND (s.area='' OR instr(lower(a.location),s.area)>0)
  AND (SELECT count(*) FROM accounts other WHERE other.handle=a.handle)=1;
CREATE TEMP VIEW IF NOT EXISTS queue_accounts AS
 SELECT account_key,handle,depth FROM frontier WHERE NOT EXISTS (SELECT 1 FROM place_scope)
 UNION ALL SELECT account_key,handle,depth FROM focused_accounts;
CREATE VIEW IF NOT EXISTS reply_edges AS
 SELECT t.author_id AS replier_id, coalesce(nullif(t.parent_author_id,''),p.author_id,'') AS recipient_id,
 t.parent_handle AS recipient_handle, t.id AS reply_id, t.parent_id AS parent_id
 FROM tweets t LEFT JOIN tweets p ON t.parent_id=p.id
 WHERE t.parent_id<>'' OR t.parent_author_id<>'' OR t.parent_handle<>'';
`

type writer interface {
	Exec(string, ...any) (sql.Result, error)
}

type harProfiles struct {
	*sql.Tx
	ids map[string]bool
}

func account(tx writer, m object) (string, error) {
	id := first(at(m, "rest_id"), at(m, "id_str"), at(m, "id"))
	if !idPattern.MatchString(id) {
		return "", nil
	}
	handle := first(at(m, "core", "screen_name"), at(m, "legacy", "screen_name"), at(m, "screen_name"))
	name := first(at(m, "core", "name"), at(m, "legacy", "name"), at(m, "name"))
	loc := first(at(m, "location", "location"), at(m, "legacy", "location"), at(m, "location"))
	bio := first(at(m, "profile_bio", "description"), at(m, "legacy", "description"), at(m, "description"))
	protected := truth(m["protected"]) || truth(obj(m["legacy"])["protected"]) || truth(obj(m["privacy"])["protected"])
	_, err := tx.Exec(`INSERT INTO accounts VALUES(?,?,?,?,?,?) ON CONFLICT(id) DO UPDATE SET
	 handle=coalesce(nullif(excluded.handle,''),handle), name=coalesce(nullif(excluded.name,''),name),
	 location=coalesce(nullif(excluded.location,''),location), bio=coalesce(nullif(excluded.bio,''),bio),
	 protected=max(excluded.protected,protected)`, id, handle, name, loc, bio, protected)
	if captured, ok := tx.(*harProfiles); ok && err == nil && !protected && handlePattern.MatchString(handle) {
		captured.ids[id] = true
	}
	return id, err
}

func accountWithID(tx writer, profile object, id, handle string) (string, error) {
	if at(profile, "rest_id") == "" && at(profile, "id_str") == "" && idPattern.MatchString(id) {
		if profile == nil {
			profile = object{}
		}
		profile["rest_id"] = id
	}
	if handlePattern.MatchString(handle) && profile != nil && at(profile, "screen_name") == "" {
		profile["screen_name"] = handle
	}
	return account(tx, profile)
}

func tweet(tx writer, m object, source string) error {
	id := first(at(m, "rest_id"), at(m, "id_str"), at(m, "id"))
	if !idPattern.MatchString(id) {
		return nil
	}
	authorResult := obj(obj(m["core"])["user_results"])
	user := obj(authorResult["result"])
	if user == nil {
		user = obj(m["author"])
	}
	author, err := accountWithID(tx, user, at(authorResult, "rest_id"), "")
	if err != nil || author == "" {
		return err
	}
	parentUser := obj(m["reply_to_user_results"])
	recipient := obj(parentUser["result"])
	parent := first(at(m, "reply_to_results", "rest_id"), at(m, "legacy", "in_reply_to_status_id_str"), at(m, "in_reply_to", "status_id"))
	parentAuthor := first(at(parentUser, "rest_id"), at(recipient, "rest_id"), at(m, "legacy", "in_reply_to_user_id_str"), at(m, "in_reply_to", "user_id"))
	parentHandle := first(at(recipient, "core", "screen_name"), at(recipient, "legacy", "screen_name"), at(m, "legacy", "in_reply_to_screen_name"), at(m, "in_reply_to", "screen_name"))
	if _, err = accountWithID(tx, recipient, parentAuthor, parentHandle); err != nil {
		return err
	}
	body := first(at(m, "note_tweet", "note_tweet_results", "result", "text"), at(m, "details", "full_text"), at(m, "legacy", "full_text"), at(m, "text"))
	_, err = tx.Exec(`INSERT INTO tweets SELECT ?,?,?,?,?,?,?,?,?
	 WHERE NOT EXISTS (SELECT 1 FROM accounts WHERE id=? AND protected=1)
	 ON CONFLICT(id) DO UPDATE SET
	 created_at=coalesce(nullif(created_at,''),excluded.created_at),
	 text=CASE WHEN length(excluded.text)>length(text) THEN excluded.text ELSE text END,
	 lang=coalesce(nullif(lang,''),excluded.lang), conversation_id=coalesce(nullif(conversation_id,''),excluded.conversation_id),
	 parent_id=coalesce(nullif(parent_id,''),excluded.parent_id),
	 parent_author_id=coalesce(nullif(parent_author_id,''),excluded.parent_author_id),
	 parent_handle=coalesce(nullif(parent_handle,''),excluded.parent_handle)`,
		id, author, first(at(m, "legacy", "created_at"), at(m, "created_at"), at(m, "details", "created_at_ms")),
		body, first(at(m, "legacy", "lang"), at(m, "lang")), first(at(m, "legacy", "conversation_id_str"), at(m, "conversation_id")),
		parent, parentAuthor, parentHandle, author)
	if err != nil {
		return err
	}
	_, err = tx.Exec("INSERT OR IGNORE INTO sightings SELECT id,? FROM tweets WHERE id=?", source, id)
	return err
}

func walk(v any, visit func(object) error) error {
	switch x := v.(type) {
	case object:
		if err := visit(x); err != nil {
			return err
		}
		for _, child := range x {
			if err := walk(child, visit); err != nil {
				return err
			}
		}
	case []any:
		for _, child := range x {
			if err := walk(child, visit); err != nil {
				return err
			}
		}
	}
	return nil
}

func isFollow(op string) bool { return op == "Following" || op == "Follows" || op == "Followers" }
func known(op string) bool {
	switch op {
	case "UserRepliesTimeline", "UserTweets", "UserTweetsAndReplies", "UserMedia",
		"UserRepostsTimeline", "UserOriginalsTimeline", "UserByScreenName", "UserByRestId", "SearchByRawQuery",
		"TweetResultByRestId", "TweetDetail":
		return true
	}
	return isFollow(op)
}

// The two filtered follower tabs provide valid edges, but only the full lists
// are used as reusable live request templates.
func captureOperation(name string) (operation string, reusable bool) {
	switch name {
	case "followingQuery":
		return "Following", true
	case "followersQuery":
		return "Followers", true
	case "verifiedFollowersQuery", "followersYouFollowQuery":
		return "Followers", false
	case "UserOriginalsTimeline":
		return "UserOriginalsTimeline", false
	}
	return name, true
}

func xUserID(user object) string {
	if id := first(at(user, "rest_id"), at(user, "id_str")); idPattern.MatchString(id) {
		return id
	}
	raw := strings.TrimRight(at(user, "id"), "=")
	for _, encoding := range []*base64.Encoding{base64.RawStdEncoding, base64.RawURLEncoding} {
		decoded, err := encoding.DecodeString(raw)
		if err != nil {
			continue
		}
		id, ok := strings.CutPrefix(string(decoded), "User:")
		if ok && idPattern.MatchString(id) {
			return id
		}
	}
	return ""
}

func followOwner(data object) object {
	if root := obj(obj(data["user_result_by_screen_name"])["result"]); root != nil {
		return root
	}
	return obj(obj(data["user"])["result"])
}

func page(tx writer, data object, op, owner, source string) (string, bool, error) {
	var next string
	hasTimeline := false
	err := walk(data, func(m object) error {
		if list, ok := m["instructions"].([]any); ok {
			hasTimeline = true
			for _, entry := range list {
				instruction := obj(entry)
				// Follow-list users must come from entries, not the enclosing profile.
				for _, key := range []string{"entries", "entry", "moduleItems", "module_items"} {
					err := walk(instruction[key], func(item object) error {
						if first(at(item, "cursor_type"), at(item, "cursorType")) == "Bottom" {
							next = at(item, "value")
						}
						if !isFollow(op) || !idPattern.MatchString(owner) ||
							(first(at(item, "__typename"), at(item, "itemType")) != "TimelineUser") {
							return nil
						}
						result := obj(item["user_results"])
						id, err := accountWithID(tx, obj(result["result"]), at(result, "rest_id"), "")
						if err != nil || id == "" || id == owner {
							return err
						}
						from, to := owner, id
						if op != "Following" {
							from, to = id, owner
						}
						_, err = tx.Exec("INSERT OR IGNORE INTO follow_edges VALUES(?,?)", from, to)
						return err
					})
					if err != nil {
						return err
					}
				}
			}
		}
		switch at(m, "__typename") {
		case "Tweet":
			return tweet(tx, m, source)
		case "User":
			_, err := account(tx, m)
			return err
		}
		return nil
	})
	return next, hasTimeline, err
}

type (
	header struct{ Name, Value string }
	entry  struct {
		Request struct {
			Method, URL string
			Headers     []header
		}
		Response struct {
			Status  int
			Content struct{ Text, Encoding string }
		}
	}
)

type template struct {
	u       *url.URL
	vars    object
	headers http.Header
}

type inputs []string

func (i *inputs) String() string     { return strings.Join(*i, ",") }
func (i *inputs) Set(s string) error { *i = append(*i, s); return nil }

func eachHAR(path string, f func(entry) error) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	d := json.NewDecoder(file)
	if token, err := d.Token(); err != nil || token != json.Delim('{') {
		return errors.New("invalid HAR object")
	}
	for d.More() {
		key, err := d.Token()
		if err != nil {
			return err
		}
		if key != "log" {
			var ignored json.RawMessage
			if err := d.Decode(&ignored); err != nil {
				return err
			}
			continue
		}
		if token, err := d.Token(); err != nil || token != json.Delim('{') {
			return errors.New("invalid HAR log")
		}
		for d.More() {
			key, err := d.Token()
			if err != nil {
				return err
			}
			if key != "entries" {
				var ignored json.RawMessage
				if err := d.Decode(&ignored); err != nil {
					return err
				}
				continue
			}
			if token, err := d.Token(); err != nil || token != json.Delim('[') {
				return errors.New("invalid HAR entries")
			}
			for d.More() {
				var e entry
				if err := d.Decode(&e); err != nil {
					return err
				}
				if err := f(e); err != nil {
					return err
				}
			}
			_, err = d.Token()
			return err
		}
		return errors.New("missing HAR entries")
	}
	return errors.New("missing HAR log")
}

func importHAR(ctx context.Context, db *sql.DB, path string, sessions map[string]map[string]template) (map[string]int, []string, error) {
	stats := make(map[string]int)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback()
	profiles := &harProfiles{Tx: tx, ids: make(map[string]bool)}
	err = eachHAR(path, func(e entry) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		u, err := url.Parse(e.Request.URL)
		if err != nil || u.Scheme != "https" || u.User != nil ||
			(u.Host != "api.x.com" && u.Host != "x.com" && u.Host != "twitter.com" && u.Host != "api.twitter.com") ||
			!strings.Contains(u.Path, "/graphql/") {
			return nil
		}
		name := u.Path[strings.LastIndex(u.Path, "/")+1:]
		op, reusable := captureOperation(name)
		if !known(op) || e.Request.Method == "OPTIONS" {
			return nil
		}
		stats[fmt.Sprintf("%s/%d", name, e.Response.Status)]++
		if e.Response.Status != http.StatusOK {
			return nil
		}
		var vars object
		if err := decode(strings.NewReader(u.Query().Get("variables")), &vars); err != nil {
			return nil
		}
		if e.Request.Method == "GET" && reusable {
			h := make(http.Header)
			for _, item := range e.Request.Headers {
				switch strings.ToLower(item.Name) {
				case "authorization", "cookie", "x-csrf-token", "x-twitter-active-user", "x-twitter-auth-type", "x-twitter-client-language", "user-agent", "accept", "origin", "referer":
					h.Add(item.Name, item.Value)
				}
			}
			if key := sessionKey(u.Host, h); key != "" {
				if sessions[key] == nil {
					sessions[key] = make(map[string]template)
				}
				sessions[key][op] = template{u, vars, h}
			}
		}
		var r io.Reader = strings.NewReader(e.Response.Content.Text)
		if e.Response.Content.Encoding == "base64" {
			r = base64.NewDecoder(base64.StdEncoding, r)
		}
		var body object
		if err := decode(r, &body); err != nil || obj(body["data"]) == nil {
			stats[name+"/no JSON data"]++
			return nil
		}
		data := obj(body["data"])
		owner := first(at(vars, "userId"), at(vars, "user_id"), at(vars, "restId"))
		if isFollow(op) {
			root := followOwner(data)
			if actual := xUserID(root); actual != "" {
				owner = actual
			}
			if _, err := accountWithID(profiles, root, owner, first(at(vars, "screenName"), at(vars, "screen_name"))); err != nil {
				return err
			}
		}
		_, _, err = page(profiles, data, op, owner, "har:"+name)
		return err
	})
	if err != nil {
		return stats, nil, err
	}
	handles, err := profiles.publicHandles()
	if err != nil {
		return stats, nil, err
	}
	return stats, handles, tx.Commit()
}

func (profiles *harProfiles) publicHandles() ([]string, error) {
	var handles []string
	for id := range profiles.ids {
		var handle string
		var protected bool
		if err := profiles.QueryRow("SELECT handle,protected FROM accounts WHERE id=?", id).Scan(&handle, &protected); err != nil {
			return nil, err
		}
		if !protected && handlePattern.MatchString(handle) {
			handles = append(handles, strings.ToLower(handle))
		}
	}
	return handles, nil
}

func importJSON(db *sql.DB, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	var rows []object
	if err := decode(f, &rows); err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, row := range rows {
		var err error
		if obj(row["author"]) != nil {
			err = tweet(tx, row, "json:tweet export")
		} else {
			_, err = account(tx, row)
		}
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func readSeeds(db *sql.DB, path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec("DELETE FROM seeds; DELETE FROM frontier"); err != nil {
		return err
	}

	for _, s := range strings.Fields(string(b)) {
		s = strings.ToLower(strings.TrimPrefix(s, "@"))
		if !handlePattern.MatchString(s) {
			return errors.New("invalid handle in seed list")
		}
		if _, err := tx.Exec("INSERT OR IGNORE INTO seeds VALUES(?)", s); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func expand(db writer, maxDepth int) error {
	if _, err := db.Exec(`INSERT INTO frontier
	 SELECT coalesce(a.id,'@'||s.handle),s.handle,0 FROM seeds s LEFT JOIN accounts a ON a.handle=s.handle
	 WHERE coalesce(a.protected,0)=0 AND (a.id IS NULL OR (SELECT count(*) FROM accounts WHERE handle=s.handle)=1)
	 ON CONFLICT(account_key) DO UPDATE SET depth=0 WHERE depth>0`); err != nil {
		return err
	}
	if _, err := db.Exec(`INSERT INTO frontier
	 SELECT a.id,a.handle,0 FROM search_roots r JOIN accounts a ON a.id=r.account_id
	 WHERE a.protected=0 AND a.handle<>''
	 ON CONFLICT(account_key) DO UPDATE SET depth=0 WHERE depth>0`); err != nil {
		return err
	}

	// Prefer known IDs over provisional handle references.
	if _, err := db.Exec(`INSERT OR IGNORE INTO frontier SELECT a.id,a.handle,f.depth FROM frontier f
	 JOIN accounts a ON a.handle=f.handle WHERE f.account_key LIKE '@%' AND a.protected=0
	 AND (SELECT count(*) FROM accounts x WHERE x.handle=a.handle)=1`); err != nil {
		return err
	}
	if _, err := db.Exec(`INSERT OR IGNORE INTO jobs
	 SELECT a.id,j.operation,j.cursor,j.pages,j.finished FROM jobs j
	 JOIN frontier provisional ON provisional.account_key=j.account_key
	 JOIN accounts a ON a.handle=provisional.handle
	 JOIN frontier confirmed ON confirmed.account_key=a.id
	 WHERE j.account_key LIKE '@%' AND (SELECT count(*) FROM accounts x WHERE x.handle=a.handle)=1`); err != nil {
		return err
	}

	for depth := 0; depth < maxDepth; depth++ {
		_, err := db.Exec(`WITH current AS MATERIALIZED (SELECT account_key,handle FROM frontier WHERE depth=?),
		  neighbours(id,handle) AS MATERIALIZED (
		   SELECT r.recipient_id,r.recipient_handle FROM reply_edges r JOIN current c ON r.replier_id=c.account_key
		   UNION ALL SELECT t.author_id,'' FROM current c JOIN tweets t ON t.parent_author_id=c.account_key
		       WHERE t.parent_author_id<>''
		   UNION ALL SELECT t.author_id,'' FROM current c JOIN tweets p ON p.author_id=c.account_key
		       JOIN tweets t ON t.parent_id=p.id WHERE t.parent_author_id='' AND t.parent_id<>''
		   UNION ALL SELECT t.author_id,'' FROM current c JOIN tweets t ON t.parent_handle=c.handle
		       WHERE t.parent_author_id='' AND t.parent_handle<>''
		       AND NOT EXISTS (SELECT 1 FROM tweets p WHERE p.id=t.parent_id)
		   UNION ALL SELECT e.followed_id,'' FROM follow_edges e JOIN current c ON e.follower_id=c.account_key
		   UNION ALL SELECT e.follower_id,'' FROM follow_edges e JOIN current c ON e.followed_id=c.account_key
		  ),
		  candidates(account_key,handle) AS (
		   SELECT a.id,coalesce(nullif(a.handle,''),n.handle)
		   FROM neighbours n JOIN accounts a ON a.id=n.id
		   WHERE n.id<>'' AND a.protected=0
		   UNION ALL
		   SELECT coalesce(a.id,'@'||lower(n.handle)),coalesce(nullif(a.handle,''),n.handle)
		   FROM neighbours n LEFT JOIN accounts a ON a.handle=n.handle
		    AND (SELECT count(*) FROM accounts x WHERE x.handle=n.handle)=1
		   WHERE n.id='' AND n.handle<>'' AND coalesce(a.protected,0)=0
		  )
		  INSERT INTO frontier
		   SELECT DISTINCT account_key,handle,? FROM candidates WHERE handle<>''
		   ON CONFLICT(account_key) DO UPDATE SET depth=excluded.depth WHERE depth>excluded.depth`, depth, depth+1)
		if err != nil {
			return err
		}
	}
	return nil
}

type job struct {
	key, handle, operation, cursor string
	pages, depthLimit              int
}

func pending(db *sql.DB, operations []string, depth, pages int, world bool) (job, error) {
	return pendingExploring(db, operations, depth, pages, world, false)
}

func pendingExploring(db *sql.DB, operations []string, depth, pages int, world, explore bool) (job, error) {
	return pendingInDepth(db, operations, 0, depth, pages, world, explore)
}

func pendingInDepth(db *sql.DB, operations []string, minDepth, depth, pages int, world, explore bool) (job, error) {
	var j job
	marks := strings.TrimSuffix(strings.Repeat("?,", len(operations)), ",")
	args := []any{minDepth, depth, pages, world, explore}
	for _, op := range operations {
		args = append(args, op)
	}
	err := db.QueryRow(`WITH limits AS (SELECT ? AS min_depth, ? AS depth, ? AS pages, ? AS world, ? AS explore),
	 options(operation) AS (SELECT DISTINCT value FROM json_each(json_array(`+marks+`))),
	 sampled AS MATERIALIZED (
	  SELECT DISTINCT j.account_key,`+locationKeySQL+` AS raw,g.country_qid,
	   CASE WHEN j.operation IN ('Following','Followers','Follows') THEN 'follows' ELSE 'reading' END AS pool
	  FROM jobs j JOIN accounts a ON a.id=j.account_key
	  LEFT JOIN location_countries g ON g.location=`+locationKeySQL+`
	  WHERE (SELECT world FROM limits) AND j.pages>0 AND trim(a.location)<>''
	   AND j.operation IN ('Following','Followers','Follows','UserRepliesTimeline','SearchFrom')
	 ),
	 countries AS MATERIALIZED (
	  SELECT pool,country_qid,count(*) AS n FROM sampled WHERE country_qid IS NOT NULL GROUP BY pool,country_qid
	 ),
	 coverage AS MATERIALIZED (SELECT pool,raw,count(*) AS n FROM sampled GROUP BY pool,raw)
	 SELECT f.account_key,coalesce(nullif(a.handle,''),f.handle),o.operation,coalesce(j.cursor,''),coalesce(j.pages,0)
	 FROM queue_accounts f CROSS JOIN options o LEFT JOIN jobs j ON j.account_key=f.account_key AND j.operation=o.operation
	 LEFT JOIN accounts a ON a.id=f.account_key
	 LEFT JOIN location_countries g ON (SELECT world FROM limits) AND g.location=`+locationKeySQL+`
	 LEFT JOIN countries co ON co.country_qid=g.country_qid AND co.pool=
	  CASE WHEN o.operation IN ('Following','Followers','Follows') THEN 'follows' ELSE 'reading' END
	 LEFT JOIN job_retry retry ON retry.account_key=f.account_key AND retry.operation=o.operation
	 LEFT JOIN coverage c ON c.raw=`+locationKeySQL+` AND c.pool=
	  CASE WHEN o.operation IN ('Following','Followers','Follows') THEN 'follows' ELSE 'reading' END
	 WHERE NOT EXISTS (SELECT 1 FROM claims x WHERE x.account_key=f.account_key AND x.operation=o.operation)
	  AND NOT EXISTS (SELECT 1 FROM claims x JOIN queue_accounts other ON other.account_key=x.account_key
	   WHERE x.operation=o.operation AND other.handle=f.handle AND (x.account_key LIKE '@%' OR f.account_key LIKE '@%'))
	  AND coalesce(retry.after_unix,0)<=unixepoch()
	  AND f.depth BETWEEN (SELECT min_depth FROM limits) AND (SELECT depth FROM limits) AND coalesce(j.finished,0)=0 AND coalesce(j.pages,0)<(SELECT pages FROM limits)
	  AND coalesce(a.protected,0)=0
	  AND (f.account_key NOT LIKE '@%' OR NOT EXISTS (SELECT 1 FROM accounts x WHERE x.handle=f.handle))
	  AND (o.operation NOT IN ('Following','Followers','Follows') OR a.id IS NOT NULL)
	  AND (o.operation <> 'ProfileLookup' OR (a.id IS NOT NULL AND trim(a.location)=''
	    AND (EXISTS (SELECT 1 FROM follow_edges e WHERE e.follower_id=a.id)
	      OR EXISTS (SELECT 1 FROM follow_edges e WHERE e.followed_id=a.id))))
	 ORDER BY CASE WHEN o.operation='ProfileLookup' THEN EXISTS (
	   SELECT 1 FROM jobs r WHERE r.account_key=a.id AND r.operation='UserRepliesTimeline' AND r.pages>0
	 ) END,
	 CASE WHEN (SELECT world AND explore FROM limits) AND NOT EXISTS (SELECT 1 FROM place_scope)
		  THEN CASE WHEN trim(a.location)<>'' AND g.country_qid IS NULL AND coalesce(g.status,'')<>'ignored' THEN 0 ELSE 1 END END,
	 CASE WHEN (SELECT world FROM limits) THEN coalesce(trim(a.location),'')='' END,
	 CASE WHEN (SELECT world FROM limits) THEN g.country_qid IS NULL END,
	 CASE WHEN g.country_qid IS NOT NULL THEN coalesce(co.n,0) END,
	 CASE WHEN (SELECT world FROM limits) THEN coalesce(c.n,0) END,
	 coalesce((SELECT sum(r.weight) FROM steer_rules r WHERE EXISTS (
	  SELECT 1 FROM json_each(r.patterns) p WHERE instr(lower(CASE r.field
	   WHEN 'location' THEN a.location WHEN 'bio' THEN a.bio WHEN 'name' THEN a.name
	   WHEN 'handle' THEN f.handle END),p.value)>0
	 )),0) DESC, f.depth,coalesce(j.pages,0),CASE o.operation WHEN 'UserRepliesTimeline' THEN 0 ELSE 1 END, f.handle,o.operation LIMIT 1`,
		args...).Scan(&j.key, &j.handle, &j.operation, &j.cursor, &j.pages)
	return j, err
}

const (
	searchFrom    = "SearchFrom"
	profileLookup = "ProfileLookup"
	seedSearch    = "SeedSearch"
	seedSearchKey = "#latest-seeds"
)

func request(ctx context.Context, t template, j job) (*http.Request, error) {
	if j.operation != seedSearch && !handlePattern.MatchString(j.handle) {
		return nil, errors.New("invalid account handle")
	}
	vars := make(object, len(t.vars))
	for k, v := range t.vars {
		vars[k] = v
	}
	delete(vars, "cursor")
	if j.cursor != "" {
		vars["cursor"] = j.cursor
	} else if _, hasCursor := t.vars["cursor"]; hasCursor && isFollow(j.operation) {
		vars["cursor"] = nil
	}
	switch j.operation {
	case seedSearch:
		vars["rawQuery"] = "-filter:retweets"
		vars["product"] = "Latest"
	case "UserRepliesTimeline", profileLookup:
		vars["screenName"] = j.handle
	case searchFrom:
		vars["rawQuery"] = "from:" + j.handle
		vars["product"] = "Latest"
	case "SearchByRawQuery":
		vars["rawQuery"] = "to:" + j.handle + " filter:replies"
		vars["product"] = "Latest"
	default:
		matched := false
		for _, k := range []string{"userId", "user_id", "restId", "screenName", "screen_name"} {
			if original, ok := vars[k]; ok {
				matched = true
				if strings.HasPrefix(k, "screen") {
					vars[k] = j.handle
				} else if _, ok := original.(json.Number); ok {
					vars[k] = json.Number(j.key)
				} else {
					vars[k] = j.key
				}
			}
		}
		if !matched {
			return nil, errors.New("capture lacks a supported follow-list owner variable")
		}
	}
	b, err := json.Marshal(vars)
	if err != nil {
		return nil, err
	}
	u := *t.u
	q := u.Query()
	q.Set("variables", string(b))
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	if err != nil {
		return nil, errors.New("invalid captured URL")
	}
	req.Header = t.headers.Clone()
	return req, nil
}

func cooldownUntil(h http.Header, now time.Time) time.Time {
	var until time.Time
	if seconds, err := strconv.Atoi(h.Get("Retry-After")); err == nil && seconds >= 0 {
		until = now.Add(time.Duration(seconds) * time.Second)
	} else if t, err := http.ParseTime(h.Get("Retry-After")); err == nil {
		until = t
	}
	if seconds, err := strconv.ParseInt(h.Get("x-rate-limit-reset"), 10, 64); err == nil {
		if reset := time.Unix(seconds, 0); reset.After(until) {
			until = reset
		}
	}
	if !until.After(now) {
		until = now.Add(5 * time.Minute)
	}
	return until.Add(time.Second)
}

func pause(ctx context.Context, timeout time.Duration) error {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func sessionKey(host string, h http.Header) string {
	if h.Get("Authorization") == "" || h.Get("Cookie") == "" || h.Get("X-Csrf-Token") == "" {
		return ""
	}
	r := http.Request{Header: h}
	if token, err := r.Cookie("auth_token"); err == nil && token.Value != "" {
		return host + "\x00" + token.Value
	}
	return host + "\x00" + h.Get("Cookie")
}

type dispatcher struct {
	mu               sync.Mutex
	depth            int
	autoDepth        bool
	assigned         int
	graphSinceSearch int
	lastSeedAttempt  time.Time
	seedEvery        int
	activeWorldSeeds bool
	profileEvery     int
	lastProfile      int
	deepExpanded     time.Time
	deepForDepth     int
}

func (d *dispatcher) claim(db *sql.DB, ops []string, pages int, world bool) (job, time.Time, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	var until int64
	if err := db.QueryRow("SELECT coalesce(max(until_unix),0) FROM cooldown").Scan(&until); err != nil {
		return job{}, time.Time{}, err
	}
	if wait := time.Unix(until, 0); wait.After(time.Now()) {
		return job{}, wait, nil
	}
	seedCapable := slices.Contains(ops, seedSearch) && d.seedEvery > 0
	if seedCapable && d.graphSinceSearch >= d.seedEvery {
		if j, err := d.claimSeedSearch(db); err != nil || j.operation != "" {
			return j, time.Time{}, err
		}
	}
	profileCapable := d.profileEvery > 0 && slices.Contains(ops, profileLookup)
	ops = slices.DeleteFunc(slices.Clone(ops), func(op string) bool { return op == seedSearch || op == profileLookup })
	explore := (d.assigned+1)%8 == 0
	var j job
	err := sql.ErrNoRows
	if world && d.autoDepth && len(ops) > 0 && (d.assigned+1)%8 == 4 {
		if d.deepForDepth != d.depth || time.Since(d.deepExpanded) >= time.Minute {
			if err := expand(db, d.depth+1); err != nil {
				return job{}, time.Time{}, err
			}
			d.deepForDepth = d.depth
			d.deepExpanded = time.Now()
		}
		j, err = d.nextGraphJob(db, ops, d.depth+1, d.depth+1, pages, world, false, false)
	}
	if errors.Is(err, sql.ErrNoRows) {
		j, err = d.nextGraphJob(db, ops, 0, d.depth, pages, world, explore, profileCapable)
	}
	for d.autoDepth && len(ops) > 0 && errors.Is(err, sql.ErrNoRows) {
		var active, deepest int
		if e := db.QueryRow("SELECT (SELECT count(*) FROM claims), coalesce(max(depth),0) FROM frontier").Scan(&active, &deepest); e != nil {
			return job{}, time.Time{}, e
		}
		if active > 0 || deepest < d.depth {
			break
		}
		if e := expand(db, d.depth+1); e != nil {
			return job{}, time.Time{}, e
		}
		if e := db.QueryRow("SELECT coalesce(max(depth),0) FROM frontier").Scan(&deepest); e != nil {
			return job{}, time.Time{}, e
		}
		if deepest <= d.depth {
			break
		}
		d.depth++
		fmt.Fprintln(os.Stderr, "Expanding to depth", d.depth)
		j, err = d.nextGraphJob(db, ops, 0, d.depth, pages, world, explore, profileCapable)
	}
	if seedCapable && errors.Is(err, sql.ErrNoRows) && time.Since(d.lastSeedAttempt) >= time.Minute {
		if j, seedErr := d.claimSeedSearch(db); seedErr != nil || j.operation != "" {
			return j, time.Time{}, seedErr
		}
	}
	if err != nil {
		return job{}, time.Time{}, err
	}
	j.depthLimit = d.depth
	if _, err := db.Exec("INSERT INTO claims VALUES(?,?)", j.key, j.operation); err != nil {
		return job{}, time.Time{}, err
	}
	d.assigned++
	if j.operation == profileLookup {
		d.lastProfile = d.assigned
	}
	d.graphSinceSearch++
	return j, time.Time{}, nil
}

func (d *dispatcher) nextGraphJob(db *sql.DB, ops []string, minDepth, maxDepth, pages int, world, explore, profileCapable bool) (job, error) {
	for i := range ops {
		op := ops[(d.assigned+i)%len(ops)]
		j, err := pendingInDepth(db, []string{op}, minDepth, maxDepth, pages, world, explore)
		if err == nil && isFollow(op) && profileCapable && d.assigned+1-d.lastProfile >= d.profileEvery {
			enrichment, lookupErr := pendingInDepth(db, []string{profileLookup}, minDepth, maxDepth, 1, world, false)
			if !errors.Is(lookupErr, sql.ErrNoRows) {
				return enrichment, lookupErr
			}
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return j, err
		}
	}
	return job{}, sql.ErrNoRows
}

func (d *dispatcher) claimSeedSearch(db *sql.DB) (job, error) {
	result, err := db.Exec(`INSERT OR IGNORE INTO claims
	 SELECT ?,? WHERE NOT EXISTS
	  (SELECT 1 FROM job_retry WHERE account_key=? AND operation=? AND after_unix>unixepoch())`,
		seedSearchKey, seedSearch, seedSearchKey, seedSearch)
	if err != nil {
		return job{}, err
	}
	n, err := result.RowsAffected()
	if err != nil || n == 0 {
		return job{}, err
	}
	d.graphSinceSearch = 0
	d.lastSeedAttempt = time.Now()
	return job{key: seedSearchKey, operation: seedSearch, depthLimit: d.depth}, nil
}

func (d *dispatcher) throttle(db *sql.DB, until time.Time) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	_, err := db.Exec(`INSERT INTO cooldown VALUES(1,?) ON CONFLICT(slot) DO UPDATE
	 SET until_unix=max(until_unix,excluded.until_unix)`, until.Unix())
	return err
}

func run(ctx context.Context, db *sql.DB, sessions map[string]map[string]template, incoming, world bool, depth, pages int, delay time.Duration, seedEvery, profileEvery int, activeWorldSeeds bool) error {
	d := dispatcher{depth: depth, autoDepth: depth < 0, seedEvery: seedEvery, profileEvery: profileEvery, activeWorldSeeds: activeWorldSeeds}
	if d.autoDepth {
		d.depth = 1
	}
	results := make(chan error, len(sessions))
	for _, templates := range sessions {
		go func() {
			results <- d.worker(ctx, db, templates, incoming, world, pages, delay)
		}()
	}
	var failures error
	for range sessions {
		failures = errors.Join(failures, <-results)
	}
	return failures
}

func (d *dispatcher) worker(ctx context.Context, db *sql.DB, templates map[string]template, incoming, world bool, pages int, delay time.Duration) error {
	var ops []string
	for _, op := range []string{"UserRepliesTimeline", "Following", "Follows", "Followers", "SearchByRawQuery", searchFrom, seedSearch, profileLookup} {
		t, ok := templates[op]
		if !ok || (op == "SearchByRawQuery" && !incoming) || (op == "Followers" && templates["Follows"].u != nil) {
			continue
		}
		if t.headers.Get("Authorization") == "" || t.headers.Get("Cookie") == "" || t.headers.Get("X-Csrf-Token") == "" {
			fmt.Fprintf(os.Stderr, "%s skipped (capture lacks session headers)\n", op)
			continue
		}
		ops = append(ops, op)
	}
	if len(ops) == 0 {
		return errors.New("no supported request templates with session headers")
	}
	fmt.Fprintln(os.Stderr, "Enabled operations:", strings.Join(ops, ", "))
	client := http.Client{Timeout: 40 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	var nextRequest time.Time
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		if wait := time.Until(nextRequest); wait > 0 {
			if err := pause(ctx, wait); err != nil {
				return err
			}
		}
		j, wait, err := d.claim(db, ops, pages, world)
		if errors.Is(err, sql.ErrNoRows) {
			fmt.Fprintln(os.Stderr, "No ready jobs. Checking again in one minute.")
			if err := pause(ctx, time.Minute); err != nil {
				return err
			}
			continue
		}
		if err != nil {
			return err
		}
		if !wait.IsZero() {
			fmt.Fprintln(os.Stderr, "Rate limit until", wait.Format(time.RFC3339))
			if err := pause(ctx, time.Until(wait)); err != nil {
				return err
			}
			continue
		}
		err = d.fetch(ctx, db, &client, templates[j.operation], j, j.depthLimit)
		sessionRejected := errors.Is(err, errSessionRejected)
		if sessionRejected {
			fmt.Fprintln(os.Stderr, "X rejected a session. Waiting five minutes before retrying that login.")
		} else if err != nil && ctx.Err() == nil {
			fmt.Fprintf(os.Stderr, "%s @%s: %v. Retrying in five minutes.\n", j.operation, j.handle, err)
			if _, retryErr := db.Exec("INSERT OR REPLACE INTO job_retry VALUES(?,?,unixepoch()+300)", j.key, j.operation); retryErr != nil {
				return retryErr
			}
		}
		if _, err := db.Exec("DELETE FROM claims WHERE account_key=? AND operation=?", j.key, j.operation); err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		nextRequest = time.Now().Add(delay)
		if sessionRejected {
			nextRequest = time.Now().Add(5 * time.Minute)
		}
	}
}

func (d *dispatcher) fetch(ctx context.Context, db *sql.DB, client *http.Client, t template, j job, depth int) error {
	req, err := request(ctx, t, j)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("%s request failed (%T), job still queued", j.operation, err)
	}
	if j.operation == seedSearch {
		fmt.Fprintf(os.Stderr, "%s -filter:retweets: %d\n", j.operation, resp.StatusCode)
	} else {
		fmt.Fprintf(os.Stderr, "%s @%s page %d: %d\n", j.operation, j.handle, j.pages+1, resp.StatusCode)
	}
	if resp.StatusCode == http.StatusTooManyRequests || (resp.StatusCode == 200 && resp.Header.Get("x-rate-limit-remaining") == "0") {
		wait := cooldownUntil(resp.Header, time.Now())
		if err := d.throttle(db, wait); err != nil {
			resp.Body.Close()
			return err
		}
		if resp.StatusCode == http.StatusTooManyRequests {
			resp.Body.Close()
			return nil
		}
	}
	if resp.StatusCode != 200 {
		resp.Body.Close()
		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
			return errSessionRejected
		}
		return fmt.Errorf("%s returned HTTP %d, job still queued", j.operation, resp.StatusCode)
	}
	var body object
	err = decode(io.LimitReader(resp.Body, 32<<20), &body)
	resp.Body.Close()
	if err != nil {
		return fmt.Errorf("%s returned unreadable JSON, job still queued", j.operation)
	}
	data := obj(body["data"])
	errs, _ := body["errors"].([]any)
	if len(errs) > 0 {
		rateLimited, details := describeGraphQLErrors(errs)
		if rateLimited {
			if err := d.throttle(db, cooldownUntil(resp.Header, time.Now())); err != nil {
				return err
			}
			fmt.Fprintln(os.Stderr, j.operation, "GraphQL rate limit:", details)
		}
		if len(data) > 0 {
			if err := d.saveResponse(db, j, data, depth, true); err != nil {
				return err
			}
		}
		if rateLimited {
			return nil
		}
		return fmt.Errorf("%s returned GraphQL errors (%s), job still queued", j.operation, details)
	}
	if data == nil {
		return fmt.Errorf("%s returned no JSON data, job still queued", j.operation)
	}
	return d.saveResponse(db, j, data, depth, false)
}

var safeGraphQLCode = regexp.MustCompile(`^(?:[0-9]{1,6}|[A-Z][A-Z_]{0,29})$`)

func describeGraphQLErrors(errs []any) (bool, string) {
	var details []string
	rateLimited := false
	for _, item := range errs {
		e := obj(item)
		code := first(at(e, "code"), at(e, "extensions", "code"))
		message := strings.ToLower(at(e, "message"))
		reason := "unspecified reason"
		switch {
		case code == "88", code == "429", code == "RATE_LIMITED", code == "TOO_MANY_REQUESTS", strings.Contains(message, "rate limit"), strings.Contains(message, "too many requests"):
			reason = "rate limit"
			rateLimited = true
		case strings.Contains(message, "suspend"):
			reason = "account suspended"
		case strings.Contains(message, "not found"), strings.Contains(message, "does not exist"):
			reason = "requested resource not found"
		case strings.Contains(message, "protected"):
			reason = "protected account"
		case strings.Contains(message, "not authorized"), strings.Contains(message, "unauthorized"), strings.Contains(message, "forbidden"):
			reason = "access denied"
		case strings.Contains(message, "internal"), strings.Contains(message, "temporar"), strings.Contains(message, "timeout"):
			reason = "service error"
		}
		if safeGraphQLCode.MatchString(code) {
			reason = code + ": " + reason
		}
		if !slices.Contains(details, reason) && len(details) < 5 {
			details = append(details, reason)
		}
	}
	return rateLimited, strings.Join(details, "; ")
}

func (d *dispatcher) saveResponse(db *sql.DB, j job, data object, depth int, partial bool) error {
	if j.operation == seedSearch {
		added, err := saveSeedSearchData(db, data, depth, d.activeWorldSeeds, worldSeedFile, partial)
		if err == nil {
			fmt.Fprintln(os.Stderr, "New live-search seeds:", added)
		}
		return err
	}
	return savePageData(db, j, data, depth, partial)
}

var errSessionRejected = errors.New("session rejected")

func savePage(db *sql.DB, j job, data object, depth int) error {
	return savePageData(db, j, data, depth, false)
}

func savePageData(db *sql.DB, j job, data object, depth int, partial bool) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if isFollow(j.operation) {
		if actual := xUserID(followOwner(data)); actual != "" && actual != j.key {
			return errors.New("follow-list response has a different account ID, job still queued")
		}
	}
	if j.operation == profileLookup {
		root := followOwner(data)
		if actual := xUserID(root); actual != "" && actual != j.key {
			return errors.New("profile response has a different account ID, job still queued")
		} else if actual == "" && !partial {
			return errors.New("profile response contains no recognised account, job still queued")
		} else if actual != "" {
			if _, err := accountWithID(tx, root, actual, j.handle); err != nil {
				return err
			}
		}
	}
	next, found, err := page(tx, data, j.operation, j.key, "live:"+j.operation)
	if err != nil {
		return err
	}
	if !partial {
		if !found && j.operation != profileLookup {
			return fmt.Errorf("%s response contains no recognised timeline, job still queued", j.operation)
		}
		if _, err := tx.Exec("INSERT OR REPLACE INTO jobs VALUES(?,?,?,?,?)", j.key, j.operation, next, j.pages+1, next == "" || next == j.cursor); err != nil {
			return err
		}
		if _, err := tx.Exec("DELETE FROM job_retry WHERE account_key=? AND operation=?", j.key, j.operation); err != nil {
			return err
		}
	}
	if j.operation == searchFrom {
		if _, err := tx.Exec("INSERT OR IGNORE INTO search_roots VALUES(?)", j.key); err != nil {
			return err
		}
		depth = max(depth, 1)
	}

	if err := expand(tx, depth); err != nil {
		return err
	}
	return tx.Commit()
}

func saveSeedSearch(db *sql.DB, data object, depth int, active bool, roster string) (int, error) {
	return saveSeedSearchData(db, data, depth, active, roster, false)
}

func saveSeedSearchData(db *sql.DB, data object, depth int, active bool, roster string, partial bool) (int, error) {
	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	profiles := &harProfiles{Tx: tx, ids: make(map[string]bool)}
	_, found, err := page(profiles, data, seedSearch, "", "live:"+seedSearch)
	if err != nil {
		return 0, err
	}
	if !found && !partial {
		return 0, errors.New("seed search response contains no recognised timeline")
	}
	handles, err := profiles.publicHandles()
	if err != nil {
		return 0, err
	}
	if active {
		if err := insertSeeds(tx, handles); err != nil {
			return 0, err
		}
		if err := expand(tx, depth); err != nil {
			return 0, err
		}
	}
	if !partial {
		if _, err := tx.Exec(`INSERT INTO seed_search VALUES(1,1,unixepoch())
	 ON CONFLICT(slot) DO UPDATE SET pages=pages+1,last_success=excluded.last_success`); err != nil {
			return 0, err
		}
		if _, err := tx.Exec("DELETE FROM job_retry WHERE account_key=? AND operation=?", seedSearchKey, seedSearch); err != nil {
			return 0, err
		}
	}
	added, err := mergeSeedRoster(roster, handles)
	if err != nil {
		return 0, err
	}
	return added, tx.Commit()
}

func main() {
	if err := mainErr(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func mainErr() error {
	var hars, exports, steers inputs
	flag.Var(&steers, "steer", "JSON priority rules (repeatable)")
	world := flag.Bool("world", true, "Favour locations with fewer crawled accounts")
	geo := flag.Bool("geo", true, "Resolve public profile locations via QLever during a live world crawl")
	geoBatches := flag.Int("geo-batches", 0, "Resolve this many QLever batches before crawling or exiting")
	localGeo := flag.Bool("geo-local", false, "Apply the offline country reference and exit unless -live is set")
	noSteer := flag.Bool("no-steer", false, "Ignore profile rules")
	flag.Var(&hars, "har", "Explicit HAR instead of the data directory (repeatable)")
	data := flag.String("data", "", "Directory of HAR files (defaults to ~/data)")
	flag.Var(&exports, "json", "Earlier tweet or profile JSON export to import (repeatable)")
	dbPath := flag.String("db", "world.sqlite", "SQLite database")
	seeds := flag.String("seeds", worldSeedFile, "Candidate seed handles, one per line")
	live := flag.Bool("live", false, "Send requests using the supplied HAR session")
	country := flag.String("country", "", "Search recent posts from indexed accounts in this Wikidata country Q-ID")
	area := flag.String("area", "", "Search recent posts from indexed accounts whose profile location contains this text")
	refresh := flag.Bool("refresh", false, "Restart focused searches from their first page")
	incoming := flag.Bool("incoming", false, "Also search for publicly indexed incoming replies")
	profileEvery := flag.Int("profile-every", 6, "Replace a follow-list request with profile enrichment at most this often (0 disables it)")
	seedEvery := flag.Int("seed-every", 2, "Run a broad Latest search after this many graph requests (0 disables it)")
	delay := flag.Duration("delay", 3*time.Second, "Minimum pause after each request")
	pages := flag.Int("pages", 2, "Page limit per account and operation")
	depth := flag.Int("depth", -1, "Maximum distance from a seed (-1 grows as needed)")
	flag.Parse()
	focused := *country != "" || strings.TrimSpace(*area) != ""
	if *refresh && (!focused || !*live) {
		return errors.New("-refresh requires -live and -country or -area")
	}
	if *world {
		// World discovery spends its requests on more accounts at greater distance.
		defaultPages := true
		flag.Visit(func(f *flag.Flag) {
			switch f.Name {
			case "pages":
				defaultPages = false
			}
		})
		if defaultPages {
			*pages = 1
		}
	}
	watchDir := ""
	if len(hars) == 0 {
		if *data == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return err
			}
			*data = filepath.Join(home, "data")
		}
		watchDir = *data
		var err error
		hars, err = findHARs(watchDir)
		if err != nil {
			return err
		}
	}

	if flag.NFlag() == 0 {
		fmt.Fprintln(os.Stderr, "Offline import. Use -live to send requests to X.")
	}

	if *pages < 1 || *depth < -1 || *delay < 1*time.Second || *seedEvery < 0 || *profileEvery < 0 {
		return errors.New("require pages >= 1, depth >= -1, delay >= 1s and non-negative seed-every and profile-every")
	}
	f, err := os.OpenFile(*dbPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	lock, err := os.OpenFile(*dbPath+".crawl.lock", os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := lockDatabase(lock); err != nil {
		return err
	}
	db, err := sql.Open("sqlite3", *dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err := db.Exec("PRAGMA journal_mode=WAL; PRAGMA busy_timeout=5000;"); err != nil {
		return err
	}
	if _, err := db.Exec(schema); err != nil {
		return err
	}
	if err := migrateGeography(db); err != nil {
		return err
	}
	if _, err := db.Exec(`
	 CREATE TABLE IF NOT EXISTS resolver_version (version INTEGER PRIMARY KEY);
	 UPDATE location_countries SET checked=0 WHERE country_qid IS NULL
	  AND NOT EXISTS (SELECT 1 FROM resolver_version WHERE version=3);
	 INSERT OR IGNORE INTO resolver_version VALUES (3);`); err != nil {
		return err
	}

	if !*noSteer {
		for _, path := range steers {
			if err := loadSteer(db, path); err != nil {
				return err
			}
		}
	}
	sessions := make(map[string]map[string]template)
	for _, path := range exports {
		if err := importJSON(db, path); err != nil {
			return err
		}
	}
	seenHARs := make(map[string]harStamp)
	var discovered []string
	for _, path := range hars {
		stamp, err := stampHAR(path)
		if err != nil {
			return err
		}
		stats, handles, err := importHAR(context.Background(), db, path, sessions)
		if err != nil {
			return err
		}
		seenHARs[path] = stamp
		discovered = append(discovered, handles...)
		fmt.Fprintln(os.Stderr, filepath.Base(path), stats)
	}
	if n, err := mergeWorldSeeds(discovered); err != nil {
		return err
	} else if n > 0 {
		fmt.Fprintln(os.Stderr, "New world seeds:", n)
	}

	if *seeds != "" {
		if err := readSeeds(db, *seeds); err != nil {
			return err
		}
	}
	initialDepth := *depth
	if initialDepth < 0 {
		initialDepth = 1
	}
	if err := expand(db, initialDepth); err != nil {
		return err
	}
	if *localGeo || *geoBatches > 0 {
		count, err := localGeocode(context.Background(), db)
		if err != nil {
			return err
		}
		fmt.Fprintln(os.Stderr, "Local location updates:", count)
	}

	geoClient := &http.Client{Timeout: 15 * time.Second}
	if *geoBatches > 0 {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		defer stop()
		for i := 0; i < *geoBatches; i++ {
			if i > 0 {
				if err := pause(ctx, time.Second); err != nil {
					return err
				}
			}
			n, err := geocodeBatch(ctx, db, geoClient, qleverWikidata, maxGeoBatch)
			if err != nil {
				return err
			}
			if n == 0 {
				break
			}
			fmt.Fprintf(os.Stderr, "Locations checked: %d\n", n)
		}
	}

	if focused {
		if err := setPlaceScope(db, *country, *area); err != nil {
			return err
		}
		var candidates int
		if err := db.QueryRow("SELECT count(*) FROM focused_accounts").Scan(&candidates); err != nil {
			return err
		}
		fmt.Fprintln(os.Stderr, "Indexed accounts matching scope:", candidates)
	}
	if *live {
		for key, templates := range sessions {
			if focused {
				t, ok := templates["SearchByRawQuery"]
				if ok {
					sessions[key] = map[string]template{searchFrom: t}
				} else {
					delete(sessions, key)
				}
			} else {
				if *seedEvery > 0 {
					if t, ok := templates["SearchByRawQuery"]; ok {
						templates[seedSearch] = t
					}
				}
				if *profileEvery > 0 {
					if t, ok := templates["UserByScreenName"]; ok {
						templates[profileLookup] = t
					}
				}
				if err := addRepliesTemplate(templates); err != nil && templates[seedSearch].u == nil &&
					templates["Following"].u == nil && templates["Followers"].u == nil && templates["Follows"].u == nil {
					delete(sessions, key)
					fmt.Fprintln(os.Stderr, "Skipping session:", err)
				}
			}
		}
		if len(sessions) == 0 {
			if focused {
				return errors.New("focused mode needs an authenticated SearchByRawQuery capture")
			}
			return errors.New("no sessions with a usable discovery operation")
		}
		if focused {
			*depth = 0
			if *refresh {
				if _, err := db.Exec(`UPDATE jobs SET cursor='',pages=0,finished=0 WHERE operation=? AND account_key IN (SELECT account_key FROM focused_accounts)`, searchFrom); err != nil {
					return err
				}
			}
		}
		fmt.Fprintf(os.Stderr, "Sessions: %d\n", len(sessions))
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		defer stop()
		if watchDir != "" {
			watchCtx, cancel := context.WithCancel(ctx)
			done := make(chan struct{})
			go func() {
				defer close(done)
				watchHARs(watchCtx, db, watchDir, seenHARs, filepath.Clean(*seeds) == worldSeedFile, initialDepth)
			}()
			defer func() { cancel(); <-done }()
		}

		if *world && *geo {
			ctx, cancel := context.WithCancel(ctx)
			done := make(chan struct{})
			go func() {
				defer close(done)
				geocodeLocations(ctx, db, geoClient)
			}()
			defer func() { cancel(); <-done }()
		}

		if err := run(ctx, db, sessions, *incoming, *world, *depth, *pages, *delay, *seedEvery, *profileEvery, filepath.Clean(*seeds) == worldSeedFile); err != nil && !errors.Is(err, context.Canceled) {
			return err
		}
	}
	for _, table := range []string{"accounts", "tweets", "reply_edges", "follow_edges", "seeds", "frontier", "jobs"} {
		var n int
		if err := db.QueryRow("SELECT count(*) FROM " + table).Scan(&n); err != nil {
			return err
		}
		fmt.Printf("%s\t%d\n", table, n)
	}
	var searchPages int
	if err := db.QueryRow("SELECT coalesce(max(pages),0) FROM seed_search").Scan(&searchPages); err != nil {
		return err
	}
	fmt.Printf("seed_search_pages\t%d\n", searchPages)
	return nil
}

func lockDatabase(f *os.File) error {
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return errors.New("could not obtain exclusive crawler lock for the database")
	}
	return nil
}

type steerRule struct {
	Field    string
	Weight   int
	Contains []string
}

func loadSteer(db *sql.DB, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	var rules []steerRule
	if err := decode(f, &rules); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for i, rule := range rules {
		switch rule.Field {
		case "location", "bio", "name", "handle":
		default:
			return fmt.Errorf("%s: invalid field in rule %d", path, i+1)
		}
		if len(rule.Contains) == 0 {
			return fmt.Errorf("%s: missing patterns in rule %d", path, i+1)
		}
		for j, pattern := range rule.Contains {
			pattern = strings.ToLower(strings.TrimSpace(pattern))
			if pattern == "" {
				return fmt.Errorf("%s: empty pattern in rule %d", path, i+1)
			}
			rule.Contains[j] = pattern
		}
		patterns, err := json.Marshal(rule.Contains)
		if err != nil {
			return err
		}
		if _, err := tx.Exec("INSERT INTO steer_rules VALUES(?,?,?)", rule.Field, rule.Weight, string(patterns)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func addRepliesTemplate(templates map[string]template) error {
	if _, exists := templates["UserRepliesTimeline"]; exists {
		return nil
	}
	session := templates["SearchByRawQuery"]
	if session.u == nil || session.u.Host != "api.x.com" ||
		session.headers.Get("Authorization") == "" || session.headers.Get("Cookie") == "" ||
		session.headers.Get("X-Csrf-Token") == "" {
		return errors.New("need an authenticated api.x.com search or replies capture")
	}
	var spec struct {
		Path      string
		Variables object
	}
	f, err := os.Open("replies-template.json")
	if err != nil {
		return err
	}
	defer f.Close()
	if err := decode(f, &spec); err != nil {
		return err
	}
	templates["UserRepliesTimeline"] = template{
		u:    &url.URL{Scheme: "https", Host: "api.x.com", Path: spec.Path},
		vars: spec.Variables, headers: session.headers.Clone(),
	}
	return nil
}

const qleverWikidata = "https://qlever.dev/api/wikidata"

type place struct {
	id, country, region string
}

var locationAliases = map[string]string{
	"usa": "United States", "u.s.a.": "United States", "uk": "United Kingdom", "u.k.": "United Kingdom",
	"uae": "United Arab Emirates", "hashemite kingdom of jordan": "Jordan",
	"nyc": "New York City", "cdmx": "Ciudad de México",
	"ciudad autónoma de buenos aire": "Buenos Aires", "sao paulo": "São Paulo",
}

var usPostalCodes = strings.Split("AL AK AZ AR CA CO CT DE DC FL GA HI ID IL IN IA KS KY LA ME MD MA MI MN MS MO MT NE NV NH NJ NM NY NC ND OH OK OR PA RI SC SD TN TX UT VT VA WA WV WI WY", " ")

func placeParts(raw string) []string {
	parts := strings.Split(locationSeparators.Replace(raw), ",")
	if len(parts) > 3 {
		return nil
	}
	for i, part := range parts {
		part = strings.Join(strings.Fields(part), " ")
		switch strings.ToLower(part) {
		case "earth", "planet earth", "world", "worldwide", "city of angels", "milky way", "jupiter", "tierra", "africa", "europe", "asia", "internet", "everywhere", "nowhere", "congo", "korea", "america":
			return nil
		}
		if len(part) < 2 || len(part) > 64 || !placeText.MatchString(part) {
			return nil
		}
		if alias := locationAliases[strings.ToLower(part)]; alias != "" {
			part = alias
		}
		if i > 0 && slices.Contains(usPostalCodes, part) {
			part = "state:" + part
		}
		parts[i] = part
	}
	return parts
}

var (
	placeText = regexp.MustCompile(`^[\p{L}\p{M} .’'\-]+$`)
	qid       = regexp.MustCompile(`^Q[1-9][0-9]*$`)
)

func pickPlace(parts []string, matches map[string][]place) (place, string) {
	if len(parts) == 0 {
		return place{}, "ignored"
	}
	if len(parts) == 1 {
		if ambiguousCountryName(parts[0]) {
			return place{}, "ambiguous"
		}
		if country, status := exactCountry(matches[parts[0]]); status != "" {
			return country, status
		}
	}
	var result place
	for _, candidate := range matches[parts[0]] {
		valid := true
		for _, qualifier := range parts[1:] {
			agrees := false
			if strings.HasPrefix(qualifier, "state:") {
				// The city must also have a Wikidata match in the indicated country.
				agrees = candidate.country == "Q30" || (qualifier == "state:CA" && candidate.country == "Q16")
			}
			hints := matches[qualifier]
			if country, status := exactCountry(hints); status == "resolved" && !ambiguousCountryName(qualifier) {
				hints = []place{country}
			}
			for _, hint := range hints {
				if hint.id == candidate.country || hint.id == candidate.region {
					agrees = true
					break
				}
			}
			if !agrees {
				valid = false
				break
			}
		}
		if !valid {
			continue
		}
		if result.id == "" {
			result = candidate
			continue
		}
		if result.country != candidate.country {
			return place{}, "ambiguous"
		}
		if result.id != candidate.id {
			// The candidates agree on the country, but their local identities differ.
			result.id = result.country
			result.region = ""
		}
		// A place can have several administrative parents in Wikidata.
		if result.region != candidate.region {
			result.region = ""
		}
	}
	if result.id == "" {
		return place{}, "unresolved"
	}
	return result, "resolved"
}

func exactCountry(matches []place) (place, string) {
	var country place
	for _, candidate := range matches {
		if candidate.id != candidate.country {
			continue
		}
		if country.id != "" && country.id != candidate.id {
			return place{}, "ambiguous"
		}
		country = candidate
	}
	if country.id != "" {
		return country, "resolved"
	}
	return place{}, ""
}

const maxGeoBatch = 48

type qleverGateway struct {
	status     int
	retryUntil time.Time
}

func (e qleverGateway) Error() string {
	return fmt.Sprintf("QLever returned HTTP %d", e.status)
}

type geoBackoff struct {
	batch int
	wait  time.Duration
}

func (b *geoBackoff) next(err error, now time.Time) time.Duration {
	if err == nil {
		b.batch = min(maxGeoBatch, b.batch+8)
		b.wait = 0
		return time.Minute
	}
	var throttle qleverThrottle
	if errors.As(err, &throttle) {
		return max(time.Minute, throttle.until.Sub(now))
	}
	var gateway qleverGateway
	var network net.Error
	if errors.As(err, &gateway) || (errors.As(err, &network) && network.Timeout()) {
		b.batch = max(8, b.batch/2)
		b.wait = min(5*time.Minute, max(time.Minute, 2*b.wait))
		return max(b.wait, gateway.retryUntil.Sub(now))
	}
	return time.Minute
}

func geocodeLocations(ctx context.Context, db *sql.DB, client *http.Client) {
	backoff := geoBackoff{batch: maxGeoBatch}
	var nextOnline time.Time
	for ctx.Err() == nil {
		if _, err := localGeocode(ctx, db); err != nil && ctx.Err() == nil {
			fmt.Fprintln(os.Stderr, "Local location lookup:", err)
		}
		if !time.Now().Before(nextOnline) {
			_, err := geocodeBatch(ctx, db, client, qleverWikidata, backoff.batch)
			now := time.Now()
			nextOnline = now.Add(backoff.next(err, now))
			if err != nil && ctx.Err() == nil {
				fmt.Fprintf(os.Stderr, "Location lookup: %v. Next QLever attempt at %s (up to %d locations).\n",
					err, nextOnline.Format(time.RFC3339), backoff.batch)
			}
		}
		if pause(ctx, time.Minute) != nil {
			return
		}
	}
}

type qleverThrottle struct{ until time.Time }

func (t qleverThrottle) Error() string {
	return "QLever rate limit until " + t.until.Format(time.RFC3339)
}

func lookupPlaces(ctx context.Context, client *http.Client, endpoint string, names map[string]bool) (map[string][]place, error) {
	matches := make(map[string][]place)
	if len(names) == 0 {
		return matches, nil
	}
	var values strings.Builder
	for name := range names {
		if strings.HasPrefix(name, "state:") {
			continue
		}
		for _, lang := range []string{"en", "es", "fr", "pt", "de", "it", "pl", "tr", "ru", "uk", "ar", "hi", "bn", "ja", "ko", "zh", "id"} {
			fmt.Fprintf(&values, "(%s %s@%s)\n", strconv.Quote(name), strconv.Quote(name), lang)
			if titled := titleLocation(name); titled != name {
				fmt.Fprintf(&values, "(%s %s@%s)\n", strconv.Quote(name), strconv.Quote(titled), lang)
			}
		}
	}
	query := `PREFIX wd: <http://www.wikidata.org/entity/>
PREFIX wdt: <http://www.wikidata.org/prop/direct/>
PREFIX rdfs: <http://www.w3.org/2000/01/rdf-schema#>
SELECT DISTINCT ?name ?place ?country ?region WHERE {
 VALUES (?name ?label) {` + values.String() + `}
 ?place rdfs:label ?label .
 { ?place wdt:P297 ?iso . BIND(?place AS ?country) }
 UNION
 { ?place wdt:P625 ?coordinate ; wdt:P17 ?country .
   ?country wdt:P297 ?iso .
   VALUES ?geographicType { wd:Q486972 wd:Q56061 }
   ?place wdt:P31/wdt:P279* ?geographicType .
   OPTIONAL { ?place wdt:P131 ?region . } }
}`
	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, strings.NewReader(query))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/sparql-query")
	req.Header.Set("Accept", "application/sparql-results+json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusTooManyRequests {
		return nil, qleverThrottle{cooldownUntil(resp.Header, time.Now())}
	}
	if resp.StatusCode >= 500 && resp.StatusCode <= 599 {
		failure := qleverGateway{status: resp.StatusCode}
		if resp.Header.Get("Retry-After") != "" {
			failure.retryUntil = cooldownUntil(resp.Header, time.Now())
		}
		return nil, failure
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("QLever returned HTTP %d", resp.StatusCode)
	}
	var data struct {
		Results struct {
			Bindings []map[string]struct{ Value string }
		}
	}
	if err := decode(io.LimitReader(resp.Body, 8<<20), &data); err != nil {
		return nil, err
	}
	if data.Results.Bindings == nil {
		return nil, errors.New("QLever returned no SPARQL bindings array")
	}
	for _, row := range data.Results.Bindings {
		entity := func(key string) string {
			id, ok := strings.CutPrefix(row[key].Value, "http://www.wikidata.org/entity/")
			if ok && qid.MatchString(id) {
				return id
			}
			return ""
		}
		name := row["name"].Value
		p := place{entity("place"), entity("country"), entity("region")}
		if names[name] && p.id != "" && p.country != "" {
			matches[name] = append(matches[name], p)
		}
	}
	return matches, nil
}

func geocodeBatch(ctx context.Context, db *sql.DB, client *http.Client, endpoint string, limit int) (int, error) {
	rows, err := db.QueryContext(ctx, `
	 SELECT `+locationKeySQL+`,min(trim(a.location))
	 FROM accounts a
	 LEFT JOIN location_countries g ON g.location=`+locationKeySQL+`
	 WHERE a.protected=0 AND trim(a.location)<>'' AND
	  (g.location IS NULL OR (g.status IN ('unresolved','ambiguous') AND g.checked<unixepoch()-2592000))
	 GROUP BY `+locationKeySQL+`
	 ORDER BY max(EXISTS (SELECT 1 FROM frontier f WHERE f.account_key=a.id
	  AND NOT EXISTS (SELECT 1 FROM jobs j WHERE j.account_key=a.id AND j.operation='UserRepliesTimeline' AND j.pages>0))) DESC,
	  count(*) DESC,`+locationKeySQL+` LIMIT ?`, limit)
	if err != nil {
		return 0, err
	}
	locations := make(map[string][]string)
	names := make(map[string]bool)
	for rows.Next() {
		var key, raw string
		if err := rows.Scan(&key, &raw); err != nil {
			rows.Close()
			return 0, err
		}
		parts := placeParts(raw)
		locations[key] = parts
		for _, name := range parts {
			names[name] = true
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, err
	}
	rows.Close()
	if len(locations) == 0 {
		return 0, nil
	}
	matches, err := lookupPlaces(ctx, client, endpoint, names)
	if err != nil {
		return 0, err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	for key, parts := range locations {
		p, status := pickPlace(parts, matches)
		var country any
		if status == "resolved" {
			id, err := strconv.ParseInt(strings.TrimPrefix(p.country, "Q"), 10, 64)
			if err != nil {
				return 0, err
			}
			country = id
		}
		if _, err := tx.Exec(`INSERT OR REPLACE INTO location_countries VALUES (?,?,?,unixepoch())`, key, country, status); err != nil {
			return 0, err
		}
	}
	return len(locations), tx.Commit()
}

func migrateGeography(db *sql.DB) error {
	var exists bool
	if err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM sqlite_schema WHERE type='table' AND name='geography')").Scan(&exists); err != nil || !exists {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`
	 INSERT OR IGNORE INTO location_countries
	 SELECT location,CASE WHEN status='resolved' AND country GLOB 'Q[1-9]*'
	  THEN CAST(substr(country,2) AS INTEGER) END,status,checked FROM geography;
	 DROP TABLE geography;
	`); err != nil {
		return err
	}
	return tx.Commit()
}

func setPlaceScope(db *sql.DB, country, area string) error {
	var countryID any
	if country != "" {
		id, err := strconv.ParseInt(strings.TrimPrefix(strings.ToUpper(strings.TrimSpace(country)), "Q"), 10, 64)
		if err != nil || id <= 0 {
			return errors.New("-country requires a Wikidata country Q-ID such as Q142")
		}
		countryID = id
	}
	_, err := db.Exec("INSERT INTO place_scope VALUES (?,?)", countryID, strings.ToLower(strings.TrimSpace(area)))
	return err
}

//go:embed country-reference.tsv
var countryReference string

var referenceNames, referenceCodes = loadCountryReference(countryReference)

func loadCountryReference(data string) (map[string]int64, map[string]int64) {
	names, codes := make(map[string]int64), make(map[string]int64)
	for _, line := range strings.Split(data, "\n") {
		row := strings.Split(line, "\t")
		if len(row) < 3 {
			continue
		}
		id, err := strconv.ParseInt(strings.TrimPrefix(row[1], "Q"), 10, 64)
		if err != nil || id <= 0 {
			continue
		}
		codes[row[0]] = id
		for _, name := range row[2:] {
			key := strings.ToLower(strings.Join(strings.Fields(name), " "))
			if key == "" {
				continue
			}
			if previous, ok := names[key]; ok && previous != id {
				names[key] = 0
			} else {
				names[key] = id
			}
		}
	}
	return names, codes
}

var (
	locationSeparators = strings.NewReplacer(" - ", ",", " – ", ",", " — ", ",", "- ", ",", "，", ",", "،", ",", "·", ",", "•", ",")
	countryFlag        = regexp.MustCompile("[\\x{1F1E6}-\\x{1F1FF}]{2}")
	nonPlaces          = strings.Fields("africa america art asia congo earth europe everywhere global here home internet jupiter korea lost mars moon nowhere saturn she somewhere tierra universe world worldwide")
	localAliases       = map[string]int64{
		"us": 30, "u.s.": 30, "usa": 30, "u.s.a.": 30, "uk": 145, "u.k.": 145,
		"the netherlands": 55, "england": 145, "scotland": 145, "wales": 145, "united kingdom": 145,
		"uae": 878, "u.a.e.": 878, "brasil": 155, "norge": 20, "österreich": 40,
		"日本": 17, "ישראל": 801, "ksa": 851, "k.s.a.": 851, "kingdom of saudi arabia": 851, "hashemite kingdom of jordan": 810, "المملكة الأردنية الهاشمية": 810,
		"東京": 17, "nairobi kenya": 114, "ciudad autónoma de buenos aire": 414, "ciudad autónoma de buenos aires": 414,
	}
)

// These defaults apply to the complete label. A qualified homonym continues
// through the ordinary country and place checks.
var prominentPlaces = map[string]int64{
	"abuja": 1033, "asunción": 733, "asuncion": 733,
	"bangkok": 869, "belo horizonte": 155,
	"dubai": 878, "johannesburg": 258, "kuala lumpur": 833,
	"lagos": 1033, "nairobi": 114, "new delhi": 668, "riyadh": 851,
	"niger, nigeria": 1033, "puerto rico, usa": 1183,
	"london": 145, "madrid": 29, "new york": 30, "paris": 142, "toronto": 16,
}

func titleLocation(s string) string {
	words := strings.Fields(strings.ToLower(s))
	for i, word := range words {
		runes := []rune(word)
		runes[0] = unicode.ToTitle(runes[0])
		words[i] = string(runes)
	}
	return strings.Join(words, " ")
}

func ambiguousCountryName(name string) bool {
	switch strings.ToLower(name) {
	case "caba", "georgia", "granada", "jersey", "rj":
		return true
	}
	return false
}

func countryName(raw string) int64 {
	key := strings.ToLower(strings.Join(strings.Fields(raw), " "))
	if ambiguousCountryName(key) || slices.Contains(nonPlaces, key) {
		return 0
	}
	if id := localAliases[key]; id != 0 {
		return id
	}
	return referenceNames[key]
}

func localCountry(raw string) (int64, string) {
	var flags []int64
	raw = strings.Trim(strings.TrimSpace(raw), "©® ")
	text := countryFlag.ReplaceAllStringFunc(raw, func(flag string) string {
		var code strings.Builder
		for _, r := range flag {
			code.WriteRune('A' + r - 0x1f1e6)
		}
		if id := referenceCodes[code.String()]; id != 0 {
			flags = append(flags, id)
		}
		return " "
	})
	text = strings.TrimSpace(text)
	key := strings.ToLower(strings.Join(strings.Fields(text), " "))
	switch key {
	case "caba":
		if text == "Caba" {
			return 0, "ambiguous"
		}
	case "rj":
		return 0, "ambiguous"
	case "planet earth", "city of angels", "the internet", "north america", "south america", "milky way", "gotham", "gotham city", "hell", "places", "decimal":
		return 0, "ignored"
	}
	if slices.Contains(nonPlaces, key) {
		return 0, "ignored"
	}
	if key == "" && len(flags) > 0 {
		// A flag can express identity or solidarity rather than where someone is based.
		return 0, "flag_hint"
	}
	id := countryName(text)
	if id == 0 {
		id = prominentPlaces[key]
	}
	if key == "caba" {
		id = 414
	}
	parts := strings.Split(locationSeparators.Replace(text), ",")
	if id == 0 && len(parts) > 1 && len(parts) <= 4 {
		// A country named explicitly at the end counts even when the city spelling
		// is absent from Wikidata. Require a place-like prefix and no conflicting country.
		if last := strings.TrimSpace(parts[len(parts)-1]); placeText.MatchString(last) {
			id = countryName(last)
			if id != 0 {
				for _, part := range parts[:len(parts)-1] {
					part = strings.TrimSpace(part)
					if !placeText.MatchString(part) || len(part) > 64 || slices.Contains(nonPlaces, strings.ToLower(part)) {
						return 0, ""
					}
					if other := countryName(part); other != 0 && other != id {
						return 0, "ambiguous"
					}
				}
			}
		}
	}
	if id == 0 {
		return 0, ""
	}
	for _, flag := range flags {
		if flag != id {
			return 0, "ambiguous"
		}
	}
	return id, "resolved"
}

func localGeocode(ctx context.Context, db *sql.DB) (int, error) {
	rows, err := db.QueryContext(ctx, `
	 SELECT `+locationKeySQL+`,min(trim(a.location)),g.country_qid,coalesce(g.status,'')
	 FROM accounts a LEFT JOIN location_countries g ON g.location=`+locationKeySQL+`
	 WHERE a.protected=0 AND trim(a.location)<>''
	 GROUP BY `+locationKeySQL+``)
	if err != nil {
		return 0, err
	}
	type change struct {
		key, status string
		id          int64
	}
	var changes []change
	for rows.Next() {
		var key, raw, status string
		var previous sql.NullInt64
		if err := rows.Scan(&key, &raw, &previous, &status); err != nil {
			rows.Close()
			return 0, err
		}
		id, next := localCountry(raw)
		if next == "" || (status == next && previous.Int64 == id) {
			continue
		}
		changes = append(changes, change{key, next, id})
	}
	err = rows.Err()
	rows.Close()
	if err != nil || len(changes) == 0 {
		return 0, err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	for _, c := range changes {
		var qid any
		if c.id != 0 {
			qid = c.id
		}
		if _, err := tx.Exec(`INSERT OR REPLACE INTO location_countries VALUES(?,?,?,unixepoch())`, c.key, qid, c.status); err != nil {
			return 0, err
		}
	}
	return len(changes), tx.Commit()
}

const worldSeedFile = "world-seeds.txt"

func findHARs(dir string) (paths []string, err error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if !e.IsDir() && strings.EqualFold(filepath.Ext(e.Name()), ".har") {
			paths = append(paths, filepath.Join(dir, e.Name()))
		}
	}
	return paths, nil
}

type harStamp struct {
	size     int64
	modified time.Time
}

func stampHAR(path string) (harStamp, error) {
	st, err := os.Stat(path)
	if err != nil {
		return harStamp{}, err
	}
	return harStamp{st.Size(), st.ModTime()}, nil
}

func mergeWorldSeeds(handles []string) (int, error) {
	return mergeSeedRoster(worldSeedFile, handles)
}

func mergeSeedRoster(path string, handles []string) (int, error) {
	if len(handles) == 0 {
		return 0, nil
	}
	lock, err := os.OpenFile(path+".lock", os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return 0, err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return 0, err
	}
	return appendSeedFile(path, handles)
}

func appendSeedFile(path string, handles []string) (int, error) {
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return 0, err
	}
	seen := make(map[string]bool)
	for _, handle := range strings.Fields(string(data)) {
		seen[strings.ToLower(strings.TrimPrefix(handle, "@"))] = true
	}
	var added []string
	for _, handle := range handles {
		handle = strings.ToLower(handle)
		if !seen[handle] && handlePattern.MatchString(handle) {
			seen[handle] = true
			added = append(added, handle)
		}
	}
	if len(added) == 0 {
		return 0, nil
	}
	sort.Strings(added)
	f, err := os.CreateTemp(filepath.Dir(path), ".world-seeds-*")
	if err != nil {
		return 0, err
	}
	defer os.Remove(f.Name())
	mode := os.FileMode(0o644)
	if st, err := os.Stat(path); err == nil {
		mode = st.Mode().Perm()
	}
	if err := f.Chmod(mode); err != nil {
		f.Close()
		return 0, err
	}
	prefix := strings.TrimRight(string(data), "\r\n")
	if prefix != "" {
		prefix += "\n"
	}
	if _, err := fmt.Fprintln(f, prefix+strings.Join(added, "\n")); err != nil {
		f.Close()
		return 0, err
	}
	if err := f.Close(); err != nil {
		return 0, err
	}
	if err := os.Rename(f.Name(), path); err != nil {
		return 0, err
	}
	return len(added), nil
}

func insertSeeds(tx writer, handles []string) error {
	for _, handle := range handles {
		if _, err := tx.Exec("INSERT OR IGNORE INTO seeds VALUES(?)", handle); err != nil {
			return err
		}
	}
	return nil
}

func enqueueHARSeeds(db *sql.DB, handles []string, depth int) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := insertSeeds(tx, handles); err != nil {
		return err
	}

	var deepest int
	if err := tx.QueryRow("SELECT coalesce(max(depth),0) FROM frontier").Scan(&deepest); err != nil {
		return err
	}
	if err := expand(tx, max(depth, deepest)); err != nil {
		return err
	}
	return tx.Commit()
}

func watchHARs(ctx context.Context, db *sql.DB, dir string, seen map[string]harStamp, useWorldSeeds bool, depth int) {
	for pause(ctx, 30*time.Second) == nil {
		paths, err := findHARs(dir)
		if err != nil {
			fmt.Fprintln(os.Stderr, "HAR directory:", err)
			continue
		}
		for _, path := range paths {
			if ctx.Err() != nil {
				return
			}
			stamp, err := stampHAR(path)
			if err != nil || stamp == seen[path] {
				continue
			}
			stats, handles, err := importHAR(ctx, db, path, make(map[string]map[string]template))
			if err == nil {
				var added int
				added, err = mergeWorldSeeds(handles)
				if err == nil && useWorldSeeds && len(handles) > 0 {
					err = enqueueHARSeeds(db, handles, depth)
				}
				if err == nil {
					seen[path] = stamp
					fmt.Fprintln(os.Stderr, filepath.Base(path), stats, "new world seeds:", added)
				}
			}
			if err != nil {
				fmt.Fprintln(os.Stderr, filepath.Base(path), "HAR import will retry:", err)
			}
		}
	}
}
