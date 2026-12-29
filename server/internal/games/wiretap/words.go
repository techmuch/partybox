// Package wiretap implements Wiretap (PartyBox's original TV + Phone
// adaptation inspired by Decrypto) with 400 original evocative keywords.
package wiretap

import "strings"

// PackInfo summarizes one toggleable Wiretap keyword pack.
type PackInfo struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Count int    `json:"count"`
}

const (
	PackObjects  = "objects"
	PackPlaces   = "places"
	PackConcepts = "concepts"
	PackCulture  = "culture"
)

func DefaultPackIDs() []string {
	return []string{PackObjects, PackPlaces, PackConcepts, PackCulture}
}

func Packs() []PackInfo {
	return []PackInfo{
		{ID: PackObjects, Label: "Objects & Gear", Count: len(objectsWords)},
		{ID: PackPlaces, Label: "Places & Nature", Count: len(placesWords)},
		{ID: PackConcepts, Label: "Science & Concepts", Count: len(conceptsWords)},
		{ID: PackCulture, Label: "Culture & Lifestyle", Count: len(cultureWords)},
	}
}

func TotalWords() int {
	return len(objectsWords) + len(placesWords) + len(conceptsWords) + len(cultureWords)
}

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
	if want[PackObjects] {
		add(objectsWords)
	}
	if want[PackPlaces] {
		add(placesWords)
	}
	if want[PackConcepts] {
		add(conceptsWords)
	}
	if want[PackCulture] {
		add(cultureWords)
	}
	if len(out) < 12 {
		add(objectsWords)
		add(placesWords)
	}
	return out
}

// 100 concrete objects & inventions (rich sensory & functional associations)
var objectsWords = []string{
	"ANCHOR", "ANVIL", "AXE", "BACKPACK", "BALLOON", "BARREL", "BASKET", "BATTERY", "BELL", "BINOCULARS",
	"BLANKET", "BOTTLE", "BRACELET", "BRICK", "BROOM", "BUCKET", "BULB", "BUTTON", "CAGE", "CAMERA",
	"CANDLE", "CANNON", "CARPET", "CHAIN", "CHALK", "CHISEL", "CLOCK", "COIN", "COMPASS", "CORKSCREW",
	"CRADLE", "CROWN", "CURTAIN", "DAGGER", "DICE", "DOMINO", "DRUM", "ENVELOPE", "FEATHER", "FLASHLIGHT",
	"FLUTE", "FORK", "FOUNTAIN", "FURNACE", "GLASSES", "GLOBE", "GLOVE", "GUITAR", "HAMMER", "HAMMOCK",
	"HELMET", "HOURGLASS", "KETTLE", "KEY", "KITE", "LADDER", "LAMP", "LANTERN", "LASSO", "LENS",
	"LOCKET", "MAGNET", "MAP", "MASK", "MATCH", "MEGAPHONE", "MICROPHONE", "MIRROR", "NEEDLE", "OAR",
	"PADLOCK", "PAINTBRUSH", "PARACHUTE", "PENDULUM", "PIANO", "PILLOW", "PIPE", "PRISM", "QUILT", "RADIO",
	"RAZOR", "RIBBON", "ROPE", "SADDLE", "SCISSORS", "SHIELD", "SHOVEL", "SIREN", "SKATEBOARD", "SPONGE",
	"STETHOSCOPE", "SUITCASE", "SWORD", "TELESCOPE", "THERMOS", "TORCH", "TROPHY", "UMBRELLA", "VIOLIN", "WHISTLE",
}

// 100 places, landmarks & natural phenomena
var placesWords = []string{
	"AIRPORT", "ALLEY", "AQUARIUM", "ARCTIC", "ARENA", "ATTIC", "AURORA", "AVALANCHE", "BAKERY", "BALCONY",
	"BASEMENT", "BEACH", "BRIDGE", "BUNKER", "CABIN", "CAMPUS", "CANAL", "CANYON", "CARNIVAL", "CASINO",
	"CASTLE", "CATHEDRAL", "CAVE", "CEMETERY", "CIRCUS", "CLIFF", "COLOSSEUM", "CORAL", "COURTYARD", "CRATER",
	"DESERT", "DOCK", "DUNGEON", "ECLIPSE", "EMBASSY", "FACTORY", "FARM", "FJORD", "FOREST", "FORTRESS",
	"FOUNDRY", "GALLERY", "GARAGE", "GARDEN", "GEYSER", "GLACIER", "GREENHOUSE", "HARBOR", "HIGHWAY", "HOSPITAL",
	"HOTEL", "HURRICANE", "ICEBERG", "ISLAND", "JUNGLE", "KITCHEN", "LABORATORY", "LAGOON", "LIBRARY", "LIGHTHOUSE",
	"MANSION", "MARKET", "MAZE", "MEADOW", "METEOR", "MINE", "MONASTERY", "MONSOON", "MOUNTAIN", "MUSEUM",
	"NEBULA", "OASIS", "OBSERVATORY", "OCEAN", "ORCHARD", "PALACE", "PHARMACY", "PIER", "PLANET", "PLATEAU",
	"PRISON", "PYRAMID", "RAINBOW", "REEF", "RESTAURANT", "RIVER", "ROOFTOP", "RUINS", "SAHARA", "SAVANNA",
	"STADIUM", "SUBWAY", "SUMMIT", "SWAMP", "TEMPLE", "THEATER", "TOWER", "TUNNEL", "VAULT", "VOLCANO",
}

// 100 science, abstract concepts, weather & forces
var conceptsWords = []string{
	"ALCHEMY", "ALIBI", "AMBITION", "ANARCHY", "ASTRONOMY", "BALANCE", "BLIZZARD", "GRAVITY", "CHAOS", "CIPHER",
	"CLIMATE", "COMEDY", "CONSPIRACY", "COURAGE", "CRYSTAL", "CURRENT", "CYCLONE", "DAYDREAM", "DESTINY", "DILEMMA",
	"DISGUISE", "DROUGHT", "ECHO", "ELECTRICITY", "EMBARGO", "ENERGY", "ENIGMA", "ENTROPY", "ENVY", "EQUATOR",
	"EROSION", "ESCAPE", "EUPHORIA", "EVOLUTION", "FAME", "FANTASY", "FEVER", "FICTION", "FLAME", "FOG",
	"FORTUNE", "FOSSIL", "FRICTION", "FROST", "FUTURE", "GALAXY", "GENIUS", "GHOST", "GLITCH", "GOSSIP",
	"HARMONY", "HARVEST", "HAZARD", "HEIST", "HISTORY", "HORIZON", "HYPNOSIS", "ILLUSION", "IMPULSE", "INFINITY",
	"INSOMNIA", "INSTINCT", "IRONY", "JEALOUSY", "JOURNEY", "JUSTICE", "KARMA", "LABYRINTH", "LASER", "LEGEND",
	"LIBERTY", "LIGHTNING", "LOGIC", "LUCK", "MAGIC", "MAGNETISM", "MEMORY", "MIRAGE", "MYSTERY", "MYTH",
	"NIGHTMARE", "NOSTALGIA", "ORBIT", "OXYGEN", "PARADOX", "PATIENCE", "PHANTOM", "POISON", "PORTAL", "PRESSURE",
	"PROPHECY", "PULSE", "QUANTUM", "RADAR", "REFLECTION", "RHYTHM", "RIDDLE", "RUMOR", "SHADOW", "SILENCE",
}

// 100 pop culture, food, animals, jobs & everyday life
var cultureWords = []string{
	"ACROBAT", "ALMOND", "ASTRONAUT", "AVOCADO", "BALLET", "BANANA", "BARISTA", "BASEBALL", "BEAR", "BICYCLE",
	"BOWLING", "BOXING", "BREAD", "BUTTERFLY", "CACTUS", "CARAMEL", "CHAMELEON", "CHEESE", "CHEF", "CHESS",
	"CHOCOLATE", "CINEMA", "CLOWN", "COBRA", "COFFEE", "COMIC", "CONCERT", "COOKIE", "COWBOY", "CRAB",
	"CROISSANT", "DETECTIVE", "DINOSAUR", "DOCTOR", "DOLPHIN", "DRAGON", "EAGLE", "ELEPHANT", "ESPRESSO", "EXPLORER",
	"FALCON", "FESTIVAL", "FIREFIGHTER", "FLAMINGO", "FOOTBALL", "FOX", "FROG", "GIRAFFE", "GOLF", "GORILLA",
	"HAWK", "HONEY", "HORSE", "ICE CREAM", "JAZZ", "JESTER", "JOCKEY", "KANGAROO", "KARAOKE", "KNIGHT",
	"KOALA", "LEMON", "LION", "LOBSTER", "MAGICIAN", "MAMMOTH", "MANGO", "MARATHON", "MERMAID", "MONKEY",
	"MUSHROOM", "NINJA", "NOODLE", "OCTOPUS", "OPERA", "ORIGAMI", "OTTER", "OWL", "PANDA", "PANCAKE",
	"PANTHER", "PARADE", "PARROT", "PASTA", "PEACH", "PEACOCK", "PENGUIN", "PHARAOH", "PHOENIX", "PICNIC",
	"PILOT", "PINEAPPLE", "PIRATE", "PIZZA", "PODCAST", "POPCORN", "PRETZEL", "ROBOT", "SAMURAI", "SHARK",
}
