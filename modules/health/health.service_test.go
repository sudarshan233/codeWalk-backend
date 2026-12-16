package health

import (
	"context"
	"errors"
	"testing"
)

type fakeRepo struct{ err error }

func (f fakeRepo) Ping(context.Context) error { return f.err }

func TestCheck(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want Status
	}{
		{"repository answers", nil, StatusOK},
		{"repository fails", errors.New("down"), StatusUnavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NewService(fakeRepo{tt.err}).Check(context.Background()); got != tt.want {
				t.Errorf("Check() = %q, want %q", got, tt.want)
			}
		})
	}
}
