package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
)

type Direction int

const (
	North Direction = iota
	East
	South
	West
)

type Room int

const (
	Cottage Room = iota
	Forest
	Riverbank
	Clearing
	SwampEdge
	Hill
	DarkCave
	Bridge
	StoneGate
	AncientShrine
)

type Item int

const (
	Artifact Item = iota
	Lantern
	Map
	Pickaxe
	Rope
)

type Command int

const (
	Look Command = iota
	Go
	Quit
	Help
	Take
	Drop
	Inventory
	Examine
	Use
	Light
)

type Status int

const (
	Playing Status = iota
	Won
	Died
	Quitting
)

var ErrUnknown = errors.New("I don't understand that.")
var ErrBadDirection = errors.New("You can't go that way.")
var ErrNoItem = errors.New("You see no such item here.")
var ErrNotCarrying = errors.New("You aren't carrying that.")
var ErrNothing = errors.New("Nothing happens.")

var commands = map[string]Command{
	"look":      Look,
	"l":         Look,
	"go":        Go,
	"move":      Go,
	"quit":      Quit,
	"q":         Quit,
	"exit":      Quit,
	"help":      Help,
	"take":      Take,
	"drop":      Drop,
	"inventory": Inventory,
	"examine":   Examine,
	"use":       Use,
	"light":     Light,
}

var directions = map[string]Direction{
	"north": North,
	"n":     North,
	"east":  East,
	"e":     East,
	"south": South,
	"s":     South,
	"west":  West,
	"w":     West,
}

var items = map[string]Item{
	"artifact": Artifact,
	"lantern":  Lantern,
	"map":      Map,
	"pickaxe":  Pickaxe,
	"rope":     Rope,
}

var allItems = []Item{Artifact, Lantern, Map, Pickaxe, Rope}

type Named interface {
	Name() string
}

func (d Direction) Name() string {
	switch d {
	case North:
		return "north"
	case East:
		return "east"
	case South:
		return "south"
	}
	return "west"
}

func (r Room) Name() string {
	switch r {
	case Cottage:
		return "Cottage"
	case Forest:
		return "Forest"
	case Riverbank:
		return "Riverbank"
	case Clearing:
		return "Clearing"
	case SwampEdge:
		return "Swamp Edge"
	case Hill:
		return "Hill"
	case DarkCave:
		return "Dark Cave"
	case Bridge:
		return "Bridge"
	case StoneGate:
		return "Stone Gate"
	}
	return "Ancient Shrine"
}

func (i Item) Name() string {
	switch i {
	case Artifact:
		return "artifact"
	case Lantern:
		return "lantern"
	case Map:
		return "map"
	case Pickaxe:
		return "pickaxe"
	}
	return "rope"
}

type Location struct {
	Carried bool
	Room    Room
}

type Link struct {
	From Room
	Dir  Direction
	To   Room
}

type Game struct {
	current        Room
	exits          map[Room]map[Direction]Room
	itemLocations  map[Item]Location
	lanternLit     bool
	bridgeRepaired bool
	rubbleCleared  bool
}

func NewGame() *Game {
	links := []Link{
		{Cottage, North, Forest},
		{Cottage, East, Riverbank},
		{Cottage, South, Hill},
		{Forest, South, Cottage},
		{Forest, East, Clearing},
		{Riverbank, West, Cottage},
		{Riverbank, East, Bridge},
		{Clearing, South, SwampEdge},
		{Clearing, West, Forest},
		{SwampEdge, North, Clearing},
		{SwampEdge, South, Cottage},
		{Hill, North, Cottage},
		{Hill, East, DarkCave},
		{DarkCave, West, Hill},
		{Bridge, West, Riverbank},
		{Bridge, South, StoneGate},
		{StoneGate, North, Bridge},
		{StoneGate, East, AncientShrine},
		{AncientShrine, West, StoneGate},
	}

	exits := make(map[Room]map[Direction]Room)
	for _, link := range links {
		if exits[link.From] == nil {
			exits[link.From] = make(map[Direction]Room)
		}
		exits[link.From][link.Dir] = link.To
	}

	itemLocations := make(map[Item]Location)
	itemLocations[Map] = Location{Room: Cottage}
	itemLocations[Rope] = Location{Room: Forest}
	itemLocations[Lantern] = Location{Room: Clearing}
	itemLocations[Pickaxe] = Location{Room: DarkCave}
	itemLocations[Artifact] = Location{Room: AncientShrine}

	return &Game{current: Cottage, exits: exits, itemLocations: itemLocations}
}

func (g *Game) exit(dir Direction) (Room, bool) {
	if g.current == Bridge && dir == South && !g.bridgeRepaired {
		return Cottage, false
	}
	if g.current == StoneGate && dir == East && !g.rubbleCleared {
		return Cottage, false
	}
	next, found := g.exits[g.current][dir]
	return next, found
}

func (g *Game) itemsAt(loc Location) []Item {
	var found []Item
	for _, item := range allItems {
		if g.itemLocations[item] == loc {
			found = append(found, item)
		}
	}
	return found
}

func joinNames(things []Named) string {
	text := ""
	for i, thing := range things {
		if i > 0 {
			text += " "
		}
		text += thing.Name()
	}
	return text
}

func namesOf(list []Item) string {
	var things []Named
	for _, item := range list {
		things = append(things, item)
	}
	return joinNames(things)
}

func (g *Game) isCarried(item Item) bool {
	return g.itemLocations[item] == Location{Carried: true}
}

func (g *Game) isHere(item Item) bool {
	return g.itemLocations[item] == Location{Room: g.current}
}

func (g *Game) describeRoom() string {
	switch g.current {
	case Cottage:
		if g.isHere(Map) {
			return "A cozy wooden cottage. There's a table with a dusty old map."
		}
		return "A cozy wooden cottage."
	case Forest:
		if g.isHere(Rope) {
			return "Tall trees surround you. A rope dangles from a branch."
		}
		return "Tall trees surround you."
	case Riverbank:
		return "Rapids block the river. A bridge lies east."
	case Clearing:
		return "Sunlight filters through the leaves."
	case SwampEdge:
		return "A murky swamp lies south. The ground looks unstable."
	case Hill:
		return "From the hilltop you see a bridge and, far beyond, a stone gate."
	case DarkCave:
		return "The cave is damp and cold. Shadows dance on the walls."
	case Bridge:
		if g.bridgeRepaired {
			return "The bridge appears to be passable now."
		}
		return "Planks are missing. It might be repaired with something sturdy."
	case StoneGate:
		if g.rubbleCleared {
			return "A stone archway."
		}
		return "A stone archway blocked by rubble."
	}
	return "A silent shrine. On a pedestal rests a glowing artifact."
}

func (g *Game) describeExits() string {
	var names []Named
	for _, dir := range []Direction{North, East, South, West} {
		if _, found := g.exit(dir); found {
			names = append(names, dir)
		}
	}
	return "Exits: " + joinNames(names)
}

func (g *Game) look() {
	fmt.Println(g.current.Name())
	fmt.Println(g.describeRoom())
	here := g.itemsAt(Location{Room: g.current})
	if len(here) > 0 {
		fmt.Println("You see: " + namesOf(here))
	}
	fmt.Println(g.describeExits())
}

func (g *Game) handleGo(arg string) Status {
	dir, ok := directions[arg]
	if !ok {
		fmt.Println(ErrBadDirection)
		return Playing
	}

	if g.current == SwampEdge && dir == South {
		fmt.Println("You sink into quicksand! Everything goes black...")
		for _, item := range g.itemsAt(Location{Carried: true}) {
			g.itemLocations[item] = Location{Room: SwampEdge}
		}
		g.lanternLit = false
		g.current = Cottage
		g.look()
		return Playing
	}

	next, found := g.exit(dir)
	if !found {
		fmt.Println(ErrBadDirection)
		return Playing
	}
	if next == DarkCave && !g.lanternLit {
		fmt.Println("It is utterly dark. You stumble and fall...")
		fmt.Println("Game Over.")
		return Died
	}
	g.current = next
	g.look()
	return Playing
}

func (g *Game) take(arg string) Status {
	item, ok := items[arg]
	if !ok || !g.isHere(item) {
		fmt.Println(ErrNoItem)
		return Playing
	}
	if item == Artifact {
		fmt.Println("As you grasp the artifact, light floods the shrine.")
		fmt.Println("You have retrieved the Artifact of the Ancients. Victory!")
		return Won
	}
	g.itemLocations[item] = Location{Carried: true}
	fmt.Println("You take the " + item.Name() + ".")
	return Playing
}

func (g *Game) drop(arg string) {
	item, ok := items[arg]
	if !ok || !g.isCarried(item) {
		fmt.Println(ErrNotCarrying)
		return
	}
	g.itemLocations[item] = Location{Room: g.current}
	fmt.Println("You drop the " + item.Name() + ".")
}

func (g *Game) showInventory() {
	carried := g.itemsAt(Location{Carried: true})
	if len(carried) == 0 {
		fmt.Println("You are carrying nothing.")
		return
	}
	fmt.Println("You are carrying: " + namesOf(carried))
}

func (g *Game) examine(arg string) {
	item, ok := items[arg]
	if !ok || (!g.isHere(item) && !g.isCarried(item)) {
		fmt.Println(ErrNoItem)
		return
	}
	switch item {
	case Map:
		fmt.Println("A dusty old map, faded but readable.")
	case Rope:
		fmt.Println("A sturdy coil of rope.")
	case Pickaxe:
		fmt.Println("A heavy iron pickaxe.")
	case Artifact:
		fmt.Println("A glowing artifact humming with power.")
	case Lantern:
		if g.lanternLit {
			fmt.Println("An old lantern. It is lit.")
		} else {
			fmt.Println("An old lantern. It is unlit.")
		}
	}
}

func (g *Game) use(arg string) {
	item, ok := items[arg]
	if !ok || !g.isCarried(item) {
		fmt.Println(ErrNothing)
		return
	}
	if item == Rope && g.current == Bridge && !g.bridgeRepaired {
		g.bridgeRepaired = true
		fmt.Println("You secure the rope and fix the bridge.")
		g.look()
	} else if item == Pickaxe && g.current == StoneGate && !g.rubbleCleared {
		g.rubbleCleared = true
		fmt.Println("You smash the rubble aside. The way is clear.")
		g.look()
	} else if item == Map {
		fmt.Println("You study the faded map. A river, a cave, and a gate are marked.")
	} else {
		fmt.Println(ErrNothing)
	}
}

func (g *Game) light(arg string) {
	item, ok := items[arg]
	if !ok || item != Lantern || !g.isCarried(item) {
		fmt.Println(ErrNothing)
		return
	}
	if !g.lanternLit {
		g.lanternLit = true
		fmt.Println("The lantern flickers to life.")
	}
}

func (g *Game) handleCommand(cmd Command, arg string) Status {
	switch cmd {
	case Help:
		fmt.Println("Commands: go <north|east|south|west>, take <item>, drop <item>, examine <item>, use <item>, inventory, look, help, quit")
	case Look:
		g.look()
	case Go:
		return g.handleGo(arg)
	case Take:
		return g.take(arg)
	case Drop:
		g.drop(arg)
	case Inventory:
		g.showInventory()
	case Examine:
		g.examine(arg)
	case Use:
		g.use(arg)
	case Light:
		g.light(arg)
	case Quit:
		fmt.Println("Goodbye.")
		return Quitting
	}
	return Playing
}

func parseCommand(line string) (Command, string, error) {
	words := strings.Fields(strings.ToLower(line))
	cmd, ok := commands[words[0]]
	if !ok {
		return Look, "", ErrUnknown
	}
	arg := ""
	if len(words) > 1 {
		arg = words[1]
	}
	return cmd, arg, nil
}

func main() {
	game := NewGame()
	game.look()

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}

		cmd, arg, err := parseCommand(line)
		if err != nil {
			fmt.Println(err)
			continue
		}

		status := game.handleCommand(cmd, arg)
		if status == Died {
			os.Exit(1)
		}
		if status == Won || status == Quitting {
			os.Exit(0)
		}
	}
}
