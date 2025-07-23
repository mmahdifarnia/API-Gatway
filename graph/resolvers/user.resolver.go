package resolvers

import (
	"context"

	"github.com/visakm/api-gateway/convert"
	"github.com/visakm/api-gateway/graph/models"
	"github.com/visakm/grpc/protobuf/aaa_pb"
)

func (r *queryResolver) GetUser(ctx context.Context, input models.GetUserInput) (*models.User, error) {
	userPB, err := r.AAAMicroStub.GetUser(ctx, &aaa_pb.GetUserInputPB{
		Id: input.ID,
	})

	if err != nil {
		return nil, err
	}

	username := userPB.GetUsername()

	userGQL := &models.User{
		ID:        userPB.GetId(),
		FirstName: userPB.GetFirstName(),
		LastName:  userPB.GetLastName(),
		Username:  &username,
		Email:     userPB.GetEmail(),
		Avatar:    convert.ConvertFilePBToGQL(userPB.GetAvatar()),
		Address: &models.Address{
			Country:    userPB.GetAddress().GetCountry(),
			City:       userPB.GetAddress().GetCity(),
			Street:     userPB.GetAddress().GetStreet(),
			PostalCode: userPB.GetAddress().GetPostalCode(),
		},
	}

	return userGQL, nil
}

func (r *mutationResolver) UpdateUser(ctx context.Context, input models.UpdateUserInput) (*models.User, error) {
	userPB, err := r.AAAMicroStub.UpdateUser(ctx, &aaa_pb.UpdateUserInputPB{
		Id:        input.ID,
		FirstName: *input.FirstName,
		LastName:  *input.LastName,
		Email:     *input.Email,
		Password:  *input.Password,
		Address: &aaa_pb.AddressPB{
			Country:    input.Address.Country,
			City:       input.Address.City,
			Street:     input.Address.Street,
			PostalCode: input.Address.PostalCode,
		},
	})

	if err != nil {
		return nil, err
	}

	username := userPB.GetUsername()

	userGQL := &models.User{
		ID:        userPB.GetId(),
		FirstName: userPB.GetFirstName(),
		LastName:  userPB.GetLastName(),
		Username:  &username,
		Email:     userPB.GetEmail(),
		Avatar:    convert.ConvertFilePBToGQL(userPB.GetAvatar()),
		Address: &models.Address{
			Country:    userPB.GetAddress().GetCountry(),
			City:       userPB.GetAddress().GetCity(),
			Street:     userPB.GetAddress().GetStreet(),
			PostalCode: userPB.GetAddress().GetPostalCode(),
		},
	}

	return userGQL, nil
}

func (r *mutationResolver) DeleteUser(ctx context.Context, id string) (*models.User, error) {
	userPB, err := r.AAAMicroStub.DeleteUser(ctx, &aaa_pb.DeleteUserInputPB{
		Id: id,
	})

	if err != nil {
		return nil, err
	}

	userGQL := &models.User{
		ID: userPB.GetId(),
	}

	return userGQL, nil
}

func (r *mutationResolver) CreateUser(ctx context.Context, input models.CreateUserInput) (*models.User, error) {
	userPB, err := r.AAAMicroStub.CreateUser(ctx, &aaa_pb.CreateUserInputPB{
		FirstName: input.FirstName,
		LastName:  input.LastName,
		Email:     input.Email,
		Password:  input.Password,
		Username:  *input.Username,
		Address: &aaa_pb.AddressPB{
			Country:    input.Address.Country,
			City:       input.Address.City,
			Street:     input.Address.Street,
			PostalCode: input.Address.PostalCode,
		},
	})

	if err != nil {
		return nil, err
	}

	username := userPB.GetUsername()

	userGQL := &models.User{
		ID:        userPB.GetId(),
		FirstName: userPB.GetFirstName(),
		LastName:  userPB.GetLastName(),
		Username:  &username,
		Email:     userPB.GetEmail(),
		Avatar:    convert.ConvertFilePBToGQL(userPB.GetAvatar()),
		Address: &models.Address{
			Country:    userPB.GetAddress().GetCountry(),
			City:       userPB.GetAddress().GetCity(),
			Street:     userPB.GetAddress().GetStreet(),
			PostalCode: userPB.GetAddress().GetPostalCode(),
		},
	}

	return userGQL, nil
}
