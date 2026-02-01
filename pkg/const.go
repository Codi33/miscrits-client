package miscritsclient

var RatingPoints = map[string]int{
	"Legendary": 5,
	"Exotic":    4,
	"Epic":      3,
	"Rare":      2,
	"Common":    1,
}

var ElementWeakness = map[string]string{
	"Fire":      "Water",
	"Water":     "Nature",
	"Nature":    "Fire",
	"Wind":      "Lightning",
	"Lightning": "Earth",
	"Earth":     "Wind",
	"Physical":  "",
}

var SpecialCooldowns = map[string]any{
	"Sleep":   []int{5, 4},
	"Confuse": []int{5, 4},
}

var Locations = map[string]int{
	"village":         1,
	"forrest":         2,
	"mansion":         3,
	"sunfall_shores":  4,
	"mount_gemma":     5,
	"cave":            6,
	"hidden_forest":   7,
	"moon":            8,
	"shack":           9,
	"vi_town":         10,
	"miscrian_jungle": 11,
}

var Xps = map[int]int{
	1: 10, 2: 14, 3: 20, 4: 29, 5: 39,
	6: 51, 7: 64, 8: 80, 9: 97, 10: 115,
	11: 135, 12: 157, 13: 180, 14: 205, 15: 231,
	16: 258, 17: 287, 18: 317, 19: 349, 20: 382,
	21: 416, 22: 451, 23: 488, 24: 527, 25: 566,
	26: 607, 27: 649, 28: 692, 29: 737, 30: 783,
	31: 830, 32: 878, 33: 928, 34: 979, 35: 1031,
}

type Opcode int

const (
	ERROR            Opcode = -1
	START            Opcode = 0
	SWITCH           Opcode = 1
	ABILITY          Opcode = 2
	POTION           Opcode = 3
	FLEE             Opcode = 4
	HANDICAP         Opcode = 5
	SLEEP            Opcode = 6
	CONFUSE          Opcode = 7
	READY            Opcode = 8
	END              Opcode = 9
	CAPTURE          Opcode = 10
	CAPTURE_CONTINUE Opcode = 11
	TERMINATE        Opcode = 12
	MISSED           Opcode = 13
	INVALID          Opcode = 14
	DISCONNECT       Opcode = 15
)
