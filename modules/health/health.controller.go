package health

import (
	"context"

	"github.com/sudarshan233/codeWalk-backend/api"
)

// Checker is what the controller needs from the service layer. Tests pass in a fake.
type Checker interface {
	Check(ctx context.Context) Status
}

// Controller is the HTTP layer. It fills in the health part of the generated api.StrictServerInterface.
type Controller struct {
	service Checker
}

func NewController(service Checker) *Controller {
	return &Controller{service: service}
}

func (c *Controller) GetHealth(ctx context.Context, _ api.GetHealthRequestObject) (api.GetHealthResponseObject, error) {
	if c.service.Check(ctx) != StatusOK {
		return api.GetHealth503JSONResponse{Status: api.Unavailable}, nil
	}
	return api.GetHealth200JSONResponse{Status: api.Ok}, nil
}
