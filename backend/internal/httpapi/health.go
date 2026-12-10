package httpapi

import (
	"context"
	"time"
)

type Pinger interface {
	Ping(ctx context.Context) error
}

type healthHandler struct {
	db      Pinger
	version string
}

func (h healthHandler) GetHealth(ctx context.Context, _ GetHealthRequestObject) (GetHealthResponseObject, error) {
	pingCtx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	err := h.db.Ping(pingCtx)
	if err != nil {
		return GetHealth503JSONResponse{Status: HealthStatusError, Db: HealthDbError, Version: h.version}, nil
	}
	return GetHealth200JSONResponse{Status: HealthStatusOk, Db: HealthDbOk, Version: h.version}, nil
}
