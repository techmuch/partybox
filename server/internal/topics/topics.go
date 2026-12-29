// Package topics provides Dead Drop's built-in library of 80 original 4x4
// Cover Grids (1,280 words) organized across 4 curated packs, plus helpers
// for filtering and assembling multiplayer custom grids.
package topics

import (
	"strings"
)

// TopicGrid represents one 4x4 Cover Grid (16 related words, A1-D4).
type TopicGrid struct {
	ID        string     `json:"id"`
	Pack      string     `json:"pack"`
	PackLabel string     `json:"pack_label"`
	Category  string     `json:"category"`
	Words     [16]string `json:"words"`
}

// PackInfo summarizes an available topic pack for lobby selection.
type PackInfo struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Count int    `json:"count"`
}

const (
	PackCoreEveryday   = "core_everyday"
	PackCinemaAndMedia = "cinema_and_media"
	PackWorldAndSci    = "world_and_science"
	PackPartyAndSocial = "party_and_social"
)

// DefaultPackIDs returns all built-in pack IDs enabled by default.
func DefaultPackIDs() []string {
	return []string{
		PackCoreEveryday,
		PackCinemaAndMedia,
		PackWorldAndSci,
		PackPartyAndSocial,
	}
}

// Packs returns metadata for every built-in topic pack.
func Packs() []PackInfo {
	counts := make(map[string]int)
	labels := make(map[string]string)
	for _, g := range catalog {
		counts[g.Pack]++
		labels[g.Pack] = g.PackLabel
	}
	order := DefaultPackIDs()
	out := make([]PackInfo, 0, len(order))
	for _, id := range order {
		out = append(out, PackInfo{
			ID:    id,
			Label: labels[id],
			Count: counts[id],
		})
	}
	return out
}

// Catalog returns a copy of all built-in 4x4 TopicGrids.
func Catalog() []TopicGrid {
	out := make([]TopicGrid, len(catalog))
	copy(out, catalog)
	return out
}

// FilterByPacks returns all grids belonging to any pack in packIDs.
// If packIDs is empty or matches nothing, all grids are returned.
func FilterByPacks(packIDs []string) []TopicGrid {
	if len(packIDs) == 0 {
		return Catalog()
	}
	want := make(map[string]bool, len(packIDs))
	for _, id := range packIDs {
		want[strings.TrimSpace(strings.ToLower(id))] = true
	}
	var out []TopicGrid
	for _, g := range catalog {
		if want[g.Pack] {
			out = append(out, g)
		}
	}
	if len(out) == 0 {
		return Catalog()
	}
	return out
}

func grid(id, pack, packLabel, category string, words [16]string) TopicGrid {
	return TopicGrid{
		ID:        id,
		Pack:      pack,
		PackLabel: packLabel,
		Category:  category,
		Words:     words,
	}
}

var catalog = []TopicGrid{
	// =========================================================================
	// PACK 1: CORE EVERYDAY (20 grids)
	// =========================================================================
	grid("core_01", PackCoreEveryday, "Core Everyday", "Breakfast Foods", [16]string{
		"Pancakes", "Waffles", "Bacon", "Omelette",
		"Bagel", "Croissant", "Oatmeal", "Granola",
		"French Toast", "Hash Browns", "Sausage", "Muffin",
		"Yogurt", "Cereal", "Burrito", "Biscuits",
	}),
	grid("core_02", PackCoreEveryday, "Core Everyday", "Zoo Animals", [16]string{
		"Lion", "Tiger", "Elephant", "Giraffe",
		"Zebra", "Gorilla", "Penguin", "Flamingo",
		"Kangaroo", "Panda", "Hippo", "Rhino",
		"Cheetah", "Crocodile", "Otter", "Meerkat",
	}),
	grid("core_03", PackCoreEveryday, "Core Everyday", "Household Tools", [16]string{
		"Hammer", "Screwdriver", "Wrench", "Pliers",
		"Hand Saw", "Power Drill", "Tape Measure", "Level",
		"Chisel", "Clamp", "Sandpaper", "Crowbar",
		"Utility Knife", "Allen Key", "Mallet", "Staple Gun",
	}),
	grid("core_04", PackCoreEveryday, "Core Everyday", "Weather & Storms", [16]string{
		"Hurricane", "Tornado", "Blizzard", "Thunderstorm",
		"Hail", "Drizzle", "Dense Fog", "Heatwave",
		"Frost", "Monsoon", "Dust Storm", "Rainbow",
		"Sleet", "Lightning", "Cyclone", "Drought",
	}),
	grid("core_05", PackCoreEveryday, "Core Everyday", "Musical Instruments", [16]string{
		"Piano", "Guitar", "Violin", "Drums",
		"Trumpet", "Saxophone", "Flute", "Cello",
		"Harp", "Clarinet", "Accordion", "Banjo",
		"Ukulele", "Trombone", "Bagpipes", "Harmonica",
	}),
	grid("core_06", PackCoreEveryday, "Core Everyday", "Kitchen Appliances", [16]string{
		"Toaster", "Blender", "Microwave", "Air Fryer",
		"Coffee Maker", "Stand Mixer", "Slow Cooker", "Dishwasher",
		"Kettle", "Waffle Iron", "Food Processor", "Rice Cooker",
		"Espresso", "Juicer", "Griddle", "Oven",
	}),
	grid("core_07", PackCoreEveryday, "Core Everyday", "Olympic Sports", [16]string{
		"Swimming", "Gymnastics", "Archery", "Fencing",
		"Rowing", "Cycling", "Boxing", "Track & Field",
		"Volleyball", "Diving", "Ski Jumping", "Figure Skating",
		"Curling", "Wrestling", "Badminton", "Weightlifting",
	}),
	grid("core_08", PackCoreEveryday, "Core Everyday", "Modes of Transport", [16]string{
		"Subway", "Helicopter", "Sailboat", "Motorcycle",
		"Bullet Train", "Hot Air Balloon", "Bicycle", "Ferry",
		"Cable Car", "Submarine", "Scooter", "Cruise Ship",
		"Spaceship", "Skateboard", "Taxi", "Glider",
	}),
	grid("core_09", PackCoreEveryday, "Core Everyday", "Professions", [16]string{
		"Surgeon", "Architect", "Firefighter", "Detective",
		"Pilot", "Chef", "Astronaut", "Lawyer",
		"Journalist", "Veterinarian", "Librarian", "Mechanic",
		"Magician", "Barista", "Pharmacist", "Paramedic",
	}),
	grid("core_10", PackCoreEveryday, "Core Everyday", "Fruits & Berries", [16]string{
		"Mango", "Pineapple", "Strawberry", "Blueberry",
		"Watermelon", "Peach", "Pomegranate", "Kiwi",
		"Cherry", "Avocado", "Lemon", "Coconut",
		"Grapefruit", "Fig", "Raspberry", "Banana",
	}),
	grid("core_11", PackCoreEveryday, "Core Everyday", "Clothing & Gear", [16]string{
		"Trench Coat", "Hoodie", "Tuxedo", "Denim Jeans",
		"Sneakers", "Rain Boots", "Scarf", "Beanie",
		"Sunglasses", "Leather Jacket", "Bathrobe", "Overalls",
		"Flip-Flops", "Bow Tie", "Parka", "Cardigan",
	}),
	grid("core_12", PackCoreEveryday, "Core Everyday", "Board & Card Games", [16]string{
		"Chess", "Checkers", "Poker", "Scrabble",
		"Monopoly", "Catan", "Clue", "Risk",
		"Uno", "Battleship", "Jenga", "Pictionary",
		"Codenames", "Yahtzee", "Mahjong", "Dominoes",
	}),
	grid("core_13", PackCoreEveryday, "Core Everyday", "School Subjects", [16]string{
		"Biology", "Chemistry", "Physics", "Calculus",
		"World History", "Geography", "Literature", "Art Class",
		"Music Theory", "Economics", "Psychology", "Astronomy",
		"Woodshop", "Drama", "Gym Class", "Philosophy",
	}),
	grid("core_14", PackCoreEveryday, "Core Everyday", "Fabrics & Materials", [16]string{
		"Silk", "Velvet", "Denim", "Wool",
		"Leather", "Linen", "Cashmere", "Cotton",
		"Suede", "Flannel", "Lace", "Nylon",
		"Corduroy", "Canvas", "Tweed", "Fleece",
	}),
	grid("core_15", PackCoreEveryday, "Core Everyday", "Desserts", [16]string{
		"Cheesecake", "Tiramisu", "Brownie", "Apple Pie",
		"Gelato", "Macaron", "Churros", "Creme Brulee",
		"Donut", "Cupcake", "Cannoli", "Baklava",
		"Pudding", "Sorbet", "Fudge", "Eclair",
	}),
	grid("core_16", PackCoreEveryday, "Core Everyday", "Hobbies", [16]string{
		"Photography", "Gardening", "Knitting", "Pottery",
		"Birdwatching", "Origami", "Woodworking", "Baking",
		"Stargazing", "Calligraphy", "Rock Climbing", "Fishing",
		"Painting", "Geocaching", "Beekeeping", "Scrapbooking",
	}),
	grid("core_17", PackCoreEveryday, "Core Everyday", "Trees & Plants", [16]string{
		"Oak", "Redwood", "Cactus", "Bamboo",
		"Willow", "Palm Tree", "Maple", "Bonsai",
		"Sunflower", "Orchid", "Ivy", "Lavender",
		"Pine", "Fern", "Venus Flytrap", "Rose",
	}),
	grid("core_18", PackCoreEveryday, "Core Everyday", "Beverages", [16]string{
		"Espresso", "Matcha", "Lemonade", "Root Beer",
		"Chai Latte", "Smoothie", "Hot Cocoa", "Kombucha",
		"Apple Cider", "Ginger Ale", "Iced Tea", "Milkshake",
		"Sparkling Water", "Orange Juice", "Horchata", "Boba Tea",
	}),
	grid("core_19", PackCoreEveryday, "Core Everyday", "Camping Gear", [16]string{
		"Tent", "Sleeping Bag", "Lantern", "Compass",
		"Camp Stove", "Hammock", "Canteen", "Pocket Knife",
		"First Aid Kit", "Cooler", "Firestarter", "Backpack",
		"Bug Spray", "Binoculars", "Folding Chair", "Tarp",
	}),
	grid("core_20", PackCoreEveryday, "Core Everyday", "Insects & Bugs", [16]string{
		"Butterfly", "Honeybee", "Dragonfly", "Ladybug",
		"Firefly", "Praying Mantis", "Grasshopper", "Ant",
		"Mosquito", "Beetle", "Caterpillar", "Cicada",
		"Wasp", "Cricket", "Moth", "Termite",
	}),

	// =========================================================================
	// PACK 2: CINEMA & MEDIA (20 grids)
	// =========================================================================
	grid("media_01", PackCinemaAndMedia, "Cinema & Media", "Heist & Caper Movies", [16]string{
		"Ocean's Eleven", "Heat", "Inception", "Inside Man",
		"Italian Job", "Baby Driver", "Reservoir Dogs", "Point Break",
		"The Town", "Now You See Me", "Snatch", "Fast Five",
		"National Treasure", "Mission Impossible", "Fantastic Mr Fox", "Rogue One",
	}),
	grid("media_02", PackCinemaAndMedia, "Cinema & Media", "Sci-Fi Classics", [16]string{
		"Blade Runner", "The Matrix", "Alien", "Interstellar",
		"Arrival", "Dune", "Jurassic Park", "Terminator",
		"Back to Future", "Star Wars", "Wall-E", "Ex Machina",
		"E.T.", "2001 Odyssey", "District 9", "Gattaca",
	}),
	grid("media_03", PackCinemaAndMedia, "Cinema & Media", "Film Genres", [16]string{
		"Film Noir", "Western", "Rom-Com", "Slasher",
		"Musical", "Documentary", "Spy Thriller", "Space Opera",
		"Mockumentary", "Disaster Film", "Courtroom", "Whodunit",
		"Anime", "Slapstick", "Biopic", "Cyberpunk",
	}),
	grid("media_04", PackCinemaAndMedia, "Cinema & Media", "Mythical Creatures", [16]string{
		"Dragon", "Phoenix", "Griffin", "Pegasus",
		"Mermaid", "Kraken", "Loch Ness", "Siren",
		"Vampire", "Werewolf", "Zombie", "Ghost",
		"Cyclops", "Minotaur", "Troll", "Bigfoot",
	}),
	grid("media_05", PackCinemaAndMedia, "Cinema & Media", "Fictional Villains", [16]string{
		"Darth Vader", "The Joker", "Thanos", "Voldemort",
		"Hannibal", "Sauron", "Maleficent", "Magneto",
		"Cruella", "Bowser", "Dracula", "Loki",
		"HAL 9000", "Ursula", "Moriarty", "Scar",
	}),
	grid("media_06", PackCinemaAndMedia, "Cinema & Media", "Superpowers", [16]string{
		"Invisibility", "Flight", "Teleportation", "Telepathy",
		"Time Travel", "Super Speed", "Shapeshifting", "Telekinesis",
		"X-Ray Vision", "Super Strength", "Healing", "Ice Control",
		"Fire Control", "Mind Control", "Shrinking", "Elasticity",
	}),
	grid("media_07", PackCinemaAndMedia, "Cinema & Media", "Video Game Genres", [16]string{
		"Platformer", "Battle Royale", "RPG", "Puzzle",
		"Racing", "Stealth", "Survival Horror", "Fighting",
		"Rhythm", "City Builder", "Sandbox", "Roguelike",
		"Strategy", "Cozy Sim", "Card Battler", "Metroidvania",
	}),
	grid("media_08", PackCinemaAndMedia, "Cinema & Media", "Spy Gadgets", [16]string{
		"Laser Watch", "Exploding Pen", "Microfilm", "Earpiece",
		"Smoke Bomb", "Grappling Hook", "Fake Passport", "Night Vision",
		"Bug Detector", "Lockpick", "Voice Changer", "Tracking Dart",
		"Hidden Camera", "Ejector Seat", "Cipher Wheel", "Disguise Kit",
	}),
	grid("media_09", PackCinemaAndMedia, "Cinema & Media", "TV Tropes", [16]string{
		"Cliffhanger", "Bottle Episode", "Evil Twin", "Time Loop",
		"Amnesia", "Flashback", "Plot Twist", "Musical Episode",
		"Fake Dating", "Red Herring", "Beach Episode", "Training Montage",
		"Love Triangle", "Secret Identity", "Body Swap", "Betrayal",
	}),
	grid("media_10", PackCinemaAndMedia, "Cinema & Media", "Music Genres", [16]string{
		"Jazz", "Hip-Hop", "Classic Rock", "Country",
		"Disco", "Reggae", "Heavy Metal", "Classical",
		"Blues", "Synthwave", "Punk Rock", "Folk",
		"Bossa Nova", "Opera", "Soul", "Bluegrass",
	}),
	grid("media_11", PackCinemaAndMedia, "Cinema & Media", "Fairy Tales", [16]string{
		"Cinderella", "Snow White", "Pinocchio", "Rapunzel",
		"Hansel & Gretel", "Peter Pan", "Aladdin", "Little Mermaid",
		"Red Riding Hood", "Goldilocks", "Jack & Beanstalk", "Rumpelstiltskin",
		"Sleeping Beauty", "Pied Piper", "Ugly Duckling", "Three Pigs",
	}),
	grid("media_12", PackCinemaAndMedia, "Cinema & Media", "Famous Duos", [16]string{
		"Holmes & Watson", "Batman & Robin", "Mario & Luigi", "Han & Chewie",
		"Tom & Jerry", "Thelma & Louise", "Shrek & Donkey", "Woody & Buzz",
		"Mulder & Scully", "Bert & Ernie", "Romeo & Juliet", "Frodo & Sam",
		"Wallace & Gromit", "Bonnie & Clyde", "Calvin & Hobbes", "Lilo & Stitch",
	}),
	grid("media_13", PackCinemaAndMedia, "Cinema & Media", "Horror Settings", [16]string{
		"Haunted Mansion", "Cabin in Woods", "Abandoned Mall", "Lighthouse",
		"Space Station", "Asylum", "Cemetery", "Submarine",
		"Summer Camp", "Carnival", "Arctic Base", "Old Hotel",
		"Subway Tunnel", "Ghost Ship", "Cornfield", "Catacombs",
	}),
	grid("media_14", PackCinemaAndMedia, "Cinema & Media", "Fantasy Classes", [16]string{
		"Wizard", "Paladin", "Rogue", "Ranger",
		"Bard", "Barbarian", "Cleric", "Necromancer",
		"Druid", "Monk", "Alchemist", "Assassin",
		"Artificer", "Sorcerer", "Knight", "Warlock",
	}),
	grid("media_15", PackCinemaAndMedia, "Cinema & Media", "Literary Classics", [16]string{
		"Moby-Dick", "Frankenstein", "Great Gatsby", "Dracula",
		"1984", "Pride & Prejudice", "The Odyssey", "Sherlock Holmes",
		"Treasure Island", "Dune", "Little Women", "Alice Wonderland",
		"Don Quixote", "Monte Cristo", "Jane Eyre", "Fahrenheit 451",
	}),
	grid("media_16", PackCinemaAndMedia, "Cinema & Media", "Action Set-Pieces", [16]string{
		"Car Chase", "Train Roof", "Laser Grid", "Skydiving",
		"Bar Brawl", "Bomb Defusal", "Vault Breach", "Helicopter Duel",
		"Bridge Collapse", "Elevator Fight", "Speedboat Escape", "Hallway Fight",
		"Rooftop Leap", "Avalanche", "Sinking Ship", "Mexican Standoff",
	}),
	grid("media_17", PackCinemaAndMedia, "Cinema & Media", "Comedy Archetypes", [16]string{
		"Straight Man", "Class Clown", "Grumpy Neighbor", "Con Artist",
		"Clumsy Hero", "Know-It-All", "Sarcastic Sidekick", "Eccentric Boss",
		"Rival Sibling", "Naive Rookie", "Drama Queen", "Deadpan Butler",
		"Overeager Intern", "Retired Legend", "Chaotic Gremlin", "Smooth Talker",
	}),
	grid("media_18", PackCinemaAndMedia, "Cinema & Media", "Iconic Vehicles", [16]string{
		"Batmobile", "DeLorean", "Millennium Falcon", "Ecto-1",
		"Enterprise", "Mystery Machine", "Nautilus", "Black Pearl",
		"TARDIS", "Hogwarts Express", "Warthog", "X-Wing",
		"Yellow Submarine", "Magic School Bus", "Mach 5", "Chitty Bang",
	}),
	grid("media_19", PackCinemaAndMedia, "Cinema & Media", "Detective Stories", [16]string{
		"Alibi", "Fingerprint", "Locked Room", "Red Herring",
		"Motive", "Witness", "Poisoned Tea", "Secret Passage",
		"Ransom Note", "Disguise", "Blackmail", "Stakeout",
		"Forensics", "Confession", "Double Cross", "Cold Case",
	}),
	grid("media_20", PackCinemaAndMedia, "Cinema & Media", "Stage & Theater", [16]string{
		"Spotlight", "Curtain Call", "Monologue", "Encore",
		"Orchestra Pit", "Trapdoor", "Understudy", "Dress Rehearsal",
		"Balcony", "Intermission", "Backstage", "Prop Master",
		"Standing Ovation", "Playbill", "Soliloquy", "Stage Fright",
	}),

	// =========================================================================
	// PACK 3: WORLD & SCIENCE (20 grids)
	// =========================================================================
	grid("world_01", PackWorldAndSci, "World & Science", "World Landmarks", [16]string{
		"Eiffel Tower", "Great Wall", "Taj Mahal", "Colosseum",
		"Machu Picchu", "Pyramids", "Statue of Liberty", "Stonehenge",
		"Big Ben", "Sydney Opera", "Angkor Wat", "Petra",
		"Golden Gate", "Mount Rushmore", "Acropolis", "Sagrada Familia",
	}),
	grid("world_02", PackWorldAndSci, "World & Science", "Countries", [16]string{
		"Japan", "Brazil", "Iceland", "Egypt",
		"Italy", "Australia", "Canada", "India",
		"Mexico", "Norway", "Greece", "Kenya",
		"Switzerland", "Peru", "Thailand", "Morocco",
	}),
	grid("world_03", PackWorldAndSci, "World & Science", "Capital Cities", [16]string{
		"Tokyo", "Paris", "London", "Cairo",
		"Rome", "Reykjavik", "Seoul", "Athens",
		"Ottawa", "Nairobi", "Vienna", "Lisbon",
		"Bangkok", "Prague", "Buenos Aires", "Stockholm",
	}),
	grid("world_04", PackWorldAndSci, "World & Science", "Space & Cosmos", [16]string{
		"Black Hole", "Supernova", "Nebula", "Comet",
		"Asteroid Belt", "Saturn", "Mars", "Milky Way",
		"Solar Eclipse", "Pulsar", "Meteor Shower", "Moon Landing",
		"Spacewalk", "Exoplanet", "Gravity", "Red Giant",
	}),
	grid("world_05", PackWorldAndSci, "World & Science", "Inventions", [16]string{
		"Printing Press", "Light Bulb", "Compass", "Telephone",
		"Airplane", "Internet", "Telescope", "Steam Engine",
		"Vaccines", "Microchip", "Camera", "Wheel",
		"Battery", "Radar", "Refrigerator", "GPS",
	}),
	grid("world_06", PackWorldAndSci, "World & Science", "Ocean Life", [16]string{
		"Octopus", "Great White", "Blue Whale", "Dolphin",
		"Jellyfish", "Sea Turtle", "Manta Ray", "Clownfish",
		"Narwhal", "Lobster", "Seahorse", "Orca",
		"Coral Reef", "Starfish", "Anglerfish", "Walrus",
	}),
	grid("world_07", PackWorldAndSci, "World & Science", "Natural Wonders", [16]string{
		"Grand Canyon", "Northern Lights", "Great Barrier", "Mount Everest",
		"Victoria Falls", "Amazon River", "Sahara Desert", "Niagara Falls",
		"Yellowstone", "Galapagos", "Dead Sea", "Kilimanjaro",
		"Yosemite", "Ha Long Bay", "Mariana Trench", "Glacier Bay",
	}),
	grid("world_08", PackWorldAndSci, "World & Science", "Gems & Minerals", [16]string{
		"Diamond", "Ruby", "Emerald", "Sapphire",
		"Amethyst", "Opal", "Pearl", "Turquoise",
		"Jade", "Obsidian", "Quartz", "Amber",
		"Topaz", "Garnet", "Onyx", "Gold Nugget",
	}),
	grid("world_09", PackWorldAndSci, "World & Science", "Historical Eras", [16]string{
		"Stone Age", "Bronze Age", "Ancient Egypt", "Classical Greece",
		"Roman Empire", "Viking Age", "Middle Ages", "Renaissance",
		"Pirate Era", "Industrial Age", "Victorian Era", "Wild West",
		"Roaring 20s", "Space Age", "Cold War", "Information Age",
	}),
	grid("world_10", PackWorldAndSci, "World & Science", "Prehistoric Life", [16]string{
		"T-Rex", "Triceratops", "Velociraptor", "Stegosaurus",
		"Brachiosaurus", "Pterodactyl", "Ankylosaurus", "Spinosaurus",
		"Woolly Mammoth", "Saber-Tooth", "Megalodon", "Trilobite",
		"Plesiosaur", "Dodo Bird", "Giant Sloth", "Archaeopteryx",
	}),
	grid("world_11", PackWorldAndSci, "World & Science", "Architecture", [16]string{
		"Skyscraper", "Cathedral", "Lighthouse", "Pagoda",
		"Castle", "Igloo", "Treehouse", "Pyramid",
		"Suspension Bridge", "Windmill", "Greenhouse", "Colosseum",
		"Chalet", "Bunker", "Observatory", "Aqueduct",
	}),
	grid("world_12", PackWorldAndSci, "World & Science", "Famous Islands", [16]string{
		"Hawaii", "Madagascar", "Greenland", "Bali",
		"Sicily", "Easter Island", "Jamaica", "Santorini",
		"Fiji", "Alcatraz", "Manhattan", "Tasmania",
		"Tahiti", "Cuba", "Bermuda", "Crete",
	}),
	grid("world_13", PackWorldAndSci, "World & Science", "Chemical Elements", [16]string{
		"Gold", "Silver", "Mercury", "Helium",
		"Oxygen", "Carbon", "Iron", "Copper",
		"Neon", "Uranium", "Platinum", "Titanium",
		"Sodium", "Chlorine", "Silicon", "Lithium",
	}),
	grid("world_14", PackWorldAndSci, "World & Science", "World Cuisines", [16]string{
		"Sushi", "Tacos", "Ramen", "Paella",
		"Pizza", "Curry", "Pho", "Croissant",
		"Dim Sum", "Falafel", "Gnocchi", "Bibimbap",
		"Poutine", "Empanada", "Pad Thai", "Pierogi",
	}),
	grid("world_15", PackWorldAndSci, "World & Science", "Earth Biomes", [16]string{
		"Rainforest", "Tundra", "Savanna", "Coral Reef",
		"Desert", "Swamp", "Alpine Peak", "Taiga",
		"Prairie", "Volcanic Vent", "Canyon", "Mangrove",
		"Cave System", "Oasis", "Fjord", "Glacier",
	}),
	grid("world_16", PackWorldAndSci, "World & Science", "Science Lab Gear", [16]string{
		"Microscope", "Beaker", "Petri Dish", "Bunsen Burner",
		"Test Tube", "Centrifuge", "Pipette", "Telescope",
		"Geiger Counter", "Magnet", "Prism", "Barometer",
		"Seismograph", "Thermometer", "Lab Coat", "Safety Goggles",
	}),
	grid("world_17", PackWorldAndSci, "World & Science", "Famous Rivers", [16]string{
		"Nile", "Amazon", "Mississippi", "Thames",
		"Danube", "Seine", "Yangtze", "Ganges",
		"Colorado", "Rhine", "Mekong", "Tigris",
		"Congo", "Rio Grande", "Yukon", "Volga",
	}),
	grid("world_18", PackWorldAndSci, "World & Science", "Energy Sources", [16]string{
		"Solar Panel", "Wind Turbine", "Hydro Dam", "Nuclear",
		"Geothermal", "Battery", "Tidal Power", "Biomass",
		"Steam Engine", "Lightning", "Fuel Cell", "Coal",
		"Natural Gas", "Waterwheel", "Fusion", "Static Shock",
	}),
	grid("world_19", PackWorldAndSci, "World & Science", "Ancient Civilizations", [16]string{
		"Egyptians", "Greeks", "Romans", "Mayans",
		"Incas", "Aztecs", "Vikings", "Persians",
		"Babylonians", "Samurai Japan", "Phoenicians", "Celts",
		"Spartans", "Ottomans", "Mongols", "Byzantines",
	}),
	grid("world_20", PackWorldAndSci, "World & Science", "Engineering Feats", [16]string{
		"Panama Canal", "Channel Tunnel", "Hoover Dam", "ISS Station",
		"Large Hadron", "Bullet Train", "James Webb", "Golden Gate",
		"Burj Khalifa", "Suez Canal", "Trans-Siberian", "Mars Rover",
		"Fiber Optics", "GPS Network", "Deep Submersible", "Wind Farm",
	}),

	// =========================================================================
	// PACK 4: PARTY & SOCIAL (20 grids)
	// =========================================================================
	grid("party_01", PackPartyAndSocial, "Party & Social", "Phobias", [16]string{
		"Spiders", "Heights", "Darkness", "Clowns",
		"Snakes", "Flying", "Germs", "Blood",
		"Needles", "Small Spaces", "Sharks", "Ghosts",
		"Dogs", "Fire", "Crowds", "Dentists",
	}),
	grid("party_02", PackPartyAndSocial, "Party & Social", "Excuses for Late", [16]string{
		"Flat Tire", "Traffic Jam", "Alarm Failed", "Lost Keys",
		"Sick Dog", "Train Delayed", "Spilled Coffee", "Wrong Address",
		"Dead Phone", "Locked Out", "Bad Weather", "Doctor Appt",
		"Wi-Fi Down", "Forgot Wallet", "Time Zone", "Elevator Stuck",
	}),
	grid("party_03", PackPartyAndSocial, "Party & Social", "First-Date Spots", [16]string{
		"Coffee Shop", "Bowling Alley", "Mini Golf", "Art Museum",
		"Movie Theater", "Bookstore", "Food Truck", "Botanical Garden",
		"Arcade", "Comedy Club", "Aquarium", "Karaoke Bar",
		"Picnic Park", "Escape Room", "Farmers Market", "Ice Skating",
	}),
	grid("party_04", PackPartyAndSocial, "Party & Social", "Road Trip Staples", [16]string{
		"Playlist", "Beef Jerky", "Rest Stop", "Toll Booth",
		"Sunglasses", "Cooler", "Paper Map", "Car Charger",
		"Motel", "License Plate", "Diner", "Cruise Control",
		"Travel Pillow", "Detour", "Gas Station", "Scenic Overlook",
	}),
	grid("party_05", PackPartyAndSocial, "Party & Social", "In a Glovebox", [16]string{
		"Napkins", "Flashlight", "Registration", "Ice Scraper",
		"Spare Change", "Tire Gauge", "Hand Sanitizer", "Owner Manual",
		"Mint Gum", "Charging Cable", "Band-Aids", "Pen",
		"Sunglasses", "Ketchup Packet", "Parking Ticket", "Air Freshener",
	}),
	grid("party_06", PackPartyAndSocial, "Party & Social", "Airport Moments", [16]string{
		"Boarding Pass", "Middle Seat", "Baggage Claim", "TSA Line",
		"Gate Change", "Duty Free", "Turbulence", "Neck Pillow",
		"Window Shade", "Overhead Bin", "Layover", "Jet Lag",
		"Takeoff", "Lost Luggage", "Lounge", "Passport Stamp",
	}),
	grid("party_07", PackPartyAndSocial, "Party & Social", "Things You Lose", [16]string{
		"Car Keys", "TV Remote", "Single Sock", "Sunglasses",
		"Lip Balm", "Earbuds", "Umbrella", "Wallet",
		"Guitar Pick", "Hair Tie", "Password", "Charger",
		"Receipt", "Tupperware Lid", "Water Bottle", "Pen",
	}),
	grid("party_08", PackPartyAndSocial, "Party & Social", "Guilty Pleasures", [16]string{
		"Reality TV", "Midnight Snack", "Binge Watching", "Pop Anthems",
		"Online Shopping", "Sleeping In", "Junk Food", "Gossip",
		"Video Games", "Bubble Bath", "Romance Novels", "Snooze Button",
		"Fast Food", "Doomscrolling", "Karaoke", "Ice Cream Tub",
	}),
	grid("party_09", PackPartyAndSocial, "Party & Social", "Office Cliches", [16]string{
		"Reply All", "Water Cooler", "Synergy", "Muted Mic",
		"Free Donuts", "Calendar Invite", "Coffee Mug", "Spreadsheet",
		"Standup Call", "Printer Jam", "Out of Office", "Pizza Party",
		"Sticky Notes", "Ergonomic Chair", "Lanyard", "Friday 4PM",
	}),
	grid("party_10", PackPartyAndSocial, "Party & Social", "Wedding Moments", [16]string{
		"Bouquet Toss", "First Dance", "Best Man Speech", "Open Bar",
		"Cake Cutting", "Ring Bearer", "Photo Booth", "Vows",
		"Conga Line", "Champagne Toast", "Tuxedo", "Seating Chart",
		"DJ Request", "Confetti", "Getaway Car", "Honeymoon",
	}),
	grid("party_11", PackPartyAndSocial, "Party & Social", "Sunday Rituals", [16]string{
		"Brunch", "Crossword", "Laundry", "Meal Prep",
		"Afternoon Nap", "Farmers Market", "Dog Walk", "Grocery Run",
		"Sports Game", "Coffee Refill", "Podcast", "Couch Blanket",
		"Plant Watering", "Board Games", "Baking Bread", "Sunday Scaries",
	}),
	grid("party_12", PackPartyAndSocial, "Party & Social", "Childhood Nostalgia", [16]string{
		"Treehouse", "Pillow Fort", "Saturday Toons", "Ice Cream Truck",
		"Jump Rope", "Hide & Seek", "Sleepover", "Sidewalk Chalk",
		"Snow Day", "Summer Camp", "Trading Cards", "Trampoline",
		"Water Balloon", "Arcade Tokens", "Recess Bell", "Lunchbox",
	}),
	grid("party_13", PackPartyAndSocial, "Party & Social", "Pet Peeves", [16]string{
		"Loud Chewing", "Slow Walkers", "Spoilers", "No Blinker",
		"Speakerphone", "Ghosting", "Tailgating", "Buffering",
		"Wet Socks", "Line Cutters", "Spam Calls", "Dead Battery",
		"Empty Milk", "Pen Clicking", "Pop-Up Ads", "Cold Shower",
	}),
	grid("party_14", PackPartyAndSocial, "Party & Social", "Bucket List Dreams", [16]string{
		"Skydiving", "Safari", "Northern Lights", "Write a Book",
		"Scuba Diving", "Hot Air Balloon", "Learn Piano", "Run a Marathon",
		"Route 66", "See Antarctica", "Open a Cafe", "Learn Japanese",
		"Sail the Ocean", "Visit Tokyo", "Surf Hawaii", "See a Launch",
	}),
	grid("party_15", PackPartyAndSocial, "Party & Social", "Hotel Amenities", [16]string{
		"Room Service", "Mini Fridge", "Keycard", "Pool Towel",
		"Wake-Up Call", "Bathrobe", "Ice Machine", "Continental",
		"Concierge", "Do Not Disturb", "Valet Parking", "Lobby Bar",
		"Pillow Menu", "Late Checkout", "Bellhop", "Tiny Shampoo",
	}),
	grid("party_16", PackPartyAndSocial, "Party & Social", "Concert Vibes", [16]string{
		"Front Row", "Encore", "Merch Table", "Mosh Pit",
		"Opening Act", "Soundcheck", "Wristband", "Stage Dive",
		"Phone Lights", "Earplugs", "Guitar Solo", "VIP Pass",
		"Food Stand", "Setlist", "Acoustic Set", "Ticket Stub",
	}),
	grid("party_17", PackPartyAndSocial, "Party & Social", "Things That Break", [16]string{
		"Phone Screen", "Wine Glass", "Shoelace", "Umbrella",
		"Zipper", "Guitar String", "Pencil Lead", "Mirror",
		"Coffee Mug", "Promise", "Wi-Fi Router", "Headphones",
		"Eggshell", "Chair Leg", "Car Belt", "Watch Strap",
	}),
	grid("party_18", PackPartyAndSocial, "Party & Social", "Holiday Traditions", [16]string{
		"Fireworks", "Trick or Treat", "Secret Santa", "Egg Hunt",
		"New Year Toast", "Ugly Sweater", "Pumpkin Carving", "Stockings",
		"Parade", "Gingerbread", "Caroling", "Resolution",
		"Candlelight", "Pie Baking", "Bonfire", "Gift Exchange",
	}),
	grid("party_19", PackPartyAndSocial, "Party & Social", "Party Games & Props", [16]string{
		"Charades", "Trivia Night", "Karaoke Mic", "Pinata",
		"Disco Ball", "Confetti Cannon", "Board Game", "Glow Sticks",
		"Punch Bowl", "Photo Props", "Card Deck", "Spin the Wheel",
		"Balloons", "Fog Machine", "Scoreboard", "Trophy",
	}),
	grid("party_20", PackPartyAndSocial, "Party & Social", "Weird Talents", [16]string{
		"Juggling", "Whistling", "Beatboxing", "Magic Tricks",
		"Ventriloquism", "Speed Cubing", "Backflip", "Impressions",
		"Origami", "Moonwalk", "Hula Hooping", "Eyebrow Wave",
		"Coin Roll", "Unicycling", "Speed Reading", "Yodeling",
	}),
}
