# xcrawl

This is my local index of public accounts and conversations on X. I use it to find people in places I have heard less from and to follow what they are saying about particular events. The graph helps me find conversations and build a sample for closer reading. It cannot tell me by itself how common a view is among everyone in a country.

## What is in the index so far

**Snapshot at 23:42 UTC on 29 December 2026.** The database contains **3,766 accounts**, **8,469 distinct posts** and **6,000 directional reply records**. Of the accounts, **1,959** give a location, **2,756** have a bio, and **867** have usable country matches across **51 countries**. We have fetched accounts in **37** of those countries. These numbers describe what is in the database at this point in the crawl.

### Posts, connections and crawl progress

The post cache contains work by **3,194 different authors**, including people encountered through someone else's timeline. **3,559 posts** have timestamps in the 24 hours before this snapshot. Stored timestamps run from 27 February 2016 to 29 December 2026, and 14 posts have no usable timestamp. The most frequent stored language codes are en 3,155, es 1,827, pt 734, fr 452, ja 449, ar 298, tr 241. 148 posts have no identified language in the archive, and 433 have service-specific codes omitted from the language summaries.

The crawl has saved **200 pages** for **200 distinct account keys**. Of those, **133** were reached beyond the starting roster and are still in the frontier. The frontier contains **1,418 entries**, including **1,046 beyond depth zero**. Saved live operations so far: `UserRepliesTimeline` (200 pages). There are **0 follow links** in the database. The replies archive includes **394 posts connecting profiles with different resolved countries**, across **159 directional country pairs**.

The import and crawl have left the following sightings: `live:UserRepliesTimeline` (8,118), `har:SearchByRawQuery` (393), `har:TweetResultByRestId` (1). A sighting records that an operation returned a particular tweet. The same tweet can appear under more than one operation, so the sighting counts do not add up to the number of distinct posts.

### Country snapshot

Of the accounts with locations, 867 have a usable resolved label, 117 have an ambiguous match, 421 have no match under the current rules, 227 have strings the resolver skipped and 317 have no cached lookup. This snapshot omits 10 accounts with dubious cached labels such as “World” or “Universe”. An unknown country can still have a useful place in the original profile.

The examples below are profile strings, with account counts for each string. They describe where people say they are. Different spellings can still appear separately. **Fetched** counts accounts with at least one saved job page. **Posts** includes replies and other posts collected incidentally. **Main languages** shows up to two stored post-language codes and their counts for those authors. These are languages used in the cached posts, not a classification of the people.

| Country | Indexed | Fetched | Posts | Main languages | Common supplied locations |
|---|---:|---:|---:|---|---|
| United States (Q30) | 188 | 17 | 625 | en 492, es 37 | Washington, DC (11), Florida, USA (9), California, USA (7) |
| Kenya (Q114) | 84 | 12 | 365 | en 209, in 48 | Nairobi, Kenya (48), Nairobi (5), Eldoret, Kenya (3) |
| Brazil (Q155) | 77 | 16 | 418 | pt 356, es 14 | Rio de Janeiro, Brasil (10), São Paulo, Brasil (8), Sao Paulo, Brazil (5) |
| South Africa (Q258) | 73 | 10 | 306 | en 184, in 26 | Johannesburg, South Africa (17), Pretoria, South Africa (8), Durban, South Africa (5) |
| France (Q142) | 41 | 12 | 327 | fr 261, en 28 | Paris, France (12), Marseille, France (2), Arras, France (1) |
| Canada (Q16) | 39 | 13 | 317 | en 250, fr 22 | Toronto, Ontario (10), Ontario, Canada (3), Montréal, Québec (2) |
| Nigeria (Q1033) | 39 | 10 | 309 | en 241, zxx 8 | Lagos, Nigeria (8), Ibadan, Nigeria (4), Abuja, Nigeria (3) |
| Spain (Q29) | 38 | 14 | 362 | es 278, ca 5 | Barcelona, España (7), Barcelona, Cataluña (3), Barcelona, Spain (3) |
| Mexico (Q96) | 35 | 12 | 337 | es 243, pt 27 | CDMX (2), Ciudad de México (2), Distrito Federal, México (2) |
| Argentina (Q414) | 34 | 10 | 253 | es 231, en 3 | Buenos Aires, Argentina (8), Córdoba, Argentina (5), La Plata, Argentina (3) |
| India (Q668) | 27 | 7 | 184 | en 108, hi 25 | Bengaluru, India (4), Kolkata, India (3), bangalore (2) |
| Paraguay (Q733) | 24 | 5 | 142 | es 134, pt 1 | Asuncion, Paraguay (8), Asunción, Paraguay (4), Central, Paraguay (2) |
| United Kingdom (Q145) | 18 | 3 | 82 | en 73, tl 1 | London, England (5), Aberdeenshire, Scotland (1), Cambridgeshire, UK (1) |
| Colombia (Q739) | 16 | 2 | 57 | es 50, en 4 | Barranquilla, Colombia (4), Cartagena, Colombia (2), Medellín, Colombia (2) |
| Japan (Q17) | 16 | 10 | 234 | ja 229, es 1 | tokyo (3), 愛知県 (3), Hokkaidō, Japan (1) |
| Turkey (Q43) | 14 | 6 | 105 | tr 88, en 9 | İstanbul, Türkiye (9), Ankara (1), Eskişehir, Türkiye (1) |
| Jordan (Q810) | 12 | 5 | 120 | ar 108, en 5 | Ajlun (2), Amman (2), Irbid (1) |
| Poland (Q36) | 10 | 4 | 91 | tr 48, pl 21 | Gdansk, Poland (1), Gorzów Wielkopolski, Polska (1), Jastrzębie-Zdrój, Polska (1) |
| Australia (Q408) | 7 | 4 | 97 | en 91, zxx 3 | Canberra, Australia (1), Fairy Hill, New South Wales (1), Melbourne, Victoria (1) |
| Botswana (Q963) | 6 | 0 | 9 | en 3, pl 1 | Gaborone (2) |
| Ghana (Q117) | 5 | 1 | 27 | en 24, et 1 | Accra, Ghana (3), Ho, Ghana (1) |
| Germany (Q183) | 4 | 2 | 58 | en 39, nl 8 | Berlin, Germany (1), Frankfurt am Main, Deutschland (1), Hofheim am Taunus (1) |
| Uganda (Q1036) | 4 | 1 | 24 | en 19, hi 1 | Kampala, Uganda (4) |
| Yemen (Q805) | 4 | 2 | 49 | ar 46, en 1 | Country label only |
| Dominican Republic (Q786) | 3 | 1 | 23 | es 19, fr 1 | Country label only |
| Israel (Q801) | 3 | 1 | 23 | en 23 | Country label only |
| Maldives (Q826) | 3 | 1 | 23 | en 15, in 1 | Country label only |
| United Arab Emirates (Q878) | 3 | 0 | 4 | en 2, tr 1 | Dubai, United Arab Emirates (3) |
| Uruguay (Q77) | 3 | 1 | 44 | es 29, zxx 7 | Montevideo, Uruguay (1) |
| Venezuela (Q717) | 3 | 2 | 53 | es 50 | Country label only |
| Belgium (Q31) | 2 | 0 | 3 | en 1, fr 1 | Country label only |
| Chile (Q298) | 2 | 0 | 4 | es 4 | Puerto Montt (1), Quillota, Chile (1) |
| China (Q148) | 2 | 1 | 23 | pt 21, eu 1 | Country label only |
| Cuba (Q241) | 2 | 1 | 52 | es 50 | Country label only |
| Ecuador (Q736) | 2 | 1 | 22 | es 19, en 1 | Quito, Ecuador (1) |
| Egypt (Q79) | 2 | 0 | 2 | fr 1, ar 1 | Dahab, Égypte (1) |
| El Salvador (Q792) | 2 | 1 | 22 | es 14, en 3 | Country label only |
| Greece (Q41) | 2 | 1 | 23 | el 19, en 4 | Pallini, Greece (1) |
| Namibia (Q1030) | 2 | 0 | 2 | en 2 | Country label only |
| Panama (Q804) | 2 | 0 | 3 | es 2, in 1 | Country label only |
| Qatar (Q846) | 2 | 2 | 80 | en 42, ar 18 | Doha, Qatar (2) |
| Sweden (Q34) | 2 | 1 | 39 | en 34, zxx 4 | Gothenburg, Sweden (1), Stockholm, Sweden (1) |
| Switzerland (Q39) | 2 | 0 | 2 | en 2 | Geneva, Switzerland (2) |
| Italy (Q38) | 1 | 0 | 1 | en 1 | Country label only |
| Kuwait (Q817) | 1 | 0 | 3 | ar 2, en 1 | Country label only |
| Madagascar (Q1019) | 1 | 0 | 1 | es 1 | Antananarivo (1) |
| Malaysia (Q833) | 1 | 0 | 1 | es 1 | Kuala Lumpur, Malasia (1) |
| Portugal (Q45) | 1 | 1 | 22 | en 22 | Lisbon, Portugal (1) |
| Russia (Q159) | 1 | 1 | 22 | pt 19, ru 1 | Moscovo, Rússia (1) |
| Thailand (Q869) | 1 | 0 | 1 | en 1 | Phuket, Thailand (1) |
| Zimbabwe (Q954) | 1 | 0 | 1 | en 1 | Bulawayo, Zimbabwe (1) |

The [country inventory query](#country-inventory) reads the live database. The figures above are held at the stated time so we have a record of what the crawl had accomplished.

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

### Country inventory

The country inventory counts three different things. **Indexed** means we have an account record with a resolved profile country. **Fetched** means at least one of that account's own jobs has saved a page. **Posts in cache** counts posts by the indexed accounts, including posts found in other people's conversations. A place example is what someone wrote in their profile, not a verified residence. A country can have posts in the cache and no fetched accounts, which is a useful sign that we have discovery leads there.

The query below gives the Wikidata country IDs, these three counts and the three most common supplied location strings per country. The small exclusion list records dubious cached matches noticed in review. It affects the report rather than altering the profile data. Check unusual labels and single-account countries before using the results.

```sql
WITH mapped AS (
  SELECT a.id, trim(a.location) AS location, c.country_qid,
         EXISTS (SELECT 1 FROM jobs j WHERE j.account_key = a.id AND j.pages > 0) AS fetched
  FROM accounts a
  JOIN location_countries c ON c.location = lower(trim(a.location))
  WHERE c.country_qid IS NOT NULL
    AND c.location NOT IN ('world', 'universe', 'decimal', 'places')
), totals AS (
  SELECT country_qid, count(*) AS indexed, sum(fetched) AS fetched,
         sum((SELECT count(*) FROM tweets t WHERE t.author_id = mapped.id)) AS posts
  FROM mapped GROUP BY country_qid
), locations AS (
  SELECT country_qid, min(location) AS location, count(*) AS n,
         row_number() OVER (PARTITION BY country_qid ORDER BY count(*) DESC, lower(location)) AS rank
  FROM mapped GROUP BY country_qid, lower(location)
)
SELECT country_qid, indexed, fetched, posts,
       (SELECT group_concat(location, ' · ' ORDER BY rank)
        FROM locations l WHERE l.country_qid = totals.country_qid AND rank <= 3) AS examples
FROM totals ORDER BY indexed DESC, country_qid;
```

SQLite stores profiles and tweets once by ID. The reply and follow graphs, sightings, frontier and jobs are stored separately. WAL lets the exporters read committed data while the crawler runs. To reclaim disk space after deleting data, stop the crawler and run `sqlite3 world.sqlite 'VACUUM;'`.

### What the database records

| Table or view | What a row represents | How I use it |
|---|---|---|
| `accounts` | One profile by numeric X account ID, with its handle, name, supplied location and bio when known | Find leads and join to author or reply IDs. Blank fields can be filled by later responses. |
| `tweets` | One stored post by ID, with author, text, supplied timestamp, language, conversation ID and available reply fields | Export the text corpus or find posts by particular accounts. The tweet exporter normalises timestamps before date comparisons. |
| `reply_edges` | A reply with a recorded parent or recipient, with the recipient inferred from the cached parent post where possible | Trace conversations. A reply can still have an unknown recipient ID or a parent we have yet to see. |
| `follow_edges` | A directed follower-to-followed relation | Expand from follow lists once we have captured and enabled those operations. |
| `location_countries` | One lookup result for a normalised profile location, with its integer Wikidata country ID and status | Group accounts geographically while keeping their original wording in `accounts.location`. |
| `sightings` | One tweet ID paired with an import or live operation that returned it | See how a post entered the cache. Repeated sightings by the same operation are collapsed. |
| `seeds`, `search_roots`, `frontier` | Starting handles, authors used as roots after focused searches, and accounts or handles at a known hop distance | See where collection began and what the graph has made reachable. The frontier contains completed as well as pending work. |
| `jobs`, `job_retry`, `cooldown` | Saved per-account operation state, deferred jobs and the shared X cooldown | Resume collection and distinguish a pause from an empty queue. |

This is an accumulating archive of what the service returned. The country table counts posts by the profile information currently in the index. An account can move between country groups if its profile changes or a place lookup is corrected. A public profile's declared country is a practical way to select material for reading. It does not establish where the author was when they posted.

For example, this lists the ten accounts with the most cached posts among profiles matched to Kenya. It helps identify whether a nominally large country sample consists mainly of posts from a few accounts.

```sql
SELECT a.handle, a.location, count(t.id) AS cached_posts
FROM accounts a
JOIN location_countries c ON c.location = lower(trim(a.location))
LEFT JOIN tweets t ON t.author_id = a.id
WHERE c.country_qid = 114
GROUP BY a.id, a.handle, a.location
ORDER BY cached_posts DESC, a.handle
LIMIT 10;
```
