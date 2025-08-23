package convert

import (
	"gitlab.testiny.ir/mirror-map/backend/api-gateway_ms/graph/models"
	"gitlab.testiny.ir/mirror-map/backend/grpc/protobuf/aaa_pb"
)

func ConvertFilePBToGQL(file *aaa_pb.FilePB) *models.File {
	return &models.File{
		FilePath:  file.GetFilepath(),
		Metadata:  ConvertMetadataPBToGQL(file.GetMetadata()),
		CreatedAt: file.GetCreatedAt().AsTime(),
	}
}

func ConvertMetadataPBToGQL(metadata map[string]string) map[string]any {
	gqlMetadata := make(map[string]interface{})
	for key, value := range metadata {
		gqlMetadata[key] = value
	}
	return gqlMetadata
}
