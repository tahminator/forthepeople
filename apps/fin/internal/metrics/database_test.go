package metrics

import (
	"testing"

	"github.com/tahminator/forthepeople/apps/fin/internal/domain"
)

func TestConnectionStatusOf(t *testing.T) {
	tests := []struct {
		name   string
		status domain.ConnectionStatus
		want   ConnectionStatus
	}{
		{name: "active", status: domain.ConnectionStatusActive, want: ConnectionStatusActive},
		{name: "needs reauth", status: domain.ConnectionStatusNeedsReauth, want: ConnectionStatusNeedsReauth},
		{name: "unknown status is other", status: domain.ConnectionStatus("weird"), want: ConnectionStatusOther},
		{name: "empty status is other", status: domain.ConnectionStatus(""), want: ConnectionStatusOther},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := connectionStatusOf(tt.status); got != tt.want {
				t.Fatalf("got %s, want %s", got, tt.want)
			}
		})
	}
}
