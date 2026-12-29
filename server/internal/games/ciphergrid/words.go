// Package ciphergrid implements Cipher Grid (PartyBox's original TV + Phone
// adaptation inspired by Codenames) with 400 original multi-meaning codenames.
package ciphergrid

import "strings"

// PackInfo summarizes one toggleable Cipher Grid word pack.
type PackInfo struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Count int    `json:"count"`
}

const (
	PackCore      = "core"
	PackEspionage = "espionage"
	PackWorld     = "world"
	PackCulture   = "culture"
)

func DefaultPackIDs() []string {
	return []string{PackCore, PackEspionage, PackWorld, PackCulture}
}

func Packs() []PackInfo {
	return []PackInfo{
		{ID: PackCore, Label: "Core Codenames", Count: len(coreWords)},
		{ID: PackEspionage, Label: "Espionage & Noir", Count: len(espionageWords)},
		{ID: PackWorld, Label: "Nature & Cosmos", Count: len(worldWords)},
		{ID: PackCulture, Label: "Culture & Everyday", Count: len(cultureWords)},
	}
}

func TotalWords() int {
	return len(coreWords) + len(espionageWords) + len(worldWords) + len(cultureWords)
}

// WordsForPacks returns a deduplicated slice of uppercase words from the chosen packs.
func WordsForPacks(packIDs []string) []string {
	if len(packIDs) == 0 {
		packIDs = DefaultPackIDs()
	}
	want := make(map[string]bool, len(packIDs))
	for _, id := range packIDs {
		want[strings.TrimSpace(strings.ToLower(id))] = true
	}
	seen := make(map[string]bool, 400)
	var out []string
	add := func(list []string) {
		for _, w := range list {
			u := strings.ToUpper(strings.TrimSpace(w))
			if u != "" && !seen[u] {
				seen[u] = true
				out = append(out, u)
			}
		}
	}
	if want[PackCore] {
		add(coreWords)
	}
	if want[PackEspionage] {
		add(espionageWords)
	}
	if want[PackWorld] {
		add(worldWords)
	}
	if want[PackCulture] {
		add(cultureWords)
	}
	if len(out) < 25 {
		add(coreWords)
		add(espionageWords)
	}
	return out
}

// 100 original multi-meaning core words (double-entendres & rich associations)
var coreWords = []string{
	"ANCHOR", "ANVIL", "ARCH", "ARROW", "ATLAS", "BADGE", "BALANCE", "BANK", "BARREL", "BATTERY",
	"BEAM", "BELL", "BELT", "BLADE", "BLOCK", "BOARD", "BOLT", "BOND", "BOW", "BRANCH",
	"BRASS", "BRIDGE", "BRUSH", "BUCKLE", "CABIN", "CABLE", "CANDLE", "CAP", "CARD", "CAST",
	"CHAIN", "CHALK", "CHAMBER", "CHARGE", "CHECK", "CHEST", "CHIME", "CLAW", "CLOCK", "COIL",
	"COIN", "COMPASS", "COPPER", "CORD", "CORK", "COURT", "CRANE", "CREST", "CROWN", "CURRENT",
	"DAGGER", "DECK", "DIAL", "DIAMOND", "DICE", "DOCK", "DOME", "DRAFT", "DRIFT", "DRUM",
	"ECHO", "EDGE", "EMBER", "ENGINE", "FANG", "FEATHER", "FENCE", "FIELD", "FILE", "FLARE",
	"FLINT", "FORGE", "FRAME", "FUSE", "GAUGE", "GEAR", "GLASS", "GLOBE", "GOLD", "GRAIN",
	"HAMMER", "HARBOR", "HELM", "HINGE", "HOOK", "HORN", "HOUND", "IVORY", "JET", "KEY",
	"KITE", "KNOT", "LANCE", "LATCH", "LENS", "LEVER", "LINE", "LOCK", "LOOM", "MAGNET",
}

// 100 original espionage, noir, tech & thriller codenames
var espionageWords = []string{
	"AGENT", "ALARM", "ALIAS", "ALIBI", "AMBUSH", "ARCHIVE", "ASSET", "BACKUP", "BEACON", "BLACKOUT",
	"BLUFF", "BORDER", "BREACH", "BRIEF", "BROKER", "BULLET", "BUNKER", "BURNER", "BYPASS", "CACHE",
	"CAMERA", "CAPSULE", "CARGO", "CELL", "CHANNEL", "CIPHER", "CLOAK", "CODE", "CONTACT", "CONVOY",
	"COURIER", "COVER", "CRYPT", "CUSTOMS", "DECOY", "DECODE", "DIPLOMAT", "DISGUISE", "DOSSIER", "DRONE",
	"DROP", "ECHOES", "EMBARGO", "EMBASSY", "ENIGMA", "ESCAPE", "ESCORT", "EXILE", "FALCON", "FIREWALL",
	"FOLDER", "FORGERY", "GADGET", "GAMBIT", "GATEWAY", "GHOST", "GLIDER", "GRID", "GUARD", "HANDLER",
	"HEIST", "HIDEOUT", "HOSTAGE", "IMPOSTOR", "INK", "INSIDER", "INTEL", "JACKAL", "JAMMER", "KEYCARD",
	"LASER", "LEAK", "LOCKPICK", "MANIFEST", "MASK", "MATRIX", "MIRAGE", "MOLE", "NETWORK", "NIGHTFALL",
	"NOMAD", "ORACLE", "OUTPOST", "PACKAGE", "PASSPORT", "PATROL", "PAYLOAD", "PHANTOM", "PORTAL", "PROXY",
	"PULSE", "RADAR", "RANSOM", "RELAY", "ROOK", "SAFEHOUSE", "SCANNER", "SECTOR", "SHADOW", "SIGNAL",
}

// 100 original geography, nature, wildlife & cosmos codenames
var worldWords = []string{
	"ACORN", "ALPINE", "AMBER", "ANTLER", "ASTEROID", "ATOLL", "AURORA", "AVALANCHE", "BAMBOO", "BASALT",
	"BAYOU", "BIRCH", "BLIZZARD", "BOULDER", "BROOK", "CACTUS", "CANYON", "CAVERN", "CEDAR", "CLIFF",
	"CLOUD", "COBRA", "COMET", "CONDOR", "CORAL", "CRATER", "CRYSTAL", "CYCLONE", "DELTA", "DESERT",
	"DOLPHIN", "DUNE", "EAGLE", "ECLIPSE", "ESTUARY", "FERN", "FJORD", "FLAMINGO", "FOSSIL", "FROST",
	"GALAXY", "GAZELLE", "GEYSER", "GLACIER", "GRANITE", "GRAVITY", "GROVE", "HARVEST", "HAWK", "HORIZON",
	"HURRICANE", "ICEBERG", "ISLAND", "JAGUAR", "JASPER", "JUNGLE", "KELP", "LAGOON", "LAVA", "LICHEN",
	"LIGHTNING", "LOTUS", "LYNX", "MAMMOTH", "MANTIS", "MAPLE", "MARSH", "MEADOW", "METEOR", "MIST",
	"MONSOON", "MOSS", "NEBULA", "OASIS", "OBSIDIAN", "OCEAN", "OLIVE", "ORBIT", "ORCHARD", "OSPREY",
	"OTTER", "PANTHER", "PEBBLE", "PELICAN", "PINE", "PLANET", "PLATEAU", "POLAR", "PRAIRIE", "QUARTZ",
	"QUICKSAND", "RAPIDS", "RAVEN", "REDWOOD", "REEF", "RIDGE", "SAVANNA", "SEQUOIA", "SUMMIT", "VOLCANO",
}

// 100 original culture, food, arts & everyday codenames
var cultureWords = []string{
	"ACCORDION", "ALCHEMY", "ANTHEM", "APRICOT", "ARCADE", "ARENA", "BALLAD", "BALLET", "BANJO", "BANNER",
	"BARISTA", "BAZAAR", "BISTRO", "BLANKET", "BONFIRE", "BOUQUET", "BOWLING", "BRIGADE", "BROADWAY", "BRONZE",
	"CAMEO", "CAMPUS", "CANVAS", "CARAMEL", "CARNIVAL", "CAROUSEL", "CASINO", "CASTLE", "CAVALRY", "CHALICE",
	"CHARADE", "CHESS", "CHORUS", "CINEMA", "CIRCUS", "CITADEL", "CLOVER", "COBBLER", "COCKTAIL", "COMEDY",
	"CONCERT", "CONFETTI", "COSTUME", "COUPON", "CROISSANT", "CURTAIN", "CYMBAL", "DOMINO", "DUET", "EASEL",
	"ENCORE", "ESPRESSO", "FABLE", "FESTIVAL", "FIDDLE", "FINALE", "FIREWORK", "FOUNTAIN", "FRESCO", "GALLERY",
	"GARLAND", "GONDOLA", "GRAFFITI", "GUITAR", "HARMONY", "HARP", "HERALD", "IMPROV", "JAZZ", "JESTER",
	"JUKEBOX", "KARAOKE", "KIMONO", "LANTERN", "LULLABY", "MARATHON", "MARBLE", "MARQUEE", "MASCOT", "MATINEE",
	"MELODY", "MENU", "MINSTREL", "MOSAIC", "MURAL", "NEON", "NOODLE", "NOVEL", "OPERA", "ORIGAMI",
	"OVERTURE", "PALETTE", "PARADE", "PASTRY", "PENDULUM", "PIANO", "PICNIC", "PODCAST", "QUILT", "VINYL",
}
