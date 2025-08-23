package resolvers

import (
	"context"
	"fmt"

	"gitlab.testiny.ir/mirror-map/backend/api-gateway_ms/convert"
	"gitlab.testiny.ir/mirror-map/backend/api-gateway_ms/graph/models"
	"gitlab.testiny.ir/mirror-map/backend/api-gateway_ms/guard"
	"gitlab.testiny.ir/mirror-map/backend/grpc/protobuf/archetype_pb"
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
	_, err := guard.RequireAuth(ctx)
	if err != nil {
		return nil, err
	}

	fmt.Println(input)

	takeQuizPB, err := r.ArchetypeMicroStub.GetTakeQuiz(ctx, &archetype_pb.GetTakeQuizInputPB{
		Id:         input.ID,
		WithResult: input.WithResult,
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
func (r *mutationResolver) StartQuiz(ctx context.Context) (*models.TakeQuiz, error) {
	user, err := guard.RequireAuth(ctx)
	if err != nil {
		return nil, err
	}

	takeQuizPB, err := r.ArchetypeMicroStub.StartQuiz(ctx, &archetype_pb.StartQuizInputPB{
		UserId: user.ID,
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
	_, err := guard.RequireAuth(ctx)
	if err != nil {
		return nil, err
	}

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

func (r *queryResolver) DownloadResult(ctx context.Context, input models.DownloadResultInput) (string, error) {
	_, err := guard.RequireAuth(ctx)
	if err != nil {
		return "", err
	}

	resultURLPB, err := r.ArchetypeMicroStub.DownloadResult(ctx, &archetype_pb.DownloadResultInputPB{
		TakeQuizId: input.TakeQuizID,
	})

	if err != nil {
		return "", err
	}

	return resultURLPB.GetUrl(), nil
}

func (r *mutationResolver) EmailResult(ctx context.Context, input models.EmailResultInput) (bool, error) {
	_, err := guard.RequireAuth(ctx)
	if err != nil {
		return false, err
	}

	emailResultPB, err := r.ArchetypeMicroStub.EmailResult(ctx, &archetype_pb.EmailResultInputPB{
		TakeQuizId: input.ID,
	})

	if err != nil {
		return false, err
	}

	return emailResultPB.GetSuccess(), nil
}
