# xcrawl

This is my local index of public accounts and conversations on X. I use it to find people in places I have heard less from and to follow what they are saying about particular events. The graph helps me find conversations and build a sample for closer reading. It cannot tell me by itself how common a view is among everyone in a country.

## The database

**Snapshot at 00:35 UTC on 30 December 2026.** The database contains **8,074 accounts**, **16,591 distinct posts** and **11,633 directional reply records**. Of the accounts, **4,046** give a location, **5,759** have a bio, and **1,844** have usable country or territory matches across **84 places**. We have fetched accounts in **62** of those places. This is a dated inventory of the database, and the queries below read its live contents.

### Posts and connections

The post cache contains work by **6,657 different authors**, including people encountered through someone else's timeline. **7,824 posts** have timestamps in the 24 hours before this snapshot. Stored timestamps run from 27 February 2016 to 30 December 2026, and 30 posts have no usable timestamp. The most frequent stored language codes are en 7,005, es 2,957, pt 1,857, ja 766, fr 756, ar 445, in 266. 315 posts have no identified language in the archive, and 772 have service-specific codes omitted from the language summaries.

The crawl has saved **374 pages** for **374 distinct account keys**. Of those, **260** were reached beyond the starting roster and are still in the frontier. The frontier contains **3,546 entries**, including **1,656 beyond depth zero**. The active roster contains **1,890 seeds**. Saved live operations: `UserRepliesTimeline` (374 pages). There are **0 follow links** in the database. The replies archive includes **780 posts connecting profiles with different resolved countries**, across **295 directional country pairs**.

The database records sightings by operation: `live:UserRepliesTimeline` (15,304), `har:SearchByRawQuery` (1,359), `har:TweetResultByRestId` (1). A sighting records that an operation returned a particular tweet. The same tweet can appear under more than one operation, so the sighting counts do not add up to the number of distinct posts.

### Country snapshot

Of the accounts with locations, 1,844 have a usable resolved label, 154 have an ambiguous match, 409 have no match under the current rules, 311 have strings the resolver skipped, 17 have a flag clue alone and 1,301 have no cached lookup. This snapshot omits 10 accounts with dubious cached labels such as “World” or “Universe”. An unknown country can still have a useful place in the original profile.

The examples below are profile strings, with account counts for each string. They describe where people say they are. Different spellings can still appear separately. **Fetched** counts accounts with at least one saved job page. **Posts** includes replies and other posts collected incidentally. **Main languages** shows up to two stored post-language codes and their counts for those authors. These are languages used in the cached posts, not a classification of the people.

| Country | Indexed | Fetched | Posts | Main languages | Common supplied locations |
|---|---:|---:|---:|---|---|
| United States (Q30) | 437 | 57 | 1759 | en 1,422, es 88 | Miami, FL (19), Washington, DC (19), Florida, USA (14) |
| Brazil (Q155) | 217 | 46 | 1267 | pt 1,038, en 48 | Rio de Janeiro, Brasil (23), São Paulo, Brasil (16), Salvador, Brasil (14) |
| Kenya (Q114) | 111 | 16 | 494 | en 284, in 65 | Nairobi, Kenya (52), Nairobi (7), Nairobi Kenya (5) |
| United Kingdom (Q145) | 103 | 20 | 548 | en 452, ar 17 | London, England (15), Glasgow, Scotland (5), Scotland (4) |
| Nigeria (Q1033) | 97 | 18 | 542 | en 457, in 9 | Lagos, Nigeria (17), Abuja, Nigeria (7), Ibadan, Nigeria (7) |
| France (Q142) | 83 | 18 | 518 | fr 422, en 40 | Paris, France (24), Montpellier, France (3), Ile-de-France, France (2) |
| South Africa (Q258) | 82 | 10 | 318 | en 193, in 26 | Johannesburg, South Africa (20), Pretoria, South Africa (8), Durban, South Africa (6) |
| Spain (Q29) | 77 | 21 | 585 | es 462, ca 15 | Barcelona, ESPAÑA (9), Madrid, Comunidad de Madrid (6), Madrid, España (4) |
| Argentina (Q414) | 70 | 12 | 333 | es 303, en 3 | Buenos Aires, Argentina (15), Ciudad Autónoma de Buenos Aire (6), Córdoba, Argentina (6) |
| Canada (Q16) | 61 | 15 | 406 | en 332, fr 25 | Toronto, Ontario (13), Ontario, Canada (4), Québec, Canada (3) |
| Mexico (Q96) | 54 | 13 | 381 | es 270, pt 34 | Monterrey, Nuevo León (4), rj (4), CDMX (3) |
| Colombia (Q739) | 48 | 6 | 189 | es 170, en 5 | Bogotá, D.C., Colombia (8), Medellín, Colombia (8), Barranquilla, Colombia (5) |
| Japan (Q17) | 42 | 12 | 303 | ja 291, en 5 | tokyo (4), Tokyo, Japan (3), 愛知県 (3) |
| India (Q668) | 38 | 7 | 196 | en 120, hi 25 | Bengaluru, India (4), Kolkata, India (3), bangalore (2) |
| Paraguay (Q733) | 35 | 5 | 155 | es 147, pt 1 | Asuncion, Paraguay (8), Asunción, Paraguay (5), Asuncion - Paraguay (2) |
| Turkey (Q43) | 21 | 6 | 112 | tr 93, en 10 | İstanbul, Türkiye (9), Ankara (1), Ankara - TÜRKİYE (1) |
| Chile (Q298) | 19 | 2 | 68 | es 58, it 3 | Santiago, Chile (5), Santiago de Chile (4), Coquimbo, Chile (1) |
| Venezuela (Q717) | 19 | 5 | 136 | es 119, en 4 | Caracas, Venezuela (5), Mérida, Venezuela (2), Caracas - Venezuela (1) |
| Jordan (Q810) | 15 | 5 | 124 | ar 110, en 7 | Amman (3), Ajlun (2), المملكة الأردنية الهاشمية (2) |
| Israel (Q801) | 14 | 4 | 105 | en 94, iw 6 | ישראל (3), US Embassy, Jerusalem, Israel (1) |
| Poland (Q36) | 12 | 4 | 93 | tr 49, pl 21 | Gdansk, Poland (1), Gorzów Wielkopolski, Polska (1), Jastrzębie-Zdrój, Polska (1) |
| Ireland (Q27) | 11 | 2 | 82 | en 57, es 17 | Donegal, Ireland (2), Dublin City, Ireland (2), Atha Cliatha, Ireland 🇮🇪 (1) |
| Australia (Q408) | 9 | 5 | 120 | en 113, zxx 3 | Canberra, Australia (1), Fairy Hill, New South Wales (1), Melbourne, Victoria (1) |
| Germany (Q183) | 9 | 3 | 86 | en 43, de 13 | Berlin, Deutschland (3), Aurich, Germany (1), Berlin, Germany (1) |
| Saudi Arabia (Q851) | 9 | 2 | 49 | ar 46 | Kingdom of Saudi Arabia (3), المملكة العربية السعودية (3), Tabuk, Kingdom of Saudi Arabia (1) |
| Botswana (Q963) | 8 | 0 | 11 | en 4, pl 1 | Gaborone (2), Botswana 🇧🇼 (1), Mosolotshane,Botswana 🇧🇼 (1) |
| Ghana (Q117) | 7 | 1 | 29 | en 26, et 1 | Accra, Ghana (4), Greater Accra, Ghana (1), Ho, Ghana (1) |
| Uganda (Q1036) | 7 | 1 | 27 | en 22, hi 1 | Kampala, Uganda (4), Bukoto,Kampala, Uganda🇺🇬 (1) |
| United Arab Emirates (Q878) | 6 | 1 | 29 | zh 21, en 5 | Dubai, United Arab Emirates (6) |
| Russia (Q159) | 5 | 1 | 31 | pt 19, ru 9 | Kazan, Russia (1), Moscovo, Rússia (1), Moscow, Russia (1) |
| Cuba (Q241) | 4 | 2 | 73 | es 51, en 10 | La Habana, Cuba (1) |
| Dominican Republic (Q786) | 4 | 1 | 24 | es 20, fr 1 | — |
| Greece (Q41) | 4 | 1 | 25 | el 20, en 5 | Anatoliki Mani, Greece (1), Attiki, Greece (1), Pallini, Greece (1) |
| Indonesia (Q252) | 4 | 1 | 28 | in 23, en 2 | Bandung, Indonesia (1) |
| Peru (Q419) | 4 | 2 | 42 | en 22, es 11 | Cerro de Pasco - Perú (1), Pusi, Peru (1) |
| Switzerland (Q39) | 4 | 1 | 27 | pt 17, en 2 | Geneva, Switzerland (2), Lugano, Switzerland (1) |
| Uruguay (Q77) | 4 | 1 | 45 | es 30, zxx 7 | Montevideo, Uruguay (1) |
| Yemen (Q805) | 4 | 2 | 49 | ar 46, en 1 | — |
| Belgium (Q31) | 3 | 0 | 4 | fr 2, en 1 | Bruxelles, Belgique (1) |
| China (Q148) | 3 | 1 | 24 | pt 21, eu 1 | Shenzhen, China (1) |
| El Salvador (Q792) | 3 | 1 | 23 | es 15, en 3 | San Salvador, El Salvador (1) |
| Hungary (Q28) | 3 | 1 | 24 | nl 18, en 4 | Budapest, Hungary (1) |
| Italy (Q38) | 3 | 0 | 3 | en 3 | Piemonte Oblast, Italy (1) |
| Maldives (Q826) | 3 | 1 | 23 | en 15, in 1 | — |
| New Zealand (Q664) | 3 | 1 | 24 | en 21 | — |
| Norway (Q20) | 3 | 2 | 42 | en 21, nl 16 | Norge (1) |
| Panama (Q804) | 3 | 1 | 23 | es 8, en 7 | — |
| State of Palestine (Q219060) | 3 | 1 | 49 | en 30, ar 19 | Palestine (2) |
| Ukraine (Q212) | 3 | 1 | 44 | en 25, uk 19 | Україна (2), Kyiv, Ukraine (1) |
| Austria (Q40) | 2 | 1 | 23 | de 15, en 4 | Österreich (2) |
| Ecuador (Q736) | 2 | 1 | 22 | es 19, en 1 | Quito, Ecuador (1) |
| Egypt (Q79) | 2 | 0 | 2 | fr 1, ar 1 | Dahab, Égypte (1) |
| Finland (Q33) | 2 | 0 | 2 | en 2 | Turku, Finland (1) |
| Guatemala (Q774) | 2 | 1 | 22 | es 17, pt 2 | — |
| Hong Kong (Q8646) | 2 | 1 | 21 | zh 19, ja 2 | — |
| Kazakhstan (Q232) | 2 | 1 | 22 | ru 20, zxx 1 | — |
| Lebanon (Q822) | 2 | 1 | 22 | en 14, zxx 6 | Beirut, Lebanon (1) |
| Namibia (Q1030) | 2 | 0 | 2 | en 2 | — |
| Netherlands (Q55) | 2 | 0 | 2 | nl 1, en 1 | — |
| Philippines (Q928) | 2 | 1 | 22 | es 19, pt 1 | caba (2) |
| Portugal (Q45) | 2 | 1 | 23 | en 22, pt 1 | Lisboa, Portugal (1), Lisbon, Portugal (1) |
| Puerto Rico (Q1183) | 2 | 0 | 2 | es 2 | Bayamón, Puerto Rico (1), San Juan, Puerto Rico (1) |
| Qatar (Q846) | 2 | 2 | 81 | en 43, ar 18 | Doha, Qatar (2) |
| Singapore (Q334) | 2 | 1 | 44 | zh 40, zxx 2 | — |
| Sweden (Q34) | 2 | 1 | 39 | en 34, zxx 4 | Gothenburg, Sweden (1), Stockholm, Sweden (1) |
| Thailand (Q869) | 2 | 0 | 2 | en 2 | Phuket, Thailand (1) |
| Vietnam (Q881) | 2 | 1 | 28 | en 26, tl 1 | Da Nang, Vietnam (1) |
| Burkina Faso (Q965) | 1 | 0 | 1 | en 1 | — |
| Costa Rica (Q800) | 1 | 0 | 1 | es 1 | Costa Rica 🇨🇷 (1) |
| Honduras (Q783) | 1 | 1 | 53 | es 47, zxx 3 | — |
| Iraq (Q796) | 1 | 0 | 3 | en 3 | — |
| Kuwait (Q817) | 1 | 0 | 3 | ar 2, en 1 | — |
| Liechtenstein (Q347) | 1 | 0 | 1 | en 1 | Vaduz, Liechtenstein (1) |
| Madagascar (Q1019) | 1 | 0 | 1 | es 1 | Antananarivo (1) |
| Malaysia (Q833) | 1 | 0 | 1 | es 1 | Kuala Lumpur, Malasia (1) |
| Mauritius (Q1027) | 1 | 0 | 1 | fr 1 | — |
| Mongolia (Q711) | 1 | 1 | 20 | en 13, it 1 | — |
| North Korea (Q423) | 1 | 1 | 20 | en 19 | — |
| Pakistan (Q843) | 1 | 0 | 1 | en 1 | Karachi, Pakistan (1) |
| Slovakia (Q214) | 1 | 0 | 1 | en 1 | EU, Slovakia (1) |
| South Korea (Q884) | 1 | 1 | 21 | ko 15, en 5 | — |
| Turks and Caicos Islands (Q18221) | 1 | 0 | 3 | en 3 | — |
| Zambia (Q953) | 1 | 0 | 1 | en 1 | Lusaka, Zambia (1) |
| Zimbabwe (Q954) | 1 | 0 | 1 | en 1 | Bulawayo, Zimbabwe (1) |

The [country inventory query](#country-inventory) reads the live database. Use it to compare the dated inventory with what is in the database now.

## Running it

From this directory, with Go 1.23 or newer, CGO and a C compiler:

```sh
go run main.go
go run main.go -live
```

The first command imports the captures and prepares the queue without making requests to X. The second does that and then starts or resumes collection. On a Mac, use `caffeinate -i go run main.go -live` for an overnight run. Stop it with Ctrl-C. The database keeps completed pages, cursors and the current X cooldown. There is no total request cap.

The crawler reads the `.har` files directly in `~/data`. Use `-data /path/to/captures` for another directory. Repeating `-har PATH` selects specific files in place of scanning the directory. The default database is `world.sqlite`. Use `-db PATH` for a different one, and `-json PATH` to import an earlier tweet or profile export.

## What it follows

### The starting roster

The handles in `world-seeds.txt` come from a brute search on X's **Latest** tab for `-filter:retweets`. There is no particular significance to the restriction. The search box needs an actual query, and there is no blank query meaning “give me everything”, so excluding retweets seemed as innocuous and defensible a condition as any. This gives the crawl a broad opening on recent public posts. It still reflects what X returned at the time, who was posting then, and which pages were captured.

When xcrawl imports a HAR, it appends any new handles found in supported public profile, search, timeline, conversation or follow-list responses. It keeps the existing roster and deduplicates handles without regard to case. A capture of loaded profiles from places that are thin in the index can give the world crawl new starting points. The seed file contains only handles and can be used directly without the captures or database.

A live run using the data directory checks it every 30 seconds for new or changed HARs. Newly imported handles join the active frontier straight away when the default seed file is in use. Use `-seeds PATH` for a different active roster. HAR imports still build up the default file, but the current crawl keeps the selected roster. Session credentials and request templates are loaded at startup, so restart to use a new login or enable an operation from a newly added capture. The account index, posts, links and saved jobs carry over.

A replies page supplies the target account's posts and some surrounding conversation. The crawler records accounts and directed reply links as it finds them. Follow-list entries can add accounts and directed follow links before any tweet is fetched from those accounts. Partial records are merged by numeric account ID when more details arrive. Accounts with handles can be queued for replies, and accounts whose profiles are marked protected are excluded from the live queue.

Live replies use `UserRepliesTimeline`. If a capture has authenticated search requests but no replies template, `replies-template.json` supplies the missing replies operation path and variables for the same X host. A fresh authenticated replies capture is the first thing to try if X changes the operation or rejects the old session. Follow lists need authenticated captures of the corresponding `Following`, `Follows` or `Followers` operation. If the terminal lists only `UserRepliesTimeline`, the run is collecting reply links and has no live follow-list operation enabled. Add `-incoming` to try collecting publicly indexed incoming replies through the captured search operation.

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

<img width="600" height="432" alt="Weirdness-first graph search algorithm." src="https://github.com/user-attachments/assets/9acd10b5-11e4-4671-88e4-262b29d65a0a" />

The default world crawl starts with the seeds and accounts one hop away. It widens by a hop when there are no ready jobs within the current depth, no jobs in flight, and another layer of the graph is reachable. Use `-depth N` for a fixed maximum distance. The default in world mode is one page per account per operation. Use `-pages N` to collect more. If there is no ready work and the graph cannot widen, the program waits a minute and checks again.

Among eligible accounts with a resolved country, the queue goes first to the country with the fewest accounts already fetched, then to the least-sampled supplied location. Several operations on the same account count once. An account found incidentally on somebody else's replies page enlarges the index. It only counts towards queue coverage when a job for that account has saved a page. Normally profiles with a location but no resolved country come after resolved profiles. Every eighth ordinary world dispatch gives preference to an unresolved, nonblank location when one is available. This gives unknown routes a chance to produce new leads. It does not change which accounts qualify in a focused search.

Once geographic priority is tied, optional steering rules apply, followed by depth and pages already fetched. Use `-steer PATH` repeatedly to layer JSON rules. Each rule has a `field` of `location`, `bio`, `name` or `handle`, an integer `weight` and a `contains` array of substrings. Matching weights add together. `-no-steer` ignores those files. `-world=false` turns off geographic priority.

## Places

The original profile text stays in `accounts.location`. During a live world crawl, a separate worker sends up to 32 distinct place strings per batch to the Wikidata QLever endpoint. It takes strings attached to reachable accounts we have not fetched first, then more common strings. Before calling QLever, it checks `country-reference.tsv`, a compact set of [country codes, names and Wikidata IDs](https://github.com/datasets/country-codes). This can interpret explicit country suffixes, translated country names and common abbreviations even while QLever is rate-limited. A flag on its own is kept as a hint without assigning a country. An explicit place and a conflicting flag are left ambiguous. It expands common aliases such as USA, checks qualifiers such as the country in Paris, France, and can use a US postal suffix when Wikidata also returns a matching US place. The cache leaves cases unresolved when evidence points to different countries. Bare Georgia, Granada and Jersey are examples of cases where a name alone can mislead. Declared locations are clues to where accounts are based.

The cache is `location_countries`. It is keyed by the profile string after SQLite trimming and lowercasing, and stores the numeric part of the Wikidata country ID. France is `142`, as in `Q142`. A missing cache row means the string is unchecked. Cache statuses include `resolved`, `ambiguous`, `unresolved` and `ignored`. Some cached results predate stricter rules, so check odd labels before using them in analysis.

Use `-geo=false` to turn off the background lookup while still using cached results. `go run main.go -geo-local` applies the offline reference, and `go run main.go -geo-batches 2` checks up to two batches without crawling X. QLever receives place strings through a separate client. It has its own rate-limit wait and never receives the X session headers.

## Sessions and pacing

Keep HARs private. The crawler reads X session headers into memory and groups captures with the same login together. Each usable session gets a worker. Workers share the queue and claim different jobs, with one request at a time per worker and a ten-second pause after each request by default.

When X returns 429 or signals that the current allowance is exhausted, new requests wait for the later of the retry or reset time X supplies. The fallback is five minutes. The cooldown is shared and saved in SQLite. Requests already in flight can finish. Other failed jobs are deferred for five minutes so the queue can move on. A session rejected with HTTP 401 or 403 waits five minutes before its next attempt. A session that gets about 50 pages between five-minute cooldowns has yielded about 200 saved pages per hour here. It is a planning figure, since the allowance and reset times come from X.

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
