package highstakes

// AllPackIDs returns all 4 toggleable trivia pack IDs in display order.
func AllPackIDs() []string {
	return []string{"world", "science", "pop_culture", "everyday"}
}

// AvailablePacks returns metadata for all 4 original trivia question packs.
func AvailablePacks() []PackMeta {
	counts := map[string]int{}
	for _, q := range questionBank {
		counts[q.Pack]++
	}
	return []PackMeta{
		{
			ID:          "world",
			Name:        "World & Landmarks",
			Description: "Monuments, history dates, geography, bridges & cities",
			Count:       counts["world"],
		},
		{
			ID:          "science",
			Name:        "Science & Nature",
			Description: "Space, wildlife, the human body, speeds & inventions",
			Count:       counts["science"],
		},
		{
			ID:          "pop_culture",
			Name:        "Movies, Music & Games",
			Description: "Cinema, gaming, sports, books & entertainment records",
			Count:       counts["pop_culture"],
		},
		{
			ID:          "everyday",
			Name:        "Everyday & Quirky Numbers",
			Description: "Food, household objects, transit & surprising counts",
			Count:       counts["everyday"],
		},
	}
}

// QuestionsForPacks filters the 120-question bank by enabled pack IDs.
func QuestionsForPacks(packs []string) []Question {
	if len(packs) == 0 {
		out := make([]Question, len(questionBank))
		copy(out, questionBank)
		return out
	}
	allowed := make(map[string]bool, len(packs))
	for _, p := range packs {
		allowed[p] = true
	}
	var out []Question
	for _, q := range questionBank {
		if allowed[q.Pack] {
			out = append(out, q)
		}
	}
	if len(out) == 0 {
		out = make([]Question, len(questionBank))
		copy(out, questionBank)
	}
	return out
}

// questionBank holds 120 100% original, verifiable numeric trivia questions (30 per pack).
var questionBank = []Question{
	// =========================================================================
	// PACK 1: WORLD & LANDMARKS (30)
	// =========================================================================
	{
		ID: "w01", Pack: "world", Unit: "FEET", Answer: 1083,
		Prompt:  "How tall is the Eiffel Tower in Paris from ground to the tip of its broadcast antenna (in feet)?",
		Factoid: "A 2022 helicopter-installed radio antenna raised the Eiffel Tower to 330 meters (1,083 feet).",
	},
	{
		ID: "w02", Pack: "world", Unit: "YEAR", Answer: 1869,
		Prompt:  "In what year was the Golden Spike driven to complete the first U.S. Transcontinental Railroad?",
		Factoid: "The ceremony took place on May 10, 1869, at Promontory Summit in Utah Territory.",
	},
	{
		ID: "w03", Pack: "world", Unit: "STEPS", Answer: 354,
		Prompt:  "How many steps lead from the lobby of the Statue of Liberty's pedestal up to the crown?",
		Factoid: "Visitors climb 354 stairs—about 20 stories—through a tight double-helix spiral staircase.",
	},
	{
		ID: "w04", Pack: "world", Unit: "MILES", Answer: 51,
		Prompt:  "How many miles long is the Panama Canal from the Atlantic entrance to the Pacific entrance?",
		Factoid: "A ship's transit through the 51-mile (82 km) waterway typically takes 8 to 10 hours.",
	},
	{
		ID: "w05", Pack: "world", Unit: "COUNTRIES", Answer: 193,
		Prompt:  "How many sovereign countries are full member states of the United Nations?",
		Factoid: "South Sudan became the 193rd UN member state when it joined in July 2011.",
	},
	{
		ID: "w06", Pack: "world", Unit: "FEET", Answer: 2717,
		Prompt:  "How tall is Dubai's Burj Khalifa—the world's tallest building—in feet?",
		Factoid: "At 828 meters (2,717 feet), its spire can be spotted from nearly 60 miles away on a clear day.",
	},
	{
		ID: "w07", Pack: "world", Unit: "YEAR", Answer: 1937,
		Prompt:  "In what year did San Francisco's Golden Gate Bridge officially open to traffic?",
		Factoid: "On May 27, 1937, roughly 200,000 pedestrians walked across the bridge on opening day.",
	},
	{
		ID: "w08", Pack: "world", Unit: "MILES", Answer: 4132,
		Prompt:  "Roughly how many miles long is the Nile River?",
		Factoid: "Flowing north through 11 African countries, the Nile stretches about 4,132 miles (6,650 km).",
	},
	{
		ID: "w09", Pack: "world", Unit: "YEAR", Answer: 1989,
		Prompt:  "In what year did the Berlin Wall fall?",
		Factoid: "Crowds began dismantling the wall on the night of November 9, 1989, after 28 years of division.",
	},
	{
		ID: "w10", Pack: "world", Unit: "ISLANDS", Answer: 7641,
		Prompt:  "How many islands make up the archipelago of the Philippines according to official mapping?",
		Factoid: "High-resolution radar surveys updated the classic 7,107 count to 7,641 islands.",
	},
	{
		ID: "w11", Pack: "world", Unit: "FEET", Answer: 29032,
		Prompt:  "What is the official elevation of Mount Everest above sea level (in feet)?",
		Factoid: "A 2020 joint Nepal–China survey set Everest's snow height at 8,848.86 meters (29,032 feet).",
	},
	{
		ID: "w12", Pack: "world", Unit: "YEAR", Answer: 1215,
		Prompt:  "In what year was the Magna Carta sealed at Runnymede in England?",
		Factoid: "King John sealed the Great Charter on June 15, 1215, laying groundwork for constitutional law.",
	},
	{
		ID: "w13", Pack: "world", Unit: "TIME ZONES", Answer: 11,
		Prompt:  "How many contiguous time zones span across Russia from Kaliningrad to Kamchatka?",
		Factoid: "Russia stretches across 11 time zones—nearly half the circumference of the globe.",
	},
	{
		ID: "w14", Pack: "world", Unit: "FEET", Answer: 455,
		Prompt:  "How tall is the Great Pyramid of Giza today (in feet)?",
		Factoid: "Originally 481 feet tall, erosion and the missing capstone leave it at 455 feet today.",
	},
	{
		ID: "w15", Pack: "world", Unit: "YEAR", Answer: 1912,
		Prompt:  "In what year did the RMS Titanic sink on its maiden voyage?",
		Factoid: "The liner struck an iceberg on April 14, 1912, and sank early the next morning.",
	},
	{
		ID: "w16", Pack: "world", Unit: "MILES", Answer: 13171,
		Prompt:  "What is the total combined length of all branches of the Great Wall of China (in miles)?",
		Factoid: "China's official archaeological survey measured 21,196 kilometers (13,171 miles) of walls and trenches.",
	},
	{
		ID: "w17", Pack: "world", Unit: "STATES", Answer: 13,
		Prompt:  "How many original American colonies ratified the Declaration of Independence in 1776?",
		Factoid: "Those 13 colonies are still honored by the 13 alternating red and white stripes on the U.S. flag.",
	},
	{
		ID: "w18", Pack: "world", Unit: "FEET", Answer: 630,
		Prompt:  "How tall is the Gateway Arch in St. Louis, Missouri (in feet)?",
		Factoid: "At 630 feet tall and 630 feet wide at its base, it is the tallest monument in the Western Hemisphere.",
	},
	{
		ID: "w19", Pack: "world", Unit: "YEAR", Answer: 1492,
		Prompt:  "In what year did Christopher Columbus make his first voyage across the Atlantic?",
		Factoid: "His three ships made landfall in the Bahamas on October 12, 1492.",
	},
	{
		ID: "w20", Pack: "world", Unit: "MILES", Answer: 31,
		Prompt:  "How many miles long is the Channel Tunnel ('Chunnel') connecting England and France?",
		Factoid: "Its 23.5-mile undersea section is the longest undersea tunnel segment in the world.",
	},
	{
		ID: "w21", Pack: "world", Unit: "ACRES", Answer: 843,
		Prompt:  "How many acres does New York City's Central Park cover?",
		Factoid: "Central Park's 843 acres make it larger than the entire principality of Monaco.",
	},
	{
		ID: "w22", Pack: "world", Unit: "YEAR", Answer: 1789,
		Prompt:  "In what year did George Washington take the oath of office as the first U.S. President?",
		Factoid: "He was inaugurated on April 30, 1789, on the balcony of Federal Hall in New York City.",
	},
	{
		ID: "w23", Pack: "world", Unit: "BRIDGES", Answer: 446,
		Prompt:  "How many bridges are inside the city limits of Pittsburgh, Pennsylvania?",
		Factoid: "Pittsburgh's 446 bridges earn it the nickname 'City of Bridges'—even edging out Venice!",
	},
	{
		ID: "w24", Pack: "world", Unit: "FEET", Answer: 3212,
		Prompt:  "How tall is Angel Falls in Venezuela—the world's highest uninterrupted waterfall—in feet?",
		Factoid: "Water plunges 979 meters (3,212 feet) off Auyán-tepui, often turning into mist before hitting bottom.",
	},
	{
		ID: "w25", Pack: "world", Unit: "YEAR", Answer: 1969,
		Prompt:  "In what year did humans first walk on the Moon during Apollo 11?",
		Factoid: "Neil Armstrong stepped onto the Sea of Tranquility on July 20, 1969.",
	},
	{
		ID: "w26", Pack: "world", Unit: "MILES", Answer: 2448,
		Prompt:  "How many miles long was historic U.S. Route 66 from Chicago to Santa Monica?",
		Factoid: "Established in 1926, the 'Mother Road' crossed eight states and three time zones.",
	},
	{
		ID: "w27", Pack: "world", Unit: "ROOMS", Answer: 775,
		Prompt:  "How many rooms are inside London's Buckingham Palace?",
		Factoid: "That includes 19 State Rooms, 52 Royal & guest bedrooms, 188 staff bedrooms, 92 offices, and 78 bathrooms.",
	},
	{
		ID: "w28", Pack: "world", Unit: "YEAR", Answer: 1953,
		Prompt:  "In what year did Edmund Hillary and Tenzing Norgay first reach the summit of Mount Everest?",
		Factoid: "They reached the summit on May 29, 1953, just days before Queen Elizabeth II's coronation.",
	},
	{
		ID: "w29", Pack: "world", Unit: "MILES", Answer: 2190,
		Prompt:  "Approximately how many miles long is the Appalachian Trail from Georgia to Maine?",
		Factoid: "Thru-hikers typically take 5 to 7 months to cover all ~2,190 miles across 14 states.",
	},
	{
		ID: "w30", Pack: "world", Unit: "FEET", Answer: 1815,
		Prompt:  "How tall is Toronto's CN Tower (in feet)?",
		Factoid: "Completed in 1976 at 553.3 meters (1,815 feet), it held the world's tallest freestanding structure record for 32 years.",
	},

	// =========================================================================
	// PACK 2: SCIENCE & NATURE (30)
	// =========================================================================
	{
		ID: "s01", Pack: "science", Unit: "BONES", Answer: 206,
		Prompt:  "How many bones are in the typical adult human skeleton?",
		Factoid: "Babies are born with around 270 soft bones, many of which fuse together to form 206 adult bones.",
	},
	{
		ID: "s02", Pack: "science", Unit: "ELEMENTS", Answer: 118,
		Prompt:  "How many confirmed chemical elements appear on the modern Periodic Table?",
		Factoid: "Element 118, Oganesson (Og), completed the seventh row when officially named in 2016.",
	},
	{
		ID: "s03", Pack: "science", Unit: "MPH", Answer: 70,
		Prompt:  "What is the top sprinting speed of a cheetah in miles per hour?",
		Factoid: "A cheetah can accelerate from 0 to 60 mph in about 3 seconds, topping out near 70 mph.",
	},
	{
		ID: "s04", Pack: "science", Unit: "SECONDS", Answer: 499,
		Prompt:  "How many seconds does it take sunlight to travel from the Sun to Earth?",
		Factoid: "At 8 minutes and 19 seconds (499 seconds), we always see the Sun as it looked moments ago.",
	},
	{
		ID: "s05", Pack: "science", Unit: "DEGREES F", Answer: 212,
		Prompt:  "At what temperature in degrees Fahrenheit does pure water boil at standard sea-level pressure?",
		Factoid: "At Denver's Mile High elevation, lower air pressure drops the boiling point down to ~202°F.",
	},
	{
		ID: "s06", Pack: "science", Unit: "FEET", Answer: 35876,
		Prompt:  "How deep is Challenger Deep in the Mariana Trench—the deepest known point in Earth's oceans (in feet)?",
		Factoid: "If Mount Everest were dropped into Challenger Deep, its peak would still sit over a mile underwater.",
	},
	{
		ID: "s07", Pack: "science", Unit: "DAYS", Answer: 687,
		Prompt:  "How many Earth days does it take Mars to complete one full orbit around the Sun?",
		Factoid: "A Martian year lasts 687 Earth days—nearly twice as long as a year on Earth.",
	},
	{
		ID: "s08", Pack: "science", Unit: "TEETH", Answer: 32,
		Prompt:  "How many permanent teeth does a typical adult human have (including wisdom teeth)?",
		Factoid: "Adults grow 8 incisors, 4 canines, 8 premolars, and 12 molars—compared to 20 baby teeth.",
	},
	{
		ID: "s09", Pack: "science", Unit: "MPH", Answer: 242,
		Prompt:  "What is the recorded top diving speed of a peregrine falcon—the fastest animal on Earth (in mph)?",
		Factoid: "During its hunting stoop, a peregrine falcon folds its wings to exceed 240 mph!",
	},
	{
		ID: "s10", Pack: "science", Unit: "FEET", Answer: 380,
		Prompt:  "How tall is Hyperion, the world's tallest known living tree (a coast redwood in California), in feet?",
		Factoid: "Discovered in 2006 in Redwood National Park, Hyperion towers 380 feet—taller than Big Ben.",
	},
	{
		ID: "s11", Pack: "science", Unit: "HEARTS", Answer: 3,
		Prompt:  "How many hearts does an octopus have?",
		Factoid: "Two branchial hearts pump blood through the gills while a third systemic heart feeds the body.",
	},
	{
		ID: "s12", Pack: "science", Unit: "MILES", Answer: 238855,
		Prompt:  "What is the average distance from Earth to the Moon (in miles)?",
		Factoid: "Every other planet in our solar system could fit side-by-side inside that 238,855-mile gap!",
	},
	{
		ID: "s13", Pack: "science", Unit: "MPH", Answer: 767,
		Prompt:  "What is the speed of sound in dry air at 68°F (Mach 1) in miles per hour?",
		Factoid: "Sound travels roughly 4.3 times faster underwater than it does through room-temperature air.",
	},
	{
		ID: "s14", Pack: "science", Unit: "PERCENT", Answer: 78,
		Prompt:  "What percentage of Earth's dry atmosphere is made up of nitrogen?",
		Factoid: "Dry air is roughly 78% nitrogen, 21% oxygen, and ~1% argon and trace gases.",
	},
	{
		ID: "s15", Pack: "science", Unit: "DAYS", Answer: 660,
		Prompt:  "Roughly how many days is an African elephant's pregnancy (the longest of any land mammal)?",
		Factoid: "Elephant calves gestate for nearly 22 months (~660 days) and weigh around 200–250 lbs at birth.",
	},
	{
		ID: "s16", Pack: "science", Unit: "FEET", Answer: 100,
		Prompt:  "Up to how many feet long can a blue whale—the largest animal ever known to live—grow?",
		Factoid: "A blue whale's tongue alone can weigh as much as an elephant, and its heart is the size of a small car.",
	},
	{
		ID: "s17", Pack: "science", Unit: "MINUTES", Answer: 93,
		Prompt:  "How many minutes does it take the International Space Station to orbit Earth once?",
		Factoid: "Cruising at 17,500 mph, astronauts aboard the ISS witness 16 sunrises and sunsets every 24 hours.",
	},
	{
		ID: "s18", Pack: "science", Unit: "YEAR", Answer: 1928,
		Prompt:  "In what year did Alexander Fleming accidentally discover penicillin?",
		Factoid: "Returning from vacation, Fleming noticed a mold colony killing bacteria on an unwashed Petri dish.",
	},
	{
		ID: "s19", Pack: "science", Unit: "MOONS", Answer: 95,
		Prompt:  "How many officially recognized moons orbit Jupiter (as cataloged by NASA)?",
		Factoid: "While Saturn holds the overall lead, Jupiter's 95 confirmed moons include Ganymede—larger than Mercury!",
	},
	{
		ID: "s20", Pack: "science", Unit: "MPH", Answer: 17500,
		Prompt:  "Roughly how fast does the International Space Station travel in orbit (in miles per hour)?",
		Factoid: "At 17,500 mph (~5 miles per second), it crosses the entire United States in about 10 minutes.",
	},
	{
		ID: "s21", Pack: "science", Unit: "CHROMOSOMES", Answer: 46,
		Prompt:  "How many total chromosomes are inside a normal human body cell?",
		Factoid: "Humans have 23 pairs (46 total)—fewer than a potato (48) or a dog (78)!",
	},
	{
		ID: "s22", Pack: "science", Unit: "YEAR", Answer: 1903,
		Prompt:  "In what year did the Wright brothers make the first powered, controlled airplane flight at Kitty Hawk?",
		Factoid: "Orville's first flight on December 17, 1903, lasted 12 seconds and covered 120 feet.",
	},
	{
		ID: "s23", Pack: "science", Unit: "BEATS/MIN", Answer: 1200,
		Prompt:  "Up to how many times per minute can a hummingbird's heart beat during peak flight?",
		Factoid: "At rest at night, hummingbirds enter torpor and drop their heart rate to ~50 beats per minute.",
	},
	{
		ID: "s24", Pack: "science", Unit: "MILES", Answer: 24901,
		Prompt:  "What is the circumference of Earth around the Equator (in miles)?",
		Factoid: "Because Earth bulges slightly at the Equator, it's 42 miles wider around the middle than pole-to-pole.",
	},
	{
		ID: "s25", Pack: "science", Unit: "YEARS", Answer: 76,
		Prompt:  "Approximately every how many years does Halley's Comet return to the inner solar system?",
		Factoid: "Last visible in 1986, Halley's Comet is scheduled to swing back past Earth in 2061.",
	},
	{
		ID: "s26", Pack: "science", Unit: "DEGREES F", Answer: 9940,
		Prompt:  "Roughly how hot is the visible surface (photosphere) of the Sun in degrees Fahrenheit?",
		Factoid: "At ~9,940°F (5,500°C), the surface is actually cool compared to the 27-million-degree core.",
	},
	{
		ID: "s27", Pack: "science", Unit: "FEET", Answer: 18,
		Prompt:  "Up to how many feet tall can an adult male giraffe stand?",
		Factoid: "Despite its 6-foot neck, a giraffe has only 7 neck vertebrae—the exact same number as a human!",
	},
	{
		ID: "s28", Pack: "science", Unit: "DAYS", Answer: 88,
		Prompt:  "How many Earth days does it take Mercury to complete one orbit around the Sun?",
		Factoid: "Mercury zips around the Sun at nearly 106,000 mph, making its year just 88 Earth days long.",
	},
	{
		ID: "s29", Pack: "science", Unit: "LITERS", Answer: 5,
		Prompt:  "Approximately how many liters of blood circulate in an average adult human body?",
		Factoid: "That's about 1.3 gallons, pumped around your body roughly 1,000 times every single day.",
	},
	{
		ID: "s30", Pack: "science", Unit: "YEAR", Answer: 1990,
		Prompt:  "In what year was the Hubble Space Telescope launched into orbit?",
		Factoid: "Deployed by Space Shuttle Discovery on April 24, 1990, Hubble has taken over 1.5 million observations.",
	},

	// =========================================================================
	// PACK 3: MOVIES, MUSIC & GAMES (30)
	// =========================================================================
	{
		ID: "p01", Pack: "pop_culture", Unit: "KEYS", Answer: 88,
		Prompt:  "How many total keys (white and black) are on a standard full-size piano?",
		Factoid: "A standard 88-key piano has 52 white keys and 36 black keys spanning just over seven octaves.",
	},
	{
		ID: "p02", Pack: "pop_culture", Unit: "YEAR", Answer: 1977,
		Prompt:  "In what year was the original Star Wars movie (Episode IV: A New Hope) released in theaters?",
		Factoid: "It opened on May 25, 1977, in only 32 theaters before becoming a global cultural phenomenon.",
	},
	{
		ID: "p03", Pack: "pop_culture", Unit: "TILES", Answer: 100,
		Prompt:  "How many total letter tiles (including blanks) come in a standard English Scrabble set?",
		Factoid: "There are 98 letter tiles and 2 blank wildcards—with 'E' appearing 12 times, the most of any letter.",
	},
	{
		ID: "p04", Pack: "pop_culture", Unit: "MINUTES", Answer: 194,
		Prompt:  "What is the theatrical runtime of James Cameron's 1997 film Titanic (in minutes)?",
		Factoid: "At 3 hours and 14 minutes (194 minutes), the VHS release famously required two separate tapes.",
	},
	{
		ID: "p05", Pack: "pop_culture", Unit: "YEAR", Answer: 1980,
		Prompt:  "In what year was the arcade classic Pac-Man first released in Japan?",
		Factoid: "Toru Iwatani's iconic maze game launched in Tokyo arcades in May 1980 as 'Puck Man'.",
	},
	{
		ID: "p06", Pack: "pop_culture", Unit: "SQUARES", Answer: 64,
		Prompt:  "How many total squares are on a standard chessboard?",
		Factoid: "An 8×8 chessboard holds 32 light squares, 32 dark squares, and 32 starting pieces.",
	},
	{
		ID: "p07", Pack: "pop_culture", Unit: "OSCARS", Answer: 11,
		Prompt:  "What is the record number of Academy Awards won by a single movie?",
		Factoid: "Three films share the record of 11 Oscars: Ben-Hur (1959), Titanic (1997), and Return of the King (2003).",
	},
	{
		ID: "p08", Pack: "pop_culture", Unit: "YEAR", Answer: 1995,
		Prompt:  "In what year was Pixar's Toy Story—the first fully computer-animated feature film—released?",
		Factoid: "Released November 22, 1995, Toy Story took over 800,000 machine-hours of rendering.",
	},
	{
		ID: "p09", Pack: "pop_culture", Unit: "HOLES", Answer: 18,
		Prompt:  "How many holes make up a standard championship round of golf?",
		Factoid: "St Andrews standardized on 18 holes in 1764 after merging several shorter holes on its Old Course.",
	},
	{
		ID: "p10", Pack: "pop_culture", Unit: "STITCHES", Answer: 108,
		Prompt:  "How many double stitches of red thread hold together an official Major League Baseball?",
		Factoid: "Every official MLB ball is still hand-stitched with exactly 108 double stitches of waxed cotton.",
	},
	{
		ID: "p11", Pack: "pop_culture", Unit: "YEAR", Answer: 1984,
		Prompt:  "In what year did Alexey Pajitnov create the original version of Tetris?",
		Factoid: "Pajitnov coded the first Tetris prototype in June 1984 on an Electronika 60 computer in Moscow.",
	},
	{
		ID: "p12", Pack: "pop_culture", Unit: "CARDS", Answer: 108,
		Prompt:  "How many total cards are in a classic deck of UNO?",
		Factoid: "A standard 108-card UNO deck contains 25 cards of each of the four colors plus 8 Wild cards.",
	},
	{
		ID: "p13", Pack: "pop_culture", Unit: "FEET", Answer: 90,
		Prompt:  "How many feet apart are the bases on a standard Major League Baseball diamond?",
		Factoid: "Running all the way around all four bases is a 360-foot sprint—and home to second is 127.3 feet.",
	},
	{
		ID: "p14", Pack: "pop_culture", Unit: "YEAR", Answer: 1964,
		Prompt:  "In what year did The Beatles make their legendary debut on The Ed Sullivan Show?",
		Factoid: "On February 9, 1964, an estimated 73 million Americans tuned in to watch them play five songs.",
	},
	{
		ID: "p15", Pack: "pop_culture", Unit: "SPACES", Answer: 40,
		Prompt:  "How many total spaces are around the perimeter of a classic Monopoly board?",
		Factoid: "The 40 spaces include 28 buyable properties, 4 corners, 6 Chance/Community Chest spaces, and 2 taxes.",
	},
	{
		ID: "p16", Pack: "pop_culture", Unit: "POINTS", Answer: 300,
		Prompt:  "What is the highest possible score in a single standard game of ten-pin bowling?",
		Factoid: "Rolling a perfect 300 requires 12 consecutive strikes—one in each frame plus two bonus rolls in the 10th.",
	},
	{
		ID: "p17", Pack: "pop_culture", Unit: "YEAR", Answer: 2009,
		Prompt:  "In what year was the very first playable version of Minecraft publicly released?",
		Factoid: "Markus 'Notch' Persson posted the first public alpha build on May 17, 2009.",
	},
	{
		ID: "p18", Pack: "pop_culture", Unit: "POKEMON", Answer: 151,
		Prompt:  "How many original Generation I Pokémon were in the Kanto Pokédex (including Mew)?",
		Factoid: "The Pokédex ran from #001 Bulbasaur through #150 Mewtwo and secret mythical #151 Mew.",
	},
	{
		ID: "p19", Pack: "pop_culture", Unit: "MINUTES", Answer: 90,
		Prompt:  "How many minutes of regulation play are in a standard FIFA soccer (football) match?",
		Factoid: "Matches consist of two 45-minute halves plus referee-determined stoppage time.",
	},
	{
		ID: "p20", Pack: "pop_culture", Unit: "YEAR", Answer: 1939,
		Prompt:  "In what year were both The Wizard of Oz and Gone with the Wind released in theaters?",
		Factoid: "1939 is widely hailed as Hollywood's greatest year, also debuting Stagecoach and Mr. Smith Goes to Washington.",
	},
	{
		ID: "p21", Pack: "pop_culture", Unit: "STRINGS", Answer: 47,
		Prompt:  "How many strings does a standard concert grand pedal harp have?",
		Factoid: "Concert harps use color-coded strings (red for C, blue/black for F) so harpists can navigate all 47 strings.",
	},
	{
		ID: "p22", Pack: "pop_culture", Unit: "YARDS", Answer: 120,
		Prompt:  "What is the total length of an NFL football field INCLUDING both end zones (in yards)?",
		Factoid: "There are 100 yards between goal lines plus two 10-yard end zones for 120 yards (360 feet) total.",
	},
	{
		ID: "p23", Pack: "pop_culture", Unit: "YEAR", Answer: 1985,
		Prompt:  "In what year did the Nintendo Entertainment System (NES) launch in North America?",
		Factoid: "It debuted in New York in October 1985 bundled with Super Mario Bros., Duck Hunt, and R.O.B.",
	},
	{
		ID: "p24", Pack: "pop_culture", Unit: "PLAYS", Answer: 37,
		Prompt:  "How many plays are traditionally credited to William Shakespeare in the standard canon?",
		Factoid: "Scholars group them into comedies, histories, and tragedies—plus 154 sonnets!",
	},
	{
		ID: "p25", Pack: "pop_culture", Unit: "POINTS", Answer: 100,
		Prompt:  "How many points did Wilt Chamberlain score in his legendary single-game NBA record in 1962?",
		Factoid: "Playing for the Philadelphia Warriors on March 2, 1962, Wilt hit 36 field goals and 28 free throws.",
	},
	{
		ID: "p26", Pack: "pop_culture", Unit: "YEAR", Answer: 1993,
		Prompt:  "In what year did Steven Spielberg's Jurassic Park premiere in theaters?",
		Factoid: "Despite groundbreaking CGI dinosaurs, Jurassic Park actually has only about 15 minutes of dinosaur screen time!",
	},
	{
		ID: "p27", Pack: "pop_culture", Unit: "DIMPLES", Answer: 336,
		Prompt:  "How many dimples are on a classic standard golf ball (typical Titleist/USGA count)?",
		Factoid: "Most modern golf balls carry between 300 and 500 dimples—336 is one of the most iconic layouts.",
	},
	{
		ID: "p28", Pack: "pop_culture", Unit: "FEET", Answer: 10,
		Prompt:  "How many feet above the court floor is an official NBA basketball rim?",
		Factoid: "James Naismith nailed the first peach baskets to a 10-foot gymnasium balcony rail in 1891, and it never changed!",
	},
	{
		ID: "p29", Pack: "pop_culture", Unit: "YEAR", Answer: 1975,
		Prompt:  "In what year was Queen's rock opera anthem 'Bohemian Rhapsody' released?",
		Factoid: "Clocking in at 5 minutes 55 seconds, it spent nine weeks at #1 in the UK despite radio skepticism.",
	},
	{
		ID: "p30", Pack: "pop_culture", Unit: "EPISODES", Answer: 236,
		Prompt:  "How many total episodes of the sitcom Friends aired across its 10 seasons?",
		Factoid: "Running from 1994 to 2004, the finale drew 52.5 million live U.S. viewers.",
	},

	// =========================================================================
	// PACK 4: EVERYDAY & QUIRKY NUMBERS (30)
	// =========================================================================
	{
		ID: "e01", Pack: "everyday", Unit: "RIDGES", Answer: 118,
		Prompt:  "How many tiny ridges ('reeds') are stamped around the edge of a U.S. dime?",
		Factoid: "A dime has 118 edge ridges, while a U.S. quarter has 119!",
	},
	{
		ID: "e02", Pack: "everyday", Unit: "MINUTES", Answer: 1440,
		Prompt:  "How many total minutes are in one 24-hour day?",
		Factoid: "Multiply 24 × 60 = 1,440 minutes (and 86,400 seconds) every single day.",
	},
	{
		ID: "e03", Pack: "everyday", Unit: "PLEATS", Answer: 100,
		Prompt:  "Traditionally, how many pleats are on a classic tall French chef's toque hat?",
		Factoid: "Culinary lore says the 100 pleats symbolize the 100 classic ways a master chef can cook an egg.",
	},
	{
		ID: "e04", Pack: "everyday", Unit: "FEET", Answer: 5280,
		Prompt:  "How many feet are in one standard statute mile?",
		Factoid: "The number comes from Queen Elizabeth I standardizing the mile as 8 furlongs of 660 feet each.",
	},
	{
		ID: "e05", Pack: "everyday", Unit: "YEAR", Answer: 2007,
		Prompt:  "In what year did Apple release the very first iPhone?",
		Factoid: "Steve Jobs unveiled it in January 2007, and it went on sale June 29, 2007, starting at $499.",
	},
	{
		ID: "e06", Pack: "everyday", Unit: "SHEETS", Answer: 500,
		Prompt:  "How many sheets of paper are in one standard commercial ream?",
		Factoid: "Historically a ream was 480 sheets (20 quires of 24), later standardized to 500 sheets worldwide.",
	},
	{
		ID: "e07", Pack: "everyday", Unit: "CRAYONS", Answer: 64,
		Prompt:  "How many crayons came in Crayola's famous 1958 box with the built-in sharpener?",
		Factoid: "The 64-box debuted on Captain Kangaroo in 1958 and quickly became a childhood icon.",
	},
	{
		ID: "e08", Pack: "everyday", Unit: "OUNCES", Answer: 128,
		Prompt:  "How many U.S. fluid ounces are in one gallon?",
		Factoid: "One gallon = 4 quarts = 8 pints = 16 cups = 128 fluid ounces.",
	},
	{
		ID: "e09", Pack: "everyday", Unit: "PIPS", Answer: 21,
		Prompt:  "What is the total sum of all dots (pips) on all six faces of a standard 6-sided die?",
		Factoid: "Opposite faces always add to 7, and 3 pairs × 7 = 21 total dots.",
	},
	{
		ID: "e10", Pack: "everyday", Unit: "YEAR", Answer: 1962,
		Prompt:  "In what year did the very first Walmart store open in Rogers, Arkansas?",
		Factoid: "Sam Walton opened 'Wal-Mart Discount City' on July 2, 1962.",
	},
	{
		ID: "e11", Pack: "everyday", Unit: "STATIONS", Answer: 472,
		Prompt:  "How many subway stations are in the New York City Subway system?",
		Factoid: "With 472 stations running 24/7, NYC has more rapid-transit stations than any other system on Earth.",
	},
	{
		ID: "e12", Pack: "everyday", Unit: "DEGREES", Answer: 360,
		Prompt:  "How many degrees are in a complete circle?",
		Factoid: "Ancient Babylonian astronomers chose 360 because it divides cleanly by 24 different numbers!",
	},
	{
		ID: "e13", Pack: "everyday", Unit: "DAYS", Answer: 366,
		Prompt:  "How many days are in a Leap Year?",
		Factoid: "Because Earth's orbit takes 365.2422 days, we add February 29 nearly every four years.",
	},
	{
		ID: "e14", Pack: "everyday", Unit: "CARDS", Answer: 52,
		Prompt:  "How many cards are in a standard deck of playing cards (excluding Jokers)?",
		Factoid: "Fun coincidence: 52 cards for 52 weeks in a year, 4 suits for 4 seasons, and 13 cards per suit!",
	},
	{
		ID: "e15", Pack: "everyday", Unit: "FLAVORS", Answer: 31,
		Prompt:  "How many original ice cream flavors made Baskin-Robbins famous?",
		Factoid: "The '31' stood for a different flavor for every single day of the month—and hides inside the pink 'BR' logo!",
	},
	{
		ID: "e16", Pack: "everyday", Unit: "YEAR", Answer: 1998,
		Prompt:  "In what year was Google officially founded in Menlo Park, California?",
		Factoid: "Larry Page and Sergey Brin incorporated Google on September 4, 1998, in Susan Wojcicki's garage.",
	},
	{
		ID: "e17", Pack: "everyday", Unit: "TEASPOONS", Answer: 48,
		Prompt:  "How many teaspoons are in one U.S. measuring cup?",
		Factoid: "1 cup = 16 tablespoons, and 1 tablespoon = 3 teaspoons, giving 48 teaspoons per cup.",
	},
	{
		ID: "e18", Pack: "everyday", Unit: "SEEDS", Answer: 200,
		Prompt:  "Roughly how many tiny seeds dot the outside of an average strawberry?",
		Factoid: "Each tiny speck is actually a separate fruit called an achene—about 200 per berry!",
	},
	{
		ID: "e19", Pack: "everyday", Unit: "YEAR", Answer: 1955,
		Prompt:  "In what year did Disneyland open its gates in Anaheim, California?",
		Factoid: "Opening day on July 17, 1955, was televised live to an estimated 90 million Americans.",
	},
	{
		ID: "e20", Pack: "everyday", Unit: "POUNDS", Answer: 2000,
		Prompt:  "How many pounds are in one U.S. short ton?",
		Factoid: "A U.S. short ton is 2,000 lbs, while a metric tonne (1,000 kg) is roughly 2,205 lbs.",
	},
	{
		ID: "e21", Pack: "everyday", Unit: "CALORIES", Answer: 140,
		Prompt:  "How many calories are in a standard 12-fluid-ounce can of classic Coca-Cola?",
		Factoid: "A 12-oz can contains 140 calories and 39 grams of sugar.",
	},
	{
		ID: "e22", Pack: "everyday", Unit: "SQUARES", Answer: 54,
		Prompt:  "How many colored stickers (individual face squares) cover a standard 3×3 Rubik's Cube?",
		Factoid: "Six faces × 9 squares = 54 stickers—and over 43 quintillion possible scrambled states!",
	},
	{
		ID: "e23", Pack: "everyday", Unit: "YEAR", Answer: 1971,
		Prompt:  "In what year did the very first Starbucks coffee shop open in Seattle's Pike Place Market?",
		Factoid: "Founded on March 30, 1971, the original store sold whole beans and spices rather than brewed lattes.",
	},
	{
		ID: "e24", Pack: "everyday", Unit: "VARIETIES", Answer: 57,
		Prompt:  "What iconic number is printed on bottles of Heinz Ketchup?",
		Factoid: "Henry Heinz actually sold over 60 products in 1896, but picked '57' because he thought it sounded lucky!",
	},
	{
		ID: "e25", Pack: "everyday", Unit: "KEYS", Answer: 104,
		Prompt:  "How many keys are on a standard full-size U.S. ANSI desktop computer keyboard (with numpad)?",
		Factoid: "The 104-key layout added the two Windows keys and Menu key to IBM's classic 101-key Model M.",
	},
	{
		ID: "e26", Pack: "everyday", Unit: "YEAR", Answer: 1908,
		Prompt:  "In what year did Ford introduce the Model T automobile?",
		Factoid: "Moving assembly lines eventually let Ford build a Model T chassis in just 93 minutes.",
	},
	{
		ID: "e27", Pack: "everyday", Unit: "LETTERS", Answer: 26,
		Prompt:  "How many letters are in the modern English alphabet?",
		Factoid: "Until the 1800s, the ampersand (&) was often recited at the end of the alphabet as a 27th character!",
	},
	{
		ID: "e28", Pack: "everyday", Unit: "MPH", Answer: 550,
		Prompt:  "Roughly what is the typical cruising speed of a commercial passenger jet (in mph)?",
		Factoid: "Most airliners cruise between 525 and 575 mph at 35,000 feet where thinner air cuts drag.",
	},
	{
		ID: "e29", Pack: "everyday", Unit: "MINUTES", Answer: 525600,
		Prompt:  "How many minutes are in a standard 365-day calendar year?",
		Factoid: "Immortalized by the musical Rent ('Seasons of Love'): 365 × 24 × 60 = 525,600 minutes!",
	},
	{
		ID: "e30", Pack: "everyday", Unit: "YEAR", Answer: 1912,
		Prompt:  "In what year was the Oreo cookie first introduced by Nabisco?",
		Factoid: "The very first Oreo was sold in Hoboken, New Jersey, on March 6, 1912, in a novelty tin.",
	},
}
