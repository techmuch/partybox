// Package spectrum implements Spectrum Dial (PartyBox's original TV + Phone
// adaptation inspired by Wavelength) with 120 original binary Spectrum Cards.
package spectrum

import "strings"

// SpectrumCard defines one opposing binary axis (Left Pole <-> Right Pole).
type SpectrumCard struct {
	ID        string `json:"id"`
	Pack      string `json:"pack"`
	PackLabel string `json:"pack_label"`
	Left      string `json:"left"`
	Right     string `json:"right"`
}

// PackInfo summarizes one toggleable Spectrum Card pack.
type PackInfo struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Count int    `json:"count"`
}

const (
	PackEveryday = "everyday"
	PackCulture  = "culture"
	PackDebates  = "debates"
	PackWeird    = "weird"
)

func DefaultPackIDs() []string {
	return []string{PackEveryday, PackCulture, PackDebates, PackWeird}
}

func Packs() []PackInfo {
	counts := make(map[string]int)
	labels := make(map[string]string)
	for _, c := range cardCatalog {
		counts[c.Pack]++
		labels[c.Pack] = c.PackLabel
	}
	order := DefaultPackIDs()
	out := make([]PackInfo, 0, len(order))
	for _, id := range order {
		out = append(out, PackInfo{ID: id, Label: labels[id], Count: counts[id]})
	}
	return out
}

func Catalog() []SpectrumCard {
	out := make([]SpectrumCard, len(cardCatalog))
	copy(out, cardCatalog)
	return out
}

func FilterByPacks(packIDs []string) []SpectrumCard {
	if len(packIDs) == 0 {
		return Catalog()
	}
	want := make(map[string]bool, len(packIDs))
	for _, id := range packIDs {
		want[strings.TrimSpace(strings.ToLower(id))] = true
	}
	var out []SpectrumCard
	for _, c := range cardCatalog {
		if want[c.Pack] {
			out = append(out, c)
		}
	}
	if len(out) == 0 {
		return Catalog()
	}
	return out
}

func card(id, pack, label, left, right string) SpectrumCard {
	return SpectrumCard{ID: id, Pack: pack, PackLabel: label, Left: left, Right: right}
}

var cardCatalog = []SpectrumCard{
	// =========================================================================
	// PACK 1: EVERYDAY & VIBES (30 cards)
	// =========================================================================
	card("ev_01", PackEveryday, "Everyday & Vibes", "Freezing Cold", "Scorching Hot"),
	card("ev_02", PackEveryday, "Everyday & Vibes", "Cheap", "Extravagant"),
	card("ev_03", PackEveryday, "Everyday & Vibes", "Soft", "Hard"),
	card("ev_04", PackEveryday, "Everyday & Vibes", "Quiet", "Deafening"),
	card("ev_05", PackEveryday, "Everyday & Vibes", "Tiny", "Colossal"),
	card("ev_06", PackEveryday, "Everyday & Vibes", "Boring", "Thrilling"),
	card("ev_07", PackEveryday, "Everyday & Vibes", "Healthy", "Junk Food"),
	card("ev_08", PackEveryday, "Everyday & Vibes", "Easy to Spell", "Impossible to Spell"),
	card("ev_09", PackEveryday, "Everyday & Vibes", "Morning Thing", "Late-Night Thing"),
	card("ev_10", PackEveryday, "Everyday & Vibes", "Sweet", "Savory"),
	card("ev_11", PackEveryday, "Everyday & Vibes", "Messy to Eat", "Neat to Eat"),
	card("ev_12", PackEveryday, "Everyday & Vibes", "Relaxing", "Stressful"),
	card("ev_13", PackEveryday, "Everyday & Vibes", "Fragile", "Indestructible"),
	card("ev_14", PackEveryday, "Everyday & Vibes", "Everyday Staple", "Special Occasion"),
	card("ev_15", PackEveryday, "Everyday & Vibes", "Slow", "Lightning Fast"),
	card("ev_16", PackEveryday, "Everyday & Vibes", "Smells Terrible", "Smells Amazing"),
	card("ev_17", PackEveryday, "Everyday & Vibes", "Useful", "Useless"),
	card("ev_18", PackEveryday, "Everyday & Vibes", "Rough", "Smooth"),
	card("ev_19", PackEveryday, "Everyday & Vibes", "Indoor Activity", "Outdoor Activity"),
	card("ev_20", PackEveryday, "Everyday & Vibes", "Easy to Learn", "Takes a Lifetime"),
	card("ev_21", PackEveryday, "Everyday & Vibes", "Plain", "Fancy"),
	card("ev_22", PackEveryday, "Everyday & Vibes", "Dry", "Soggy"),
	card("ev_23", PackEveryday, "Everyday & Vibes", "Safe", "Dangerous"),
	card("ev_24", PackEveryday, "Everyday & Vibes", "Short-Lived", "Lasts Forever"),
	card("ev_25", PackEveryday, "Everyday & Vibes", "Casual", "Formal"),
	card("ev_26", PackEveryday, "Everyday & Vibes", "Heavy", "Weightless"),
	card("ev_27", PackEveryday, "Everyday & Vibes", "Old-Fashioned", "Futuristic"),
	card("ev_28", PackEveryday, "Everyday & Vibes", "Rare", "Everywhere"),
	card("ev_29", PackEveryday, "Everyday & Vibes", "Mild", "Blazing Spicy"),
	card("ev_30", PackEveryday, "Everyday & Vibes", "Need", "Pure Luxury"),

	// =========================================================================
	// PACK 2: POP CULTURE & MEDIA (30 cards)
	// =========================================================================
	card("cu_01", PackCulture, "Pop Culture & Media", "Hero", "Villain"),
	card("cu_02", PackCulture, "Pop Culture & Media", "Guilty Pleasure", "Masterpiece"),
	card("cu_03", PackCulture, "Pop Culture & Media", "Underrated", "Overrated"),
	card("cu_04", PackCulture, "Pop Culture & Media", "Niche Cult Hit", "Global Phenomenon"),
	card("cu_05", PackCulture, "Pop Culture & Media", "Kid-Friendly", "Adults Only"),
	card("cu_06", PackCulture, "Pop Culture & Media", "Tearjerker", "Comedy Gold"),
	card("cu_07", PackCulture, "Pop Culture & Media", "Better as a Book", "Better as a Movie"),
	card("cu_08", PackCulture, "Pop Culture & Media", "Aged Poorly", "Timeless Classic"),
	card("cu_09", PackCulture, "Pop Culture & Media", "Low Budget", "Blockbuster"),
	card("cu_10", PackCulture, "Pop Culture & Media", "Silly", "Dead Serious"),
	card("cu_11", PackCulture, "Pop Culture & Media", "Forgettable", "Iconic"),
	card("cu_12", PackCulture, "Pop Culture & Media", "Sci-Fi", "Fantasy"),
	card("cu_13", PackCulture, "Pop Culture & Media", "Underdog", "Overpowered"),
	card("cu_14", PackCulture, "Pop Culture & Media", "Bad Sequel", "Better Than Original"),
	card("cu_15", PackCulture, "Pop Culture & Media", "Chill Background", "Edge of Your Seat"),
	card("cu_16", PackCulture, "Pop Culture & Media", "One-Hit Wonder", "Hall of Fame"),
	card("cu_17", PackCulture, "Pop Culture & Media", "Style", "Substance"),
	card("cu_18", PackCulture, "Pop Culture & Media", "Sidekick", "Main Character"),
	card("cu_19", PackCulture, "Pop Culture & Media", "Predictable", "Mind-Blowing Twist"),
	card("cu_20", PackCulture, "Pop Culture & Media", "Cozy Game", "Rage-Quit Game"),
	card("cu_21", PackCulture, "Pop Culture & Media", "Terrible Superpower", "God-Tier Power"),
	card("cu_22", PackCulture, "Pop Culture & Media", "Hype Only", "Lives Up to Hype"),
	card("cu_23", PackCulture, "Pop Culture & Media", "Historical", "Made Up"),
	card("cu_24", PackCulture, "Pop Culture & Media", "Earworm", "Instant Skip"),
	card("cu_25", PackCulture, "Pop Culture & Media", "Realistic", "Total Cartoon Logic"),
	card("cu_26", PackCulture, "Pop Culture & Media", "Nostalgic", "Brand New"),
	card("cu_27", PackCulture, "Pop Culture & Media", "Bad Movie Night", "Oscar Bait"),
	card("cu_28", PackCulture, "Pop Culture & Media", "Quiet Indie", "Stadium Anthem"),
	card("cu_29", PackCulture, "Pop Culture & Media", "Pure Luck", "Pure Skill"),
	card("cu_30", PackCulture, "Pop Culture & Media", "Cringe", "Cool"),

	// =========================================================================
	// PACK 3: SPICY DEBATES (30 cards)
	// =========================================================================
	card("db_01", PackDebates, "Spicy Debates", "Socially Awkward", "Smooth Move"),
	card("db_02", PackDebates, "Spicy Debates", "Bad First-Date Idea", "Elite First-Date Idea"),
	card("db_03", PackDebates, "Spicy Debates", "White Lie", "Unforgivable Betrayal"),
	card("db_04", PackDebates, "Spicy Debates", "Bad Gift", "Incredible Gift"),
	card("db_05", PackDebates, "Spicy Debates", "Waste of Money", "Worth Every Penny"),
	card("db_06", PackDebates, "Spicy Debates", "Red Flag", "Green Flag"),
	card("db_07", PackDebates, "Spicy Debates", "Terrible Roommate", "Dream Roommate"),
	card("db_08", PackDebates, "Spicy Debates", "Unpopular Opinion", "Universal Truth"),
	card("db_09", PackDebates, "Spicy Debates", "Tacky", "Classy"),
	card("db_10", PackDebates, "Spicy Debates", "Bad Habit", "Healthy Ritual"),
	card("db_11", PackDebates, "Spicy Debates", "Overpaid Job", "Underpaid Job"),
	card("db_12", PackDebates, "Spicy Debates", "Rude", "Polite"),
	card("db_13", PackDebates, "Spicy Debates", "Weak Excuse", "Airtight Alibi"),
	card("db_14", PackDebates, "Spicy Debates", "Tourist Trap", "Hidden Gem"),
	card("db_15", PackDebates, "Spicy Debates", "Overpriced", "Bargain"),
	card("db_16", PackDebates, "Spicy Debates", "Annoying Habit", "Endearing Quirk"),
	card("db_17", PackDebates, "Spicy Debates", "Terrible Advice", "Life-Changing Wisdom"),
	card("db_18", PackDebates, "Spicy Debates", "Hard to Forgive", "Instant Forgiveness"),
	card("db_19", PackDebates, "Spicy Debates", "Awkward Small Talk", "Deep Conversation"),
	card("db_20", PackDebates, "Spicy Debates", "Lazy", "Clever Shortcut"),
	card("db_21", PackDebates, "Spicy Debates", "Overrated Holiday", "Best Holiday"),
	card("db_22", PackDebates, "Spicy Debates", "Worst Chore", "Satisfying Chore"),
	card("db_23", PackDebates, "Spicy Debates", "Bad Boss Move", "Great Leader Move"),
	card("db_24", PackDebates, "Spicy Debates", "Embarrassing", "Badge of Honor"),
	card("db_25", PackDebates, "Spicy Debates", "Fad", "Here to Stay"),
	card("db_26", PackDebates, "Spicy Debates", "Selfish", "Generous"),
	card("db_27", PackDebates, "Spicy Debates", "Skeptical", "100% Believer"),
	card("db_28", PackDebates, "Spicy Debates", "High Maintenance", "Low Maintenance"),
	card("db_29", PackDebates, "Spicy Debates", "Petty", "Completely Justified"),
	card("db_30", PackDebates, "Spicy Debates", "Chaotic", "Orderly"),

	// =========================================================================
	// PACK 4: WEIRD & HYPOTHETICAL (30 cards)
	// =========================================================================
	card("wd_01", PackWeird, "Weird & Hypothetical", "Harmless", "Lethal"),
	card("wd_02", PackWeird, "Weird & Hypothetical", "Terrible Pet", "Best Pet Ever"),
	card("wd_03", PackWeird, "Weird & Hypothetical", "Bad Zombie Weapon", "Elite Zombie Weapon"),
	card("wd_04", PackWeird, "Weird & Hypothetical", "Weird to Collect", "Cool to Collect"),
	card("wd_05", PackWeird, "Weird & Hypothetical", "Useless on Desert Island", "Essential on Island"),
	card("wd_06", PackWeird, "Weird & Hypothetical", "Scary", "Adorable"),
	card("wd_07", PackWeird, "Weird & Hypothetical", "Normal at 2 PM", "Creepy at 2 AM"),
	card("wd_08", PackWeird, "Weird & Hypothetical", "Bad Band Name", "Awesome Band Name"),
	card("wd_09", PackWeird, "Weird & Hypothetical", "Easy to Fight", "Impossible to Fight"),
	card("wd_10", PackWeird, "Weird & Hypothetical", "Terrible Hiding Spot", "Genius Hiding Spot"),
	card("wd_11", PackWeird, "Weird & Hypothetical", "Looks Edible", "Definitely Poison"),
	card("wd_12", PackWeird, "Weird & Hypothetical", "Weird Pizza Topping", "Elite Pizza Topping"),
	card("wd_13", PackWeird, "Weird & Hypothetical", "Bad Time-Travel Era", "Best Time-Travel Era"),
	card("wd_14", PackWeird, "Weird & Hypothetical", "Could Fit in Pocket", "Needs a Freight Train"),
	card("wd_15", PackWeird, "Weird & Hypothetical", "Terrible Spy Gadget", "Q-Branch Masterpiece"),
	card("wd_16", PackWeird, "Weird & Hypothetical", "Weird to Whisper", "Normal to Shout"),
	card("wd_17", PackWeird, "Weird & Hypothetical", "Bad Password", "Uncrackable"),
	card("wd_18", PackWeird, "Weird & Hypothetical", "Looks Expensive", "Actually Expensive"),
	card("wd_19", PackWeird, "Weird & Hypothetical", "Bad Movie Villain Lair", "Iconic Villain Lair"),
	card("wd_20", PackWeird, "Weird & Hypothetical", "Weird Thing to Rent", "Normal Thing to Rent"),
	card("wd_21", PackWeird, "Weird & Hypothetical", "Bad Escape Vehicle", "Elite Getaway Car"),
	card("wd_22", PackWeird, "Weird & Hypothetical", "Weird Ice Cream Flavor", "Genius Flavor"),
	card("wd_23", PackWeird, "Weird & Hypothetical", "Suspicious to Buy Alone", "Totally Innocent"),
	card("wd_24", PackWeird, "Weird & Hypothetical", "Bad Tattoo", "Legendary Tattoo"),
	card("wd_25", PackWeird, "Weird & Hypothetical", "Easy to Smuggle", "Impossible to Hide"),
	card("wd_26", PackWeird, "Weird & Hypothetical", "Bad Theme Park Ride", "Best Coaster Ever"),
	card("wd_27", PackWeird, "Weird & Hypothetical", "Cursed Object", "Blessed Artifact"),
	card("wd_28", PackWeird, "Weird & Hypothetical", "Bad Mascot", "S-Tier Mascot"),
	card("wd_29", PackWeird, "Weird & Hypothetical", "Sounds Fake", "100% Real"),
	card("wd_30", PackWeird, "Weird & Hypothetical", "Would Survive Mars", "Instant Doom on Mars"),
}
