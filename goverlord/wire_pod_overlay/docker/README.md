# GOPOD core in Docker

- **summary:** GOPOD's core in one Docker package: its Dockerfile, the build script and how to run it.

---

The core of GOPOD in one package: Wire-Pod at the commit GOPOD follows, built with GOPOD's
overlay, and the chat page. For a Linux machine that isn't set up the native way
(`GOPOD_YOURSELF.md`).

- **In it:** the robots' server, the chat page, the cards and look-ups, the game.
- **Not in it:** the room mic, the numpad, the stage camera and the Edge TPU (native only), the
  reporter voices (Kokoro) and the AI. Point it at an Ollama on your network.

## Build

You need Docker, your Wire-Pod clone at commit `dc6ae0c`, and the Vosk library (`libvosk.so`,
`vosk_api.h`). Nothing is downloaded from GitHub during the build.

```
bash goverlord/wire_pod_overlay/docker/build_core.sh
```

`GOPOD_WIREPOD_DIR` and `GOPOD_VOSK_LIB` point it at other folders (defaults: `~/wire-pod`,
`~/.vosk/libvosk`).

## Run

One Wire-Pod per network: stop any other one first.

```
docker run -d --name gopod-core --network host -v gopod-data:/data gopod-core
```

Then open `http://<this machine>:8080/`. To try it next to a running Wire-Pod instead, leave out
`--network host` and map another port (`-p 18080:8080`): the robots won't find it, but the chat
page works.

## Admin page

Visitors get the chat page; the admin page is for the addresses and devices on the admin list, one
a line. Behind Docker's port mapping every browser comes from one address, so add the device: open
the page once, find its ID in the log (`GOPOD_VISITOR new device ... id v...`), add it, reload. It
lives in the saved data, so a rebuild keeps it:

```
docker logs gopod-core 2>&1 | grep "new device"
docker exec gopod-core sh -c 'echo v1a2b3c4d5e6 >> /data/gopod_admin_addresses'
```

## AI

The chat's AI is the Ollama named in Wire-Pod's AI settings (`/data/chipper/apiConfig.json`,
`knowledge.endpoint`), as on a native install.
