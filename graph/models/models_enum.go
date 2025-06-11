package models

type ArchetypeName string

type ArchetypePosition map[uint8]ArchetypeName

type Uint8Hash map[uint8]Uint8KeyValue

type Uint8KeyValue map[uint8]uint8

const (
	Mirror            ArchetypeName = "The Mirror"
	Map               ArchetypeName = "The Map"
	Collectivephile   ArchetypeName = "The Collectivephile"
	LimitialSwimmer   ArchetypeName = "The Liminal Swimmer"
	SymbolicArchitect ArchetypeName = "The Symbolic Architect"
	EchoWeaver        ArchetypeName = "The Echo Weaver"
	SignalSplitter    ArchetypeName = "The Signal Splitter"
)

var PositionToArchetype = ArchetypePosition{
	1: Mirror,
	2: Map,
	3: Collectivephile,
	4: LimitialSwimmer,
	5: SymbolicArchitect,
	6: EchoWeaver,
	7: SignalSplitter,
}
