// Package health answers GET /health: it reports whether the backend and the
// things it depends on (from Nano 1.2, the database) are working.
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

// NewController returns a Controller that asks service whether the backend is healthy.
func NewController(service Checker) *Controller {
	return &Controller{service: service}
}

// GetHealth handles GET /health: 200 when the service reports OK, 503 otherwise.
func (c *Controller) GetHealth(ctx context.Context, _ api.GetHealthRequestObject) (api.GetHealthResponseObject, error) {
	if c.service.Check(ctx) != StatusOK {
		return api.GetHealth503JSONResponse{Status: api.Unavailable}, nil
	}
	return api.GetHealth200JSONResponse{Status: api.Ok}, nil
}
