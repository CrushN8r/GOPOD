"""A Moorebot Scout's own moves, through the services it already runs - it stops by itself at the angle or distance.
Usage: scout_move.py <host> swivel <degrees, + left, - right> [rad/s]
       scout_move.py <host> sideways <cm, + right, - left> [m/s]
       scout_move.py <host> forward <cm, + forward, - back> [m/s]
       scout_move.py <host> stop             its wheels still, now
       scout_move.py <host> night_vision <on|off|auto>
       scout_move.py <host> night            what it is now (reads only)"""
import math, socket, struct, sys, time, xmlrpc.client
from urllib.parse import urlparse
import scout_ros as r

NIGHT = {"off": 0, "on": 1, "auto": 2}
TWIST = ("geometry_msgs/Twist", "9f195f881246fdfa2798d1d3eebca84a",
         "geometry_msgs/Vector3 linear\ngeometry_msgs/Vector3 angular\n" + "=" * 80 + "\nMSG: geometry_msgs/Vector3\nfloat64 x\nfloat64 y\nfloat64 z\n")


def call(host, service, body, timeout=20):
    """One ROS service call -> the answer's bytes."""
    code, why, uri = xmlrpc.client.ServerProxy("http://%s:11311" % host).lookupService("/gopod", service)
    if code != 1:
        raise RuntimeError(why)
    with socket.create_connection((host, urlparse(uri).port), timeout=timeout) as s:
        s.sendall(r.header({"callerid": "/gopod", "service": service, "md5sum": "*"}))
        h = r.read_header(s)
        if "error" in h:
            raise RuntimeError(h["error"])
        s.sendall(struct.pack("<I", len(body)) + body)
        ok = r.recv_n(s, 1)[0]
        answer = r.recv_n(s, struct.unpack("<I", r.recv_n(s, 4))[0])
    if not ok:
        raise RuntimeError(answer.decode(errors="replace") or "refused")
    return answer


def request(what, value="", speed=None):
    """A move -> (service, body)."""
    if what == "swivel":  # angle rad, rad/s, at most 10 s, within 3 degrees
        return "/UtilNode/algo_roll", struct.pack("<ffif", math.radians(float(value)), float(speed or 1.0), 10000, math.radians(3))
    if what == "sideways":  # x (its side) m, y (its front) m, m/s
        return "/UtilNode/algo_move", struct.pack("<fff", float(value) / 100, 0.0, float(speed or 0.15))
    if what == "forward":  # its front is y; + forward, - back
        return "/UtilNode/algo_move", struct.pack("<fff", 0.0, float(value) / 100, float(speed or 0.15))
    if what == "night_vision":  # dynamic_reconfigure: one int, no bools, strings, doubles or groups
        name = b"image_night_mode"
        return "/ParamNode/video/set_parameters", struct.pack("<III", 0, 1, len(name)) + name + struct.pack("<iIII", NIGHT[value], 0, 0, 0)
    if what == "night":
        return "/CoreNode/night_get", b""
    raise ValueError("no such move: " + what)


def stop(host):
    """Its wheels still: all-zero speeds on /cmd_vel, a few times over half a second."""
    node = r.Node(host)
    state = node.advertise("/cmd_vel", *TWIST)
    try:
        state["ready"].wait(5)
        zero = struct.pack("<I", 48) + bytes(48)
        for _ in range(5):
            node.publish("/cmd_vel", zero)
            time.sleep(0.1)
    finally:
        node.unadvertise("/cmd_vel")
    if not state["conns"]:
        raise RuntimeError("the Scout didn't take the stop")
    return "SCOUT_STOP_OK"


def move(host, what, value="", speed=None):
    if what == "stop":
        return stop(host)
    answer = call(host, *request(what, value, speed))
    if what in ("swivel", "sideways", "forward") and struct.unpack("<i", answer[:4])[0] != 0:
        raise RuntimeError("the Scout didn't finish the move")
    if what == "night":
        night, light = struct.unpack("<bi", answer[:5])
        return "night vision %s, its light %d" % ("on" if night else "off", light)
    return "SCOUT_%s_OK" % what.upper()


if __name__ == "__main__":
    print(move(*sys.argv[1:5]))
