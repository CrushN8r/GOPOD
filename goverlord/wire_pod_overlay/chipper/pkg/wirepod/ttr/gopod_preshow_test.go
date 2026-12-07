// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_preshow_test.go
package wirepod_ttr

import (
	"strings"
	"testing"
)

// the pre-show pass names the voltage dip: dizzy off the charger, not on it.
func TestPreshowBatteryDip(t *testing.T) {
	_, line := gopodPreshowLine()
	if strings.Contains(line, "battery dip:") || !strings.Contains(line, "a voltage dip: dizzy off the charger, not on it") {
		t.Errorf("the pre-show pass's dip check: %s", line)
	}
}
