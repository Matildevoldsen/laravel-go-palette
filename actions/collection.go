package actions

type Colour struct {
	Name string `json:"name"`
	Hex  string `json:"hex"`
}

type collection struct {
	name    string
	colours [5]Colour
}

var collections = [...]collection{
	{"Citrus Club", [5]Colour{
		{"Grapefruit", "#FF8776"}, {"Tangerine", "#FF592D"}, {"Custard", "#FFDC63"},
		{"Pool Blue", "#99D7FF"}, {"Ultramarine", "#2545C7"},
	}},
	{"Night Market", [5]Colour{
		{"Orchid", "#C493FF"}, {"Cherry", "#C72C55"}, {"Neon Peach", "#FF896E"},
		{"Turmeric", "#FFCA47"}, {"Midnight", "#261948"},
	}},
	{"Wild Mint", [5]Colour{
		{"Eucalyptus", "#165D57"}, {"Peppermint", "#68D7A8"}, {"Lime", "#CEF06D"},
		{"Linen", "#F8EBD2"}, {"Marigold", "#FF9B2B"},
	}},
	{"Blue Hour", [5]Colour{
		{"Ink", "#142D55"}, {"Lagoon", "#0E68BB"}, {"Hydrangea", "#9985F7"},
		{"Lilac", "#D1BEFA"}, {"Moonlight", "#FFEBC6"},
	}},
	{"Peach Radio", [5]Colour{
		{"Raspberry", "#9A244B"}, {"Flamingo", "#F35478"}, {"Sorbet", "#FF956D"},
		{"Apricot", "#FFCB94"}, {"Glacier", "#92DCE6"},
	}},
	{"Forest Floor", [5]Colour{
		{"Fir", "#133A33"}, {"Moss", "#577A46"}, {"Meadow", "#A3BB74"},
		{"Wheat", "#F5D38B"}, {"Clay", "#C45836"},
	}},
	{"Electric Picnic", [5]Colour{
		{"Iris", "#5936D8"}, {"Bubblegum", "#FDA4D1"}, {"Poppy", "#FC492B"},
		{"Lemon", "#FEDE3A"}, {"Viridian", "#008F7C"},
	}},
	{"Salt Water", [5]Colour{
		{"Deep Sea", "#153D60"}, {"Reef", "#0C8290"}, {"Sea Glass", "#6DCFCB"},
		{"Foam", "#D6EEDF"}, {"Sand", "#F6CB94"},
	}},
	{"Afterglow", [5]Colour{
		{"Aubergine", "#46143F"}, {"Mulberry", "#8B2B5D"}, {"Guava", "#E54F65"},
		{"Papaya", "#FE955B"}, {"Vanilla", "#FFDB90"},
	}},
	{"Match Point", [5]Colour{
		{"Pine", "#01483C"}, {"Courtside", "#0C9663"}, {"Chartreuse", "#DCF356"},
		{"Sky", "#BADBFF"}, {"Royal", "#343CBD"},
	}},
	{"Lavender Hill", [5]Colour{
		{"Pansy", "#4F3792"}, {"Violet", "#8466D7"}, {"Wisteria", "#CDB8FF"},
		{"Rosewater", "#FCBCD6"}, {"Sherbet", "#FBE39B"},
	}},
	{"High Desert", [5]Colour{
		{"Canyon", "#833D37"}, {"Terracotta", "#D86941"}, {"Ochre", "#ECB453"},
		{"Dune", "#F6DDAC"}, {"Agave", "#6A9892"},
	}},
	{"Pool Party", [5]Colour{
		{"Watermelon", "#F83F60"}, {"Candyfloss", "#FFB0C8"}, {"Butter", "#FAEB8D"},
		{"Turquoise", "#4DCEC8"}, {"Lapis", "#255BA1"},
	}},
	{"Black Coffee", [5]Colour{
		{"Espresso", "#30211E"}, {"Cocoa", "#705040"}, {"Cinnamon", "#B67D5A"},
		{"Oat", "#DFBB93"}, {"Cream", "#F7E6CB"},
	}},
	{"Red Shift", [5]Colour{
		{"Signal", "#F23827"}, {"Petal", "#FFA7A2"}, {"Parchment", "#F5EFD8"},
		{"Fog", "#A7B7BE"}, {"Graphite", "#202A35"},
	}},
	{"Soft Serve", [5]Colour{
		{"Pistachio", "#BCDEA5"}, {"Melon", "#FFD2A2"}, {"Strawberry", "#FC97AF"},
		{"Blush", "#F9CBE5"}, {"Blueberry", "#7869C2"},
	}},
}
