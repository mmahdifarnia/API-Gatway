package convert

import (
	"gitlab.testiny.ir/mirror-map/backend/api-gateway_ms/graph/scalar"
	"gitlab.testiny.ir/mirror-map/backend/grpc/protobuf/archetype_pb"
)

func ConvertOptionsPBToGQL(options map[uint32]*archetype_pb.OptionPB) scalar.Uint8Hash {
	optionsGQL := make(scalar.Uint8Hash)

	for questionNo, answer := range options {
		ansToIntensity := make(scalar.Uint8KeyValue)
		for answerNo, intensity := range answer.GetOption() {
			ansToIntensity[uint8(answerNo)] = uint8(intensity)
		}
		optionsGQL[uint8(questionNo)] = ansToIntensity
	}

	return optionsGQL
}
