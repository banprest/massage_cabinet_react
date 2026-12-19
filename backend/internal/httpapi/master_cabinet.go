package httpapi

import (
	"context"

	"github.com/banprest/massage_cabinet_react/backend/internal/auth"
)

func (h apiHandler) GetMasterCabinet(ctx context.Context, _ GetMasterCabinetRequestObject) (GetMasterCabinetResponseObject, error) {
	user, ok := identityFromContext(ctx)

	if !ok {
		return GetMasterCabinet500Response{}, nil
	}

	allowed := auth.CanAccessMasterCabinet(user)

	if !allowed {
		return GetMasterCabinet403Response{}, nil
	}

	return GetMasterCabinet200JSONResponse{Id: &user.ID, Email: &user.Email, Role: &user.Role}, nil
}
