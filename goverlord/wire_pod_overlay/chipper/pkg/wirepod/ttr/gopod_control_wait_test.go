// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_control_wait_test.go
package wirepod_ttr

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/fforchino/vector-go-sdk/pkg/vector"
	"github.com/fforchino/vector-go-sdk/pkg/vectorpb"
	"google.golang.org/grpc"
)

// gopodHungConn: a robot that never answers a control request.
type gopodHungConn struct {
	vectorpb.ExternalInterfaceClient
}

func (gopodHungConn) BehaviorControl(ctx context.Context, opts ...grpc.CallOption) (vectorpb.ExternalInterface_BehaviorControlClient, error) {
	select {} // never answers
}

// A robot that doesn't answer the control request in robots_off.control_wait_seconds: the answer
// goes on (start), as with robots off for him, with a silent network-error note in his bubble, and
// its release at the end doesn't hang.
func TestControlWaitGoesOn(t *testing.T) {
	saved := gopodBrobotsSettings.RobotsOff
	defer func() { gopodBrobotsSettings.RobotsOff = saved; gopodRobotDown.Delete(gopodBrobot2ESN) }()
	gopodBrobotsSettings.RobotsOff.ControlWait = 0.2
	gopodChatFeed.Lock()
	savedEvents := gopodChatFeed.events
	gopodChatFeed.events = nil
	gopodChatFeed.Unlock()
	defer func() { gopodChatFeed.Lock(); gopodChatFeed.events = savedEvents; gopodChatFeed.Unlock() }()

	robot, err := vector.New(vector.WithSerialNo(gopodBrobot2ESN), vector.WithToken("x"), vector.WithTarget("127.0.0.1:1"))
	if err != nil {
		t.Fatal(err)
	}
	robot.Conn = gopodHungConn{}
	robot = GopodRobotsOffConn(robot)
	start, stop := make(chan bool, 1), make(chan bool)
	gopodLogBControl(robot, context.Background(), start, stop)
	select {
	case <-start:
	case <-time.After(3 * time.Second):
		t.Fatal("the answer waited on a robot that never answered")
	}
	if _, down := gopodRobotDown.Load(gopodBrobot2ESN); !down {
		t.Error("the robot isn't marked down for this answer")
	}
	if _, err := robot.Conn.PlayAnimation(context.Background(), &vectorpb.PlayAnimationRequest{}); err != nil {
		t.Errorf("an animation on the robot that's down for this answer: %v", err)
	}
	found := false
	for _, e := range gopodChatFeedSince(time.Time{}) {
		if strings.Contains(e.Text, saved.DownTitle) && strings.Contains(e.Text, "Brobot 2") {
			found = true
		}
	}
	if saved.DownTitle != "" && !found {
		t.Error("no network-error note in his bubble")
	}
	select {
	case stop <- true:
	case <-time.After(3 * time.Second):
		t.Fatal("the answer's release hung")
	}
}
