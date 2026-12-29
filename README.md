# xcrawl

This is my local index of public accounts and conversations on X. I use it to find people in places I have heard less from and to follow what they are saying about particular events. The graph helps me find conversations and build a sample for closer reading. It cannot tell me by itself how common a view is among everyone in a country.

## Running it

From this directory, with Go 1.23 or newer, CGO and a C compiler:

```sh
go run main.go
go run main.go -live
```

The first command imports the captures and prepares the queue without making requests to X. The second does that and then starts or resumes collection. On a Mac, use `caffeinate -i go run main.go -live` for an overnight run. Stop it with Ctrl-C. The database keeps completed pages, cursors and the current X cooldown. There is no total request cap.

The crawler reads the `.har` files directly in `~/data`. Use `-data /path/to/captures` for another directory. Repeating `-har PATH` selects specific files in place of scanning the directory. The default database is `world.sqlite`. Use `-db PATH` for a different one, and `-json PATH` to import an earlier tweet or profile export.

## What it follows

The starting roster is `world-seeds.txt`, a fixed list drawn from public authors in the original capture. `-seeds PATH` selects a different roster of handles, one per line. This rebuilds the frontier from those seeds while retaining the account index, posts, connections and jobs already saved.

A replies page supplies the target account's posts and some surrounding conversation. The crawler records accounts and directed reply links as it finds them. Follow-list entries can add accounts and directed follow links before any tweet is fetched from those accounts. Partial records are merged by numeric account ID when more details arrive. Accounts with handles can be queued for replies, and accounts whose profiles are marked protected are excluded from the live queue.

Live replies use `UserRepliesTimeline`. The original world capture contained authenticated search requests, so `replies-template.json` supplies the missing replies operation path and variables for the same X host. A fresh authenticated replies capture is the first thing to try if X changes the operation or rejects the old session. Follow lists need authenticated captures of the corresponding `Following`, `Follows` or `Followers` operation. If the terminal lists only `UserRepliesTimeline`, the run is collecting reply links and has no live follow-list operation enabled. Add `-incoming` to try collecting publicly indexed incoming replies through the captured search operation.

## Looking for posts in a particular place

```sh
go run main.go -country Q142
go run main.go -live -country Q142
go run main.go -live -country Q142 -area Paris
```

The first command shows how many indexed public accounts match France without making a request to X. The second runs a recent-post search for each matching handle using X's recorded `SearchByRawQuery` operation with `from:HANDLE`. `-area` matches text in the supplied profile location. It can be used alone or together with `-country`, in which case both must match. This starts with the whole local index, including accounts outside the current crawl frontier. It can pick up further accounts as their profiles arrive or get a country match. Searching by profile location this way depends on who is already in the index and what their profiles say.

Focused searches use the same database and rate-limit handling as the world crawl. They default to one page per author. Increase `-pages` to continue through saved cursors, or use `-refresh` with a live focused search to restart those authors from their first pages. The ordinary crawl keeps its own page state. Once a focused search has fetched a matching author, that account also becomes a starting point for discovery through any links we collect.

I want to use each response nose to tail, as at St John. A profile or follow-list response can contain posts worth keeping. A tweet search can turn up authors, people they reply to and bits of profile information. We keep what comes back, link it by ID and fill in gaps when another response supplies more. A sparse record can sit in the index until we have a reason to fetch it again.

## How the queue chooses

<img width="600" height="362" alt="Weirdness-first graph search algorithm." src="https://github.com/user-attachments/assets/f3719877-c2d3-4552-94f1-30d4e2cde700" />

The default world crawl starts with the seeds and accounts one hop away. It widens by a hop when there are no ready jobs within the current depth, no jobs in flight, and another layer of the graph is reachable. Use `-depth N` for a fixed maximum distance. The default in world mode is one page per account per operation. Use `-pages N` to collect more. If there is no ready work and the graph cannot widen, the program waits a minute and checks again.

Among eligible accounts with a resolved country, the queue goes first to the country with the fewest accounts already fetched, then to the least-sampled supplied location. Several operations on the same account count once. An account found incidentally on somebody else's replies page enlarges the index. It only counts towards queue coverage when a job for that account has saved a page. Profiles with a location but no resolved country come after resolved profiles. Blank locations come last.

Once geographic priority is tied, optional steering rules apply, followed by depth and pages already fetched. Use `-steer PATH` repeatedly to layer JSON rules. Each rule has a `field` of `location`, `bio`, `name` or `handle`, an integer `weight` and a `contains` array of substrings. Matching weights add together. `-no-steer` ignores those files. `-world=false` turns off geographic priority.

## Places

The original profile text stays in `accounts.location`. During a live world crawl, a separate worker sends up to 32 distinct place strings per batch to the Wikidata QLever endpoint. It takes the more common unchecked strings first. It expands common aliases such as USA, checks qualifiers such as the country in Paris, France, and can use a US postal suffix when Wikidata also returns a matching US place. The cache leaves cases unresolved when evidence points to different countries. A declared place is a clue to where the account is based.

The cache is `location_countries`. It is keyed by the profile string after SQLite trimming and lowercasing, and stores the numeric part of the Wikidata country ID. France is `142`, as in `Q142`. A missing cache row means the string is unchecked. Cache statuses include `resolved`, `ambiguous`, `unresolved` and `ignored`. Some cached results predate stricter rules, so check odd labels before using them in analysis.

Use `-geo=false` to turn off the background lookup while still using cached results. Run `go run main.go -geo-batches 2` to check up to two batches without crawling X. QLever receives place strings through a separate client. It has its own rate-limit wait and never receives the X session headers.

## Sessions and pacing

Keep HARs private. The crawler reads X session headers into memory and groups captures with the same login together. Each usable session gets a worker. Workers share the queue and claim different jobs, with one request at a time per worker and a ten-second pause after each request by default.

When X returns 429 or signals that the current allowance is exhausted, new requests wait for the later of the retry or reset time X supplies. The fallback is five minutes. The cooldown is shared and saved in SQLite. Requests already in flight can finish. Other failed jobs are deferred for five minutes so the queue can move on. A session rejected with HTTP 401 or 403 waits five minutes before its next attempt. In the first observed cycle, one session saved 50 pages before the five-minute wait. At ten seconds per request, that works out to roughly 225 pages an hour before response time, if that cycle repeats.

## Looking at what we have

The exporters read `world.sqlite` by default and write CSV to stdout. Either accepts another database path as its first argument. The users export includes the original location, bio, Wikidata country ID and lookup status. The tweets export includes author details, reply and conversation identifiers, and timestamps in UTC. Import the ID columns as text in a spreadsheet to preserve every digit.

```sh
./export-users.py > users.csv
./export-tweets.py > tweets.csv
sqlite3 -header -column world.sqlite 'SELECT operation, count(*) AS accounts, sum(pages) AS pages FROM jobs GROUP BY operation;'
```

This query shows the distinction between profiles present in the index and those whose pages have actually been fetched. It gives Wikidata IDs without the leading Q.

```sql
SELECT c.country_qid, count(*) AS indexed,
       sum(EXISTS (SELECT 1 FROM jobs j WHERE j.account_key = a.id AND j.pages > 0)) AS fetched
FROM accounts a
JOIN location_countries c ON c.location = lower(trim(a.location))
WHERE c.country_qid IS NOT NULL
GROUP BY c.country_qid
ORDER BY fetched, indexed DESC;
```

SQLite stores profiles and tweets once by ID. The reply and follow graphs, sightings, frontier and jobs are stored separately. WAL lets the exporters read committed data while the crawler runs. To reclaim disk space after deleting data, stop the crawler and run `sqlite3 world.sqlite 'VACUUM;'`.
