# Narrative research: how reel-saver apps pitch themselves, and how users talk (2026-12-13)

Fills the gaps left by `docs/research/consumer-positioning.md` and `consumer-growth.md`: store screenshots, long-description arcs, and real review language. Headline lines already in those files are not repeated.

Method: Play listings and Play review dialogs read in the built-in browser (US store, not signed in). App Store reviews from Apple's public review feed (`itunes.apple.com/{country}/rss/customerreviews/id={id}/sortby=mostrecent/json`, US + IN + GB, most recent ~500 per app). Websites via fetch. Raw dumps are in `.scratch/brand/raw-reviews/` (git-ignored).
[V] = seen at the linked source. [U] = unverified or my inference.

## 1. Gaps that remain

- Reddit could not be read: the browser refused reddit.com, and I did not work around it. r/Instagram and r/ADHD language is therefore missing; one 2021 r/ADHD thread showed up only as a search snippet [U]. A human should skim 2-3 threads before locking copy.
- Screenshot captions were read from thumbnail strips. Small text may be slightly off; the first 3-5 are given, not the full set.
- mymind and Recall store screenshots were not captured (they target knowledge workers, lower priority).
- Vestron and SavedStash have no store listing that I could find; only the Product Hunt lines already in `consumer-growth.md`.
- Mediawallet's Play reviews look partly seeded (dozens of near-identical 5-star "lock pocket" reviews). Its quotes are weighted low.

## 2. The real competitor is Albo, not memry

The earlier docs missed it. **Albo: Save & Organize** (The Feel Good Project Ltd) is on both stores:
- Play: 100K+ downloads, 4.7 stars, 19.5K reviews [V](https://play.google.com/store/apps/details?id=com.thesortdapp.sortd). App Store: 4.9 from 2.1K ratings [V](https://apps.apple.com/us/app/id6578421992).
- User claims don't match: store copy says "Over 250,000 people love Albo"; the website says "Loved by 600k users" [V](https://www.albo.inc).
- Every other reel organiser on Play has 5 to 10K installs. Vexo Save (10K+) and Mediawallet (100K+, a link saver) are the only others above 1K [V].

## 3. How the closest apps pitch themselves

Format: store title / subtitle, then the description arc (open → promise → features), then screenshots 1-2-3, then the web hero if there is one.

**Albo** [V] (links above)
- Subtitle (iOS): "Bookmark reels & screenshots".
- Arc: "Save it, sort it, plan it – and finally do the things you save." → it works out the place, recipe, film or book → outcome features (recipe out of the video, meal plan and shopping list, reels into trips, map, "Can't decide? Let Albo pick") → close: "'I'll check it later' becomes 'done'."
- Screenshots: 1 "Organize all your saves, links & screenshots" with a laurel rating badge · 2 "Turn reels into travel plans" · 3 "Plan all your meals in seconds!" · 4 "Auto-extract recipes from videos".
- Web hero: "Actually do the things you've saved." Sub: "Turn your finds into meals, trips, and plans."
- Opens with: you save and never act. Shows first: a grid of your saves.

**memry** (iOS, 1 rating) [V](https://apps.apple.com/us/app/id6761550397)
- Arc: "You save Reels... You never go back to them." → "95% of saved content is never revisited" (no source given) and "quiet guilt" → Save / Understand / Remember → "Memry comes to you" (daily nudges, "emotional understanding").
- Screenshots: 1 "Save anything, your way" · 2 "The right memory, right time" · 3 "Your saved content finally organized".
- Opens with: guilt. Promises: resurfacing. Shows first: the save menu.

**Sparkstr: Save & Rediscover** (Play, 50+, has ads) [V](https://play.google.com/store/apps/details?id=com.sparkstr.MR)
- Arc: "How many great videos have you saved that you've never looked at again?" → "eventually it gets buried" → summaries, "search by what a video is actually about", auto folders, reminders → "Stop letting useful videos disappear into your saved tab." Tagline: "Scroll with Purpose."
- Screenshots: 1 "Save the videos that matter" · 2 "Every video, Organized" · 3 "Every video summarized" · 4 "Find any video" · 5 "Scroll through your saves".
- This is the closest feature match to Snipple on Android. Search is screenshot 4, not 1.

**DeDoom: Saved Reels Organizer** (Play 50+, iOS 1 rating) [V](https://play.google.com/store/apps/details?id=app.dedoom)
- Arc: saved reels organiser → "search in your own words, like 'that pizza place I saved'" → you DM reels to its Instagram account → lists that build themselves (map, watchlist, recipes, wishlist).
- Screenshots: 1 "Send the reel. Find it for real." · 2 "Search the way you remember." · 3 "The details, at a glance." · 4 "Every spot, on one map." · 5 "From reel to recipe."
- Web hero [V](https://dedoom.app): "Send the reel. Find it for real." Pitch and example are almost the same as Snipple's.

**SaveStack: Reels Organizer** (Play, 10+) [V](https://play.google.com/store/apps/details?id=com.thiramstudios.savestack)
- Arc: "find that recipe, workout or travel tip months later" → share and keep scrolling → weekly round-up → "Your library stays yours": no account, on-device, no tracking.
- Screenshots: 1 "Find that reel in seconds" · 2 "Share a reel. It sorts itself." · 3 "You see what you saved, at a glance."
- Note: also has a weekly round-up and a "Find that reel" opener.

**Savio: Save Smarter** (Play, 50+) [V](https://play.google.com/store/apps/details?id=com.rovae.savio)
- Arc: "Stop losing the reels you save." → "then never see them again" → pin to the share sheet, offline-first, previews survive a private post.
- Screenshots: 1 "Your own space for what matters" · 2 "Saved it. Now find it." · 3 "Come back. Stay on track." · 4 "Make 'later' happen."
- Its website line ("Happy Hoarding") is in the earlier doc. The Play title has since changed.

**Vexo Save** (Play, 10K+, ads) [V](https://play.google.com/store/apps/details?id=com.galvexo.app)
- Arc: "Stop losing what you saved for later." → "'Saved' folders you'll never open again" → collections, reminders "so 'later' doesn't become never", social feed.
- Screenshots: 1 "Save from Anywhere" · 2 "Save, Organize & Find Fast" · 3 "Organize Everything Your Way" · 4 "Stay on Top of Every Reminder".

**Others on Play** [V]
- Reel Organizer (100+): "Never lose a great video again."; manual tags.
- ReelsBook (50+): "Tired of losing that one perfect reel in a sea of 'Saved' folders".
- ReelSafe (100+): screenshot 1 "Save your favourite reels instantly", 2 "AI auto-tags every video".
- SaveNest (5+): "No more screenshots, endless 'saved' lists or links sent to yourself."
- Mediawallet (100K+): "Save it. Organize it. Find it anytime."

**New on iOS in late 2026** (all 0-5 ratings) [V via iTunes lookup]
- SavedThat [V](https://apps.apple.com/us/app/id6815791580): "Saved a Reel and now can't find it? Type what you remember, like 'pasta with miso'... opens the video at the second it was said." This is a transcript search, Snipple's exact mechanism, and iOS-only.
- TapFold [V](https://apps.apple.com/us/app/id6784698559): "Saved a Reel and can't find it again?"
- Keepster [V](https://apps.apple.com/us/app/id6794297674): "One search across everything you ever saved."
- resaw [V](https://apps.apple.com/us/app/id6763090945): "dropped into a hole you never open again."
- GetReel [V](https://apps.apple.com/us/app/id6757408903): "Never lose a reel again."

**Instagram itself.** Saved still has no text search as of Aug 2026. Mosseri said in July 2026 that a team "has been experimenting" [V](https://www.kontentino.com/q-and-a/search-instagram-saved-posts/). If Instagram ships search, "find your saved reel" loses part of its edge. Searching what was said (transcripts) and searching across apps would remain.

## 4. User language (exact words, all under 15 words)

Sources: Albo Play reviews [A-P](https://play.google.com/store/apps/details?id=com.thesortdapp.sortd); Albo App Store [A-iOS](https://itunes.apple.com/us/rss/customerreviews/id=6578421992/sortby=mostrecent/json); TikReel App Store [T](https://itunes.apple.com/us/rss/customerreviews/id=1574049816/sortby=mostrecent/json); Instagram App Store [IG](https://itunes.apple.com/us/rss/customerreviews/id=389801252/sortby=mostrecent/json) (GB feed: swap `us` for `gb`); mymind App Store [M](https://itunes.apple.com/gb/rss/customerreviews/id=1520332347/sortby=mostrecent/json); Mediawallet Play [MW](https://play.google.com/store/apps/details?id=com.clickq.mediawallet); Lemon8 ADHD post [L8](https://www.lemon8-app.com/@_bellasmithhh/7585586091692933645?region=us). All [V] at those sources on 2026-12-13.

The problem (saving without using):
1. "We all do it, save something and then never go back to it." [A-iOS, GB]
2. "I have so many recipes saved and I never look at them" [L8]
3. "save it for later but never do" [L8]
4. "I'm a chronic saver" [A-iOS, GB]
5. "as a chronic data hoarder this is actually life changing" [A-iOS, US]
6. "cured my insta save dump" [A-P]
7. "way too many screenshots and saved posts" [A-P]
8. "I have so many saved videos." [T]
9. "15+ saved reels collections on both my accounts" [A-iOS, IN]
10. "now no need to save the links to the notepad" [A-P]

The finding problem:
11. "I am BEGGING you to create a search bar option for collections" [IG, US]
12. "still doesn't offer a basic search function when saving posts" [IG, GB]
13. "the poor user experience of trying to find that same video on instagram" [A-iOS, US]
14. "find one of the hundreds of 'quick and easy recipes' I've saved" [A-iOS, US]
15. "without fumbling through multiple apps to remember where I saved something" [A-iOS, US]
16. "find items that are on the tip of your tongue" [M, GB]
17. "find 'that one thing I saw'" [M, GB]

The wish, or praise once it's solved:
18. "I can finally find stuff I saved" [A-iOS, US]
19. "the first app that actually makes me use the things I save" [A-iOS, US]
20. "let me ACTUALLY do the things that I saved" [A-P]
21. "Great for rediscovering otherwise lost content." [A-iOS, GB]
22. "It Makes Doom-Scrolling Feel Less Pointless" (review title) [A-iOS, GB]
23. "no folders, no rules, no guilt" [M, GB]
24. "the peace of mind I get saving things here" [M, IN]

Trust and price, the top complaints about the leader:
25. "I wish I had saved them on IG instead of trusting this app." [A-P]
26. "I have saved 100s of recipes and places... it just deleted everything." [A-P]
27. "I've lost 100+ favorites because now the links all don't work" [T]
28. "My whole collection is gone." [T]
29. "only save 5 videos A WEEK for free?? this is ridiculous" [A-P]
30. "predatory credit limits on importing saved content" [A-P]
31. "for 2500 . u will get 1 year subscription. too costly" (INR) [MW]

Word counts across 186 recent organiser reviews (Albo + TikReel, App Store, first 260 characters of each; directional only) [V, raw in scratch]:
- saved/saves 43, organise 35, folder 13, find 12, collection 11, never 11, remember 6, lost/lose 5.
- search 4, finally 4, bookmark 2, hoard 1, memory 0, "second brain" 0.

What this shows:
- People say **"my saves"** and **"saved"**, and use them as nouns. They do not say "bookmarks", "memory" or "second brain".
- **"Find"** is a user word. **"Search"** shows up mostly as a missing feature ("a search bar").
- **"Lost"** mostly means an app ate their data, not that a save got buried.
- **"Remember"** appears in the finding sense ("remember where I saved something").

## 5. Pattern summary

Frames that recur, from most to least used:

1. **"Stop losing / never lose"**: Savio, Vexo, Reel Organizer, ReelsBook, GetReel, Mediawallet. Worn out. It also clashes with how users use "lost" (for apps that lose data).
2. **"You save, you never use it. Finally do it."**: Albo (hero), memry, Sparkstr ("actually use it"), Savio ("Make 'later' happen"), Vexo. Owned by Albo, which has the scale and the outcome features (meals, trips, map). Matching it puts Snipple head-to-head with the leader.
3. **Graveyard / hole / buried / doom**: resaw "a hole", Sparkstr "buried", DeDoom (the name), Albo reviewers "doom scrolling" and "insta save dump". Users do say "dump" and "hoard" about themselves, but fondly ("chronic saver"). They don't call it a graveyard. Use it lightly; the joke is on the habit, not the user.
4. **"Search the way you remember"**: DeDoom, SavedThat, TapFold, Keepster, Sparkstr (screenshot 4). New in late 2026. Every app using it has under 100 installs or 0-5 ratings. Nobody owns it, but it is no longer unique.
5. **Memory / brain**: memry, mymind, Vestron. Users never used these words in the reviews I read.
6. **Calm / no guilt**: only mymind. The reel field is loud: orange, emoji, laurels, exclamation marks.

The open gap for Snipple [U, my reading]:
- On **Android**, the "describe it and find it" promise has no credible holder. Albo leads with doing things; Sparkstr puts search fourth; DeDoom needs an Instagram DM workflow.
- **Searching what was said in the video** (transcripts) is claimed only by SavedThat, on iOS, with 1 rating. Captions and auto-tags (ReelSafe, SaveStack, Albo) cannot find a line spoken in a reel.
- **Trust** is the leader's weakest point (items 25-31) and nobody pitches it. Open source plus "your saves stay yours" is a proof no competitor can copy. SaveStack comes closest with "no account, on-device".
- **India pricing** is a visible complaint ("too costly" at INR 2,500/yr; "5 videos A WEEK" caps). A fair free tier is a message in itself.

## 6. Recommendation

Narrative in four beats:
1. **Problem.** "You saved it. Now it's one of 400 saves across Instagram, YouTube and TikTok, and Saved has no search." (Item 11; Instagram has no text search [V].)
2. **Moment.** You only remember a scrap: "that pasta place", "the guy on index funds", "the stretch for lower back". Show the scrap typed in plain words, not a keyword.
3. **Promise.** Type what you remember and the reel comes back, because Snipple listened to it, not just read the caption.
4. **Proof.**
   - First: a result card with the matching spoken line highlighted.
   - Second: trust. Open source, your saves stay yours. Add "export anytime" or "keeps working if the post is deleted" only if true.
   - Third, and only here: the weekly digest. Leading with "finally use what you save" means fighting Albo on Albo's ground.

Draft tagline, "Find that reel. Even if you only half remember it.": **it holds, keep it.**
- It uses user words ("find", "that reel", the remember idea) and names the exact moment.
- "Find that reel" alone is not ownable: SaveStack's screenshot 1 says "Find that reel in seconds" and DeDoom says "Find it for real". **"Half remember" is the part that differentiates**, so never cut it in short placements.
- Draft promise, "Save it in one tap. Find it by describing it.": swap "describing" for the user's word, giving "Find it by what you remember." People say "remember" and "find"; nobody says "describe".

Alternatives grounded in the user language:
- "Half remember it. Find it anyway."
- "Your saves, searchable by what you remember."
- "Saved it, can't find it? Type what you remember."
- Avoid "Saved it. Now find it.": Savio already uses it.

First three Play Store screenshots (search first, unlike every Android competitor):
1. **"Find that reel. Even if you only half remember it."** Show a search box with a vague query (for an India-first set, e.g. "that biryani place in the reel") and the matched reel with the spoken line highlighted.
2. **"Save from Instagram, YouTube or TikTok in one tap."** Show the Android share sheet with Snipple pinned. Every competitor shows this; it is table stakes, so second, not first.
3. **"It listens, so search finds what was said."** Show a summary and transcript snippet. This is the proof captions-only apps (ReelSafe, SaveStack) can't make.
4. (Optional) **"Open source. Your saves stay yours."** Answers the trust complaints directly.
5. (Optional) **"A weekly digest of what you saved."**

Words to avoid in store copy [U, from §4]:
- "second brain", "memory", "bookmark", "knowledge".
- "never lose": users use "lost" for apps that lose their data.
- "AI" as the headline noun. Use it as a feature detail at most.
