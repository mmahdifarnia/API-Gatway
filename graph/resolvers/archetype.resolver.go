package resolvers

import (
	"context"

	"gitlab.testiny.ir/mirror-map/backend/api-gateway_ms/convert"
	"gitlab.testiny.ir/mirror-map/backend/api-gateway_ms/graph/models"
	"gitlab.testiny.ir/mirror-map/backend/grpc/protobuf/archetype_pb"
)

// GetArchetypeByID resolver
func (r *queryResolver) Archetype(ctx context.Context, id string) (*models.Archetype, error) {
	archetypePB, err := r.ArchetypeMicroStub.GetArchetype(ctx, &archetype_pb.GetArchetypeInputPB{
		Id: id,
	})
	if err != nil {
		return nil, err
	}

	archetypeGQL := &models.Archetype{
		ID:                 archetypePB.GetId(),
		Name:               convert.ConvertArchetypeNamePBToGQL(archetypePB.GetName()),
		Mantra:             archetypePB.GetMantra(),
		Signs:              archetypePB.GetSigns(),
		Planets:            archetypePB.GetPlanets(),
		Houses:             convert.ConvertHousesPBToGQL(archetypePB.GetHouses()),
		Language:           archetypePB.GetLanguage(),
		Title:              archetypePB.GetTitle(),
		Function:           archetypePB.GetFunction(),
		CoreSymbol:         archetypePB.GetCoreSymbol(),
		PsychicGift:        archetypePB.GetPsychicGift(),
		Shadow:             archetypePB.GetShadow(),
		Theme:              archetypePB.GetTheme(),
		MainDescription:    archetypePB.GetMainDescription(),
		InnerQuestions:     archetypePB.GetInnerQuestions(),
		SymbolicSuggestion: archetypePB.GetSymbolicSuggestion(),
		Position:           uint8(archetypePB.GetPosition()),
		CreatedAt:          archetypePB.GetCreatedAt().AsTime(),
		UpdatedAt:          archetypePB.GetUpdatedAt().AsTime(),
	}
	return archetypeGQL, nil
}

// ListArchetypes resolver
func (r *queryResolver) Archetypes(ctx context.Context) ([]*models.ShortArchetype, error) {
	archetypes, err := r.ArchetypeMicroStub.GetArchetypes(ctx, &archetype_pb.GetArchetypesInputPB{})
	if err != nil {
		return nil, err
	}
	archetypesPB := archetypes.GetArchetypes()

	archetypesGQL := make([]*models.ShortArchetype, len(archetypesPB))

	for i, archetype := range archetypesPB {

		houses := convert.ConvertHousesPBToGQL(archetype.GetHouses())

		archetypesGQL[i] = &models.ShortArchetype{
			ID:       archetype.GetId(),
			Name:     convert.ConvertArchetypeNamePBToGQL(archetype.GetName()),
			Mantra:   archetype.GetMantra(),
			Signs:    archetype.GetSigns(),
			Planets:  archetype.GetPlanets(),
			Houses:   houses,
			Language: archetype.GetLanguage(),
		}
	}
	return archetypesGQL, nil
}
