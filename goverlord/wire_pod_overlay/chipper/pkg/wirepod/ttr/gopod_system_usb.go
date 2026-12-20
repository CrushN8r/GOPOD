// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_system_usb.go
package wirepod_ttr

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type gopodUSBDevice struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Bus  string `json:"bus"`
}

var gopodUSBLineRE = regexp.MustCompile(`^Bus (\d+) Device \d+: ID ([0-9a-f]{4}:[0-9a-f]{4}) ?(.*)$`)

func gopodUSBDevices() []gopodUSBDevice {
	list, _ := gopodUSBDevicesErr()
	return list
}

// gopodUSBDevicesErr: the devices, or lsusb's error (review: a failed lsusb isn't "the mic is
// missing").
func gopodUSBDevicesErr() ([]gopodUSBDevice, error) {
	out, err := exec.Command("lsusb").Output()
	if err != nil {
		return nil, err
	}
	var list []gopodUSBDevice
	for _, l := range strings.Split(string(out), "\n") {
		m := gopodUSBLineRE.FindStringSubmatch(strings.TrimSpace(l))
		if m == nil || strings.HasPrefix(m[2], "1d6b:") { // root hubs
			continue
		}
		name := strings.TrimSpace(m[3])
		if name == "" {
			name = "(no name)"
		}
		list = append(list, gopodUSBDevice{ID: m[2], Name: name, Bus: m[1]})
	}
	return list, nil
}

// gopodUSBPort: a port's job, and what's in it ("" - nothing).
type gopodUSBPort struct {
	Job string `json:"job"`
	gopodUSBDevice
}

// gopodUSBPorts: the mic, the numpad and the ports on Git Repo's job card (numpad_ptt.usb_ports), each
// with its device; then every other device but the hubs.
func gopodUSBPorts(list []gopodUSBDevice) (ports []gopodUSBPort, rest []gopodUSBDevice) {
	np := gopodBrobotsSettings.NumpadPTT
	jobs := [][2]string{{"mic", strings.Join(np.MicUSBIDs, ",")}, {"numpad", strings.Join(np.NumpadUSBIDs, ",")}}
	for _, p := range np.USBPorts {
		job, ids, _ := strings.Cut(p, ">")
		jobs = append(jobs, [2]string{strings.TrimSpace(job), ids})
	}
	used := map[string]bool{}
	for _, j := range jobs {
		port := gopodUSBPort{Job: j[0]}
		for _, id := range strings.Split(j[1], ",") {
			id = strings.ToLower(strings.TrimSpace(id))
			for _, d := range list {
				if d.ID == id && port.ID == "" {
					port.gopodUSBDevice = d
					used[id] = true
				}
			}
		}
		ports = append(ports, port)
	}
	for _, d := range list {
		if !used[d.ID] && !strings.HasSuffix(strings.TrimSpace(d.Name), "Hub") {
			rest = append(rest, d)
		}
	}
	return ports, rest
}

// gopodUSBPanelTitle: whose panel it is, and who assigned it (managers.takes, kind usb).
func gopodUSBPanelTitle() string {
	for _, t := range gopodBrobotsSettings.Managers.Takes {
		if t.Kind == "usb" {
			return gopodSystemText("system_extras.usb_panel", "who", gopodCallName(t.Host), "boss", gopodCallName(t.Via))
		}
	}
	return ""
}

// gopodWeatherMapLines: the weather run's pieces (live_weather.api_map), each with the API's call and
// fields, their values now, and what's said from them.
func gopodWeatherMapLines(facts gopodWeatherFacts, err error) []string {
	lw := gopodBrobotsSettings.LiveWeather
	out := []string{gopodSystemText("system_extras.weather_map", "api", "OpenWeatherMap", "place", lw.Location)}
	if err != nil {
		out = append(out, "  "+gopodSystemText("system_extras.weather_map_offline", "error", gopodWeatherNoKey(err)))
	}
	said := map[string]string{"[evening]": gopodPartOfDay(time.Now())}
	if err == nil {
		for slot, v := range gopodWeatherSlots(gopodBrobotESN("Brobot 1"), facts) {
			said[slot] = v
		}
		kind, dayNight, sky, when, _ := gopodWeatherSky("")
		said["{sky line}"] = kind + ", " + dayNight
		said["{for the take}"] = sky + ", " + when
	}
	for _, row := range lw.APIMap {
		f := strings.Split(row, " > ")
		if len(f) != 4 {
			continue
		}
		var fields []string
		for _, field := range strings.Split(f[3], ",") {
			field = strings.TrimSpace(field)
			if v := gopodWeatherField(facts.Answers[f[2]], field); v != "" {
				field += " = " + v
			}
			fields = append(fields, field)
		}
		call := f[2]
		line := "  " + gopodSystemText("system_extras.weather_map_row", "steps", f[0], "piece", f[1], "call", call, "fields", strings.Join(fields, ", "))
		if call == "none" {
			line = strings.Replace(line, "none: ", "", 1)
		}
		out = append(out, line)
		if v := said[f[1]]; v != "" {
			out = append(out, "      "+v)
		}
	}
	for _, call := range []string{"geocode", "weather"} {
		out = append(out, "  "+call+": "+lw.APICalls[call])
	}
	return out
}

// gopodWeatherNoKey: an error's words without the address (it carries the API key).
func gopodWeatherNoKey(err error) string {
	var ue *url.Error
	if errors.As(err, &ue) {
		return ue.Err.Error()
	}
	return err.Error()
}

// gopodWeatherField: a field of the API's answer by its path ("weather.0.description"), "" without it.
func gopodWeatherField(answer any, path string) string {
	for _, k := range strings.Split(path, ".") {
		switch v := answer.(type) {
		case map[string]any:
			answer = v[k]
		case []any:
			i, err := strconv.Atoi(k)
			if err != nil || i < 0 || i >= len(v) {
				return ""
			}
			answer = v[i]
		default:
			return ""
		}
	}
	switch v := answer.(type) {
	case string:
		return v
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	}
	return ""
}

func init() {
	// Git Repo's panel: the USB ports; with weather=1, the weather run's map too
	http.HandleFunc("/api-sdk/gopod_usb", func(w http.ResponseWriter, r *http.Request) {
		list := gopodUSBDevices()
		ports, rest := gopodUSBPorts(list)
		out := map[string]any{"title": gopodUSBPanelTitle(), "ports_title": gopodSystemText("system_extras.usb_ports", "n", strconvItoa(len(list))),
			"out": gopodSystemText("system_extras.usb_out"), "rest_title": gopodSystemText("system_extras.usb_rest"), "ports": ports, "rest": rest}
		if r.FormValue("weather") != "" {
			facts, err := gopodLiveWeatherFacts("")
			out["weather"] = gopodWeatherMapLines(facts, err)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(out)
	})
}

// gopodSystemUSB: "system-usb" - the same panel as text.
func gopodSystemUSB() string {
	list := gopodUSBDevices()
	ports, rest := gopodUSBPorts(list)
	out := []string{gopodUSBPanelTitle(), gopodSystemText("system_extras.usb_ports", "n", strconvItoa(len(list)))}
	for _, p := range ports {
		name := p.Name
		if p.ID == "" {
			name = gopodSystemText("system_extras.usb_out")
		}
		out = append(out, "  "+p.Job+": "+name)
	}
	if len(rest) > 0 {
		out = append(out, gopodSystemText("system_extras.usb_rest"))
	}
	for _, d := range rest {
		out = append(out, "  "+d.Name+" ("+d.ID+")")
	}
	facts, err := gopodLiveWeatherFacts("")
	return gopodJoinLines(append(append(out, ""), gopodWeatherMapLines(facts, err)...))
}

func strconvItoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

// ## EOF
