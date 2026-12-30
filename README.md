# xcrawl

> *πολλῶν δ᾽ ἀνθρώπων ἴδεν ἄστεα καὶ νόον ἔγνω.*
>
> *Of many men he saw their cities and came to know their minds.*
>
> – Homer, *Odyssey*, I.3

## Purpose

This is my local index of public accounts and conversations on X. I am building it principally because I should like to know more of the minds of men in other parts of the world, particularly those parts about which I presently know very little.

Much of what we learn about foreign peoples comes from people whose business it is to explain them to us: journalists, academics, diplomats, expatriates and the people I have elsewhere called countryologists. There is some usefulness in all of this, but it is a rather peculiar state of affairs that an Englishman wishing to know what the Persians think should spend quite so much of his time reading the writings of Americans about the Persians, when the Persians themselves are now quite readily accessible to him.

There is also a difficulty with the ordinary means of finding people on the internet. If I search for Cuba, I shall find people talking about Cuba, many of whom are not in Cuba. If I search for the Cuban government, I shall find people with something to say about the Cuban government. Neither is quite what I want. I should rather find a Cuban who is talking about football, discover whom he talks to, and subsequently ascertain what he and his acquaintances think about the affairs of their country, if indeed they have anything to say about them.

The order of inquiry matters. I want to find the people before deciding what I want to know about them.

My interest is by no means exclusively political. I should like to know how people live, what they eat, what they find funny, what they do for one another, what difficulties they encounter and what they have accomplished. I am interested in the remarkable success of the Cubans in certain branches of medicine, for instance, and in the Gambians' ingenious means of conducting elections with marbles. There are presumably thousands of things of which I have never heard that other peoples could usefully teach us in England, and perhaps a few things we could teach them.

### Knowing what people mean

There is a further difficulty in understanding the speech of foreigners, even when we can translate their words.

If an Englishman in his twenties, with a picture of an anthropomorphic animal in lieu of a photograph of himself, tells me that he wishes to abolish the monarchy, the police and several other English institutions, I have some means of understanding what sort of thing he is saying. He may have quite definite objections to these institutions, but he may also be expressing the more general view that life and the universe are not wholly to his liking. His remarks need not amount to a considered judgement of the merits of our form of government relative to any other.

We possess a great deal of knowledge of our own countrymen which we bring to the interpretation of their speech without particularly noticing that we are doing so. We know something of their humour, their social circumstances, their habits, their grievances and the various stages of life through which they pass.

We are liable to misunderstand foreigners because we lack much of this knowledge. We may attribute to the peculiarities of their country or government things which are quite ordinary features of human life. Conversely, we may fail to recognise grievances which really are peculiar to their circumstances.

I hope that reading a greater variety of the ordinary conversations of foreign peoples, including conversations which have nothing whatever to do with politics, will help remedy this difficulty.

### How I go about it

The program begins with a broad collection of recent public posts, without stipulating a subject. It discovers further people through replies, followers and followed accounts, and continually introduces fresh starting points from broad searches.

I have devised what I call a weirdness-first graph search. The name is slightly facetious. There is nothing necessarily weird about the people whom it finds. They are merely unfamiliar to me, or belong to places which are poorly represented in the index.

Rather than allowing the crawl to spend most of its time in the largest and most readily accessible parts of the network, I give preference to countries about which the index knows least, and within those countries to places which it has sampled least. Some of the work is also devoted to accounts whose locations we have not yet been able to decipher, and to exploring further reaches of the graph.

The principle is that my ignorance of a place is a reason to devote more resources to it, rather than fewer. The discovery of another hundred Americans is not necessarily as useful to my present purposes as the discovery of a single Gambian or Mongolian.

The program preserves what it finds in a local SQLite database. Accounts, posts, replies, follow relationships and the circumstances in which material was collected are recorded separately. The original wording of people's supplied locations is retained alongside our attempts to identify those places geographically.

The intention is to build an increasingly useful index through which I can find people in particular parts of the world, read what they have been saying, and return to them when something of interest happens.

### What this is not

This is not an opinion poll in the ordinary statistical sense. The people who use X are not a random sample of mankind, the people who supply usable locations are not a random sample of its users, and the people whom this program encounters are not a random sample of either.

I am interested in the existence and character of opinions as well as their prevalence. These are different matters. It can be useful to discover that some Persian monarchists oppose foreign military intervention, for example, even if I cannot ascertain what proportion of Persian monarchists hold that view.

The index can help me discover opinions which I had not previously encountered, disagreements within groups which I had supposed to be of one mind, and questions which had not occurred to me to ask. It cannot, merely by counting posts or accounts, tell me what proportion of a country holds a particular opinion.

Nor do I suppose that reading people's public conversations is equivalent to visiting their countries or knowing them personally. But it seems a useful addition to the means by which an Englishman can acquire some acquaintance with the rest of mankind.

---

## The database

The database contains ~90,000 accounts, ~70,000 distinct posts, and ~50,000 follow links. Of the accounts, ~20,000 give a location, ~60,000 a bio, and ~8,000 usable country or territory matches across ~140 places. On the UN-based list of 195 countries, ~130 are represented.

The world count uses the [UN list of 195 countries](https://unstats.un.org/unsd/ungegn/sessions/3rd_session_2023/documents/GEGN.2_2023_116_CRP.116.pdf#page=4). The table also counts separately indexed places such as Hong Kong, Puerto Rico, and Taiwan.

### Posts and connections

The archive contains posts from more than 30,000 authors, including people encountered in someone else’s conversation. There are tens of thousands of recent posts and a smaller amount of older material. English and Spanish are the largest language groups in the cache, with substantial Japanese, Arabic and Portuguese collections.

The queue has tens of thousands of seeds and more leads beyond them. The archive contains thousands of saved account requests and hundreds of broad Latest pages. There are thousands of replies and hundreds of follow links between accounts with different mapped countries or territories.

Posts are stored once by ID. The sightings table records which operation returned a post. A post may appear under several operations.

### Geographic coverage

The tables are a rough inventory from 30 December. Small counts are shown in bands and larger counts are rounded. The world crawl is strongest in Asia, Europe and the Americas by number of places reached. The index has useful depth in parts of Africa and much thinner coverage across the Pacific. Many of the places we can identify still have only a few accounts. Plenty of profiles have locations the resolver has yet to check or cannot place confidently.

| Region | Places represented | Places fetched | Places with five replies timelines or more | Mapped accounts |
|---|---:|---:|---:|---:|
| Asia | ~40 | ~40 | ~30 | ~1,800 |
| Europe | ~35 | ~35 | ~15 | ~1,200 |
| Africa | ~30 | ~30 | ~15 | ~1,200 |
| Latin America and the Caribbean | ~25 | ~25 | ~15 | ~1,500 |
| Oceania | 4 | 4 | 2 | ~125 |
| United States and Canada | 2 | 2 | 2 | ~1,700 |

The country table keeps the distinctions that matter for using the index. **Fetched** includes a saved profile or follow list as well as a timeline. **Replies** counts accounts whose replies timelines have been fetched. **Posts** includes material picked up in other people’s conversations. A dash means none in this inventory or no example to show. Languages are recorded on posts, and the places are what profiles say.

| Country or territory | Indexed | Fetched | Replies | Posts | Main languages | Common supplied locations |
|---|---:|---:|---:|---:|---|---|
| United States (Q30) | ~1,500 | ~60 | ~55 | ~3,000 | en, es | Los Angeles, CA, New York, USA, California, USA |
| Japan (Q17) | ~425 | ~40 | ~35 | ~1,300 | ja, en | 東京, tokyo, Tokyo, Japan |
| Brazil (Q155) | ~400 | ~50 | ~45 | ~1,500 | pt, en | Rio de Janeiro, Brasil, São Paulo, Brasil, Sao Paulo, Brazil |
| Nigeria (Q1033) | ~400 | ~35 | ~35 | ~1,200 | en, in | Lagos, Nigeria, Abuja, Nigeria, Lagos |
| United Kingdom (Q145) | ~400 | ~35 | ~35 | ~1,200 | en, ar | London, England, London, Manchester, England |
| India (Q668) | ~300 | ~25 | ~25 | ~900 | en, hi | New Delhi, India, Mumbai, India, Mumbai |
| Argentina (Q414) | ~225 | ~35 | ~35 | ~1,000 | es, en | Buenos Aires, Argentina, Ciudad Autónoma de Buenos Aire, Córdoba, Argentina |
| South Africa (Q258) | ~225 | ~20 | 10–19 | ~650 | en, in | Johannesburg, South Africa, Pretoria, South Africa, Cape Town, South Africa |
| Spain (Q29) | ~200 | ~35 | ~35 | ~1,000 | es, pt | Madrid, Madrid, Comunidad de Madrid, Barcelona, ESPAÑA |
| Mexico (Q96) | ~200 | ~35 | ~30 | ~950 | es, en | Monterrey, Nuevo León, CDMX, Ciudad de México |
| Canada (Q16) | ~200 | ~35 | ~35 | ~1,000 | en, fr | Toronto, Ontario, Toronto, Ontario, Canada |
| Kenya (Q114) | ~200 | ~20 | 10–19 | ~650 | en, in | Nairobi, Kenya, Nairobi, Nairobi Kenya |
| Colombia (Q739) | ~175 | ~30 | ~30 | ~900 | es, zxx | Bogotá, D.C., Colombia, Medellín, Colombia, Cali, Colombia |
| France (Q142) | ~175 | ~30 | ~30 | ~900 | fr, en | Paris, France, Paris, Marseille, France |
| Saudi Arabia (Q851) | ~150 | ~20 | ~20 | ~550 | ar, zxx | المملكة العربية السعودية, Kingdom of Saudi Arabia, Riyadh |
| Chile (Q298) | ~125 | ~30 | ~25 | ~800 | es, en | Santiago, Chile, Santiago de Chile, Viña del Mar, Chile |
| Turkey (Q43) | ~125 | 10–19 | 10–19 | ~400 | tr, en | İstanbul, Türkiye, İstanbul, Ankara |
| Australia (Q408) | ~90 | 10–19 | 10–19 | ~475 | en, zh | Sydney, Australia, Melbourne, Victoria, Brisbane, Queensland |
| Indonesia (Q252) | ~85 | 10–19 | 10–19 | ~400 | in, en | Bandung, Jakarta, DKI Jakarta, Indonesia |
| Uganda (Q1036) | ~85 | 10–19 | 5–9 | ~275 | en, zxx | Kampala, Uganda, Mbarara, Uganda, Arua , Uganda |
| Uruguay (Q77) | ~70 | 10–19 | 10–19 | ~550 | es, zxx | Montevideo, Uruguay, Canelones, Uruguay, Canelones, Uruguay 🇺🇾🇺🇾 |
| Venezuela (Q717) | ~70 | 10–19 | 10–19 | ~550 | es, zxx | Caracas, Venezuela, Maracaibo, Venezuela, La Guaira, Venezuela |
| Israel (Q801) | ~65 | 10–19 | 10–19 | ~500 | iw, en | ישראל, Tel Aviv, Israel, Jerusalem, Israel |
| Germany (Q183) | ~60 | 10–19 | 5–9 | ~275 | en, de | Berlin, Germany, Deutschland, Berlin, Deutschland |
| Pakistan (Q843) | ~60 | 10–19 | 5–9 | ~275 | ur, en | Lahore, Pakistan, Karachi, Pakistan, Islamabad, Pakistan |
| Hong Kong (Q8646) | ~50 | 10–19 | 5–9 | ~225 | zh, ja | 香港, hongkong, Wan Chai District, Hong Kong |
| Paraguay (Q733) | ~45 | 5–9 | 5–9 | ~300 | es, en | Asuncion, Paraguay, Asunción, Paraguay, Asunción |
| Tanzania (Q924) | ~45 | 5–9 | 5–9 | ~250 | in, en | Dar es Salaam, Tanzania, Arusha, Tanzania, Kilimanjaro, Tanzania |
| Ghana (Q117) | ~45 | 5–9 | 5–9 | ~225 | en, zxx | Accra, Ghana, Greater Accra, Ghana, Aburi, Ghana |
| Thailand (Q869) | ~45 | 5–9 | 5–9 | ~200 | th, en | Bangkok, Bangkok, Thailand, BKK, Thailand |
| Poland (Q36) | ~40 | 10–19 | 5–9 | ~200 | pl, tr | Warszawa, Polska, Warsaw, Poland, Kraków, Polska |
| Ukraine (Q212) | ~40 | 5–9 | 5–9 | ~250 | uk, en | Україна, Kyiv, Kyiv, Ukraine |
| Mongolia (Q711) | ~40 | 5–9 | 5–9 | ~225 | ru, en | Ulaanbaatar, Mongolia |
| United Arab Emirates (Q878) | ~40 | 10–19 | 5–9 | ~200 | en, zh | Dubai, United Arab Emirates, Dubai, UAE |
| Malawi (Q1020) | ~35 | 5–9 | 5–9 | ~200 | en, in | Lilongwe, Lilongwe, Malawi, Blantyre, Malawi |
| Zimbabwe (Q954) | ~35 | 10–19 | 5–9 | ~250 | en, in | Harare, Zimbabwe, Bulawayo, Zimbabwe, Harare , Zimbabwe |
| Lebanon (Q822) | ~35 | 5–9 | 5–9 | ~225 | ar, en | Beirut, Lebanon, لبنان, Beirut - Lebanon |
| Finland (Q33) | ~35 | 5–9 | 5–9 | ~275 | fi, en | Helsinki, Helsinki, Finland, Eläkejärjestelmä, Finland |
| Egypt (Q79) | ~35 | 5–9 | 5–9 | ~200 | ar, en | Cairo, Egypt, القاهرة, مصر, الأسكندرية, مصر |
| Dominican Republic (Q786) | ~30 | 5–9 | 5–9 | ~225 | es, pt | Constanza, Dominican Republic, Azua, Dominican Republic, Baní, Dominican Republic |
| Taiwan (Q865) | ~30 | 5–9 | 5–9 | ~250 | zh, ja | Taipei City, Taiwan, Taichung City, Taiwan, Tainan City, Taiwan |
| Peru (Q419) | ~30 | 10–19 | 5–9 | ~200 | es, en | Lima, Peru, Perú, Lima, Perú |
| Vietnam (Q881) | ~30 | 5–9 | 5–9 | ~200 | vi, en | Hanoi, Vietnam, Ho Chi Minh, Vietnam, Da Nang, Vietnam |
| Russia (Q159) | ~30 | 5–9 | 5–9 | ~200 | ru, en | Moscow, Russia, Россия, Санкт-Петербург, Россия |
| Ecuador (Q736) | ~30 | 5–9 | 5–9 | ~225 | es, zxx | Guayaquil, Ecuador, Quito, Ecuador, Chuyuipe, Sta Elena, Ecuador |
| Panama (Q804) | ~30 | 5–9 | 5–9 | ~225 | es, zxx | Ciudad de Panamá, Panamá, David, Chiriquí - Panamá, Panama, Panama |
| Cameroon (Q1009) | ~30 | 5–9 | 5–9 | ~200 | fr, en | Littoral, Cameroon, Centre, Cameroon, Cameroon🇨🇲 |
| Guatemala (Q774) | ~30 | 5–9 | 5–9 | ~250 | es, en | Ciudad de Guatemala, Antigua Guatemala, Guatemala City, Guatemala |
| Kuwait (Q817) | ~30 | 5–9 | 5–9 | ~225 | ar, en | الكويت, Abdulla Al Salem, Kuwait, Fahad Al Ahmad, Kuwait |
| Nepal (Q837) | ~30 | 5–9 | 5–9 | ~200 | en, ne | kathmandu, Nepal, kathmandu, Nepal🇳🇵🇳🇵 |
| Ireland (Q27) | ~25 | 5–9 | 5–9 | ~225 | en, es | Dublin City, Ireland, Donegal, Ireland, Atha Cliatha, Ireland 🇮🇪 |
| New Zealand (Q664) | ~25 | 5–9 | 5–9 | ~175 | en, in | Auckland, New Zealand, Christchurch City, New Zealand, New Zealand 🇳🇿 |
| Rwanda (Q1037) | ~25 | 5–9 | 5–9 | ~200 | en, tl | Kigali, Kigali, Rwanda, Rwanda 🇷🇼 |
| China (Q148) | ~25 | 5–9 | 5–9 | ~200 | zh, en | Beijing, Hangzhou, 中国 |
| Malaysia (Q833) | ~25 | 5–9 | 5–9 | ~175 | en, zh | Kuala Lumpur, Selangor, Malaysia, Sarawak, Malaysia |
| South Korea (Q884) | ~25 | 5–9 | 5–9 | ~200 | ko, in | 대한민국, Republic of Korea, Seoul, Republic of Korea |
| Uzbekistan (Q265) | ~25 | 5–9 | 5–9 | ~175 | tr, in | Tashkent, Uzbekistan, Ouzbékistan, Ташкент, Узбекистан |
| Andorra (Q228) | ~25 | 5–9 | 5–9 | ~275 | ca, zxx | Andorra la Vieja, Andorra, Andorre-la-Vieille, Andorre, Canillo, Andorra |
| Italy (Q38) | ~25 | 5–9 | 5–9 | ~200 | it, en | Italia, Emilia Romagna, Italy, Rome, Italy |
| Namibia (Q1030) | ~25 | 5–9 | 5–9 | ~200 | en, pt | Namibia🇳🇦, St Helena, Namibia, Windhoek, Namibia |
| Portugal (Q45) | ~25 | 10–19 | 5–9 | ~150 | en, pt | Lisbon, Portugal, Aveiro, Portugal, Coimbra - portugal |
| Costa Rica (Q800) | ~20 | 5–9 | 5–9 | ~225 | es, ja | Colima, Costa Rica, Costa Rica 🇨🇷, Puntarenas, Costa Rica |
| Singapore (Q334) | ~20 | 5–9 | 5–9 | ~225 | zh, en | 新加坡, Central Region, Singapore, West Region, Singapore |
| Bangladesh (Q902) | ~20 | 5–9 | 5–9 | ~200 | en, in | Dhaka, Bangladesh, Chittagong, Bangladesh, Chittagong |
| Jordan (Q810) | ~20 | 5–9 | 5–9 | ~175 | ar, en | المملكة الأردنية الهاشمية, Amman, Ajlun |
| Netherlands (Q55) | ~20 | 10–19 | 5–9 | ~200 | en, nl | Amsterdam, The Netherlands, The Netherlands, Rotterdam, The Netherlands |
| Norway (Q20) | ~20 | 5–9 | 5–9 | ~175 | en, no | Norge, Oslo, Norway, Kolbotn, Norway |
| Qatar (Q846) | ~20 | 10–19 | 5–9 | ~250 | ar, en | Doha, Qatar, الدوحة - قطر, Umm Salal, Qatar |
| Myanmar (Q836) | 10–19 | 5–9 | 5–9 | ~175 | my, en | Myanmar 🇲🇲 |
| Iraq (Q796) | 10–19 | 10–19 | 5–9 | ~225 | ar, en | العراق, Abu Ghraib, Ctesiphon |
| Sweden (Q34) | 10–19 | 5–9 | 5–9 | ~225 | en, sv | Stockholm, Sweden, Gothenburg, Sweden, Gävle, Sweden |
| Iran (Q794) | 10–19 | 5–9 | 5–9 | ~200 | fa, en | Tehran, IL |
| Oman (Q842) | 10–19 | 5–9 | 5–9 | ~125 | ar, ur | سلطنة عمان, Muscat, Oman, Rustaq, Oman |
| Switzerland (Q39) | 10–19 | 5–9 | 5–9 | ~200 | en, es | Geneva, Switzerland, Lausanne, Switzerland, Lucerna, Suiza |
| Cuba (Q241) | 10–19 | 5–9 | 5–9 | ~275 | es, en | La Habana, Cuba |
| Cyprus (Q229) | 10–19 | 1–4 | 1–4 | ~85 | el, en | Nicosia, Cyprus |
| Montenegro (Q236) | 10–19 | 1–4 | 1–4 | ~125 | en, sl | Bar, Montenegro, Montenegro 🇲🇪, Tivat, Montenegro |
| Greece (Q41) | 10–19 | 5–9 | 5–9 | ~175 | el, en | Athens, Greece, Anatoliki Mani, Greece, Attiki, Greece |
| Philippines (Q928) | 10–19 | 5–9 | 5–9 | ~200 | en, tl | Manila, Philippines, Pampanga, Philippines🇵🇭 |
| Botswana (Q963) | 10–19 | 1–4 | 1–4 | ~55 | en, es | Gaborone, Botswana 🇧🇼, Mosolotshane,Botswana 🇧🇼 |
| Libya (Q1016) | 10–19 | 5–9 | 5–9 | ~175 | ar, zxx | Bani Walid, Libya, Libya🇱🇾, ليبيا |
| Puerto Rico (Q1183) | 10–19 | 5–9 | 5–9 | ~175 | es, en | Puerto Rico, USA, San Juan, Puerto Rico, Bayamón, Puerto Rico |
| Belgium (Q31) | 10–19 | 1–4 | 1–4 | ~100 | nl, en | Antwerp, Belgium, Bruxelles, Belgique, Hasselt, Belgium |
| Guyana (Q734) | 5–9 | 5–9 | 5–9 | ~150 | en, es | Georgetown, Guyana |
| Senegal (Q1041) | 5–9 | 1–4 | 1–4 | ~50 | fr, ht | Sénégal |
| Yemen (Q805) | 5–9 | 5–9 | 5–9 | ~125 | ar, en | Yemen 🇾🇪 |
| Niger (Q1032) | 5–9 | 1–4 | 1–4 | ~40 | fr, en | Niger 🇳🇪 |
| State of Palestine (Q219060) | 5–9 | 5–9 | 5–9 | ~150 | en, ar | Palestine, Gaza, Palestine |
| Hungary (Q28) | 5–9 | 1–4 | 1–4 | ~45 | en, nl | Budapest, Hungary, Karcag, Hungary |
| Austria (Q40) | 1–4 | 1–4 | 1–4 | ~50 | ar, de | Vienna, Austria, Österreich |
| Denmark (Q35) | 1–4 | 1–4 | 1–4 | ~65 | en, es | Copenhagen, Denmark, Dinamarca |
| El Salvador (Q792) | 1–4 | 1–4 | 1–4 | ~25 | es, en | San Salvador, El Salvador |
| Kazakhstan (Q232) | 1–4 | 1–4 | 1–4 | ~70 | ru, en | — |
| Maldives (Q826) | 1–4 | 1–4 | 1–4 | ~45 | en, in | — |
| Zambia (Q953) | 1–4 | 1–4 | 1–4 | ~25 | en | Lusaka, Zambia, Mansa, Zambia |
| Algeria (Q262) | 1–4 | 1–4 | 1–4 | ~25 | ar | Algérie, الجزائر |
| Bahrain (Q398) | 1–4 | 1–4 | 1–4 | ~20 | en, ar | Manama, Bahrain |
| Bulgaria (Q219) | 1–4 | 1–4 | 1–4 | ~25 | tr, bg | Dünya, Sofia, Bulgaria, Varna, Bulgaria |
| Lithuania (Q37) | 1–4 | 1–4 | 1–4 | ~45 | en, de | Vilnius, Lithuania |
| Monaco (Q235) | 1–4 | 1–4 | 1–4 | ~45 | es, fr | Mónaco |
| Romania (Q218) | 1–4 | 1–4 | 1–4 | ~45 | zh, en | Bucharest, Romania, Roumanie, 罗马尼亚 |
| Syria (Q858) | 1–4 | 1–4 | 1–4 | ~25 | ar, ca | — |
| Burkina Faso (Q965) | 1–4 | 1–4 | 1–4 | ~20 | en, tl | — |
| Fiji (Q712) | 1–4 | 1–4 | 1–4 | ~45 | en, de | Suva, Fiji |
| Isle of Man (Q9676) | 1–4 | 1–4 | 1–4 | ~20 | en | Douglas, Isle of Man |
| Morocco (Q1028) | 1–4 | 1–4 | 1–4 | ~25 | ar, zxx | Maroc |
| Nicaragua (Q811) | 1–4 | — | — | 1–4 | es | — |
| Serbia (Q403) | 1–4 | 1–4 | 1–4 | ~20 | de, en | — |
| Seychelles (Q1042) | 1–4 | 1–4 | 1–4 | ~25 | en, ht | — |
| Slovakia (Q214) | 1–4 | 1–4 | 1–4 | ~20 | en, tl | EU, Slovakia |
| Slovenia (Q215) | 1–4 | 1–4 | 1–4 | ~45 | en, it | Izola, Slovenia, Maribor,Slovenia |
| Antigua & Barbuda (Q781) | 1–4 | 1–4 | 1–4 | ~20 | es, ht | Antigua y Barbuda |
| Armenia (Q399) | 1–4 | 1–4 | 1–4 | ~20 | en, ro | — |
| Azerbaijan (Q227) | 1–4 | 1–4 | 1–4 | ~20 | tr, en | — |
| Barbados (Q244) | 1–4 | 1–4 | — | 1–4 | en | — |
| Belarus (Q184) | 1–4 | 1–4 | 1–4 | ~20 | ru | Беларусь |
| Brunei (Q921) | 1–4 | 1–4 | 1–4 | ~20 | en, tr | — |
| Czechia (Q213) | 1–4 | 1–4 | 1–4 | ~25 | en, cs | Czech Republic |
| Equatorial Guinea (Q983) | 1–4 | 1–4 | 1–4 | ~20 | en, in | — |
| Ethiopia (Q115) | 1–4 | 1–4 | 1–4 | ~60 | zxx, en | — |
| Faroe Islands (Q4628) | 1–4 | 1–4 | 1–4 | ~20 | en | Argir |
| Guam (Q16635) | 1–4 | 1–4 | 1–4 | ~20 | ja, en | — |
| Guinea (Q1006) | 1–4 | — | — | 1–4 | fr | Guinée |
| Haiti (Q790) | 1–4 | 1–4 | — | 1–4 | es | — |
| Honduras (Q783) | 1–4 | 1–4 | 1–4 | ~55 | es, zxx | — |
| Iceland (Q189) | 1–4 | 1–4 | 1–4 | ~20 | zh, en | 冰岛 |
| Jamaica (Q766) | 1–4 | — | — | 1–4 | en | Jamaica 🇯🇲 |
| Latvia (Q211) | 1–4 | 1–4 | 1–4 | ~20 | en | — |
| Liechtenstein (Q347) | 1–4 | — | — | 1–4 | en | Vaduz, Liechtenstein |
| Madagascar (Q1019) | 1–4 | 1–4 | 1–4 | ~20 | es | Antananarivo |
| Mali (Q912) | 1–4 | 1–4 | 1–4 | ~25 | fr, it | — |
| Mauritius (Q1027) | 1–4 | 1–4 | 1–4 | ~20 | fr, en | — |
| Mozambique (Q1029) | 1–4 | 1–4 | 1–4 | ~20 | en | — |
| North Korea (Q423) | 1–4 | 1–4 | 1–4 | ~20 | en | — |
| North Macedonia (Q221) | 1–4 | 1–4 | 1–4 | ~20 | tr, en | Skopje, North Macedonia |
| Somalia (Q1045) | 1–4 | 1–4 | 1–4 | ~20 | en | — |
| Sri Lanka (Q854) | 1–4 | 1–4 | 1–4 | ~20 | en, pl | — |
| Trinidad & Tobago (Q754) | 1–4 | 1–4 | 1–4 | ~20 | en | Trinidad and Tobago |
| Turks and Caicos Islands (Q18221) | 1–4 | — | — | 1–4 | en | — |

The [country inventory query](#country-inventory) reads the live database. Use it when you want exact counts, including places added since this inventory.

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

Ordinary live discovery also repeats the broad Latest search. With an authenticated search template, xcrawl takes a fresh first page of `-filter:retweets` after every two graph requests by default. Those pages can bring in authors from outside the current network. We save the posts and profile details, keep the reply links, and add newly encountered handles to `world-seeds.txt`. The default active roster takes those seeds straight into the queue. A custom roster keeps its scope. Use `-seed-every N` to change the mix or `-seed-every 0` to turn off broad searches. Focused searches by country or area stay within their chosen scope.

Graph requests rotate among the enabled operations that have ready accounts. Replies and follow lists let us reach people who may be absent from the Latest feed, while broad search can bring in fresh starting points. Follow-list requests still require captured templates. Broad search uses the same X cooldown as the graph operations. Its saved page count is in `seed_search`, separate from the per-account jobs.

A live run using the data directory checks it every 30 seconds for new or changed HARs. Newly imported handles join the active frontier straight away when the default seed file is in use. Use `-seeds PATH` for a different active roster. HAR imports still build up the default file, but the current crawl keeps the selected roster. Session credentials and request templates are loaded at startup, so restart to use a new login or enable an operation from a newly added capture. The account index, posts, links and saved jobs carry over.

A replies page supplies the target account's posts and some surrounding conversation. The crawler records accounts and directed reply links as it finds them. Follow-list entries can add accounts and directed follow links before any tweet is fetched from those accounts. Partial records are merged by numeric account ID when more details arrive. Accounts with handles can be queued for replies, and accounts whose profiles are marked protected are excluded from the live queue.

Live replies use `UserRepliesTimeline`. If a capture has authenticated search requests but no replies template, `replies-template.json` supplies the missing replies operation path and variables for the same X host. A fresh authenticated replies capture is the first thing to try if X changes the operation or rejects the old session. Follow lists use authenticated templates from a capture of the Following and Followers tabs. The current web operations, `followingQuery` and `followersQuery`, are enabled in the queue as `Following` and `Followers`. Captured verified-follower and mutual-follower lists also contribute links, while live requests use the full lists. If the terminal lists only `UserRepliesTimeline`, the run is collecting reply links and has no live follow-list operation enabled. Add `-incoming` to try collecting publicly indexed incoming replies through the captured search operation.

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

The default world crawl starts with the seeds and accounts one hop away. It widens by a hop when there are no ready jobs within the current depth, no jobs in flight, and another layer of the graph is reachable. Use `-depth N` for a fixed maximum distance. The default in world mode is one page per account per operation. In automatic-depth mode, one in eight graph turns first looks one layer deeper; work in the nearer layers continues in between. Use `-pages N` to collect more. If there is no ready work and the graph cannot widen, the program waits a minute and checks again.

Among eligible accounts with a resolved country, the queue goes first to the country with the fewest accounts sampled for that kind of work, then to the least-sampled supplied location. Replies and focused author searches count towards reading coverage. Following and Followers count towards follow-list coverage. Each account counts once in each group. A standalone profile lookup adds information without counting as a fetched timeline. An account found incidentally on somebody else's replies page enlarges the index. It only counts towards queue coverage when a job for that account has saved a page. Normally profiles with a location but no resolved country come after resolved profiles. One in eight ordinary world graph turns gives preference to an unresolved, nonblank location when one is available. This is a separate turn from the deeper hop. This gives unknown routes a chance to produce new leads. It does not change which accounts qualify in a focused search.

Once geographic priority is tied, optional steering rules apply, followed by depth and pages already fetched. Use `-steer PATH` repeatedly to layer JSON rules. Each rule has a `field` of `location`, `bio`, `name` or `handle`, an integer `weight` and a `contains` array of substrings. Matching weights add together. `-no-steer` ignores those files. `-world=false` turns off geographic priority.

When there is a captured `UserByScreenName` request, xcrawl can fetch fuller profiles for public accounts reached through follows whose location is still blank. By default, after at least six graph turns since the previous profile lookup, a ready follow-list turn is used for one of these profiles if there is a candidate. The terminal calls this operation `ProfileLookup`. It uses the ordinary X pacing and shared cooldown, and leaves an unsuccessful lookup eligible for retry. A successful lookup is recorded even when the profile has no location. Use `-profile-every N` to change the spacing or `-profile-every 0` to turn off enrichment.

## Places

The original profile text stays in `accounts.location`. During a live world crawl, a separate worker sends up to 48 distinct place strings per batch to the Wikidata QLever endpoint. It starts with strings attached to reachable accounts whose replies timelines we have yet to fetch, including people already seen on a follow list, then takes more common strings. Before calling QLever, it checks `country-reference.tsv`, a compact set of [country codes, names and Wikidata IDs](https://github.com/datasets/country-codes). This can interpret explicit country suffixes, translated country names and common abbreviations even while QLever is rate-limited. A flag on its own is kept as a hint without assigning a country. An explicit place and a conflicting flag are left ambiguous. It expands common aliases such as USA and KSA, checks qualifiers such as the country in Paris, France, and can use a US postal suffix when Wikidata also returns a matching US place. The cache leaves cases unresolved when evidence points to different countries. Bare Georgia, Granada, Jersey and RJ stay ambiguous. Bare CABA or caba is treated as the City of Buenos Aires. Title-case Caba stays ambiguous without a qualifier, since it can refer to a municipality in the Philippines. An explicit country takes precedence. A short list of familiar bare city labels, including Abuja, Bangkok, London, Madrid, New York, Paris and Toronto, gets a local default. Explicitly qualified locations such as Lagos, Portugal or London, Ontario, Canada are handled on their own terms. Generic labels such as “here”, “moon” and “Mars” are ignored. Declared locations are clues to where accounts are based.

The cache is `location_countries`. It is keyed by the profile string after SQLite trimming and lowercasing, except that title-case Caba has its own key. It stores the numeric part of the Wikidata country ID. France is `142`, as in `Q142`. A missing cache row means the string is unchecked. Cache statuses are `resolved`, `ambiguous`, `unresolved`, `ignored` and `flag_hint`. Check unusual labels before treating single-account countries as established coverage.

Use `-geo=false` to turn off the background lookup while still using cached results. `go run main.go -geo-local` applies the offline reference, and `go run main.go -geo-batches 2` checks up to two batches without crawling X. QLever receives place strings through a separate client. It has its own rate-limit wait and never receives the X session headers. Gateway errors and timeouts cut the online batch size and space out retries. Offline location matching continues once a minute during that wait, and a failed batch leaves its locations available for a later attempt.

## Sessions and pacing

Keep HARs private. The crawler reads X session headers into memory and groups captures with the same login together. Each usable session gets a worker. Workers share the queue and claim different jobs, with one request at a time per worker and a three-second pause after each request by default.

When X returns 429 or signals that the current allowance is exhausted, new requests wait for the later of the retry or reset time X supplies. The fallback is five minutes. The cooldown is shared and saved in SQLite. Requests already in flight can finish. Other failed jobs are deferred for five minutes so the queue can move on. An HTTP 200 can still carry GraphQL errors. The crawler reports the error code and any recognised reason, saves usable records from a partial response, and leaves that page queued. A GraphQL rate-limit error sets the shared cooldown. A session rejected with HTTP 401 or 403 waits five minutes before its next attempt. Actual throughput depends on response times, database work and the allowance X gives each session. A challenge that requires action in the app must be completed there.

In one run with the three-second setting, a single session completed about 70 mixed requests in seven minutes, including about two dozen Latest searches. X then signalled that the allowance was exhausted after a successful response, and the crawler waited about two minutes for the stated reset. That gives an idea of how the pacing behaves in practice. X can supply a different allowance or reset on another run. QLever returned gateway errors during the same stretch and backed off separately while X collection continued.

## Looking at what we have

The exporters read `world.sqlite` by default and write CSV to stdout. Either accepts another database path as its first argument. The users export includes the original location, bio, Wikidata country ID and lookup status. The tweets export includes author details, reply and conversation identifiers, and timestamps in UTC. Import the ID columns as text in a spreadsheet to preserve every digit.

```sh
./export-users.py > users.csv
./export-tweets.py > tweets.csv
sqlite3 -header -column world.sqlite 'SELECT operation, count(*) AS accounts, sum(pages) AS pages FROM jobs GROUP BY operation;'
```

### Country inventory

The country inventory separates **indexed accounts**, **accounts fetched by any operation**, **replies timelines fetched**, and **posts in the cache**. Posts include material found in other people's conversations. A place example is what someone wrote in their profile, not a verified residence. A country can have posts in the cache and no fetched accounts, which is a useful sign that we have discovery leads there.

The query below gives the Wikidata country IDs, these four counts and the three most common supplied location strings per country. It excludes non-geographic labels such as “World” and gives countries and separately indexed territories their own rows. Check unusual labels and single-account countries before using the results.

```sql
WITH mapped AS (
  SELECT a.id, trim(a.location) AS location, c.country_qid,
         EXISTS (SELECT 1 FROM jobs j WHERE j.account_key = a.id AND j.pages > 0) AS fetched,
         EXISTS (SELECT 1 FROM jobs j WHERE j.account_key = a.id
                 AND j.operation = 'UserRepliesTimeline' AND j.pages > 0) AS replies
  FROM accounts a
  JOIN location_countries c ON c.location = CASE WHEN trim(a.location) COLLATE BINARY = 'Caba'
                             THEN 'Caba' ELSE lower(trim(a.location)) END
  WHERE c.country_qid IS NOT NULL AND c.country_qid <> 51
    AND c.location NOT IN ('world', 'universe', 'decimal', 'places', 'here', 'moon', 'she', 'art', 'lost')
), totals AS (
  SELECT country_qid, count(*) AS indexed, sum(fetched) AS fetched, sum(replies) AS replies,
         sum((SELECT count(*) FROM tweets t WHERE t.author_id = mapped.id)) AS posts
  FROM mapped GROUP BY country_qid
), locations AS (
  SELECT country_qid, min(location) AS location, count(*) AS n,
         row_number() OVER (PARTITION BY country_qid ORDER BY count(*) DESC, lower(location)) AS rank
  FROM mapped GROUP BY country_qid, lower(location)
)
SELECT country_qid, indexed, fetched, replies, posts,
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
| `seed_search` | Number of recurring Latest pages saved and the time of the most recent successful one | Check how much independent seed discovery has run. |
| `jobs`, `job_retry`, `cooldown` | Saved per-account operation state, deferred jobs and the shared X cooldown | Resume collection and distinguish a pause from an empty queue. |

This is an accumulating archive of what the service returned. The country table counts posts by the profile information currently in the index. An account can move between country groups if its profile changes or a place lookup is corrected. A public profile's declared country is a practical way to select material for reading. It does not establish where the author was when they posted.

For example, this lists the ten accounts with the most cached posts among profiles matched to Kenya. It helps identify whether a nominally large country sample consists mainly of posts from a few accounts.

```sql
SELECT a.handle, a.location, count(t.id) AS cached_posts
FROM accounts a
JOIN location_countries c ON c.location = CASE WHEN trim(a.location) COLLATE BINARY = 'Caba'
                             THEN 'Caba' ELSE lower(trim(a.location)) END
LEFT JOIN tweets t ON t.author_id = a.id
WHERE c.country_qid = 114
GROUP BY a.id, a.handle, a.location
ORDER BY cached_posts DESC, a.handle
LIMIT 10;
```

---

## Interpreting the material

The distinction between the discovery of people and the reading of their posts is important throughout this undertaking. An account discovered on a follow list is a lead. An account whose recent posts we have fetched is a source of material for reading. Neither is necessarily a person whose circumstances or opinions we understand.

In examining the material from a particular country, I am interested in several things:

- The number of distinct authors, rather than merely the number of posts.
- The variety of places and conversational circles from which those authors come.
- The languages in which they ordinarily converse.
- The things they discuss when they are not discussing politics.
- The arguments they make, including disagreements with people with whom they otherwise appear to have much in common.
- The distinction between inhabitants of a country, people temporarily abroad, expatriates and their descendants.

Where possible, I want to read a man's remarks in the context of his other remarks and the conversations in which they occurred. A single sentence, however accurately translated, may give a very poor account of what he means.

The country inventory is principally a means of directing further inquiry. It tells me where I have found people, where I have material to read, and where I ought to look next. It is not a league table of the peoples of the world, nor a measure of their political opinions.

The database is the means of the undertaking, not its end. I shall consider the program successful insofar as it helps me understand people whom I would otherwise have understood poorly, discover useful things which I would otherwise not have discovered, and avoid saying foolish things about countries of which I know little.
