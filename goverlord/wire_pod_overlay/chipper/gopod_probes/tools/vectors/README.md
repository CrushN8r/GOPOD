# Vectors

- **summary:** The Brobots' Vectors: everything a Vector can do through its SDK - what GOPOD already uses, which Blockly blocks drive it, and what's next - the one place it's kept.

---

## What GOPOD uses now

| Feature | SDK call | In GOPOD |
|---------|----------|----------|
| wake, behaviour control | `BehaviorControl`, `AppIntent` | wake both Brobots block |
| speak | `SayText`, `ExternalAudioStreamPlayback` | says block, the Brobots' voices |
| arm lift | `MoveLift` | arm lift block |
| head nod | `MoveHead` | nod block |
| swivel | `DriveWheels` | swivel block |
| animations | `PlayAnimation`, `PlayAnimationTrigger`, `ListAnimations` | plays block |
| cube lights | `ConnectCube`, `SetCubeLights` | ready block (cube lights), vcube1 / vcube2 |
| eye colour | `SetEyeColor` | the Brobots' eye colours |
| battery | `BatteryState` | the guards' battery watch |
| charger | `DriveOnCharger`, `DriveOffCharger` | ready off the charger, battery go-home |
| a picture | `CaptureSingleImage`, `EnableMirrorMode` | photos |
| events | `EventStream` | the touch interrupt |
| version | `VersionState`, `ProtocolVersion` | robot info |

## Next, for Blockly

| Block | SDK call |
|-------|----------|
| drive forward or back | `DriveStraight` |
| turn by degrees | `TurnInPlace` |
| head angle, lift height | `SetHeadAngle`, `SetLiftHeight` |
| go to charger, off charger | `DriveOnCharger`, `DriveOffCharger` |
| look around | `LookAroundInPlace` |
| turn to a face | `TurnTowardsFace`, `FindFaces` |
| roll, pick up or dock with the cube | `RollBlock`, `PickupObject`, `DockWithCube`, `PlaceObjectOnGroundHere` |
| pop a wheelie | `PopAWheelie` |
| flash the cube | `FlashCubeLights` |
| volume | `SetMasterVolume` |
| stop | `StopAllMotors` |
| camera feed | `CameraFeed`, `EnableImageStreaming` |
| mic | `AudioFeed` |
| face, motion and marker sensing | `EnableFaceDetection`, `EnableMotionDetection`, `EnableMarkerDetection` |
| show a picture on its face | `DisplayFaceImageRGB` |
| go to a spot | `GoToPose`, `GoToObject` |

## Everything else the SDK has

```
AlexaOptIn CancelActionByIdTag CancelFaceEnrollment CheckCloudConnection CheckUpdateStatus
CreateFixedCustomObject CubesAvailable DefineCustomObject DeleteCustomObjects DeletePhoto
DisconnectCube EraseAllEnrolledFaces EraseEnrolledFaceByID ForgetPreferredCube
GetAlexaAuthState GetFeatureFlag GetFeatureFlagList GetLatestAttentionTransfer GetOnboardingState
IsImageStreamingEnabled NavMapFeed Photo PhotosInfo PullJdocs RequestEnrolledNames RollObject
SDKInitialization SendOnboardingInput SetFaceToEnroll SetPreferredCube StartUpdateEngine Thumbnail
UpdateAccountSettings UpdateAndRestart UpdateEnrolledFaceByID UpdateSettings UserAuthentication
```
