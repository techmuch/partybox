package lastclue

type wordPack struct {
	ID    string
	Label string
	Words []string
}

// 400 100% original Mystery Words crafted specifically for vivid, fun
// one-word associations and high collision drama across 4 themed packs.
var allWordPacks = []wordPack{
	{
		ID:    "everyday",
		Label: "Everyday & Objects",
		Words: []string{
			"ANCHOR", "APRON", "BACKPACK", "BALLOON", "BANDAGE", "BARREL", "BASKET", "BATTERY", "BELL", "BINOCULARS",
			"BLANKET", "BLENDER", "BOOKMARK", "BOOMERANG", "BOTTLE", "BRACELET", "BROOM", "BUCKET", "BUTTON", "CALENDAR",
			"CAMERA", "CANDLE", "CANOE", "CARPET", "CHALK", "CHANDELIER", "CHECKERS", "CHIMNEY", "CLOCK", "COASTER",
			"COMPASS", "CORKSCREW", "COUCH", "CRADLE", "CRAYON", "CROWN", "CRUTCH", "CURTAIN", "CUSHION", "DARTS",
			"DICE", "DOMINO", "DOORBELL", "DRILL", "DRUM", "ENVELOPE", "ERASER", "ESCALATOR", "FEATHER", "FLASHLIGHT",
			"FLUTE", "FOUNTAIN", "FRISBEE", "FUNNEL", "GAZEBO", "GLASSES", "GLOBE", "GLOVE", "GOGGLES", "GUITAR",
			"HAMMOCK", "HAMMER", "HANGER", "HARMONICA", "HELMET", "HOURGLASS", "IRONING", "JIGSAW", "KALEIDOSCOPE", "KETTLE",
			"KEYCHAIN", "KITE", "LADDER", "LANTERN", "LASSO", "LEASH", "LOCKET", "MAGNET", "MAILBOX", "MARBLE",
			"MATTRESS", "MEGAPHONE", "METRONOME", "MICROSCOPE", "MIRROR", "MITTEN", "MOP", "NECKLACE", "NOTEBOOK", "ORIGAMI",
			"PADLOCK", "PAINTBRUSH", "PARACHUTE", "PENDULUM", "PILLOW", "PINWHEEL", "POSTCARD", "PRISM", "PUZZLE", "UMBRELLA",
		},
	},
	{
		ID:    "places",
		Label: "Places & Nature",
		Words: []string{
			"ACORN", "ALPS", "AMAZON", "ANTARCTICA", "AQUARIUM", "ARCHIPELAGO", "ASTEROID", "AURORA", "AVALANCHE", "BAMBOO",
			"BAYOU", "BEACH", "BLIZZARD", "BONFIRE", "BOTANICAL", "BOULDER", "CACTUS", "CAMPGROUND", "CANYON", "CARNIVAL",
			"CASCADE", "CASTLE", "CATHEDRAL", "CAVERN", "CHAMELEON", "CLIFF", "COMET", "CORAL", "CRATER", "CYPRESS",
			"DESERT", "DOLPHIN", "DROUGHT", "DUNE", "ECLIPSE", "EQUATOR", "ESTUARY", "EVEREST", "FIREFLY", "FJORD",
			"FLAMINGO", "FOREST", "GALAXY", "GEYSER", "GLACIER", "GORGE", "GREENHOUSE", "GROTTO", "HARBOR", "HEDGEHOG",
			"HORIZON", "HURRICANE", "ICEBERG", "IGLOO", "ISLAND", "JUNGLE", "KANGAROO", "LAGOON", "LAVA", "LIGHTHOUSE",
			"MANGROVE", "MEADOW", "METEOR", "MIRAGE", "MONSOON", "MOUNTAIN", "MUSEUM", "NEBULA", "OASIS", "OBSERVATORY",
			"OCTOPUS", "ORCHARD", "ORCHID", "PALM", "PANDA", "PEACOCK", "PELICAN", "PENGUIN", "PENINSULA", "PIER",
			"PLANETARIUM", "PLATEAU", "PRAIRIE", "PYRAMID", "RAINBOW", "REDWOOD", "REEF", "RIVER", "SAHARA", "SAVANNA",
			"SEQUOIA", "STALACTITE", "SUMMIT", "SWAMP", "TIDEPOOL", "TORNADO", "TUNDRA", "VALLEY", "VOLCANO", "WATERFALL",
		},
	},
	{
		ID:    "culture",
		Label: "Stories & Pop Culture",
		Words: []string{
			"ACROBAT", "ALADDIN", "ALCHEMY", "ALIEN", "AMULET", "ARCADE", "ARCHERY", "ARMOR", "ATLANTIS", "AUDITION",
			"AUTOGRAPH", "BALLET", "BALLROOM", "BANJO", "BARD", "BASEBALL", "BATON", "BILLBOARD", "BLOCKBUSTER", "BOWLING",
			"BROADWAY", "CAMEO", "CAROUSEL", "CARTOON", "CASINO", "CATAPULT", "CELEBRITY", "CENTAUR", "CHARIOT", "CHESS",
			"CHORUS", "CINEMA", "CIRCUS", "CLIFFHANGER", "CLOWN", "COLOSSEUM", "COMEDY", "CONCERT", "CONFETTI", "COSTUME",
			"COWBOY", "CROSSWORD", "CYBORG", "DETECTIVE", "DINOSAUR", "DIRECTOR", "DISCO", "DRAGON", "DRAWBRIDGE", "DUEL",
			"DUNGEON", "ENCORE", "EXCALIBUR", "FABLE", "FAIRYTALE", "FENCING", "FESTIVAL", "FIREWORKS", "FOLKLORE", "FORTUNE",
			"FOSSIL", "GARGOYLE", "GENIE", "GHOST", "GLADIATOR", "GOBLIN", "GONDOLA", "GRAFFITI", "GRIFFIN", "GYMNASTICS",
			"HALLOWEEN", "HEIST", "HERO", "HOLOGRAM", "ILLUSION", "IMPROV", "JAZZ", "JESTER", "JOUST", "JUKEBOX",
			"KARAOKE", "KARATE", "KNIGHT", "KRAKEN", "LABYRINTH", "LEGEND", "LULLABY", "MAGICIAN", "MARATHON", "MARIONETTE",
			"MASCOT", "MASQUERADE", "MATADOR", "MEDUSA", "MERMAID", "MIME", "MINOTAUR", "MONOPOLY", "MUMMY", "MYSTERY",
		},
	},
	{
		ID:    "concepts",
		Label: "Food, People & Concepts",
		Words: []string{
			"ALMOND", "AMBER", "ANTIDOTE", "APPETITE", "APRICOT", "ARCHITECT", "AROMA", "ASTRONAUT", "AVOCADO", "BAGEL",
			"BAKERY", "BALANCE", "BANQUET", "BARISTA", "BAROMETER", "BASIL", "BLACKSMITH", "BLUEBERRY", "BOUQUET", "BREEZE",
			"BROWNIE", "BUBBLE", "BURRITO", "BUTTERSCOTCH", "CAFFEINE", "CAMOUFLAGE", "CAPPUCCINO", "CARAMEL", "CARPENTER", "CASHEW",
			"CAVALRY", "CAVIAR", "CENTURY", "CHAMPAGNE", "CHAOS", "CHARISMA", "CHEESECAKE", "CHEF", "CHEMISTRY", "CHESTNUT",
			"CHILI", "CHOCOLATE", "CHOWDER", "CIDER", "CINNAMON", "CITRUS", "COBBLER", "COCOA", "COCONUT", "COFFEE",
			"COMPASSION", "CONSPIRACY", "COOKBOOK", "COURAGE", "CRANBERRY", "CROISSANT", "CRUMB", "CRYSTAL", "CUPCAKE", "CURIOSITY",
			"CURRY", "CUSTARD", "DAYDREAM", "DEJA", "DESTINY", "DIAMOND", "DIPLOMAT", "DONUT", "DOUGH", "DUMPLING",
			"ECHO", "ECLAIR", "EMERALD", "EMPATHY", "ENIGMA", "ENTROPY", "ESPRESSO", "EUPHORIA", "EXPLORER", "FALAFEL",
			"FONDUE", "FRICTION", "FROSTING", "FUDGE", "GARLIC", "GELATO", "GINGER", "GLACIAL", "GLORY", "GRAVITY",
			"GUACAMOLE", "HARMONY", "HAZELNUT", "HONEYCOMB", "HOROSCOPE", "HUMMUS", "HYPNOSIS", "ICICLE", "IMPULSE", "INFINITY",
		},
	},
}

func DefaultPackIDs() []string {
	out := make([]string, len(allWordPacks))
	for i, p := range allWordPacks {
		out[i] = p.ID
	}
	return out
}

func PacksInfo() ([]PackInfo, int) {
	info := make([]PackInfo, len(allWordPacks))
	total := 0
	for i, p := range allWordPacks {
		info[i] = PackInfo{ID: p.ID, Label: p.Label, Count: len(p.Words)}
		total += len(p.Words)
	}
	return info, total
}

type deckWord struct {
	Word      string
	PackLabel string
}

func wordsForPacks(selected []string) []deckWord {
	allow := make(map[string]bool, len(selected))
	for _, id := range selected {
		allow[id] = true
	}
	var out []deckWord
	for _, p := range allWordPacks {
		if len(allow) == 0 || allow[p.ID] {
			for _, w := range p.Words {
				out = append(out, deckWord{Word: w, PackLabel: p.Label})
			}
		}
	}
	if len(out) == 0 {
		for _, p := range allWordPacks {
			for _, w := range p.Words {
				out = append(out, deckWord{Word: w, PackLabel: p.Label})
			}
		}
	}
	return out
}
