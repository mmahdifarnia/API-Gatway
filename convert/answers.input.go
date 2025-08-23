package convert

import (
	"gitlab.testiny.ir/mirror-map/backend/api-gateway_ms/graph/models"
	"gitlab.testiny.ir/mirror-map/backend/grpc/protobuf/archetype_pb"
)

func ConvertAnswersGQLToPB(answers []*models.AnswerInput) []*archetype_pb.AnswerInputPB {
	answersPB := make([]*archetype_pb.AnswerInputPB, len(answers))
	for i, answer := range answers {
		answersPB[i] = &archetype_pb.AnswerInputPB{
			AnswerNo:  uint32(answer.AnswerNo),
			Intensity: uint32(answer.Intensity),
		}
	}

	return answersPB
}
