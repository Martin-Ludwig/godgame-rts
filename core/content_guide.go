package core

// The numbers and texts of the lessons and of the guide.

const (
	afterLessons = 3 * 60 * TicksPerSecond // so much time is left before the first attack
	edgeOfMist   = 3
)

// A text of a lesson has to fit into two lines.
const (
	lessonLook  = "Schau dich um: Zieh die Karte oder bewege deine Hand ein Stück weiter."
	lessonWater = "Wähle ein Feld mit Wiese und wirke die Kraft Wasser."
	lessonSeed  = "Lege einen Samen auf die feuchte Wiese. Daraus wächst ein Baum mit Früchten."
	lessonAir   = "Wechsle zur Kraft Luft und wirke sie. Der Wind treibt Wolken und Feuer."
	lessonWish  = "Jemand bittet dich um etwas. Gib es genau dort, wo der goldene Ring ist."
	lessonGolem = "Lege Stein auf ein freies Feld neben dem Lager. Dein Volk formt einen Golem."
	lessonMist  = "Wirke etwas am Rand des Nebels. Dein Volk kommt nachsehen und entdeckt Neues."
	lessonGuide = "Öffne die Pause und dort das Handbuch. Es zeigt dir alle Kombos."
)

// Guide are its pages in their order.
var Guide = []Page{
	{"Zwei Hände", false, []Icon{WaterIcon, PersonIcon, SeedIcon},
		"Links hältst du eine Kraft, rechts einen Stoff. Du erschaffst nur Anfänge. Was daraus wird, entscheiden die Welt und dein Volk."},
	{"Wünsche", false, []Icon{WishIcon, HeartIcon, StatueIcon},
		"Ein goldener Ring zeigt, wo jemand um etwas bittet. Erfüllte Wünsche heilen dein Volk. Zum Dank baut es dir eine Statue und kämpft tapferer."},
	{"Baum", true, []Icon{WaterIcon, SeedIcon, TreeIcon},
		"Ein Samen auf feuchter Wiese wird in einer halben Minute zum Baum. Er trägt Früchte und sät sich selbst aus."},
	{"Wasserstelle", true, []Icon{WaterIcon, WaterIcon, PondIcon},
		"Zweimal Wasser auf dieselbe Stelle gibt eine Pfütze. Dein Volk trinkt daraus, bis sie trocknet."},
	{"Neues Land", true, []Icon{SoilIcon, SeaIcon, SandIcon},
		"Boden macht aus Meer Sand. Noch einmal Boden, und eine Wiese liegt da. So baust du Brücken."},
	{"Wiese auf Fels", true, []Icon{SoilIcon, RockIcon, MeadowIcon},
		"Boden macht auch kahlen Fels fruchtbar. Liegt Erz darauf, geht es nicht."},
	{"Land heben", true, []Icon{EarthIcon, MeadowIcon, RockIcon},
		"Erde hebt den Boden um eine Stufe: Meer, Sand, Wiese, Fels. Über Fels kommen alle nur halb so schnell voran."},
	{"Waldbrand", true, []Icon{FireIcon, TreeIcon, FireIcon},
		"Feuer entzündet Bäume und Keimlinge. Nasse Pflanzen trocknet es zuerst. Dein Volk flieht davor."},
	{"Feuer lenken", true, []Icon{AirIcon, FireIcon, FireIcon},
		"Wind treibt das Feuer in seine Richtung. Jeder Stoß Luft dreht ihn: Ost, Süd, West, Nord."},
	{"Feuer löschen", true, []Icon{WaterIcon, FireIcon, MeadowIcon},
		"Wasser löscht alles im Umkreis von einem Feld."},
	{"Wald säen", true, []Icon{AirIcon, TreeIcon, SproutIcon},
		"Bäume auf feuchter Wiese werfen Samen ab. Mit Wind fallen sie in seine Richtung."},
	{"Wolken lenken", true, []Icon{AirIcon, CloudIcon, WaterIcon},
		"Wolken ziehen mit dem Wind. Lenke sie über trockene Bäume, dann musst du nicht selbst gießen."},
	{"Gewitter lenken", true, []Icon{AirIcon, StormIcon, MachineIcon},
		"Blitze verletzen Feinde und beschädigen ihre Lager. Sie zünden aber auch deine Bäume an."},
	{"Steingolem", true, []Icon{StoneIcon, CampIcon, StoneGolemIcon},
		"Stein bis drei Felder vom Lager wird zum Wächter. Das kostet drei Früchte aus dem Vorrat. Je drei Erwachsene halten einen Golem wach."},
	{"Erzgolem", true, []Icon{OreIcon, CampIcon, OreGolemIcon},
		"Aus Erz wird ein Krieger. Er greift entdeckte Lager an: Wölfe allein, Orks zu zweit, die Festung zu fünft. Nässe lässt ihn rosten."},
	{"Golem heilen", true, []Icon{StoneIcon, StoneGolemIcon, HeartIcon},
		"Lege den Stoff, aus dem er ist, genau auf einen verletzten Golem. Dann ist er wieder ganz."},
	{"Hütte", true, []Icon{StoneIcon, WishIcon, HutIcon},
		"Bittet jemand um Stein, baut dein Volk daraus eine Hütte. Kinder kommen dann schneller, und alle wagen sich weiter hinaus."},
	{"Matsch", true, []Icon{WaterIcon, MachineIcon, FearIcon},
		"Auf nassem Boden brauchen Maschinen dreimal so lang und rosten."},
	{"Mauer", true, []Icon{StoneIcon, MachineIcon, FearIcon},
		"Steht ein Stein im Weg, muss die Maschine ihn zerdrücken. Das hält sie fünf Sekunden auf und beschädigt sie."},
	{"Beben", true, []Icon{EarthIcon, MachineIcon, FearIcon},
		"Hebst du den Boden unter Feinden, stehen sie zwei Sekunden still."},
	{"Frieden", true, []Icon{OreIcon, MachineIcon, HeartIcon},
		"Maschinen riechen Erz bis fünf Felder weit. Mit drei Erz ziehen sie zufrieden ab. Nach zwölf davon herrscht Frieden."},
	{"Lager angreifen", true, []Icon{FireIcon, DenIcon, RuinIcon},
		"Feuer und Erde schaden einem Lager der Feinde alle drei Sekunden. Die Festung hält dreimal so viel aus."},
	{"Dein Volk locken", true, []Icon{WaterIcon, MistIcon, PersonIcon},
		"Dein Volk kommt zu allem, was du in seiner Nähe tust. Am Rand des Nebels entdeckt es dabei neues Land."},
	{"Volk vertreiben", true, []Icon{FireIcon, PersonIcon, FearIcon},
		"Vor der Kraft Feuer laufen alle davon, die nahe dabei sind. So holst du sie aus der Gefahr."},
	{"Erkunden", false, []Icon{MistIcon, RuinIcon, HeartIcon},
		"Im Nebel warten Vorräte, Quellen, alte Bilder von dir und Verirrte, die sich anschließen."},
	{"Wölfe, Orks, Festung", false, []Icon{WolfIcon, OrcIcon, FortressIcon},
		"Sie jagen jeden, der ihrem Lager zu nahe kommt. Aus der Festung marschieren die Maschinen los. Fällt sie, hast du gewonnen."},
}
