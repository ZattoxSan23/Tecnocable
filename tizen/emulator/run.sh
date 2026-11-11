#!/usr/bin/env bash
set -euo pipefail

project_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
container_name="tecnocable-tizen-emulator"
image_name="tecnocable-tizen-emulator:10.0"
sdk_dir="/home/tizen/sdk-final"
vm_name="Tecnocable-Samsung-TV"
auth_file="${XAUTHORITY:-$HOME/.Xauthority}"
runtime_dir="${XDG_RUNTIME_DIR:-/run/user/$(id -u)}"
pulse_dir="$runtime_dir/pulse"
pulse_socket="$pulse_dir/native"

if [[ ! -e /dev/kvm ]]; then
  echo "No se encontró /dev/kvm; activa la virtualización del equipo." >&2
  exit 1
fi
if [[ ! -f "$auth_file" ]]; then
  echo "No se encontró XAUTHORITY: $auth_file" >&2
  exit 1
fi
if [[ ! -S "$pulse_socket" ]]; then
  echo "No se encontró el servidor de audio en $pulse_socket; inicia PipeWire Pulse o PulseAudio." >&2
  exit 1
fi

if ! docker image inspect "$image_name" >/dev/null 2>&1; then
  docker build -t "$image_name" "$project_root/tizen/emulator"
fi

if docker inspect "$container_name" >/dev/null 2>&1; then
  container_image="$(docker inspect -f '{{.Image}}' "$container_name")"
  current_image="$(docker image inspect -f '{{.Id}}' "$image_name")"
  if [[ "$container_image" != "$current_image" ]] ||
     ! docker inspect -f '{{range .Mounts}}{{println .Destination}}{{end}}' "$container_name" | grep -Fxq "$pulse_dir"; then
    docker stop "$container_name" >/dev/null
    docker container rm "$container_name" >/dev/null
  fi
fi

if [[ "$(docker inspect -f '{{.State.Running}}' "$container_name" 2>/dev/null || true)" != true ]]; then
  docker container rm "$container_name" >/dev/null 2>&1 || true
  gpu_devices=()
  for render_node in /dev/dri/renderD*; do
    [[ -e "$render_node" ]] && gpu_devices+=(--device="$render_node")
  done
  docker run -d --name "$container_name" \
    --device=/dev/kvm "${gpu_devices[@]}" --network=host \
    -e "DISPLAY=${DISPLAY:-:0}" -e "XAUTHORITY=$auth_file" -e TERM=xterm \
    -e "XDG_RUNTIME_DIR=$runtime_dir" -e "PULSE_SERVER=unix:$pulse_socket" \
    -e "QEMU_AUDIO_DRV=alsa" \
    -v "$project_root:$project_root" \
    -v "$project_root/.tools/tizen-home:/home/tizen" \
    -v /tmp/.X11-unix:/tmp/.X11-unix \
    -v "$pulse_dir:$pulse_dir" \
    -v "$auth_file:$auth_file:ro" \
    "$image_name" sleep infinity >/dev/null
fi

if docker exec "$container_name" pgrep -f "sdk-final-data/emulator/vms/$vm_name/vm_launch.conf" >/dev/null 2>&1; then
  echo "El emulador $vm_name ya está encendido."
else
  docker exec "$container_name" "$sdk_dir/tools/emulator/bin/em-cli" launch -n "$vm_name"
fi

docker exec "$container_name" "$sdk_dir/tools/sdb" devices
