package main

// Real titles with approximate release dates, written by hand. Prices and
// seller names are made up.

type title struct {
	name       string
	released   string // YYYY-MM-DD
	priceCents int64
	genres     []string
	platforms  []string
}

var games = []title{
	// Titles the search criteria in PLAN.md (S1) rely on.
	{"Elden Ring", "2022-02-25", 3499, []string{"action", "rpg"}, []string{"steam", "xbox", "psn"}},
	{"Cyberpunk 2077", "2020-12-10", 2499, []string{"action", "rpg"}, []string{"steam", "xbox", "psn"}},
	{"The Witcher 3: Wild Hunt", "2015-05-19", 899, []string{"rpg", "adventure"}, []string{"steam", "xbox", "psn", "nintendo"}},
	{"Minecraft", "2011-11-18", 1799, []string{"sandbox", "survival"}, []string{"xbox", "nintendo"}},
	{"Red Dead Redemption 2", "2018-10-26", 1999, []string{"action", "adventure"}, []string{"steam", "xbox", "psn"}},
	{"Grand Theft Auto V", "2013-09-17", 1499, []string{"action", "adventure"}, []string{"steam", "xbox"}},
	{"Pokémon Scarlet", "2022-11-18", 4499, []string{"rpg", "adventure"}, []string{"nintendo"}},

	{"Pokémon Violet", "2022-11-18", 4499, []string{"rpg", "adventure"}, []string{"nintendo"}},
	{"Pokémon Legends: Arceus", "2022-01-28", 4299, []string{"rpg", "adventure"}, []string{"nintendo"}},
	{"The Legend of Zelda: Tears of the Kingdom", "2023-05-12", 5299, []string{"action", "adventure"}, []string{"nintendo"}},
	{"The Legend of Zelda: Breath of the Wild", "2017-03-03", 4699, []string{"action", "adventure"}, []string{"nintendo"}},
	{"Mario Kart 8 Deluxe", "2017-04-28", 4299, []string{"racing"}, []string{"nintendo"}},
	{"Animal Crossing: New Horizons", "2020-03-20", 4199, []string{"simulation"}, []string{"nintendo"}},
	{"Super Mario Odyssey", "2017-10-27", 4199, []string{"platformer"}, []string{"nintendo"}},
	{"Hogwarts Legacy", "2023-02-10", 1699, []string{"action", "rpg"}, []string{"steam", "xbox", "psn", "nintendo"}},
	{"Baldur's Gate 3", "2023-08-03", 4499, []string{"rpg", "strategy"}, []string{"steam", "psn"}},
	{"Starfield", "2023-09-06", 2999, []string{"action", "rpg"}, []string{"steam", "xbox"}},
	{"Helldivers 2", "2024-02-08", 3199, []string{"action", "shooter"}, []string{"steam", "psn"}},
	{"Palworld", "2024-01-19", 2199, []string{"survival", "adventure"}, []string{"steam", "xbox"}},
	{"Black Myth: Wukong", "2024-08-20", 4799, []string{"action", "rpg"}, []string{"steam", "psn"}},
	{"Hollow Knight", "2017-02-24", 799, []string{"platformer", "indie"}, []string{"steam", "xbox", "nintendo"}},
	{"Hollow Knight: Silksong", "2025-09-04", 1699, []string{"platformer", "indie"}, []string{"steam", "xbox", "nintendo"}},
	{"Hades", "2020-09-17", 1199, []string{"action", "indie"}, []string{"steam", "xbox", "nintendo"}},
	{"Hades II", "2025-09-25", 2399, []string{"action", "indie"}, []string{"steam", "nintendo"}},
	{"Stardew Valley", "2016-02-26", 899, []string{"simulation", "indie"}, []string{"steam", "xbox", "nintendo"}},
	{"Terraria", "2011-05-16", 499, []string{"sandbox", "indie"}, []string{"steam", "psn"}},
	{"Clair Obscur: Expedition 33", "2025-04-24", 3599, []string{"rpg"}, []string{"steam", "xbox", "psn"}},
	{"Kingdom Come: Deliverance II", "2025-02-04", 3799, []string{"rpg", "adventure"}, []string{"steam", "xbox", "psn"}},
	{"Monster Hunter Wilds", "2025-02-28", 4199, []string{"action", "rpg"}, []string{"steam", "xbox", "psn"}},
	{"Monster Hunter: World", "2018-01-26", 999, []string{"action", "rpg"}, []string{"steam", "psn"}},
	{"Resident Evil 4", "2023-03-24", 1999, []string{"horror", "action"}, []string{"steam", "xbox", "psn"}},
	{"Resident Evil Village", "2021-05-07", 1299, []string{"horror", "action"}, []string{"steam", "psn"}},
	{"Dark Souls III", "2016-04-12", 1999, []string{"action", "rpg"}, []string{"steam", "psn"}},
	{"Sekiro: Shadows Die Twice", "2019-03-22", 2999, []string{"action", "adventure"}, []string{"steam", "psn"}},
	{"Doom Eternal", "2020-03-20", 899, []string{"shooter", "action"}, []string{"steam", "xbox", "nintendo"}},
	{"Doom: The Dark Ages", "2025-05-15", 4499, []string{"shooter", "action"}, []string{"steam", "xbox"}},
	{"Fallout 4", "2015-11-10", 699, []string{"rpg", "shooter"}, []string{"steam", "xbox"}},
	{"The Elder Scrolls V: Skyrim Special Edition", "2016-10-28", 999, []string{"rpg", "adventure"}, []string{"steam", "xbox", "nintendo"}},
	{"Sid Meier's Civilization VI", "2016-10-21", 599, []string{"strategy"}, []string{"steam", "nintendo"}},
	{"Sid Meier's Civilization VII", "2025-02-11", 4299, []string{"strategy"}, []string{"steam"}},
	{"Cities: Skylines II", "2023-10-24", 2499, []string{"simulation", "strategy"}, []string{"steam"}},
	{"Euro Truck Simulator 2", "2012-10-18", 599, []string{"simulation"}, []string{"steam"}},
	{"Football Manager 2024", "2023-11-06", 1999, []string{"sports", "simulation"}, []string{"steam"}},
	{"God of War", "2018-04-20", 1899, []string{"action", "adventure"}, []string{"steam", "psn"}},
	{"God of War Ragnarök", "2022-11-09", 3699, []string{"action", "adventure"}, []string{"steam", "psn"}},
	{"Marvel's Spider-Man Remastered", "2020-11-12", 2499, []string{"action", "adventure"}, []string{"steam", "psn"}},
	{"Ghost of Tsushima Director's Cut", "2021-08-20", 3499, []string{"action", "adventure"}, []string{"steam", "psn"}},
	{"The Last of Us Part I", "2022-09-02", 2999, []string{"action", "adventure"}, []string{"steam", "psn"}},
	{"Forza Horizon 5", "2021-11-09", 2799, []string{"racing"}, []string{"steam", "xbox"}},
	{"Halo Infinite", "2021-12-08", 1999, []string{"shooter"}, []string{"steam", "xbox"}},
	{"It Takes Two", "2021-03-26", 1299, []string{"adventure", "platformer"}, []string{"ea", "steam"}},
	{"EA Sports FC 25", "2024-09-27", 1499, []string{"sports"}, []string{"ea", "steam", "xbox", "psn"}},
	{"EA Sports FC 26", "2025-09-26", 3999, []string{"sports"}, []string{"ea", "xbox", "psn"}},
	{"Star Wars Jedi: Survivor", "2023-04-28", 1799, []string{"action", "adventure"}, []string{"ea", "steam", "xbox"}},
	{"Battlefield 6", "2025-10-10", 4799, []string{"shooter"}, []string{"ea", "steam"}},
	{"The Sims 4", "2014-09-02", 499, []string{"simulation"}, []string{"ea"}},
	{"Assassin's Creed Valhalla", "2020-11-10", 1299, []string{"action", "rpg"}, []string{"ubisoft", "xbox"}},
	{"Assassin's Creed Shadows", "2025-03-20", 3499, []string{"action", "rpg"}, []string{"ubisoft", "steam", "xbox"}},
	{"Far Cry 6", "2021-10-07", 1199, []string{"shooter", "action"}, []string{"ubisoft"}},
	{"Tom Clancy's Rainbow Six Siege", "2015-12-01", 799, []string{"shooter"}, []string{"ubisoft", "steam"}},
}

var dlcs = []title{
	{"Elden Ring: Shadow of the Erdtree", "2024-06-21", 2999, []string{"action", "rpg"}, []string{"steam", "xbox"}},
	{"Cyberpunk 2077: Phantom Liberty", "2023-09-26", 1999, []string{"action", "rpg"}, []string{"steam", "xbox"}},
	{"The Witcher 3: Wild Hunt - Blood and Wine", "2016-05-31", 699, []string{"rpg", "adventure"}, []string{"steam", "xbox"}},
	{"The Witcher 3: Wild Hunt - Hearts of Stone", "2015-10-13", 399, []string{"rpg", "adventure"}, []string{"steam"}},
	{"Sid Meier's Civilization VI: Gathering Storm", "2019-02-14", 899, []string{"strategy"}, []string{"steam"}},
	{"Monster Hunter World: Iceborne", "2019-09-06", 1199, []string{"action", "rpg"}, []string{"steam", "psn"}},
	{"Assassin's Creed Valhalla: Dawn of Ragnarök", "2022-03-10", 1999, []string{"action", "rpg"}, []string{"ubisoft", "xbox"}},
	{"Far Cry 6: Lost Between Worlds", "2022-12-06", 1099, []string{"shooter", "action"}, []string{"ubisoft"}},
	{"Mario Kart 8 Deluxe: Booster Course Pass", "2022-03-18", 1999, []string{"racing"}, []string{"nintendo"}},
	{"The Sims 4: Cats & Dogs", "2017-11-10", 1799, []string{"simulation"}, []string{"ea"}},
	{"Euro Truck Simulator 2: Scandinavia", "2015-05-07", 799, []string{"simulation"}, []string{"steam"}},
	{"Destiny 2: The Final Shape", "2024-06-04", 1999, []string{"shooter"}, []string{"steam", "xbox"}},
}

// Sold in 10, 20 and 50 EUR (Europe) and USD (North America).
var giftCards = []struct{ name, platform string }{
	{"Steam Wallet Gift Card", "steam"},
	{"Xbox Gift Card", "xbox"},
	{"PlayStation Store Gift Card", "psn"},
	{"Nintendo eShop Gift Card", "nintendo"},
	{"EA Gift Card", "ea"},
}

// Sold for 1, 3 and 12 months.
var subscriptions = []struct {
	name, platform string
	monthlyCents   int64
}{
	{"Xbox Game Pass Ultimate", "xbox", 1299},
	{"PlayStation Plus Essential", "psn", 699},
	{"Nintendo Switch Online", "nintendo", 299},
	{"EA Play", "ea", 399},
}

var sellerNames = []string{
	"PixelPantry", "KeyOtter", "LootLagoon", "NorthKeys", "QuestCrate",
	"ByteBazaar", "TurboTokens", "CobaltCodes", "GameGrove", "SaveSlot",
	"RedFoxKeys", "LevelLantern", "CodeCorsair", "MintedKeys", "PlayHarbor",
	"DragonDepot", "SideQuestShop", "ArcadeAttic", "SwiftUnlock", "BonusRound",
	"KeyMeadow", "NebulaGoods", "CheckpointCo", "IronPixel", "HappyRespawn",
}
