-- Seed for the public catalog.
--
-- Book titles, descriptions, cover paths, and Amazon links are copied from the
-- 2018 site templates (templates/home.html and templates/all_books.html on master).
-- Nothing else — publishers, dates, ISBNs, other store links, prices, or tags —
-- is filled in, because those facts were not on the old pages.
--
-- The four titles in the old home-page "Recent Books" section are marked featured.
-- sort_order follows that section, then the order of the old all-books page.
-- The first featured row (All American) is what the home hero shows.
--
-- Re-running this file does not overwrite rows that already exist, so a later
-- edit to a book or page is kept. ON CONFLICT DO NOTHING is the whole policy.
--
-- About text is the single biography paragraph from the old home page, plus a
-- placeholder for the rest. Contact copy is a placeholder. The published email
-- address lives in the Go contact page, taken from the old README, not invented here.

-- All American
INSERT INTO books (
    title, slug, description, cover_image_url, amazon_url,
    is_featured, is_published, sort_order
) VALUES (
    'All American',
    'all-american',
    'All American is Steve Eubanks inspiring story of two football rivals who faced each other in the momentous 2001 Army-Navy Game who would both go on to serve in the United States military in the Iraq War.

In December, 2001, as fires still burned beneath the World Trade Center ruins, West Point cadet Chad Jenkins and Naval Academy midshipman Brian Stann faced off at Veterans Stadium in Philadelphia in what would become the most-watched college football game of the decade: the matchup between the Army Black Knights and the Navy Midshipmen.

With his team down by thirteen points, Stann, a Navy linebacker, came into contact with Jenkins, the Army quarterback, for the first time, landing a perfect tackle. Though these two players would not meet again for another decade, Stann and Jenkins shared the same path: both went to war, led soldiers, and witnessed and participated in events they never imagined possible.

A moving and fascinating dual profile of honor, duty, courage, and competition, illustrated with photos, All American is a thoughtful exploration of American character and values, embodied in the lives of two remarkable young men.',
    '/static/covers/all-american.jpg',
    'https://www.amazon.com/All-American-Young-Army-Navy-Fought/dp/0062202812',
    1, 1, 1
)
ON CONFLICT(slug) DO NOTHING;

-- Going Down to the River
INSERT INTO books (
    title, slug, description, cover_image_url, amazon_url,
    is_featured, is_published, sort_order
) VALUES (
    'Going Down to the River',
    'going-down-to-the-river',
    'Doug Seegers left New York for Nashville in search of every songwriter’s dream. When he didn’t find success, he fell into a state of loneliness that fed an addiction he had battled since adolescence. Soon, he was homeless, playing his guitar on the street with a cardboard sign asking for money. But then he cried out to God in repentance and need, and God graciously met him. Doug then found sobriety, regained some footing, and in a miraculous moment was discovered outside a food pantry by a Swedish musician and documentarian who put his story on the air in Stockholm. Within days of the documentary airing--even though he still walked to the public library every day and acquired most of his belongings from nearby Dumpsters--Doug had the number-one selling song in Sweden.

Going Down to the River is Doug’s inspirational story of faith, forgiveness, and the power of prayer and belief. It is also the never-give-up tale of a man who played music for 55 years without success only to become a chart-topping artist at the age of 62.',
    '/static/covers/going-down-to-the-river.jpg',
    'https://www.amazon.com/Going-Down-River-Unforgettable-Miraculous/dp/0718095677',
    1, 1, 2
)
ON CONFLICT(slug) DO NOTHING;

-- To Win and Die in Dixie
INSERT INTO books (
    title, slug, description, cover_image_url, amazon_url,
    is_featured, is_published, sort_order
) VALUES (
    'To Win and Die in Dixie',
    'to-win-and-die-in-dixie',
    'A fascinating biography of a forgotten golf legend, a riveting whodunit of a covered-up killing, a scalding exposé of a closed society—in To Win and Die in Dixie, award-winning writer Steve Eubanks weaves all these elements into a masterly book that resurrects a superb sportsman and reconstructs a startling crime.

J. Douglas Edgar was the British-born golfer who broke every record, invented the modern swing, and coached such winners as Bobby Jones, the greatest amateur in history, and Alexa Stirling, the finest female player of her day. But on August 8, 1921, he was a man dead in the middle of the road, the victim, conventional wisdom said, of a hit-and-run.

Comer Howell thought otherwise. He was an Atlanta Constitution reporter and heir to the paper’s fortune, a man frustrated by his reputation as the pampered boss’s son. To Howell, the physical evidence didn’t add up to a car accident. As he chronicled Edgar’s life, Howell discovered a working-class striver who had risen in the world through a passion to succeed, a quality the newspaperman admired. And as he investigated Edgar’s death, Howell also found a man whose recklessness may have doomed him to a violent demise.

Cutting cinematically between Howell’s present and Edgar’s championship past, To Win and Die in Dixie brilliantly portrays one man’s quest for excellence and another’s search for redemption and the truth. Their stories meet in a Southern society of plush country-club golf courses, vast wealth, and decadent secrets.

Filled with the vivid golf writing for which its author is renowned, To Win and Die in Dixie is a real-life story both shocking and inspiring, a book that propels Steve Eubanks to a new level of literary achievement.',
    '/static/covers/to-win-and-die-in-dixie.jpg',
    'https://www.amazon.com/Win-Die-Dixie-Mysterious-Creator/dp/034551081X',
    1, 1, 3
)
ON CONFLICT(slug) DO NOTHING;

-- Augusta
INSERT INTO books (
    title, slug, description, cover_image_url, amazon_url,
    is_featured, is_published, sort_order
) VALUES (
    'Augusta',
    'augusta',
    'Founded in 1933, the Augusta National Golf Club is the perfect course. Co-designed by legends Bobby Jones and Alister MacKenzie, Augusta boasts gorgeous fairways and perfectly manicured greens, set against a breathtaking backdrop of azaleas and pines. Every April, the invitation-only Masters Tournament is watched by millions of avid viewers around the globe. But the exclusive club, with a membership comprising some of the world''s most powerful and influential men, is also notorious for a legacy of secrets and controversy.

Journalist and novelist Steve Eubanks used all of his investigative and storytelling talents to get to the heart of Augusta''s turbulent history, including its 44-year rule under the iron fist of Cliff Roberts and his suicide on the club''s grounds; the Masters'' impetuous yet long-standing relationship with CBS; allegations of racism; and the club''s countless, rigid rules (members can even be expelled for wearing their green Augusta blazers outside the club).

With 45 inspiring photographs, Eubanks''s balanced account also captures the historic moments that evoke deep affection for Augusta, from Dwight Eisenhower teeing off in the days before the Masters was televised to Jack Nicklaus''s emotional victory at age 46, 23 years after he won his first green jacket. With a new chapter on Tiger Woods''s 1997 triumph and published just in time for the 1998 Masters, Augusta is essential reading for anyone who wants the complete story of American golf''s most hallowed ground.',
    '/static/covers/augusta.jpg',
    'https://www.amazon.com/Augusta-Masters-Tournament-Steve-Eubanks/dp/0767902157',
    1, 1, 4
)
ON CONFLICT(slug) DO NOTHING;

-- Racing Back to the Front
INSERT INTO books (
    title, slug, description, cover_image_url, amazon_url,
    is_featured, is_published, sort_order
) VALUES (
    'Racing Back to the Front',
    'racing-back-to-the-front',
    '"As a longtime NASCAR fan, I often wondered how Jeff Gordon found his way into the seat of the 24 car and how it felt once he got there. We all knew the basic details, but the specifics were lacking. In his memoir, Gordon fills in the blanks for us, offering interesting insights into how it all came together. More importantly, he offers his perspective on the team, and how decisions are made week to week and how he and the team react to events on the track. When you watch a race, and JG goes from 2nd to 8th at lap 35, you sit there wondering ''what happened?'' ''What are they thinking?'' Having read this book, I now have an idea." ~ Caroline - Amazon Review

"While I`m a NASCAR fan I wouldn''t say I`m a typical Jeff Gordon fan. While I`ve always admired his talent he wasn''t my favorite racer. After reading this I have even more admiration for him and recommend this book to any NASCAR fan or anyone else that would like to know more about stock car racing in general. You''ll have a much different appreciation for Jeff Gordon and all the other people of NASCAR including drivers, crew chiefs, owners and what it takes to compete." ~ John S. - Amazon Review',
    '/static/covers/racing-back-to-the-front.jpg',
    'https://www.amazon.com/Jeff-Gordon-Racing-Front-My-Paperback/dp/B010EVB2UQ',
    0, 1, 5
)
ON CONFLICT(slug) DO NOTHING;

-- King of the Cowboys
INSERT INTO books (
    title, slug, description, cover_image_url, amazon_url,
    is_featured, is_published, sort_order
) VALUES (
    'King of the Cowboys',
    'king-of-the-cowboys',
    'The most famous rodeo champion of all time tells his amazing true story -- and opens a fascinating window into the world of the professional cowboy.

Ty Murray was born to be a rodeo star -- in fact, his first words were "I''m a bull rider." Before he was even out of diapers, he was climbing atop his mother''s Singer sewing machine case, which just so happened to be the perfect mechanical bull for a 13-month-old. Before long, Ty was winning peewee events by the hatful, and his special talent was obvious...obvious even to a man called Larry Mahan. At the time the greatest living rodeo legend, six-time champion Mahan invited a teenaged Ty Murray to spend a summer on his ranch learning not just rodeoing but also some life lessons. Those lessons prepared Ty for a career that eventually surpassed even Mahan''s own -- Ty''s seven All-Around Championships.

In King of the Cowboys, Ty Murray invites us into the daredevil world of rodeo and the life of the cowboy. Along the way, he details a life spent constantly on the road, heading to the next event; the tragic death of his friend and fellow rodeo star Lane Frost; and the years of debilitating injuries that led some to say Ty Murray was finished.

He wasn''t. In fact, Ty Murray has brought the world of rodeo into the twenty-first century, through his unparalleled achievements in the ring, through advancing the case for the sport as a television color-commentator, and through the Professional Bull Riders, an organization he helped to build.

In the end, though, Ty Murray is first and foremost a cowboy, and now that he''s retired from competition, he takes this chance to reflect on his remarkable life and career. In King of the Cowboys, Ty Murray opens up his world as never before.',
    '/static/covers/king-of-the-cowboys.jpg',
    'https://www.amazon.com/King-Cowboys-Ty-Murray/dp/141657039X',
    0, 1, 6
)
ON CONFLICT(slug) DO NOTHING;

-- At the Turn
INSERT INTO books (
    title, slug, description, cover_image_url, amazon_url,
    is_featured, is_published, sort_order
) VALUES (
    'At the Turn',
    'at-the-turn',
    'At the turn of the new millennium, the sports world is about to change forever.

In two-and-a-half astonishing years, professional golf was reborn. Formerly dismissed as an elite, white, middle-aged, rich man''s game, golf has rocketed into the mainstream to become a multicultural, multibillion-dollar sport, with young, hotshot athletes to rival those in the NBA and demographics to win the hearts of networks and merchandisers everywhere.

From the U.S. team''s devastating loss at the 1997 Ryder Cup to their come-from-behind triumph at the 1999 Cup through the record-setting summer of 2000, Steve Eubanks tells the story of the new boys, the bad boys, and the good old boys who changed the way America -- and the world -- think about golf. With detailed coverage of the rise of David Duval, Sergio Garcia, and, of course, Tiger Woods, as well as the backbiting and chaos at the British Open, the backstage power struggles at the PGA, and the tragic death of Payne Stewart, At the Turn is a must-read for any fan.

This is the true story of a game''s seemingly miraculous transformation -- a no-holds-barred, reporter''s-eye view of pro golf, written by a true insider who rivals John Feinstein at his best.',
    '/static/covers/at-the-turn.jpg',
    'https://www.amazon.com/At-Turn-Electrifying-Changed-Forever/dp/060960743X',
    0, 1, 7
)
ON CONFLICT(slug) DO NOTHING;

-- But Now I See
INSERT INTO books (
    title, slug, description, cover_image_url, amazon_url,
    is_featured, is_published, sort_order
) VALUES (
    'But Now I See',
    'but-now-i-see',
    'One of the top bobsledders in the world and leader of the four-man American team, Steven Holcomb had finished sixth in the 2006 Olympics and medaled in nearly every competition he entered. He was considered a strong gold contender for the 2010 Vancouver Olympic Winter Games. Talented, aggressive, and fearless, he was at the top of his game. But he had a dangerous secret.

Steven Holcomb was going blind.

In the prime of his athletic career, he was diagnosed with keratoconus—a degenerative disease affecting 1 in 1,000 and leaving 1 in 4 totally blind without a cornea transplant. In the world of competitive sports, it was a dream killer. Not a sport for the timid, bobsledding speeds approach 100 miles per hour through a series of hairpin turns. Serious injuries—even deaths—can result. But Holcomb kept his secret from his coach, sled mates, and the public for months and continued to drive the legendary sled The Night Train.

When he finally told his coach, Holcomb was led to a revolutionary treatment, later named the Holcomb C3-R. With his sight restored to 20/20, Holcomb became the first American in 50 years to win the International Bobsled and Skeleton Federation World Championship, and the first American bobsledder since 1948 to win the Olympic gold medal.

With a foreword by Geoff Bodine, NASCAR champion and founder of the Bo-Dyn Bobsled Project, But Now I See is the intimate portrait of a man’s pursuit of a dream, laced with humility and the faith to find a way when all seems hopeless. It’s about knowing anything is possible and the gift of a second chance.',
    '/static/covers/but-now-i-see.jpg',
    'https://www.amazon.com/But-Now-See-Journey-Blindness/dp/1939529859',
    0, 1, 8
)
ON CONFLICT(slug) DO NOTHING;

-- The Pro
INSERT INTO books (
    title, slug, description, cover_image_url, amazon_url,
    is_featured, is_published, sort_order
) VALUES (
    'The Pro',
    'the-pro',
    'Butch Harmon is the world’s number one golf coach. He taught Tiger Woods through one of the greatest stretches of victories in golf history (and, perhaps even more conspicuously, did not teach Tiger Woods following his unprecedented run), as well as superstars like Greg Norman, Adam Scott, Fred Couples, Darren Clarke, Natalie Gulbis, and Davis Love III. How did he become such a legendary teacher and mentor? The answer is simple: He learned from watching his father.

The Harmons are the First Family of golf, and Claude Harmon, Sr., was the greatest of them all. His skill as a player, an innovator, a teacher, a devoted father, a loyal friend, and a peer of giants such as Ben Hogan has gone largely unappreciated by all but those who knew him best. In this book by his son, he finally gets his due. In <em>The Pro</em>, Butch Harmon paints a compelling portrait of an era in sports before the emergence of big media and bigger money, and shows how the lessons he learned about life and golf at his father’s knee made him the man he is today.

<em>The Pro</em> is both a family and a golf memoir, as well as an inside look at what it takes to teach the Tigers of the world. It describes how Butch and his brothers, who are also teachers, transfer their father’s unique wit, wisdom, and philosophy to the next generation of golfers. Sometimes their advice relates to the game, sometimes they simply offer words of encouragement and motivation, sometimes they make pointed criticisms intended to shock their students into focus, and sometimes they try to impart simple advice about “walking around through life.” The Harmon brothers are teachers who share a special quality: All of their lessons are passed down from their father.

Millions of golf fans know Butch Harmon; many are even familiar with his father and brothers. But never before have we been given such an intimate look at life among the legends of golf. <em>The Pro</em> is the story of an extraordinary father and son that will resonate with anyone who has ever looked back on life and recognized the wisdom of their parents’ teachings.

“<em>Golf''s hard</em>,”Dad would say, pointing a meaty finger at me as if he were about to reveal the secret of the Rosetta Stone. “Good golf is damn hard, and championship golf is something only a few will ever see. But that’s how it should be. If it were easy, everybody would do it. And where’s the fun in that?”

From Butch Harmon, the world’s number one golf coach, comes the inside story of how he learned everything he knows about golf and life from his father, Claude Harmon, Sr. Both a family memoir and a reminiscence of growing up among the legends of sport, <em>The Pro </em> is a portrait of one extraordinary family and the game that will carry their legacy for years to come.',
    '/static/covers/the-pro.jpg',
    'https://www.amazon.com/Pro-Lessons-Father-Claude-Harmon/dp/0307338045',
    0, 1, 9
)
ON CONFLICT(slug) DO NOTHING;

-- Ride of Your Life
INSERT INTO books (
    title, slug, description, cover_image_url, amazon_url,
    is_featured, is_published, sort_order
) VALUES (
    'Ride of Your Life',
    'ride-of-your-life',
    '<strong>Fasten your seat belts! Indy 500 driver Lyn St. James provides inspirational advice for everyone as she recounts her inspiring career as a world-renowned Indy driver</strong>. Lyn St. James was 45 years old when she joined the world of Indy racing. Now known as the American Woman Racing Icon of the Century, Lyn is a testament to the power of determination and positive thinking. In this inspiring, motivational book, St. James chronicles her last Indy 500 and looks back on a career filled with challenges. She recounts years of adversity and the struggle to obtain corporate sponsorships, despite being named the Indy 500 Rookie of the Year. She recalls record-breaking runs at Talladega and Daytona, terrifying crashes, and the joys of mentoring young women drivers. On every page of this story people will find the motivation and encouragement to follow their dreams and reach their goals.',
    '/static/covers/ride-of-your-life.jpg',
    'https://www.amazon.com/Lyn-St-James-Incredible-Journey/dp/0982884206',
    0, 1, 10
)
ON CONFLICT(slug) DO NOTHING;

-- Mr. Hogan, the Man I Knew
INSERT INTO books (
    title, slug, description, cover_image_url, amazon_url,
    is_featured, is_published, sort_order
) VALUES (
    'Mr. Hogan, the Man I Knew',
    'mr-hogan-the-man-i-knew',
    'Ben Hogan is known as the greatest ball striker of all time, and he was also one of the most private. These are the Hogan stories that you''ve never heard, stories that unlock the mystery to who he was as person.

As a collegiate golfer in the 1980''s, Kris Tschetter was fortunate enough to gain membership to the prestigious Shady Oaks Country Club in Texas where Ben Hogan was a member. There was an unwritten rule at the club: Don''t bother Mr. Hogan. But 18-year-old Tschetter was unaware of the spell he held over the golf world when she first passed him in the halls of Shady Oaks. Maybe it was Tschetter''s work ethic, or maybe it was just her youthful enthusiasm, but Hogan noticed her practicing and offered to help her with her swing. And a unique friendship began.

By the time Tschetter met Mr. Hogan he was in his 70''s and although his golf swing hadn''t changed, his enthusiasm for the game had waned. The two spent countless hours practicing together on the "little nine" at Shady Oaks, and Tschetter saw a side of Mr. Hogan that few ever knew. While he taught her priceless lessons on golf and life, she helped him recapture his passion for golf by giving him the chance to take the journey all over again.

<em>Mr. Hogan, The Man I Knew</em> sets the record straight about this American icon,revealing his humor and sensitivity. It captures the magical connection that sometimes happens in life in a truly beautiful story about an unlikely friendship between two very different people who shared the same passion.',
    '/static/covers/mr-hogan-the-man-i-knew.jpg',
    'https://www.amazon.com/Mr-Hogan-Man-Knew-Friendship/dp/1592405452',
    0, 1, 11
)
ON CONFLICT(slug) DO NOTHING;

INSERT INTO pages (slug, title, body) VALUES (
    'about',
    'About',
    'Steve Eubanks is a New York Times bestselling author and award-winning journalist. He has authored or co-authored more than 30 titles in biography, business and narrative non-fiction. An accomplished speaker, Steve''s diverse range has allowed him to do everything from teach the apprentice business schools for the PGA of America to provide the keynote address at the Joint Forces Reserve Orientation Course of the Command Second Fleet.

[About bio — to be provided]'
)
ON CONFLICT(slug) DO NOTHING;

INSERT INTO pages (slug, title, body) VALUES (
    'contact',
    'Contact',
    '[Contact copy — to be provided]'
)
ON CONFLICT(slug) DO NOTHING;
