# GOPOD core in Docker: Wire-Pod at GOPOD's pinned commit, built with GOPOD's overlay, plus the
# chat page. Grown from Wire-Pod's own dockerfile (same libraries, same entrypoint).
#
# Core only: the robots, the chat page and the look-ups. The room mic, the numpad, the stage
# camera and the Edge TPU stay native; the AI is an Ollama you point it at.
#
# Built by build_core.sh, from your own clones - no downloads from GitHub inside the build:
#   GOPOD/      GOPOD's tracked files
#   wire-pod/   Wire-Pod's tracked files, at the commit GOPOD follows
#   libvosk/    the Vosk library (libvosk.so, vosk_api.h)

FROM golang:1.25-bookworm AS builder

ENV DEBIAN_FRONTEND=noninteractive CGO_ENABLED=1 HOME=/opt

RUN apt-get update \
    && apt-get install -y --no-install-recommends build-essential ca-certificates curl \
        libasound2-dev libopus-dev libopusfile-dev libsox-dev libsodium-dev pkg-config \
    && rm -rf /var/lib/apt/lists/*

COPY libvosk /opt/vosk/libvosk
COPY wire-pod /opt/wire-pod
RUN cd /opt/wire-pod/chipper && go mod download

# GOPOD, pointed at this container's folders (gopod_paths.sh), then built with its overlay.
COPY GOPOD /opt/GOPOD
ARG WIREPOD_COMMIT=dc6ae0c
RUN find /opt/GOPOD /opt/wire-pod -name '*.sh' -exec sed -i 's/\r$//' {} + \
    && bash /opt/GOPOD/goverlord/gopod_paths.sh --apply --home /opt >/dev/null \
    && GOPOD_WIREPOD_DIR=/opt/wire-pod GOPOD_WIREPOD_COMMIT="${WIREPOD_COMMIT}" \
       GOPOD_VOSK_LIB=/opt/vosk/libvosk GOPOD_VOSK_INC=/opt/vosk/libvosk GOPOD_GO="$(command -v go)" \
       bash /opt/GOPOD/goverlord/wire_pod_overlay/build_with_overlay.sh /opt/wire-pod/chipper/chipper


FROM ubuntu:22.04

ENV DEBIAN_FRONTEND=noninteractive WIREPOD_DATA_DIR=/data LD_LIBRARY_PATH=/opt/vosk/libvosk HOME=/opt

RUN apt-get update \
    && apt-get install -y --no-install-recommends avahi-daemon avahi-utils bash ca-certificates curl ffmpeg git \
        iproute2 libasound2 libatomic1 libopus0 libopusfile0 libsodium23 libsox3 tzdata unzip wget \
    && rm -rf /var/lib/apt/lists/*

COPY --from=builder /opt/vosk/libvosk /opt/vosk/libvosk
COPY --from=builder /opt/wire-pod /opt/wire-pod
COPY --from=builder /opt/GOPOD /opt/GOPOD

RUN chmod +x /opt/wire-pod/setup.sh /opt/wire-pod/chipper/start.sh /opt/wire-pod/docker/entrypoint.sh

# GOPOD's "~/" files are root's home (/opt here, as HOME). The admin list (the addresses and devices
# that get the admin page) lives in the saved data, so a rebuild keeps it.
RUN sed -i "s#^root:\([^:]*\):0:0:\([^:]*\):/root:#root:\1:0:0:\2:/opt:#" /etc/passwd && grep -q "^root:.*:/opt:" /etc/passwd && ln -s /data/gopod_admin_addresses /opt/.gopod_admin_addresses

WORKDIR /opt/wire-pod
VOLUME ["/data"]
EXPOSE 80 443 8080 8084

ENTRYPOINT ["/opt/wire-pod/docker/entrypoint.sh"]
CMD ["/opt/wire-pod/chipper/start.sh"]
