//go:build windows

package tun

import (
	"testing"

	"github.com/metacubex/sing-tun/internal/winipcfg"
)

func TestDefaultRouteOptionsNeedRestore(t *testing.T) {
	tests := []struct {
		name string
		row  winipcfg.MibIPInterfaceRow
		want bool
	}{
		{
			name: "configured TUN interface",
			row:  winipcfg.MibIPInterfaceRow{Metric: 0},
			want: false,
		},
		{
			name: "default routes disabled",
			row:  winipcfg.MibIPInterfaceRow{DisableDefaultRoutes: true},
			want: true,
		},
		{
			name: "automatic metric enabled",
			row:  winipcfg.MibIPInterfaceRow{UseAutomaticMetric: true},
			want: true,
		},
		{
			name: "nonzero metric",
			row:  winipcfg.MibIPInterfaceRow{Metric: 1},
			want: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := defaultRouteOptionsNeedRestore(&test.row); got != test.want {
				t.Errorf("defaultRouteOptionsNeedRestore() = %v, want %v", got, test.want)
			}
		})
	}
}
