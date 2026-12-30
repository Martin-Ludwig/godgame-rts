#!/bin/bash
# Entry in the menu "Ports" of the RG 35. Lies in /roms/ports beside the folder godgame.

# PortMaster knows the buttons of the device and describes them for SDL.
for controlfolder in /roms/ports/PortMaster /opt/system/Tools/PortMaster /opt/tools/PortMaster "$HOME/.local/share/PortMaster"; do
  if [ -f "$controlfolder/control.txt" ]; then
    source "$controlfolder/control.txt"
    get_controls
    export SDL_GAMECONTROLLERCONFIG="$sdl_controllerconfig"
    break
  fi
done

# The saved game lies outside of the folder, so replacing the folder never deletes it.
export HOME="${HOME:-/storage}"

cd "$(dirname "$(readlink -f "$0")")/godgame" || exit 1
chmod +x ./godgame
./godgame > log.txt 2>&1

printf "\033c" > /dev/tty1
