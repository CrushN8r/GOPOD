// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_system_window_more.go
package wirepod_ttr

import (
	"strings"
)

// gopodSystemRecord: system-record on|off.
func gopodSystemRecord(text string) string {
	f := strings.Fields(strings.ToLower(text))
	if len(f) < 2 || (f[1] != "on" && f[1] != "off") {
		return gopodSystemText("system_window_more.system_record_on_off_record")
	}
	GopodRecordSessionSet(f[1] == "on")
	return gopodSystemText("system_window_more.record_session", "arg1", f[1])
}

// ## EOF
