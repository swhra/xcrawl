# xcrawl

> *πολλῶν δ᾽ ἀνθρώπων ἴδεν ἄστεα καὶ νόον ἔγνω.*
>
> *Of many men he saw their cities and came to know their minds.*
>
> – Homer, *Odyssey*, I.3

## Purpose

This is my local index of public accounts and conversations on X. I am building it principally because I should like to know more of the minds of men in other parts of the world, particularly those parts about which I presently know very little.

<img width="1237" height="1051" alt="Map of XCrawl-indexed users." src="https://github.com/user-attachments/assets/043f782c-83a1-4726-a385-443c4c131070" />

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

The database contains about **185,000 accounts**, **130,000 distinct posts**, **85,000 reply records** and **115,000 follow links**. Roughly 39,000 profiles supply a location and 135,000 a bio. About 17,000 profiles have usable country or territory matches across 185 current places. About 170 of the 195 countries on the UN-based list are represented.

The world count uses the [UN list of 195 countries](https://unstats.un.org/unsd/ungegn/sessions/3rd_session_2023/documents/GEGN.2_2023_116_CRP.116.pdf#page=4). The table also counts separately indexed places such as Hong Kong, Puerto Rico and Taiwan.

### Posts and connections

The post cache contains material from around 68,000 authors. The world crawl has saved about 4,500 account-operation pages and 1,900 Latest seed-search pages. The active roster contains roughly 65,000 seeds. Profiles can enter the index through someone else's replies, through follow lists or through a broad search before they are fetched directly.

The two graphs include roughly 6,200 reply records and 1,600 follow links between profiles with different mapped countries or territories. Posts are stored once by ID, with separate sightings for the operations that returned them.

### Geographic coverage

This is a rounded inventory from 30 December 2026. About 9,000 profiles with locations still have no cached lookup, with about 8,000 more checked but ambiguous or unresolved. The dashboard reads the current numbers.

The snapshot has profile-location matches in 172 of the 195 countries. The remaining gaps are Albania, Angola, Cape Verde, Comoros, Grenada, Guinea-Bissau, Kiribati, Marshall Islands, Micronesia, Moldova, Nauru, Palau, Republic of the Congo, Samoa, San Marino, Solomon Islands, South Sudan, St. Kitts & Nevis, St. Vincent & Grenadines, São Tomé & Príncipe, Timor-Leste, Tonga, Tunisia. The inventory excludes Antarctica and the historical Yugoslavia label. A current country can appear in the table on the strength of a single profile, and that profile can still need review.

About 140 places have replies timelines from at least five distinct accounts, while about 40 have fewer than five matched profiles altogether. The first pages with dispatch telemetry also include about 60 graph requests at three hops or more, including six at five hops. Across all tracked operations, roughly 275 existing profiles gained a location string.

**Fetched** counts any saved account-operation page, including a profile or follow list. **Replies** counts accounts with a saved replies timeline. **Posts** includes posts collected incidentally. The examples are profile strings, and the language codes describe the cached posts.

| Region | Places represented | Places fetched | Places with five replies timelines or more | Mapped accounts |
|---|---:|---:|---:|---:|
| Asia | ~50 | ~50 | ~45 | ~4,700 |
| Europe | ~45 | ~45 | ~30 | ~3,400 |
| Africa | ~50 | ~50 | ~35 | ~2,600 |
| Latin America and the Caribbean | ~35 | ~35 | ~25 | ~2,700 |
| Oceania | 5–9 | 5–9 | 5–9 | ~275 |
| Northern America | 1–4 | 1–4 | 1–4 | ~3,100 |

| Country or territory | Indexed | Fetched | Replies | Posts | Main languages | Examples of supplied locations |
|---|---:|---:|---:|---:|---|---|
| United States (Q30) | ~2,800 | ~100 | ~60 | ~4,500 | en, es | New York, USA · Los Angeles, CA · California, USA |
| Japan (Q17) | ~1,200 | ~45 | ~35 | ~2,100 | ja, en | 東京 · 北海道 · 東京都 |
| Brazil (Q155) | ~800 | ~60 | ~45 | ~1,900 | pt, en | Rio de Janeiro, Brasil · São Paulo, Brasil · Rio de Janeiro, Brazil |
| United Kingdom (Q145) | ~800 | ~50 | ~35 | ~1,700 | en, ar | London, England · London · Manchester, England |
| India (Q668) | ~700 | ~40 | ~25 | ~1,400 | en, hi | New Delhi, India · Mumbai · Mumbai, India |
| Nigeria (Q1033) | ~700 | ~45 | ~35 | ~1,500 | en, in | Lagos, Nigeria · Abuja, Nigeria · Lagos |
| France (Q142) | ~475 | ~40 | ~30 | ~1,300 | fr, en | Paris, France · Paris · Ile-de-France, France |
| Spain (Q29) | ~425 | ~45 | ~35 | ~1,300 | es, en | Madrid · Madrid, Comunidad de Madrid · Madrid, España |
| South Africa (Q258) | ~375 | ~30 | 10–19 | ~800 | en, in | Johannesburg, South Africa · Cape Town, South Africa · Pretoria, South Africa |
| Argentina (Q414) | ~350 | ~40 | ~35 | ~1,100 | es, en | Buenos Aires, Argentina · Ciudad Autónoma de Buenos Aire · Buenos Aires |
| Türkiye (Q43) | ~350 | ~25 | 10–19 | ~700 | tr, en | İstanbul, Türkiye · Turkey · Ankara, Türkiye |
| Saudi Arabia (Q851) | ~325 | ~35 | ~20 | ~800 | ar, zxx | المملكة العربية السعودية · Kingdom of Saudi Arabia · Riyadh |
| Canada (Q16) | ~325 | ~45 | ~35 | ~1,200 | en, fr | Toronto, Ontario · Toronto · Montréal, Québec |
| Mexico (Q96) | ~275 | ~40 | ~30 | ~1,000 | es, en | Monterrey, Nuevo León · CDMX · Ciudad de México |
| Kenya (Q114) | ~275 | ~25 | 10–19 | ~700 | en, in | Nairobi, Kenya · Nairobi · Mombasa, Kenya |
| Colombia (Q739) | ~250 | ~35 | ~30 | ~1,000 | es, zxx | Bogotá, D.C., Colombia · Medellín, Colombia · Cali, Colombia |
| Germany (Q183) | ~225 | ~20 | 10–19 | ~600 | en, de | Deutschland · Berlin, Germany · Berlin, Deutschland |
| Pakistan (Q843) | ~200 | 10–19 | 10–19 | ~600 | ur, en | Islamabad, Pakistan · Lahore, Pakistan · Karachi, Pakistan |
| Indonesia (Q252) | ~200 | ~25 | 10–19 | ~600 | in, en | Jakarta · Jakarta, Indonesia · Bandung |
| Australia (Q408) | ~175 | ~25 | 10–19 | ~600 | en, zh | Melbourne, Victoria · Sydney, Australia · Sydney, New South Wales |
| Chile (Q298) | ~175 | ~35 | ~25 | ~800 | es, en | Santiago, Chile · Santiago de Chile · Viña del Mar, Chile |
| Ukraine (Q212) | ~175 | 10–19 | 10–19 | ~500 | uk, en | Україна · Kyiv · Kyiv, Ukraine |
| Uganda (Q1036) | ~150 | 10–19 | 10–19 | ~425 | en, in | Kampala, Uganda · Kampala · Mbarara, Uganda |
| Poland (Q36) | ~150 | 10–19 | 10–19 | ~400 | pl, tr | Warsaw, Poland · Warszawa, Polska · Kraków, Polska |
| Netherlands (Q55) | ~125 | 10–19 | 10–19 | ~400 | en, nl | Nederland · The Netherlands · Amsterdam, The Netherlands |
| Hong Kong (Q8646) | ~100 | 10–19 | 10–19 | ~350 | zh, ja | 香港 · HONGKONG · Wan Chai District, Hong Kong |
| Iran (Q794) | ~100 | 10–19 | 10–19 | ~350 | fa, ar | Tehran · تهران · shiraz |
| Israel (Q801) | ~100 | ~25 | 10–19 | ~600 | iw, en | ישראל · Tel Aviv · Jerusalem |
| Russia (Q159) | ~100 | 10–19 | 10–19 | ~375 | ru, en | Moscow, Russia · Россия · Москва, Россия |
| Thailand (Q869) | ~100 | 10–19 | 10–19 | ~350 | th, en | Bangkok, Thailand · Bangkok · BKK, Thailand |
| Uruguay (Q77) | ~100 | ~20 | 10–19 | ~600 | es, zxx | Montevideo, Uruguay · Montevideo · Maldonado, Uruguay |
| Ghana (Q117) | ~100 | 10–19 | 10–19 | ~375 | en, zxx | Accra, Ghana · Greater Accra, Ghana · Accra |
| Venezuela (Q717) | ~100 | ~25 | 10–19 | ~600 | es, zxx | Caracas, Venezuela · Caracas · Maracaibo, Venezuela |
| Bangladesh (Q902) | ~90 | 10–19 | 10–19 | ~350 | en, bn | Dhaka, Bangladesh · Chittagong, Bangladesh · Rajshahi, Bangladesh |
| Egypt (Q79) | ~90 | 10–19 | 10–19 | ~375 | ar, zxx | Cairo, Egypt · القاهرة, مصر · Alexandria, Egypt |
| Finland (Q33) | ~90 | 10–19 | 10–19 | ~375 | fi, en | Helsinki · Helsinki, Finland · Suomi |
| United Arab Emirates (Q878) | ~80 | 10–19 | 10–19 | ~325 | en, zxx | Dubai, United Arab Emirates · Dubai · UAE |
| Sweden (Q34) | ~80 | 10–19 | 10–19 | ~350 | en, sv | Stockholm, Sweden · Sverige · Stockholm |
| Italy (Q38) | ~80 | 10–19 | 10–19 | ~350 | it, en | Italia · Emilia Romagna, Italy · Firenze |
| South Korea (Q884) | ~70 | 10–19 | 10–19 | ~300 | ko, en | 대한민국 · Republic of Korea · Seoul |
| Ireland (Q27) | ~70 | 10–19 | 10–19 | ~375 | en, es | Dublin City, Ireland · Cork, Ireland · Dublin, Ireland |
| Paraguay (Q733) | ~70 | 10–19 | 10–19 | ~400 | es, en | Asuncion, Paraguay · Asunción, Paraguay · Asuncion |
| Vietnam (Q881) | ~70 | 10–19 | 10–19 | ~350 | vi, en | Ho Chi Minh, Vietnam · Hanoi, Vietnam · Viet Nam |
| China (Q148) | ~70 | 10–19 | 10–19 | ~325 | zh, en | 中国 · Beijing · hangzhou |
| Lebanon (Q822) | ~70 | 10–19 | 10–19 | ~325 | ar, en | Beirut · Beirut, Lebanon · لبنان |
| Mongolia (Q711) | ~70 | 10–19 | 10–19 | ~300 | ru, en | Ulaanbaatar, Mongolia · Ulaanbaatar · Burkhan Khaldun, Mongolia |
| Switzerland (Q39) | ~70 | 10–19 | 10–19 | ~350 | en, pt | Geneva, Switzerland · Schweiz · Lausanne, Switzerland |
| Zimbabwe (Q954) | ~70 | 10–19 | 10–19 | ~350 | en, in | Harare, Zimbabwe · Bulawayo, Zimbabwe · Harare |
| Ecuador (Q736) | ~60 | 10–19 | 10–19 | ~350 | es, zxx | Guayaquil, Ecuador · Quito, Ecuador · Guayaquil |
| Senegal (Q1041) | ~60 | 10–19 | 10–19 | ~325 | fr, ht | Dakar · Sénégal · Dakar, Senegal |
| Tanzania (Q924) | ~60 | 10–19 | 10–19 | ~325 | in, en | Dar es Salaam, Tanzania · Arusha, Tanzania · Kilimanjaro, Tanzania |
| Cameroon (Q1009) | ~60 | 10–19 | 10–19 | ~300 | fr, en | Littoral, Cameroon · Centre, Cameroon · Douala |
| Dominican Republic (Q786) | ~60 | 10–19 | 10–19 | ~325 | es, pt | Santo Domingo · Constanza, Dominican Republic · Santiago, Dominican Republic |
| Namibia (Q1030) | ~60 | 10–19 | 10–19 | ~325 | en, tl | Windhoek · Ongwediva · Swakopmund |
| Kuwait (Q817) | ~60 | 10–19 | 10–19 | ~375 | ar, en | الكويت · The Capital, Kuwait · Kuwait 🇰🇼 |
| Zambia (Q953) | ~60 | 10–19 | 10–19 | ~300 | en, tl | Lusaka, Zambia · Lusaka · Copperbelt, Zambia |
| Norway (Q20) | ~60 | 10–19 | 10–19 | ~300 | en, no | Oslo, Norway · Norge · Oslo |
| Belgium (Q31) | ~60 | 10–19 | 10–19 | ~350 | en, nl | Antwerp, Belgium · Brussels · Bruxelles |
| Peru (Q419) | ~50 | 10–19 | 10–19 | ~325 | es, en | Lima, Peru · Lima, Perú · Perú |
| Portugal (Q45) | ~50 | 10–19 | 10–19 | ~250 | pt, en | Lisbon, Portugal · Lisboa, Portugal · Aveiro, Portugal |
| Taiwan (Q865) | ~50 | 10–19 | 10–19 | ~300 | zh, ja | Taipei City, Taiwan · New Taipei City, Taiwan · Taichung City, Taiwan |
| Botswana (Q963) | ~50 | 5–9 | 5–9 | ~250 | en, tl | Gaborone, Botswana · Gaborone · Maun |
| Ethiopia (Q115) | ~50 | 10–19 | 10–19 | ~375 | en, am | Addis Ababa, Ethiopia · Addis Ababa · Ethiopia 🇪🇹 |
| Malawi (Q1020) | ~50 | 10–19 | 10–19 | ~300 | en, in | Lilongwe · Lilongwe, Malawi · Blantyre, Malawi |
| Guatemala (Q774) | ~45 | 10–19 | 10–19 | ~325 | es, en | Ciudad de Guatemala · Antigua Guatemala · Antigua, Guatemala. |
| Malaysia (Q833) | ~45 | 10–19 | 10–19 | ~300 | en, in | Kuala Lumpur · Kuching, Sarawak · Selangor, Malaysia |
| Maldives (Q826) | ~45 | 10–19 | 10–19 | ~325 | en, dv | Male', Maldives · Maldives 🇲🇻 |
| Singapore (Q334) | ~45 | 10–19 | 10–19 | ~325 | zh, en | 新加坡 · Central Region, Singapore · North-East Region, Singapore |
| New Zealand (Q664) | ~45 | 10–19 | 10–19 | ~250 | en, in | Auckland, New Zealand · Christchurch City, New Zealand · Auckland |
| Oman (Q842) | ~45 | 10–19 | 10–19 | ~350 | ar, zxx | سلطنة عمان · Muscat, Oman · مسقط, سلطنة عمان |
| Côte d’Ivoire (Q1008) | ~45 | 10–19 | 10–19 | ~300 | fr, en | Côte d'Ivoire · Abidjan · Ivory Coast |
| Panama (Q804) | ~45 | 10–19 | 10–19 | ~325 | es, zxx | Panama City, Panama · Ciudad de Panamá · Ciudad de Panamá, Panamá |
| Uzbekistan (Q265) | ~45 | 10–19 | 10–19 | ~275 | tr, in | Tashkent · Tashkent, Uzbekistan · Uzbekistan, Tashkent |
| Sri Lanka (Q854) | ~40 | 10–19 | 10–19 | ~275 | en, si | Colombo, Sri Lanka · Colombo · boralesgamuwa |
| Andorra (Q228) | ~40 | 10–19 | 10–19 | ~450 | ca, zxx | Canillo, Andorra · Andorra la Vella, Andorra · Andorra la Vieja, Andorra |
| Austria (Q40) | ~40 | 10–19 | 10–19 | ~325 | de, en | Österreich · Vienna, Austria · Vienna |
| Rwanda (Q1037) | ~40 | 10–19 | 10–19 | ~275 | en, tl | Kigali · Kigali, Rwanda · Nyanza |
| Cyprus (Q229) | ~35 | 10–19 | 10–19 | ~300 | el, en | Nicosia, Cyprus · Nicosia · Cyprus, Limassol |
| Greece (Q41) | ~35 | 10–19 | 10–19 | ~300 | el, en | Athens, Greece · Attiki, Greece · Anatoliki Mani, Greece |
| Myanmar (Q836) | ~35 | 10–19 | 10–19 | ~325 | my, en | Myanmar 🇲🇲 · Myanmar🇲🇲 |
| Yemen (Q805) | ~35 | 10–19 | 10–19 | ~275 | ar, zxx | تعز · صنعاء · ibb |
| Nepal (Q837) | ~35 | 10–19 | 10–19 | ~275 | en, ne | kathmandu · kathmandu, Nepal · jumla |
| Iraq (Q796) | ~35 | 10–19 | 10–19 | ~325 | ar, en | العراق · بغداد · Abu Ghraib |
| Latvia (Q211) | ~35 | 5–9 | 5–9 | ~200 | lv, en | Riga, Latvia · Riga · Jūrmala |
| Montenegro (Q236) | ~35 | 5–9 | 5–9 | ~225 | ru, en | Podgorica · Bar, Montenegro · Herceg Novi, Montenegro |
| Qatar (Q846) | ~35 | 10–19 | 10–19 | ~350 | ar, en | Doha, Qatar · الدوحة - قطر · Qatar 🇶🇦 |
| Costa Rica (Q800) | ~35 | 10–19 | 10–19 | ~325 | es, ja | San José, Costa Rica · Alajuela · Alajuela, Costa Rica |
| Denmark (Q35) | ~35 | 10–19 | 10–19 | ~300 | en, da | Danmark · Copenhagen, Denmark · Copenhagen |
| Fiji (Q712) | ~30 | 10–19 | 5–9 | ~175 | en, de | Suva, Fiji · Kadavu · Lautoka, Fiji |
| Cuba (Q241) | ~30 | 10–19 | 10–19 | ~375 | es, en | La Habana, Cuba · Havana · Cuba 🇨🇺 |
| Czechia (Q213) | ~30 | 10–19 | 10–19 | ~275 | en, cs | Prague, Czech Republic · Prague · Czech Republic |
| Jordan (Q810) | ~30 | 10–19 | 10–19 | ~250 | ar, en | Amman · المملكة الأردنية الهاشمية · Irbid |
| Philippines (Q928) | ~30 | 10–19 | 10–19 | ~300 | en, tl | Manila, Philippines · Pampanga · Quezon City |
| Algeria (Q262) | ~25 | 10–19 | 10–19 | ~275 | ar, fr | Algiers · Algérie · Sétif |
| Estonia (Q191) | ~25 | 10–19 | 10–19 | ~275 | et, en | Tallinn, Estonia · ESTLAND · Estonia, Tallinn |
| Puerto Rico (Q1183) | ~25 | 10–19 | 10–19 | ~275 | es, en | Puerto Rico, USA · SAN JUAN, PUERTO RICO · Bayamón, Puerto Rico |
| Eswatini (Q1050) | ~25 | 5–9 | 5–9 | ~200 | en, in | Swaziland · Mbabane, Eswatini · Hhohho Eswatini |
| Libya (Q1016) | ~25 | 10–19 | 10–19 | ~275 | ar, zxx | BENGHAZI · ليبيا · Bani Walid, Libya |
| Sudan (Q1049) | ~25 | 10–19 | 5–9 | ~200 | ar, en | Khartoum · السودان · nil |
| Lesotho (Q1013) | ~20 | 5–9 | 5–9 | ~175 | en, in | Maseru · Maseru, Lesotho · Butha-Buthe |
| Mali (Q912) | ~20 | 5–9 | 5–9 | ~200 | fr, en | Bamako · Timbuktu · Bamako - Mali |
| Sierra Leone (Q1044) | ~20 | 5–9 | 5–9 | ~175 | en, es | Freetown,Sierra Leone · Freetown · Sierra Leone, Freetown |
| Niger (Q1032) | ~20 | 5–9 | 5–9 | ~250 | fr, en | niamey · Niamey, Niger · Niger 🇳🇪 |
| Honduras (Q783) | ~20 | 5–9 | 5–9 | ~175 | es, zxx | San Pedro Sula · San Pedro Sula, Honduras · Tegucigalpa |
| Jamaica (Q766) | ~20 | 5–9 | 5–9 | ~150 | en, zxx | Kingston, Jamaica · Jamaica 🇯🇲 · Jamaica. |
| Serbia (Q403) | ~20 | 5–9 | 5–9 | ~175 | sr, de | Belgrade · Beograd · Apatin |
| Kyrgyzstan (Q813) | 10–19 | 5–9 | 5–9 | ~225 | ru, en | Bishkek · Bishkek, Kyrgyzstan · Бишкек |
| Syria (Q858) | 10–19 | 5–9 | 5–9 | ~175 | ar, pt | سوريا · aju · Damascus |
| Bhutan (Q917) | 10–19 | 5–9 | 5–9 | ~200 | en, zxx | Thimphu · Thimphu, Bhutan · Thimphu, BHUTAN. |
| El Salvador (Q792) | 10–19 | 5–9 | 5–9 | ~250 | es, en | El Salvador 🇸🇻 · San Miguel, El Salvador · San Salvador, El Salvador |
| Kazakhstan (Q232) | 10–19 | 5–9 | 5–9 | ~175 | ru, en | Aktau · Almaty · Astana, Kazakhstan |
| Papua New Guinea (Q691) | 10–19 | 5–9 | 5–9 | ~175 | en, tr | Port Moresby, Papua New Guinea · Papua New Guinea 🇵🇬 · Papua yeni gine |
| Togo (Q945) | 10–19 | 5–9 | 5–9 | ~200 | fr, zxx | dapaong · lome · Sokode |
| Bolivia (Q750) | 10–19 | 5–9 | 5–9 | ~225 | es, zxx | Santa Cruz, Bolivia · La Paz, Bolivia · La Paz - Bolivia |
| Democratic Republic of the Congo (Q974) | 10–19 | 5–9 | 5–9 | ~225 | fr, en | Kinshasa · Kabambare,Maniema🇨🇩 · République Démocratique Du Congo |
| Haiti (Q790) | 10–19 | 5–9 | 5–9 | ~225 | ht, es | Haïti · Port-au-Prince, Haiti · Port-au-Prince, Ouest, Haiti |
| Morocco (Q1028) | 10–19 | 5–9 | 5–9 | ~175 | ar, zh | Casablanca · rabat · Agadir, Morocco |
| Slovenia (Q215) | 10–19 | 5–9 | 5–9 | ~225 | sl, ko | Ljubljana · PLAVE · Celje |
| Afghanistan (Q889) | 10–19 | 5–9 | 5–9 | ~175 | en, ps | Afghanistan KABUL · Afghanistan, Kabul · Kabul - Afghanistan |
| Bahrain (Q398) | 10–19 | 5–9 | 5–9 | ~175 | ar, en | البحرين · Hamad town · Manama, Bahrain |
| Chad (Q657) | 10–19 | 5–9 | 5–9 | ~150 | fr, in | Tchad · N'Djamena |
| Romania (Q218) | 10–19 | 5–9 | 5–9 | ~250 | en, ro | Bucharest, Romania · Bucharest · Constanza |
| Armenia (Q399) | 10–19 | 5–9 | 5–9 | ~150 | fa, ru | Teh · Yerevan · Armenia 🇦🇲🇪🇺 |
| Azerbaijan (Q227) | 10–19 | 5–9 | 5–9 | ~200 | ru, tr | Azerbaijan, Baku · Baku · Баку |
| Hungary (Q28) | 10–19 | 5–9 | 5–9 | ~225 | en, hu | Budapest, Hungary · Budapest · Budapest, Hungría |
| Lithuania (Q37) | 10–19 | 5–9 | 5–9 | ~225 | en, ru | Vilnius, Lithuania · Vilnius · Death Valley |
| Palestine (Q219060) | 10–19 | 5–9 | 5–9 | ~200 | en, ar | Gaza, Palestine · Palestine, gaza · Palestine- Gaza 🇵🇸🇵🇸 |
| Belize (Q242) | 5–9 | 5–9 | 5–9 | ~60 | en, ar | Belize City, Belize · Caye Caulker , Belize · Orange Walk , Belize |
| Burkina Faso (Q965) | 5–9 | 5–9 | 5–9 | ~175 | fr, en | FAFO · Gourma · MIA |
| Guyana (Q734) | 5–9 | 5–9 | 5–9 | ~200 | en, es | Georgetown, Guyana |
| Gambia (Q1005) | 5–9 | 5–9 | 5–9 | ~125 | en, ko | Gambia 🇬🇲 · Gambia 🇬🇲🇬🇲🇬🇲🇬🇲 · The Gambia 🇬🇲 |
| Guadeloupe (Q17012) | 5–9 | 5–9 | 1–4 | ~125 | fr, en | Sud Basse-Terre, Guadeloupe |
| Mayotte (Q17063) | 5–9 | 5–9 | 5–9 | ~125 | fr, en | — |
| Belarus (Q184) | 5–9 | 5–9 | 5–9 | ~125 | ru, uk | Беларусь · Astraviec · Belarus, Minsk |
| Tajikistan (Q863) | 5–9 | 5–9 | 5–9 | ~125 | ru, en | Dushanbe · Dushanbe, Tajikistan · Tajikistan, Dushanbe |
| Vanuatu (Q686) | 5–9 | 5–9 | 5–9 | ~150 | en, tl | Port Vila, Vanuatu |
| Bulgaria (Q219) | 5–9 | 5–9 | 5–9 | ~100 | tr, de | Dünya · Bulgaria, Plovdiv · Bulgarien |
| Burundi (Q967) | 5–9 | 1–4 | 1–4 | ~150 | fr, en | Burundi Bujumbura 🇧🇮 |
| Georgia (Q230) | 5–9 | 5–9 | 5–9 | ~100 | ru, fr | Tbilisi · Batumi, Georgia · Géorgie |
| Mauritania (Q1025) | 5–9 | 5–9 | 5–9 | ~100 | ar, zxx | الطينطان · Nouakchott, Mauritania · النعمة |
| Iceland (Q189) | 5–9 | 5–9 | 5–9 | ~100 | en, ru | Island · Reykjavik · Reykjavik, Iceland |
| Madagascar (Q1019) | 5–9 | 5–9 | 5–9 | ~100 | fr, es | Antananarivo · مدغشقر |
| Nicaragua (Q811) | 5–9 | 1–4 | 1–4 | ~80 | es, de | — |
| Luxembourg (Q32) | 1–4 | 1–4 | 1–4 | ~125 | en, fr | Esch-sur-Alzette, Luxembourg · Hesperange, Luxembourg · luxemburg |
| Martinique (Q17054) | 1–4 | 1–4 | 1–4 | ~60 | fr, ht | — |
| Monaco (Q235) | 1–4 | 1–4 | 1–4 | ~90 | en, es | Mónaco |
| North Korea (Q423) | 1–4 | 1–4 | 1–4 | ~80 | en, in | Pyongyang |
| Slovakia (Q214) | 1–4 | 1–4 | 1–4 | ~90 | en, pt | EU, Slovakia · Hybe |
| Benin (Q962) | 1–4 | 1–4 | 1–4 | ~60 | fr, en | Cotonou, BENIN · Ouidah, Bénin |
| Croatia (Q224) | 1–4 | 1–4 | 1–4 | ~60 | en, zh | Zagreb |
| Isle of Man (Q9676) | 1–4 | 1–4 | 1–4 | ~45 | en, fr | Douglas, Isle of Man |
| Liberia (Q1014) | 1–4 | 1–4 | 1–4 | ~70 | en, pt | — |
| Somalia (Q1045) | 1–4 | 1–4 | 1–4 | ~60 | en, fr | Somalie |
| Trinidad & Tobago (Q754) | 1–4 | 1–4 | 1–4 | ~60 | en | Trinidad and Tobago |
| Vatican City (Q237) | 1–4 | 1–4 | 1–4 | ~175 | es, en | Ciudad del Vaticano · Vaticano |
| Bahamas (Q778) | 1–4 | 1–4 | 1–4 | ~40 | en, zh | cat island |
| Eritrea (Q986) | 1–4 | 1–4 | 1–4 | ~20 | am, en | Rahayta, Eritrea |
| Gabon (Q1000) | 1–4 | 1–4 | 1–4 | ~35 | fr, zxx | Libreville |
| Laos (Q819) | 1–4 | 1–4 | 1–4 | ~40 | lo, en | — |
| Malta (Q233) | 1–4 | 1–4 | 1–4 | ~45 | ar, en | — |
| Mozambique (Q1029) | 1–4 | 1–4 | 1–4 | ~40 | es, en | MoMA |
| New Caledonia (Q33788) | 1–4 | 1–4 | 1–4 | ~50 | es, en | Noumea, New Caledonia · Nueva Caledonia |
| North Macedonia (Q221) | 1–4 | 1–4 | 1–4 | ~40 | tr, en | Skopje, North Macedonia |
| Seychelles (Q1042) | 1–4 | 1–4 | 1–4 | ~45 | fr, en | — |
| Tuvalu (Q672) | 1–4 | 1–4 | 1–4 | ~80 | en, zxx | Funafuti, Tuvalu |
| Antigua & Barbuda (Q781) | 1–4 | 1–4 | 1–4 | ~20 | es, ht | Antigua y Barbuda |
| Barbados (Q244) | 1–4 | 1–4 | 1–4 | ~20 | en | — |
| Bosnia and Herzegovina (Q225) | 1–4 | 1–4 | 1–4 | ~20 | in, tl | Sarajevo |
| Brunei (Q921) | 1–4 | 1–4 | 1–4 | ~20 | en, tr | — |
| Cambodia (Q424) | 1–4 | 1–4 | 1–4 | ~20 | pl, en | Kambodża |
| Cayman Islands (Q5785) | 1–4 | 1–4 | 1–4 | ~20 | en | — |
| Central African Republic (Q929) | 1–4 | 1–4 | 1–4 | ~35 | fr, et | République Centrafricaine |
| Djibouti (Q977) | 1–4 | 1–4 | 1–4 | ~20 | ar | — |
| Dominica (Q784) | 1–4 | 1–4 | 1–4 | ~20 | fr, en | Dominique |
| Equatorial Guinea (Q983) | 1–4 | 1–4 | 1–4 | ~20 | en, in | — |
| Faroe Islands (Q4628) | 1–4 | 1–4 | 1–4 | ~20 | en | Argir |
| Guam (Q16635) | 1–4 | 1–4 | 1–4 | ~20 | ja, en | — |
| Guernsey (Q25230) | 1–4 | 1–4 | 1–4 | ~20 | en, lv | Saint Sampson, Guernsey |
| Guinea (Q1006) | 1–4 | 1–4 | 1–4 | ~30 | fr, en | Guinée |
| Liechtenstein (Q347) | 1–4 | 1–4 | 1–4 | ~20 | en, in | Vaduz, Liechtenstein |
| Mauritius (Q1027) | 1–4 | 1–4 | 1–4 | ~20 | fr, en | — |
| Réunion (Q17070) | 1–4 | 1–4 | 1–4 | ~20 | fr | La Réunion |
| St. Lucia (Q760) | 1–4 | 1–4 | 1–4 | ~45 | en | Saint Lucia |
| Suriname (Q730) | 1–4 | 1–4 | 1–4 | ~25 | es, en | Paramaribo |
| Turkmenistan (Q874) | 1–4 | 1–4 | 1–4 | ~20 | tr | 🇹🇲 TÜRKMENİSTAN |
| Turks & Caicos Islands (Q18221) | 1–4 | 1–4 | 1–4 | ~25 | en, eu | Turks and Caicos Islands |

The [country inventory query](#country-inventory) reads the live database. Use it to compare the dated inventory with what is in the database now.

## Running it

From this directory, with Go 1.23 or newer, CGO and a C compiler:

```sh
go run main.go
go run main.go -live
```

The first command imports the captures and prepares the queue without making requests to X. The second does that and then starts or resumes collection. On a Mac, use `caffeinate -i go run main.go -live` for an overnight run. Stop it with Ctrl-C. The database keeps completed pages, cursors and the current X cooldown. There is no total request cap.

The crawler reads the `.har` files directly in `~/data`. Use `-data /path/to/captures` for another directory. Repeating `-har PATH` selects specific files in place of scanning the directory. The default database is `world.sqlite`. Use `-db PATH` for a different one, and `-json PATH` to import an earlier tweet or profile export.

## Dashboard

```sh
go run main.go -web
go run main.go -live
```

The first command opens a read-only view of the existing database. It can run while another process is crawling and needs no HAR files. The second serves the dashboard by default from the same process as the world crawl, so you can give a country priority or clear the preference while it runs. Priority favours eligible accounts already located in that country, including accounts outside the existing queue. The crawler continues to discover accounts worldwide, observes its usual cooldowns, and forgets the preference when restarted.

Open [the dashboard](http://127.0.0.1:8787) in your browser. It listens only on this machine. Use `-web-port` to run it on a different port or `-no-web` to disable it during a live crawl. The full-window map, totals and any open country view refresh every 20 seconds. Open the location backlog beneath the totals to see unchecked profiles and distinct strings, the change since an earlier saved observation, and current country matches by resolver. Older matches are listed without a recorded source. The crawl saves a backlog observation each minute and keeps a week of observations. The status capsule shows the crawl state and net additions per minute over the last five minutes of dashboard observations. The map uses OpenStreetMap tiles and Natural Earth boundaries. For coverage purposes, the Somalia outline includes Somaliland. Select a place on the map or find it in the Countries list. The overlay shows accounts and posts in a compact list, with the profile location by the author. Download or copy the entire selection as CSV. A post is grouped by its author's resolved profile location. A grey country has no resolved accounts in the database.

## What it follows

### The starting roster

The handles in `world-seeds.txt` come from a brute search on X's **Latest** tab for `-filter:retweets`. There is no particular significance to the restriction. The search box needs an actual query, and there is no blank query meaning “give me everything”, so excluding retweets seemed as innocuous and defensible a condition as any. This gives the crawl a broad opening on recent public posts. It still reflects what X returned at the time, who was posting then, and which pages were captured.

When xcrawl imports a HAR, it appends any new handles found in supported public profile, search, timeline, conversation or follow-list responses. It keeps the existing roster and deduplicates handles without regard to case. A capture of loaded profiles from places that are thin in the index can give the world crawl new starting points. The seed file contains only handles and can be used directly without the captures or database.

With an authenticated search template, live discovery takes a fresh first page from Latest after every two graph requests by default. It spends one in ten searches on a quoted place name or capital, cycling through leads such as Tunis, Luanda, Chișinău and Port Moresby. Otherwise it alternates the broad `-filter:retweets` query with the same query plus one rotating language filter, including Arabic, French, Swahili, Spanish, Indonesian, Portuguese, Hausa and Amharic. Swahili and Hausa get half as many turns as each of the other languages after their early searches returned empty pages. This gives other language communities regular chances to enter the queue. The filter depends on X recognising the language of a post, and the same language can lead to many countries. Those pages can bring in authors from outside the current network. We save the posts and profile details, keep the reply links, and add newly encountered handles to `world-seeds.txt`. The default active roster takes those seeds straight into the queue. A custom roster keeps its scope. Use `-seed-every N` to change the mix or `-seed-every 0` to turn off recurring seed searches. Focused searches by country or area stay within their chosen scope.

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

The default world crawl starts with seeds and their immediate neighbours. Two turns in every eight try deeper layers, cycling from two through five hops at startup. If the selected layer has no eligible work, the dispatcher tries nearer layers. It refreshes the deeper frontier periodically even while shallow work is available. Other turns periodically prefer unresolved locations, accounts encountered on pages from countries with little sampled material, and a random eligible account. An association with a country only affects queue priority. Use `-depth N` to set a fixed maximum and disable automatic excursions. The default is one page per account per operation. Use `-pages N` to collect more.

Among eligible accounts with a resolved country, the queue goes first to the country with the fewest accounts sampled for that kind of work, then to the least-sampled supplied location. Replies and focused author searches count towards reading coverage. Following and Followers count towards follow-list coverage. Each account counts once in each group. A standalone profile lookup adds information without counting as a fetched timeline. An account found incidentally on somebody else's replies page enlarges the index. It only counts towards queue coverage when a job for that account has saved a page. Normally profiles with a location but no resolved country come after resolved profiles. One in eight ordinary world graph turns gives preference to an unresolved, nonblank location when one is available. This is a separate turn from the deeper hop. This gives unknown routes a chance to produce new leads. It does not change which accounts qualify in a focused search.

Once geographic priority is tied, optional steering rules apply, followed by depth and pages already fetched. Use `-steer PATH` repeatedly to layer JSON rules. Each rule has a `field` of `location`, `bio`, `name` or `handle`, an integer `weight` and a `contains` array of substrings. Matching weights add together. `-no-steer` ignores those files. `-world=false` turns off geographic priority.

When there is a captured `UserByScreenName` request, xcrawl can fetch fuller profiles for public accounts reached through follows whose location is still blank. By default, after at least six graph turns since the previous profile lookup, a ready follow-list turn is used for one of these profiles if there is a candidate. The terminal calls this operation `ProfileLookup`. It uses the ordinary X pacing and shared cooldown, and leaves an unsuccessful lookup eligible for retry. A successful lookup is recorded even when the profile has no location. Use `-profile-every N` to change the spacing or `-profile-every 0` to turn off enrichment.

## Places

The original profile text stays in `accounts.location`. The resolver stores the numeric Wikidata country ID separately, along with a city or region ID when it can identify one. The cache is keyed by the supplied string after SQLite trimming and lowercasing, with a case-sensitive exception for Caba. France is stored as `142`, corresponding to `Q142`. A missing row in `location_countries` means there is no saved decision. A failed offline attempt can still be recorded in `offline_misses`. Saved outcomes include resolved, ambiguous, unresolved, ignored and flag hint. A flag by itself is a clue. A country assignment describes a profile's stated location, which may differ from where its author posted.

The dashboard separates strings already tried offline from those with no recorded offline check. The `offline_misses` table records the rules version and catalogue timestamp for unsuccessful checks. The worker reconsiders these strings on the full pass. The recorded miss saves a repeat write. It does not prevent another attempt. The online queue can also revisit unresolved and ambiguous decisions after 30 days. Ignored strings and lone flags are outside that queue.

The offline worker checks new strings every five seconds and revisits the full backlog about once a minute. It uses the bundled country names, codes and abbreviations, an offline list of capitals and major cities from [Natural Earth](https://www.naturalearthdata.com/downloads/10m-cultural-vectors/10m-populated-places/), and earlier cached matches. The same location can be reused across differences in spacing, Unicode composition and punctuation when the cached evidence agrees. Explicit country qualifiers are useful for shared place names. La Paz, Bolivia can be placed even though bare La Paz has several possible matches. A conflicting flag or conflicting countries leave the string ambiguous.

### The place catalogue

Put `catalogue.bin` beside `main.go` and run xcrawl from that directory. Use `-catalogue /path/to/catalogue.bin` for another file. Set `-catalogue=""` to use the other offline references alone. The catalogue is optional. The reader in `internal/catalogue` accepts versions 2 and 3 of the gzip-compressed `NCAT` format. The place records supply names, aliases, Wikidata IDs, administrative parents and country codes.

The worker builds a place index in memory and reloads it when the file changes. A distinctive bare name such as Sarajevo can match when the catalogue points to one plausible country. When candidate places within that country disagree on the city, xcrawl keeps the country only. Cross-country conflicts and generic names need a qualifier. A small bundled list supplies additional reviewed catalogue matches. These results are provisional and eligible for online review after a day. Agreement confirms the match, a conflicting country returns the string to the ambiguous queue, and an inconclusive result leaves it provisional for another attempt.

### Online lookup and the backlog

The online worker runs separately from the offline matcher and the X crawl. It sends up to 48 strings per round to QLever, with a five-second pause after each live round. Reachable accounts and common strings take precedence. When both queues are full, three quarters of the batch go to missing or inconclusive country matches and the rest to finer locations and provisional catalogue matches. Either queue can use spare capacity. If QLever fails or is cooling down, the official Wikidata Query Service can check a batch once a minute on its own cooldown. It starts at 16 strings and grows by four per full successful batch up to 48. Failures reduce the batch and extend the wait. Both query Wikidata, so agreement gives little protection against a mistake in Wikidata itself. Both services receive place strings only, and a failed batch leaves the strings available for retry.

The dashboard shows unchecked profiles and distinct strings, measured changes in the backlog, and current matches by resolver. Country matches made before source tracking are listed as unattributed. Use `go run main.go -geo-local` for a single offline pass or `go run main.go -geo-batches 2` for a limited online pass. Both can work on the database without making requests to X. `-geo=false` turns off recurring location work while retaining existing matches.

## Sessions and pacing

Keep HARs private. The crawler reads X session headers into memory and groups captures with the same login together. Each usable session gets a worker. Workers share the queue and claim different jobs, with one request at a time per worker and a four-second pause after each request by default.

When X returns 429 or signals that the current allowance is exhausted, new requests wait for the later of the retry or reset time X supplies. The fallback is five minutes. The cooldown is shared and saved in SQLite. Requests already in flight can finish. Other failed jobs are deferred for five minutes so the queue can move on. An HTTP 200 can still carry GraphQL errors. The crawler reports the error code and any recognised reason, saves usable records from a partial response, and leaves that page queued. A GraphQL rate-limit error sets the shared cooldown. A session rejected with HTTP 401 or 403 waits five minutes before its next attempt. Actual throughput depends on response times, database work and the allowance X gives each session. A challenge that requires action in the app must be completed there.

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
  WHERE c.country_qid IS NOT NULL AND c.country_qid NOT IN (51, 36704)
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

### Discovery by query

`discovery_pages` records the actual seed query or the account and operation that produced a saved page, its post count and whether it was partial. `discovery_accounts` links each page to the public accounts encountered, marking those inserted for the first time by that page. Locations can resolve later. This query attributes each currently matched country to the earliest recorded page that introduced a new account now matched there. The archive predates this instrumentation, and country assignments can change.

```sql
WITH introduced AS (
  SELECT da.page_id, da.account_id, c.country_qid,
         row_number() OVER (PARTITION BY c.country_qid ORDER BY da.page_id, da.account_id) AS first
  FROM discovery_accounts da JOIN accounts a ON a.id=da.account_id AND a.protected=0
  JOIN location_countries c ON c.location=CASE WHEN trim(a.location) COLLATE BINARY='Caba'
                                  THEN 'Caba' ELSE lower(trim(a.location)) END
  WHERE da.is_new=1 AND c.country_qid IS NOT NULL AND c.country_qid NOT IN (51, 36704)
), results AS (
  SELECT page_id,sum(is_new) AS new_accounts
  FROM discovery_accounts GROUP BY page_id
), places AS (
  SELECT page_id,count(*) AS first_tracked_countries FROM introduced WHERE first=1 GROUP BY page_id
)
SELECT p.subject AS query,count(*) AS pages,sum(p.posts) AS post_sightings,
       sum(coalesce(r.new_accounts,0)) AS new_accounts,
       sum(coalesce(g.first_tracked_countries,0)) AS first_tracked_countries
FROM discovery_pages p
LEFT JOIN results r ON r.page_id=p.id LEFT JOIN places g ON g.page_id=p.id
WHERE p.method='SeedSearch' GROUP BY p.subject ORDER BY new_accounts DESC;
```

New pages also record the graph depth at dispatch and count existing public profiles whose location was filled in or changed. These counts measure supplied text. Geographic matching can happen later. The earlier pages have no equivalent measurements.

```sql
SELECT p.method, m.dispatch_depth, count(*) AS pages,
       sum(m.locations_added) AS blanks_filled,
       sum(m.locations_changed) AS locations_changed
FROM discovery_metrics m JOIN discovery_pages p ON p.id=m.page_id
GROUP BY p.method,m.dispatch_depth ORDER BY p.method,m.dispatch_depth;
```

### What the database records

| Table or view | What a row represents | How I use it |
|---|---|---|
| `accounts` | One profile by numeric X account ID, with its handle, name, supplied location and bio when known | Find leads and join to author or reply IDs. Blank fields can be filled by later responses. |
| `tweets` | One stored post by ID, with author, text, supplied timestamp, language, conversation ID and available reply fields | Export the text corpus or find posts by particular accounts. The tweet exporter normalises timestamps before date comparisons. |
| `reply_edges` | A reply with a recorded parent or recipient, with the recipient inferred from the cached parent post where possible | Trace conversations. A reply can still have an unknown recipient ID or a parent we have yet to see. |
| `follow_edges` | A directed follower-to-followed relation | Expand from follow lists once we have captured and enabled those operations. |
| `location_countries` | One lookup result for a normalised profile location, with its integer Wikidata country ID and status | Group accounts geographically while keeping their original wording in `accounts.location`. |
| `location_matches` | A match’s resolver and any city or region Wikidata IDs | Keep provisional catalogue matches distinct and revisit them online. |
| `offline_misses` | Last recorded unsuccessful offline check, rules version and catalogue timestamp | Distinguish outstanding strings already tried locally from those with no recorded attempt. |
| `location_backlog` | A minute-by-minute count of profiles with unchecked locations | Track whether the backlog is growing or shrinking. |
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

## What a blank on the map means

The [location audit](location-audit.md) examines profiles and cached posts from North Korea, Madagascar, Antarctica and Vatican City, and compares recorded matches with a fresh offline replay. For reading local opinion, it suggests withholding all four North Korea profiles in the snapshot and retaining one of the four Madagascar profiles as a plausible local author. The Vatican material is best read as institutional. The dashboard still counts geographical matches to the original profile text.

There are several quite different ways of drawing a blank. Have I come across anyone who gives the place as their address? Did I recognise the address? Have I fetched anything they wrote? I can answer those questions in reverse order by looking at the posts, the country inventory and finally the original strings in `accounts.location`. I cannot tell from any of them how many people in the country use X.

Take **Georgia**. In the December inventory there were eight profiles saying simply Georgia, several explicitly in the United States and one saying Mtskheta, Georgia. It would be very easy to put Georgia on the map eight times and be wrong eight times. Mtskheta gives me a much better reason to do it once. The offline references also recognise Tbilisi, თბილისი and საქართველო. The same difficulty arises with initials. A gazetteer produced a place in Iran for CA and one in Japan for DE. Finding a place with the requisite name is a remarkably poor test of what somebody meant. Two Latin letters on their own now need an explicit rule such as US or UK. A state abbreviation after a town is a different matter.

For **Mauritania**, I found Dakar-Nouakchott. There is a useful lead here even though the string names cities in two countries. I would leave it out of both national totals. The resolver knows موريتانيا and نواكشوط. For **Tunisia**, تونس is enough to count the country and insufficient to put somebody in the capital. Tunis and تونس العاصمة are more specific. I found no overlooked cluster under the spellings I checked. There is also a substantial difference between the audiences one can reach on different services. [DataReportal’s figures for Tunisia](https://datareportal.com/reports/digital-2026-tunisia) give potential advertising audiences of about 7.8 million on Facebook and 356,000 on X in late 2025. These are advertising estimates with different methods, not a census of active users. They make a small sample on X quite plausible. They cannot explain why this particular sample came up empty.

For **Suriname** and **Belize** I would start by looking for Paramaribo, Belmopan and Belize City. The offline references cover all three. I found none of those names in the snapshot. Country size may matter, but so may the route by which I arrived in the neighbourhood. Following a succession of conversations in Spanish and Portuguese need never take me to a Dutch-speaking circle in Suriname. An English-speaking Belizean may be easier to reach through the Caribbean than through the adjacent mainland. These are hypotheses I could test by tracing actual replies and follows once I have some examples.

For **Tajikistan** the references include Тоҷикистон, Таджикистан, Душанбе and Dushanbe. I found no hits under those spellings. A Tajik living in Moscow who puts Moscow on his profile presents no difficulty to a geocoder and a considerable one to anybody trying to infer nationality from it. For **Turkmenistan** there was already a profile saying 🇹🇲 TÜRKMENİSTAN. The spelling was enough once recognised. It tells me nothing about where the person is writing from. [Human Rights Watch describes extensive internet blocking and penalties for the use of VPNs](https://www.hrw.org/world-report/2025/country-chapters/turkmenistan). People willing and able to speak publicly and identify their whereabouts may be a particularly unusual sample.

An earlier offline trial on a copy found five additional location strings with country matches, including Mtskheta and the Turkmen example, and withdrew seven doubtful two-letter assignments covering thirteen profiles. The map can gain countries while the number of mapped people falls. I would judge progress by how often a new lead yields several authors who write regularly about local affairs, and whether I can reach them by more than one route.

## Interpreting the material

The distinction between the discovery of people and the reading of their posts is important throughout this undertaking. An account discovered on a follow list is a lead. An account whose recent posts we have fetched is a source of material for reading. Neither is necessarily a person whose circumstances or opinions we understand.

A place name can be correctly resolved while the profile's claim is doubtful. In a country with very few indexed accounts, a joke location or a visitor can account for much of the apparent coverage. I keep the declared location for discovery and review thin samples before using them to read local opinion. Sustained references to local affairs, a consistent account of where a person lives, and ties to several independently credible local accounts help. A flag, a single language or a bare country name is weak evidence on its own.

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
