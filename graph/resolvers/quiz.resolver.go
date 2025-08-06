package resolvers

import (
	"context"

	"github.com/visakm/api-gateway/convert"
	"github.com/visakm/api-gateway/graph/models"
	"github.com/visakm/grpc/protobuf/archetype_pb"
)

// Quiz resolver
func (r *queryResolver) Quiz(ctx context.Context) (*models.Quiz, error) {
	quizPB, err := r.ArchetypeMicroStub.GetActiveQuiz(ctx, &archetype_pb.GetActiveQuizInputPB{})

	if err != nil {
		return nil, err
	}

	quizGQL := &models.Quiz{
		ID:        quizPB.GetId(),
		Active:    quizPB.GetActive(),
		Questions: convert.ConvertQuestionsPBToGQL(quizPB),
		Version:   quizPB.GetVersion(),
		CreatedAt: quizPB.GetCreatedAt().AsTime(),
		UpdatedAt: quizPB.GetUpdatedAt().AsTime(),
	}
	return quizGQL, nil
}

// GetQuizByID resolver
func (r *queryResolver) GetTakeQuiz(ctx context.Context, input models.GetTakeQuizInput) (*models.TakeQuiz, error) {
	takeQuizPB, err := r.ArchetypeMicroStub.GetTakeQuiz(ctx, &archetype_pb.GetTakeQuizInputPB{
		Id: input.ID,
	})

	if err != nil {
		return nil, err
	}

	completedAt := takeQuizPB.GetCompletedAt().AsTime()

	takeQuizGQL := &models.TakeQuiz{
		ID:          takeQuizPB.GetId(),
		QuizID:      takeQuizPB.GetQuizId(),
		UserID:      takeQuizPB.GetUserId(),
		Options:     convert.ConvertOptionsPBToGQL(takeQuizPB.GetOptions()),
		StartedAt:   takeQuizPB.GetStartedAt().AsTime(),
		CompletedAt: &completedAt,
		Result:      convert.ConvertResultPBToGQL(takeQuizPB.GetResult()),
	}
	return takeQuizGQL, nil
}

// StartQuiz resolver
func (r *mutationResolver) StartQuiz(ctx context.Context, input models.StartQuizInput) (*models.TakeQuiz, error) {
	takeQuizPB, err := r.ArchetypeMicroStub.StartQuiz(ctx, &archetype_pb.StartQuizInputPB{
		QuizId: input.QuizID,
		UserId: input.UserID,
	})

	if err != nil {
		return nil, err
	}

	takeQuizGQL := &models.TakeQuiz{
		ID:          takeQuizPB.GetId(),
		QuizID:      takeQuizPB.GetQuizId(),
		UserID:      takeQuizPB.GetUserId(),
		Options:     convert.ConvertOptionsPBToGQL(takeQuizPB.GetOptions()),
		StartedAt:   takeQuizPB.GetStartedAt().AsTime(),
		CompletedAt: nil,
		Result:      nil,
	}
	return takeQuizGQL, nil
}

// CheckQuestion resolver
func (r *mutationResolver) CheckQuestion(ctx context.Context, input models.CheckQuestionInput) (*models.TakeQuiz, error) {

	inputPB := &archetype_pb.CheckQuestionInputPB{
		QuestionNo: uint32(input.QuestionNo),
		Answers:    convert.ConvertAnswersGQLToPB(input.Answers),
		TakeQuizId: input.TakeQuizID,
	}
	takeQuizPB, err := r.ArchetypeMicroStub.CheckQuestion(ctx, inputPB)

	if err != nil {
		return nil, err
	}

	completedAt := takeQuizPB.GetCompletedAt().AsTime()

	takeQuizGQL := &models.TakeQuiz{
		ID:          takeQuizPB.GetId(),
		QuizID:      takeQuizPB.GetQuizId(),
		UserID:      takeQuizPB.GetUserId(),
		Options:     convert.ConvertOptionsPBToGQL(takeQuizPB.GetOptions()),
		StartedAt:   takeQuizPB.GetStartedAt().AsTime(),
		CompletedAt: &completedAt,
		Result:      convert.ConvertResultPBToGQL(takeQuizPB.GetResult()),
	}
	return takeQuizGQL, nil
}

// // FinishQuiz resolver
// func (r *mutationResolver) FinishQuiz(ctx context.Context, input models.FinishQuizInput) (*models.TakeQuiz, error) {
// 	takeQuizPB, err := r.ArchetypeMicroStub.FinishQuiz(ctx, &archetype_pb.FinishQuizInputPB{
// 		TakeQuizId: input.TakeQuizID,
// 	})

// 	if err != nil {
// 		return nil, err
// 	}

// 	completedAt := takeQuizPB.GetCompletedAt().AsTime()
// 	takeQuizGQL := &models.TakeQuiz{
// 		ID:          takeQuizPB.GetId(),
// 		QuizID:      takeQuizPB.GetQuizId(),
// 		UserID:      takeQuizPB.GetUserId(),
// 		Options:     convert.ConvertOptionsPBToGQL(takeQuizPB.GetOptions()),
// 		StartedAt:   takeQuizPB.GetStartedAt().AsTime(),
// 		CompletedAt: &completedAt,
// 		Result:      convert.ConvertResultPBToGQL(takeQuizPB.GetResult()),
// 	}
// 	return takeQuizGQL, nil
// }

func (r *queryResolver) DownloadResult(ctx context.Context, input models.DownloadResultInput) (string, error) {
	resultURLPB, err := r.ArchetypeMicroStub.DownloadResult(ctx, &archetype_pb.DownloadResultInputPB{
		TakeQuizId: input.TakeQuizID,
	})

	if err != nil {
		return "", err
	}

	return resultURLPB.GetUrl(), nil
}

func (r *mutationResolver) EmailResult(ctx context.Context, input models.EmailResultInput) (bool, error) {
	emailResultPB, err := r.ArchetypeMicroStub.EmailResult(ctx, &archetype_pb.EmailResultInputPB{
		TakeQuizId: input.ID,
	})

	if err != nil {
		return false, err
	}

	return emailResultPB.GetSuccess(), nil
}
