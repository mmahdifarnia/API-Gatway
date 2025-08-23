package convert

import (
	"gitlab.testiny.ir/mirror-map/backend/api-gateway_ms/graph/models"
	"gitlab.testiny.ir/mirror-map/backend/grpc/protobuf/archetype_pb"
)

func ConvertQuestionsPBToGQL(quizPB *archetype_pb.QuizPB) []*models.Question {
	questionsGQL := make([]*models.Question, len(quizPB.GetQuestions()))

	for i, question := range quizPB.GetQuestions() {
		answersGQL := make([]*models.Answer, len(question.GetAnswers()))
		for j, answer := range question.GetAnswers() {
			answersGQL[j] = &models.Answer{
				Number: uint8(answer.GetNumber()),
				Text:   answer.GetText(),
			}
		}
		questionsGQL[i] = &models.Question{
			Number:  uint8(question.GetNumber()),
			Title:   question.GetTitle(),
			Text:    question.GetText(),
			Answers: answersGQL,
		}
	}

	return questionsGQL
}
