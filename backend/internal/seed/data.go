package seed

// Demo catalog. Everything here is hand-written or derived deterministically in
// catalog.go, so every run of the seed produces exactly the same rows.
// Prices are in euro cents.

type platform struct {
	Slug, Name string
	Device     string // shown in product names: "(PC)", "(PS5)"
	Store      string // shown in product names: "Steam Key", "PSN Key"
}

var platforms = []platform{
	{"steam", "Steam", "PC", "Steam"},
	{"epic-games", "Epic Games", "PC", "Epic Games"},
	{"gog", "GOG", "PC", "GOG"},
	{"playstation", "PlayStation", "PS5", "PSN"},
	{"xbox", "Xbox", "Xbox Series X|S", "Xbox Live"},
	{"nintendo", "Nintendo", "Nintendo Switch", "eShop"},
}

type region struct{ Slug, Name string }

var regions = []region{
	{"global", "GLOBAL"},
	{"europe", "EUROPE"},
	{"north-america", "NORTH AMERICA"},
	{"united-kingdom", "UNITED KINGDOM"},
	{"united-states", "UNITED STATES"},
}

type seller struct {
	Name   string
	Rating float64
}

// Fictional sellers.
var sellers = []seller{
	{"PixelVault", 4.9},
	{"KeyHaven", 4.7},
	{"GameNest", 4.5},
	{"LootLine", 4.2},
	{"CodeCrate", 3.9},
	{"NorthStar Keys", 4.8},
}

// title is one game/card/subscription; each edition ("platform/region") becomes its own product.
type title struct {
	Name        string
	Kind        string // game | dlc | gift_card | subscription
	Released    string // YYYY-MM-DD, empty for cards and subscriptions
	RetailCents int64
	Description string
	Editions    []string
}

var titles = []title{
	// Games
	{"Elden Ring", "game", "2022-02-25", 5999, "Open-world action RPG set in the Lands Between.",
		[]string{"steam/global", "steam/europe", "playstation/europe", "xbox/global"}},
	{"Cyberpunk 2077", "game", "2020-12-10", 5999, "Story-driven open-world RPG in the megacity of Night City.",
		[]string{"steam/global", "gog/global", "playstation/europe", "xbox/north-america"}},
	{"Baldur's Gate 3", "game", "2023-08-03", 5999, "Party-based fantasy RPG with turn-based combat.",
		[]string{"steam/global", "gog/global", "playstation/europe"}},
	{"Red Dead Redemption 2", "game", "2018-10-26", 5999, "Western epic following an outlaw gang across America.",
		[]string{"steam/global", "playstation/north-america", "xbox/global"}},
	{"The Witcher 3: Wild Hunt Complete Edition", "game", "2015-05-19", 4999, "Monster-hunting RPG including both expansions.",
		[]string{"steam/global", "gog/global", "nintendo/europe"}},
	{"Hogwarts Legacy", "game", "2023-02-10", 5999, "Open-world adventure at a 19th-century school of magic.",
		[]string{"steam/global", "playstation/europe", "xbox/europe"}},
	{"Grand Theft Auto V", "game", "2013-09-17", 2999, "Crime sandbox with three playable protagonists.",
		[]string{"steam/global", "playstation/europe", "xbox/global"}},
	{"Starfield", "game", "2023-09-06", 6999, "Space exploration RPG across hundreds of planets.",
		[]string{"steam/global", "xbox/global"}},
	{"Forza Horizon 5", "game", "2021-11-09", 5999, "Open-world racing festival set in Mexico.",
		[]string{"steam/global", "xbox/global"}},
	{"Hollow Knight", "game", "2017-02-24", 1499, "Hand-drawn metroidvania in a ruined insect kingdom.",
		[]string{"steam/global", "gog/global"}},
	{"Stardew Valley", "game", "2016-02-26", 1399, "Farming and life sim in a small countryside town.",
		[]string{"steam/global", "gog/global", "nintendo/north-america"}},
	{"It Takes Two", "game", "2021-03-26", 3999, "Co-op only platform adventure for two players.",
		[]string{"steam/global", "playstation/europe", "xbox/global"}},
	{"Resident Evil 4", "game", "2023-03-24", 3999, "Remake of the survival-horror classic.",
		[]string{"steam/global", "playstation/europe"}},
	{"Hades", "game", "2020-09-17", 2499, "Fast roguelike dungeon crawler set in the underworld.",
		[]string{"steam/global", "epic-games/global", "nintendo/europe"}},
	{"Alan Wake 2", "game", "2023-10-27", 4999, "Psychological survival-horror thriller.",
		[]string{"epic-games/global", "playstation/europe", "xbox/global"}},
	{"The Legend of Zelda: Tears of the Kingdom", "game", "2023-05-12", 6999, "Open-air adventure across land and sky.",
		[]string{"nintendo/europe", "nintendo/north-america", "nintendo/united-kingdom"}},
	{"Mario Kart 8 Deluxe", "game", "2017-04-28", 5999, "Kart racing with local and online multiplayer.",
		[]string{"nintendo/europe", "nintendo/north-america"}},
	{"God of War Ragnarök", "game", "2022-11-09", 6999, "Norse mythology action adventure.",
		[]string{"playstation/europe", "playstation/north-america", "steam/global"}},
	{"Marvel's Spider-Man 2", "game", "2023-10-20", 6999, "Superhero action across an open-world New York.",
		[]string{"playstation/europe", "playstation/united-states"}},
	{"Diablo IV", "game", "2023-06-06", 6999, "Dark action RPG with seasonal content.",
		[]string{"steam/global", "playstation/europe", "xbox/global"}},
	{"EA Sports FC 25", "game", "2024-09-27", 6999, "Football simulation with club and career modes.",
		[]string{"steam/global", "playstation/europe", "xbox/global"}},
	{"Call of Duty: Black Ops 6", "game", "2024-10-25", 6999, "Military shooter with campaign, multiplayer and zombies.",
		[]string{"steam/global", "playstation/europe", "xbox/global"}},
	{"Helldivers 2", "game", "2024-02-08", 3999, "Four-player co-op shooter against alien swarms.",
		[]string{"steam/global", "playstation/europe"}},
	{"Palworld", "game", "2024-01-19", 2999, "Survival crafting game with collectible creatures.",
		[]string{"steam/global"}},
	{"Disco Elysium The Final Cut", "game", "2021-03-30", 3999, "Detective RPG driven by dialogue and skill checks.",
		[]string{"gog/global", "steam/global"}},
	{"Factorio", "game", "2020-08-14", 3200, "Factory-building and automation strategy game.",
		[]string{"steam/global"}},
	{"Sea of Thieves", "game", "2018-03-20", 3999, "Shared-world pirate adventure.",
		[]string{"steam/global", "xbox/global"}},
	{"Minecraft", "game", "2011-11-18", 2999, "Block-building sandbox with survival and creative modes.",
		[]string{"xbox/global", "playstation/europe", "nintendo/europe"}},

	// DLC
	{"Elden Ring: Shadow of the Erdtree", "dlc", "2024-06-21", 3999, "Expansion adding a new region and bosses. Requires the base game.",
		[]string{"steam/global", "playstation/europe"}},
	{"Cyberpunk 2077: Phantom Liberty", "dlc", "2023-09-26", 2999, "Spy-thriller expansion. Requires the base game.",
		[]string{"steam/global", "gog/global"}},

	// Gift cards (no release date)
	{"Steam Gift Card 20 EUR", "gift_card", "", 2000, "Adds 20 EUR to a Steam Wallet.", []string{"steam/europe"}},
	{"Steam Gift Card 50 EUR", "gift_card", "", 5000, "Adds 50 EUR to a Steam Wallet.", []string{"steam/europe"}},
	{"PlayStation Store Gift Card 20 EUR", "gift_card", "", 2000, "Adds 20 EUR to a PlayStation Network wallet.", []string{"playstation/europe"}},
	{"PlayStation Store Gift Card 10 GBP", "gift_card", "", 1150, "Adds 10 GBP to a PlayStation Network wallet.", []string{"playstation/united-kingdom"}},
	{"Xbox Gift Card 25 USD", "gift_card", "", 2300, "Adds 25 USD to a Microsoft account.", []string{"xbox/united-states"}},
	{"Nintendo eShop Card 25 EUR", "gift_card", "", 2500, "Adds 25 EUR to a Nintendo account.", []string{"nintendo/europe"}},

	// Subscriptions (no release date)
	{"Xbox Game Pass Ultimate 1 Month", "subscription", "", 1799, "One month of Game Pass Ultimate.", []string{"xbox/global", "xbox/europe"}},
	{"Xbox Game Pass Ultimate 3 Months", "subscription", "", 5397, "Three months of Game Pass Ultimate.", []string{"xbox/europe"}},
	{"PlayStation Plus Essential 12 Months", "subscription", "", 7199, "Twelve months of PlayStation Plus Essential.", []string{"playstation/europe"}},
	{"Nintendo Switch Online 12 Months", "subscription", "", 1999, "Twelve months of Nintendo Switch Online.", []string{"nintendo/europe"}},
}
