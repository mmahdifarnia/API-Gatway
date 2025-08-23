package convert

import (
	"gitlab.testiny.ir/mirror-map/backend/api-gateway_ms/graph/models"
	"gitlab.testiny.ir/mirror-map/backend/grpc/protobuf/archetype_pb"
)

func convertModePBToGQL(modePB *archetype_pb.ModePB, typeGQL models.ModeType, modesChan chan<- *models.Mode) {
	astrologyGQL := modePB.GetAstrology()

	modeGQL := &models.Mode{
		ID: modePB.GetId(),
		Archetype: &models.ShortArchetype{
			ID:       modePB.GetArchetype().GetId(),
			Name:     ConvertArchetypeNamePBToGQL(modePB.GetArchetype().GetName()),
			Mantra:   modePB.GetArchetype().GetMantra(),
			Signs:    modePB.GetArchetype().GetSigns(),
			Planets:  modePB.GetArchetype().GetPlanets(),
			Houses:   ConvertHousesPBToGQL(modePB.GetArchetype().GetHouses()),
			Language: modePB.GetArchetype().GetLanguage(),
		},
		Type:         typeGQL,
		Description:  modePB.GetDescription(),
		SymbolicTask: modePB.GetSymbolicTask(),
		Astrology:    &astrologyGQL,
		CreatedAt:    modePB.GetCreatedAt().AsTime(),
		UpdatedAt:    modePB.GetCreatedAt().AsTime(),
	}

	modesChan <- modeGQL
}

func ConvertResultPBToGQL(resultPB *archetype_pb.ResultPB) *models.Result {

	modesChan := make(chan *models.Mode, 3)

	modePBs := make(map[models.ModeType]*archetype_pb.ModePB)

	modePBs[models.ModeTypePrimary] = resultPB.GetPrimaryMode()
	modePBs[models.ModeTypeSupporting] = resultPB.GetSupportingMode()
	modePBs[models.ModeTypeShadow] = resultPB.GetShadowMode()

	for modeType, modePB := range modePBs {
		go convertModePBToGQL(modePB, modeType, modesChan)
	}

	modesGQL := make(map[models.ModeType]*models.Mode, 3)

	for len(modesGQL) < 3 {
		modeGQL := <-modesChan
		modesGQL[modeGQL.Type] = modeGQL
	}

	pdfGQL := &models.File{
		FilePath:  resultPB.GetPdf().GetFilepath(),
		CreatedAt: resultPB.GetPdf().GetCreatedAt().AsTime(),
		Metadata:  ConvertMetadataPBToGQL(resultPB.GetPdf().GetMetadata()),
	}

	return &models.Result{
		PrimaryMode:    modesGQL[models.ModeTypePrimary],
		SupportingMode: modesGQL[models.ModeTypeSupporting],
		ShadowMode:     modesGQL[models.ModeTypeShadow],
		PDF:            pdfGQL,
	}
}
