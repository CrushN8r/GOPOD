// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_no_robot_test.go
package wirepod_ttr

import (
	"context"
	"strings"
	"testing"

	"github.com/fforchino/vector-go-sdk/pkg/vector"
	"github.com/fforchino/vector-go-sdk/pkg/vectorpb"
)

// TestNoRobotStandIn: a Brobot with no robot on this Wire-Pod (a core with no robots) gets a
// connection that fails the way a robot not reached does ("connection error"), so his answer goes
// on in his page voice - never a nil robot.
func TestNoRobotStandIn(t *testing.T) {
	robot, err := vector.New(vector.WithSerialNo("ESN01"), vector.WithToken(gopodNoRobotTarget), vector.WithTarget(gopodNoRobotTarget))
	if err != nil || robot == nil {
		t.Fatalf("no stand-in connection: %v", err)
	}
	robot = GopodRobotsOffConn(robot)
	if _, err = robot.Conn.BatteryState(context.Background(), &vectorpb.BatteryStateRequest{}); err == nil || !strings.Contains(err.Error(), "connection error") {
		t.Errorf("the stand-in should fail as not reached, got %v", err)
	}
}

// ## EOF
