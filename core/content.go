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
func (t Thing) String() string  { return [...]string{"", "Stein", "Erz"}[t] }
func (w Wind) String() string {
	return [...]string{"windstill", "Wind nach Osten", "Wind nach Süden", "Wind nach Westen", "Wind nach Norden"}[w]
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
)

// What the game answers.
const (
	sayRain    = "Es regnet"
	sayLift    = "Der Boden hebt sich"
	sayTop     = "Höher geht es nicht"
	sayFire    = "Es brennt"
	sayTooWet  = "Zu nass für Feuer"
	sayNoFuel  = "Hier brennt nichts"
	saySeed    = "Der Samen liegt in der Erde"
	saySeaSeed = "Im Meer wächst nichts"
	sayNoSeed  = "Samen brauchen eine Wiese"
	sayTaken   = "Hier ist kein Platz"
	saySoil    = "Fruchtbarer Boden"
	sayIsSoil  = "Hier ist schon Wiese"
	saySand    = "Aus Meer wird Sand"
	sayStone   = "Ein Stein liegt da"
	sayOre     = "Erz liegt da"
	saySunk    = "Es versinkt im Meer"
	sayBurning = "Hier brennt es"
	sayStart   = "Lege einen Samen auf die Wiese"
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
)

// Next is what the hand holds after a change.
func (f Force) Next() Force { return (f + 1) % forces }

// Next is what the hand holds after a change.
func (m Matter) Next() Matter { return (m + 1) % matters }
