# Scouts

- **summary:** The guards' Moorebot Scouts: move (swivel, sideways, forward or back, stop), night vision, its distance sensor and its own AI, play a sound on a Scout's speaker, record its mic, and the Scout's whole ROS list - the one place it's kept.

---

## The tools

1. `scout_move.py` - swivel, sideways, forward or back, stop, night vision.
2. `scout_play.py` - a sound on the Scout's speaker.
3. `scout_record.py` - the Scout's mic.
4. `scout_ros.py` - the ROS plumbing they share.
5. `scout_sense.py` - its distance clear ahead and what its own AI sees; a song's wait on either (the blocks
   "waits until something is ... cm ahead" and "waits until its AI sees ...").

## The Scout's controls GOPOD uses, and can use next

| Control | What it uses on the Scout |
|---------|---------------------------|
| swivel | `/UtilNode/algo_roll` (stops by itself at the angle) |
| sideways, forward or back | `/UtilNode/algo_move` (stops by itself at the distance) |
| stop | `/cmd_vel`, all zero |
| night vision | `/ParamNode/video/set_parameters`, `/CoreNode/night_get` |
| a sound | `/net_audio_frame` |
| its camera | `/CoreNode/jpg`, `/CoreNode/h264` |
| its mic | `/CoreNode/aac` |
| lights on (next) | `/led_all_on`, `/CoreNode/adjust_light` |
| distance ahead | `/SensorNode/tof` |
| battery (next) | `/SensorNode/simple_battery_status` |
| sees a person, cat or dog | `/CoreNode/obj` |
| sees motion (next) | `/CoreNode/motion` |
| sees its charger (next) | `/CoreNode/chargingPile` |
| go home to its charger (next) | `/CoreNode/going_home_status`, `/navBackup`, `/CoreNode/backing_up` |
| record (next) | `/RecorderAgentNode/record_start`, `record_stop` |
| patrol (next) | `/NavPathNode/nav_patrol`, `nav_patrol_stop` |
| timed routines (next) | `/SchedNode/sched_list`, `sched_delete` |
| its Wi-Fi, no app | `/WiFiNode/switch_wifi_ssidkey 1 <network> <password>` |

## Everything the Scout runs

Topics (IN = the Scout listens for it, OUT = the Scout sends it):

```
OUT /AppNode/cancel_detect std_msgs/Int32
IN  /AppNode/p2p_status roller_eye/status
IN  /AppNode/sock_status roller_eye/status
OUT /AppNode/talking_stop std_msgs/String
OUT /CloudNode/cat_monitor std_msgs/String
IN  /CloudNode/cloud_cmd_resp std_msgs/String
OUT /CloudNode/dog_monitor std_msgs/String
OUT /CloudNode/motion_monitor std_msgs/String
OUT /CloudNode/person_monitor std_msgs/String
IN  /CloudNode/status roller_eye/status
OUT /CoreNode/aac roller_eye/frame
IN  /CoreNode/alg_test std_msgs/Int32
OUT /CoreNode/backing_up std_msgs/Int32
OUT /CoreNode/backing_up_status roller_eye/status
OUT /CoreNode/chargingPile roller_eye/detect
IN  /CoreNode/going_home_status std_msgs/Int32
OUT /CoreNode/grey_img sensor_msgs/Image
OUT /CoreNode/h264 roller_eye/frame
OUT /CoreNode/jpg roller_eye/frame
OUT /CoreNode/motion roller_eye/detect
OUT /CoreNode/obj roller_eye/detect
IN  /CoreNode/testBackup std_msgs/Int8
IN  /CoreNode/testMoveByObj geometry_msgs/Pose
IN  /CoreNode/testMoveRoll geometry_msgs/Pose
OUT /MotorNode/baselink_odom_relative nav_msgs/Odometry
OUT /MotorNode/disable std_msgs/String
OUT /MotorNode/disable_adjust std_msgs/String
OUT /MotorNode/enable_fix_dir std_msgs/String
OUT /MotorNode/vio_odom_relative nav_msgs/Odometry
IN  /NavPathNode/alexSkill roller_eye/alexskill
IN  /NavPathNode/pose geometry_msgs/PoseStamped
IN  /NavPathNode/status roller_eye/status
IN  /ParamNode/video/parameter_descriptions dynamic_reconfigure/ConfigDescription
IN  /ParamNode/video/parameter_updates dynamic_reconfigure/Config
OUT /RecorderAgentNode/status roller_eye/status
IN  /SchedNode/timer_task roller_eye/task
OUT /SensorNode/ibeacon sensor_msgs/Range
OUT /SensorNode/imu sensor_msgs/Imu
IN  /SensorNode/light sensor_msgs/Illuminance
IN  /SensorNode/simple_battery_status roller_eye/status
OUT /SensorNode/tof sensor_msgs/Range
OUT /Switch std_msgs/Int32
OUT /UpgraderNode/upgrader_status std_msgs/String
IN  /UpgraderNode/upgrader_status_get std_msgs/String
IN  /WiFiNode/configNet roller_eye/wifi_config_info
IN  /WiFiNode/status roller_eye/status
IN  /cmd_vel geometry_msgs/Twist
IN  /cmd_vel2 geometry_msgs/Twist
IN  /cmd_vel3 geometry_msgs/Twist
IN  /cmd_vel4 geometry_msgs/Twist
IN  /cmd_vel8003 geometry_msgs/Twist
IN  /cmd_vel_force geometry_msgs/Twist
IN  /navBackup std_msgs/Int32
IN  /nav_trace_done std_msgs/Int32
IN  /net_audio_frame roller_eye/frame
IN  /patrol_status roller_eye/patrol_status
IN  /rosout rosgraph_msgs/Log
OUT /rosout_agg rosgraph_msgs/Log
IN  /speaker_cmd std_msgs/Int32
IN  /system_event std_msgs/Int32
IN  /testAlex std_msgs/Int32
IN  /testNav std_msgs/Int32
```

Services:

```
/AppNode/programming_exception_handle  /AppNode/programming_meta_handle
/AppNode/programming_msg_handle        /AppNode/programming_stop
/BistNode/get_bist_result              /BistNode/start_bist
/CloudNode/cloud_cmd_send
/CoreNode/adjust_exposure_time         /CoreNode/adjust_light
/CoreNode/getDiffAngleWhenPatrol       /CoreNode/motion_set_zone
/CoreNode/nav_cancel                   /CoreNode/night_get
/CoreNode/saveTmpPicForStartPath       /CoreNode/stop_detect
/DetectRecordNode/get_status           /DetectRecordNode/rtmp_start   /DetectRecordNode/rtmp_stop
/NavPathNode/enable_vio                /NavPathNode/nav_calibration_get_status
/NavPathNode/nav_cancel                /NavPathNode/nav_delete_path   /NavPathNode/nav_exit
/NavPathNode/nav_get_patrol_name       /NavPathNode/nav_get_status    /NavPathNode/nav_list_path
/NavPathNode/nav_mag_calibra           /NavPathNode/nav_path_save     /NavPathNode/nav_path_start
/NavPathNode/nav_patrol                /NavPathNode/nav_patrol_stop
/NavPathNode/nav_waypoint_add          /NavPathNode/nav_waypoint_query
/ParamNode/video/set_parameters
/RTMPNode/rtmp_start                   /RTMPNode/rtmp_stop
/RecorderAgentNode/record_clean        /RecorderAgentNode/record_delete_file
/RecorderAgentNode/record_get_file_num /RecorderAgentNode/record_get_file_path
/RecorderAgentNode/record_get_files    /RecorderAgentNode/record_get_status
/RecorderAgentNode/record_start        /RecorderAgentNode/record_stop
/S3Node/s3_setting
/SchedNode/sched_add_mod  /SchedNode/sched_delete  /SchedNode/sched_delete_byName  /SchedNode/sched_list
/UpgraderNode/upgrader_cmd_send        /UpgraderNode/upgrader_status_get
/UtilNode/ai_get_detect_setting        /UtilNode/ai_set_detect_setting
/UtilNode/algo_action  /UtilNode/algo_move  /UtilNode/algo_roll
/WiFiNode/add_wifi  /WiFiNode/switch_wifi  /WiFiNode/switch_wifi_ssidkey
/WiFiNode/wifi_config_ssid_result  /WiFiNode/wifi_get_mode  /WiFiNode/wifi_scan_list
/getimu_patrolcalib_status  /imu_calib  /imu_patrol_calib
/led_all_on  /nav_low_bat  /sys/get_userid  /system_event
```
