// Package core holds state and rules of the game. It never imports raylib or
// syscall/js, so its tests run without a window.
package core

import (
	_ "embed"
	"strings"
)

//go:embed VERSION
var versionFile string

// Version is the version of the game. It is written in core/VERSION and nowhere else.
var Version = strings.TrimSpace(versionFile)

const (
	Title = "Godgame"
	Motto = "Du bist ein Gott, der nur Anfänge erschaffen kann, und dein Volk muss daraus selbst etwas machen."
)

// Force is what the left hand holds, Matter what the right one holds.
type (
	Force  int
	Matter int
)

const (
	Water Force = iota
	Earth
	Fire
	Air
	forces
)

const (
	Seed Matter = iota
	Soil
	Stone
	Ore
	matters
)

func (f Force) String() string  { return [...]string{"Wasser", "Erde", "Feuer", "Luft"}[f] }
func (m Matter) String() string { return [...]string{"Samen", "Boden", "Stein", "Erz"}[m] }

func (g Ground) String() string { return [...]string{"Meer", "Sand", "Wiese", "Fels"}[g] }
func (p Plant) String() string  { return [...]string{"", "Samen", "Keimling", "Baum"}[p] }
func (t Thing) String() string {
	return [...]string{"", "Stein", "Erz", "Quelle", "Baustelle", "Hütte", "Statue", "Ruine", "Lager der Feinde"}[t]
}
func (w Wind) String() string {
	return [...]string{"", "Wind: Ost", "Wind: Süd", "Wind: West", "Wind: Nord"}[w]
}

// The numbers of the world. A tick is a tenth of a second.
const (
	TicksPerSecond = 10

	growTime  = 12 * TicksPerSecond // for one step of a plant
	burnTime  = 5 * TicksPerSecond
	windTime  = 15 * TicksPerSecond
	dryEvery  = 6 // ticks until a tile loses one part of its moisture
	seedEvery = 40 * TicksPerSecond

	fullWet  = 100
	rainWet  = 45 // that one use of water brings
	growWet  = 30 // that a plant needs to grow
	shoreWet = 45 // beside the sea a tile never gets drier
	burnWet  = 60 // above it nothing catches fire

	puddleWet  = 80 // from here on people can drink
	fruitEvery = 40 * TicksPerSecond
	mostFruit  = 2
)

// The numbers of the people. Needs and health go from 0 to full.
const (
	full = 100

	settlers   = 6
	townPeople = 15 // children are born up to here, every hut has room for more
	hutPeople  = 2
	mostPeople = 27
	sight      = 3 // tiles that somebody sees and remembers
	farSight   = 4 // up to here the mist lifts
	arrival    = 7 // so far around the camp there is none from the start
	signSight  = 7 // from so far a deed of the god is noticed
	roam       = 6 // nobody goes farther from home without a reason

	thirstEvery = 9  // ticks for one part of thirst: a minute and a half until it hurts
	hungerEvery = 13 // the same for hunger
	need        = 45 // they start to look for something
	urgent      = 70 // nothing else counts
	harmEvery   = 3  // ticks for one part of health while thirst or hunger is full
	healEvery   = 10

	walkTime  = 4 // ticks for a step
	climbTime = 8 // for one on rock
	lookTime  = 3 * TicksPerSecond
	scareTime = 3 * TicksPerSecond
	childTime = 60 * TicksPerSecond

	sipWet     = 12 // that one drink takes out of a puddle
	storeMost  = 12
	birthEvery = 45 * TicksPerSecond
	birthCost  = 4 // fruit out of the store
)

// names are given in this order, again and again.
var names = [...]string{"Oru", "Tala", "Bem", "Iska", "Dorn", "Mira", "Kolo", "Senna", "Rurik", "Alwa", "Tibo", "Hedda", "Juno", "Pell", "Wanda", "Emso"}

func (g Goal) String() string {
	return [...]string{"ruht sich aus", "sucht Wasser", "sucht Nahrung", "erkundet die Insel", "sammelt Früchte", "bringt Früchte heim", "sieht dein Zeichen an", "flieht", "kämpft", "formt einen Golem", "baut", "bittet dich um etwas"}[g]
}

func (c Clay) String() string { return [...]string{"Steingolem", "Erzgolem"}[c] }

func (k WishKind) String() string {
	return [...]string{"Regen", "einen Samen", "Stein für eine Hütte", "Erz für einen Golem"}[k]
}

// The numbers of the wishes.
const (
	firstWish   = 12 * TicksPerSecond
	wishTime    = 60 * TicksPerSecond // so long they pray
	wishPause   = 15 * TicksPerSecond
	wishHeals   = 15
	joyTime     = 4 * TicksPerSecond
	buildTime   = 16 * TicksPerSecond // for one alone
	mostHuts    = 4
	enoughTrees = 25
	statueEvery = 3 // granted wishes for a statue, and for every time that it grows
	mostPraise  = 3
)

// The numbers of the sky.
const (
	firstCloud = 25 * TicksPerSecond
	cloudPause = 30 * TicksPerSecond // at least, at most twice
	calmStart  = 60 * TicksPerSecond // before that there is no lightning
	stormShare = 0.45
	cloudWet   = 70 // it leaves no puddles
	boltEvery  = 25
	boltHit    = 35
)

// The numbers of the golems, for one of stone and one of ore.
const (
	peoplePerGolem = 3 // so many adults keep one awake
	shapeNear      = 3 // matter has to lie so close to the camp
	shapeCost      = 3 // fruit out of the store
	shapeTime      = 8 * TicksPerSecond
	golemBeat      = 12
)

var (
	golemTime  = [...]int{OfStone: 8, OfOre: 6}
	golemHit   = [...]int{OfStone: 20, OfOre: 26}
	golemReach = [...]int{OfStone: 6, OfOre: 12} // tiles from the camp in which they fight
)

func (b Beast) String() string { return [...]string{"Maschine", "Ork", "Wolf"}[b] }

func (k LairKind) String() string {
	return [...]string{"Wolfsbau", "Orklager der Elfen", "Festung der Maschinen"}[k]
}

// The numbers of the lairs: wolves, orcs, fortress.
const (
	whelpTime  = 60 * TicksPerSecond
	beastSight = 5
	shakeTime  = 3 * TicksPerSecond
	shakeFire  = 24
	shakeEarth = 15
	lairStore  = 6
	ruinStore  = 5
	golemSight = 4
	golemTired = 40 // below that a golem goes home
	golemHeals = 8
	shipFar    = 30
)

var (
	beastOf       = [...]Beast{WolfDen: Wolf, OrcCamp: Orc, Fortress: Machine}
	mostBeasts    = [...]int{WolfDen: 3, OrcCamp: 4, Fortress: 6}
	beastHealth   = [...]int{WolfDen: 40, OrcCamp: 65, Fortress: 100}
	beastHit      = [...]int{WolfDen: 9, OrcCamp: 13, Fortress: 15}
	beastTime     = [...]int{WolfDen: 3, OrcCamp: 5, Fortress: 7}
	beastReach    = [...]int{WolfDen: 6, OrcCamp: 7, Fortress: 7}
	golemsAgainst = [...]int{WolfDen: 1, OrcCamp: 2, Fortress: 5}

	newsLair = [...]string{WolfDen: "Ein Wolfsbau!", OrcCamp: "Ein Orklager der Elfen!", Fortress: "Die Festung der Maschinen!"}
	newsFell = [...]string{WolfDen: "Der Wolfsbau ist leer", OrcCamp: "Das Orklager ist gefallen", Fortress: "Die Festung ist gefallen"}
	newsFind = [...]string{Strays: "Verirrte schließen sich an", Ruin: "Vorräte in einer Ruine", Relic: "Ein altes Bild von dir"}
)

// The numbers of the machine people.
const (
	firstRaid   = 4 * 60 * TicksPerSecond
	raidEvery   = 4 * 60 * TicksPerSecond
	shipSight   = 60 * TicksPerSecond // so long before it lands the god sees a ship
	firstRobots = 2
	machines    = 20 // that the great power has, then the war is won
	peaceTrust  = 12 // machines that left satisfied, then there is peace
	mostRobots  = 8

	robotTime     = 7 // ticks for a step, twice on rock, three times in mud
	robotLoad     = 3 // ore and fruit, then it goes home
	robotPatience = 100 * TicksPerSecond
	robotHit      = 15
	robotBeat     = 10 // ticks between two hits
	oreSmell      = 5
	mineTime      = 4 * TicksPerSecond
	lootTime      = 2 * TicksPerSecond
	campHit       = 4
	crushTime     = 5 * TicksPerSecond
	crushHarm     = 30 // a wall wears it down
	quakeTime     = 2 * TicksPerSecond

	foeSight   = 5
	personHit  = 2
	personBeat = 8
)

func (d Duty) String() string {
	return [...]string{"marschiert", "holt Erz", "plündert", "greift an", "zieht ab", "lauert"}[d]
}

// What the forces do at once.
const (
	fireHarm  = 20
	quakeHarm = 12
	waterHarm = 4
	gustHarm  = 5
	gustReach = 3 // tiles around the hand
	gustPush  = 2 // so far enemies fly
	gustStun  = 15
	mistReach = 6
	windPush  = 3  // so much faster are clouds in the wind
	grassTime = 25 // that flames last on bare ground
)

// rest is how long a force gathers before it can be used again, in ticks.
var rest = [...]int{Water: 8, Earth: 25, Fire: 30, Air: 25}

func (w Wind) toward() string {
	return [...]string{"", "nach Osten", "nach Süden", "nach Westen", "nach Norden"}[w]
}

// What the game answers.
const (
	sayGust   = "Windstoß "
	sayFlames = "Flammen schlagen hoch"
	saySteam  = "Das Meer dampft"
	sayOneFoe = ", ein Feind getroffen"
	sayFoes   = " Feinde getroffen"
	sayRest   = " sammelt sich noch"

	markOut   = "gelöscht"
	markGrows = "wächst"
	markMist  = "Nebel weg"
	markWhole = "geheilt"

	sayRain    = "Es regnet"
	sayLift    = "Der Boden hebt sich"
	sayTop     = "Der Fels bebt, höher geht es nicht"
	sayFire    = "Es brennt"
	sayTooWet  = "Zu nass für Feuer"
	saySeed    = "Der Samen liegt in der Erde"
	saySeaSeed = "Im Meer wächst nichts"
	sayNoSeed  = "Samen brauchen eine Wiese"
	sayTaken   = "Hier ist kein Platz"
	saySoil    = "Fruchtbarer Boden"
	sayIsSoil  = "Hier ist schon Wiese"
	saySand    = "Aus Meer wird Sand"
	sayStone   = "Ein Stein liegt da"
	sayShape   = "Daraus kann ein Golem werden"
	sayNoRoom  = "Zu wenig Leute für noch einen Golem"
	sayMend    = "Der Golem ist wieder ganz"
	sayOre     = "Erz liegt da"
	saySunk    = "Es versinkt im Meer"
	sayBurning = "Hier brennt es"
	sayMist    = "Hier sieht dich noch niemand"
	sayLair    = "Das Lager der Feinde bebt"
	sayRight   = "Gut gemacht"
	sayLearnt  = "Geschafft! Gib auf dein Volk acht"
	sayThanks  = "Dein Volk dankt dir"
	sayStart   = "Dein Volk sucht Wasser und Nahrung"

	newsSpring = "Dein Volk hat die Quelle gefunden"
	newsBirth  = "Ein Kind ist geboren: "
	newsThirst = " ist verdurstet"
	newsHunger = " ist verhungert"
	newsBurnt  = " ist verbrannt"
	newsFallen = " ist gefallen"

	newsAwake    = " erweckt einen "
	newsCrumbled = " ist zerfallen"

	newsCamp = "Sie reißen das Lager nieder!"

	newsHut         = "Eine Hütte ist fertig"
	newsHutLost     = "Eine Hütte ist zerstört"
	newsStatue      = "Dein Volk baut dir eine Statue"
	newsStatueGrows = "Deine Statue wächst"
	newsCloud       = "Eine Regenwolke zieht auf"
	newsStorm       = "Ein Gewitter zieht auf"
	newsBolt        = "Ein Blitz setzt einen Baum in Brand"
	newsBoltHits    = "Ein Blitz trifft einen Feind"

	newsShip    = "Ein Schiff der Maschinenmenschen!"
	newsMarch   = "Die Maschinen rüsten zum Angriff"
	newsLeft    = "Die Maschinen marschieren los"
	newsLanded  = "Die Maschinen landen"
	newsAground = "Das Schiff ist gestrandet"
	newsNoBeach = "Das Schiff findet keinen Strand"
	newsBroken  = "Maschine zerstört, übrig: "
	newsTrust   = "Zufrieden abgezogen: "
	newsOver    = "Der Angriff ist vorbei"

	newsEnd = "Dein Volk ist ausgestorben"
)

// Labels of the menus.
const (
	textContinue = "Weiterspielen"
	textNew      = "Neue Welt"
	textControls = "Steuerung"
	textUpdate   = "Update"
	textQuit     = "Beenden"
	textResume   = "Weiter"
	textMain     = "Hauptmenü"
	textBack     = "Zurück"
	textReplace  = "Alte Welt ersetzen"
	textPaused   = "Pause"
	textSure     = "Neue Welt?"
	textHome     = "Lager deines Volkes"
	textPeople   = "Volk "
	textGolems   = ", Golems "
	textStore    = ", Vorrat "
	textShip     = "Schiff der Maschinenmenschen"
	textOf       = " von "
	textLeft     = " Maschinen übrig"
	textWar      = "Großmacht: "
	textPeace    = "Vertrauen: "
	textPrays    = " bittet um "
	textWish     = "Wunsch: "
	textGranted  = "Erfüllte Wünsche: "
	textHuts     = ", Hütten: "
	textGoal     = "Dein Ziel"
	textBegin    = "Ohne Einführung"
	textFreePlay = "Weiter zuschauen"
	textSeen     = "Entdeckt: "
	textAtlas    = "Weltkarte"
	textMist     = "Unbekanntes Land"
	textGuide    = "Handbuch"
	textIndex    = "Übersicht"
	textClose    = "Schließen"
	textTeach    = "Mit Einführung"
	textSkip     = "Einführung aus"
	textLesson   = "Einführung"
	textCombo    = "Kombo"
	textBasics   = "Grundlagen"
	textPace     = "Tempo: "
)

// Next is what the hand holds after a change.
func (f Force) Next() Force { return (f + 1) % forces }

// Next is what the hand holds after a change.
func (m Matter) Next() Matter { return (m + 1) % matters }

// GoalLines explain how a world is won and lost.
var GoalLines = []string{
	"Erkunde mit deinem Volk eine Welt voller Feinde.",
	"Goldene Ringe zeigen Wünsche. Erfülle sie.",
	"Krieg: Nimm die Festung ein oder zerstöre 20 Maschinen.",
	"Frieden: Lass 12 Maschinen nur mit Erz abziehen.",
	"Verloren: Das Lager fällt oder niemand lebt mehr.",
}

// The end of a story: a heading and what became of it.
var endings = [...]struct{ heading, text string }{
	War:   {"Sieg", "Die Großmacht hat keine Maschinen mehr. Ihre Schiffe kommen nie wieder."},
	Peace: {"Frieden", "Die Maschinenmenschen bitten jetzt um Erz, statt es zu holen. Sie nennen dich beim Namen."},
	Lost:  {"Verloren", "Dein Volk hat keine Heimat mehr. Die Insel wartet auf ein neues."},
}
