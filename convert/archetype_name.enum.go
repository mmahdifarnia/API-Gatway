package convert

import (
	"gitlab.testiny.ir/mirror-map/backend/api-gateway_ms/graph/models"
	"gitlab.testiny.ir/mirror-map/backend/grpc/protobuf/archetype_pb"
)

// ConvertArchetypeNamePBToGQL converts Protobuf ArchetypeName to GraphQL ArchetypeName
func ConvertArchetypeNamePBToGQL(name archetype_pb.ArchetypeNamePB) models.ArchetypeName {
	switch name {
	case archetype_pb.ArchetypeNamePB_MIRROR:
		return models.Mirror
	case archetype_pb.ArchetypeNamePB_MAP:
		return models.Map
	case archetype_pb.ArchetypeNamePB_COLLECTIVEPHILE:
		return models.Collectivephile
	case archetype_pb.ArchetypeNamePB_LIMINAL_SWIMMER:
		return models.LimitialSwimmer
	case archetype_pb.ArchetypeNamePB_SYMBOLIC_ARCHITECT:
		return models.SymbolicArchitect
	case archetype_pb.ArchetypeNamePB_ECHO_WEAVER:
		return models.EchoWeaver
	case archetype_pb.ArchetypeNamePB_SIGNAL_SPLITTER:
		return models.SignalSplitter
	default:
		return "" // Fallback to a default value
	}
}
