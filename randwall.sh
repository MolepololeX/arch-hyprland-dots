#!/usr/bin/env bash

WALLPAPER_DIR=$1

if [[ -d "$WALLPAPER_DIR" ]]; then

    CURRENT_WALL=$(awww query | grep --max-count=1 -o "/.*")
    # WALLPAPER=$(find "$WALLPAPER_DIR" -type f ! -wholename "$CURRENT_WALL" | shuf -n 1)
    WALLPAPER=$(find "$WALLPAPER_DIR" -type f ! -wholename "$CURRENT_WALL" -exec file --mime-type {} \+ | awk -F: '{if ($2 ~/image\//) print $1}' | shuf -n 1)
    echo "WALLPAPER: $WALLPAPER"
    if [[ ! -f "$WALLPAPER" ]]; then
        echo "no wallpaper found in given directory"
        exit 1
    fi

else 

    if [[ -f "$WALLPAPER_DIR" ]]; then
        WALLPAPER=$WALLPAPER_DIR
    else
        echo "given directory or file not found"
        exit 1
    fi

fi

# awww img "$WALLPAPER" \
#     --transition-type grow \
#     --transition-pos 0.8,0.3 \
#     --transition-fps 240 \
#     --transition-duration 0.2 \
#     # --filter Nearest

awww img "$WALLPAPER" \
    --transition-type wipe \
    --transition-angle 30 \
    --transition-fps 240 \
    --transition-duration 0.5 \
#     # --filter Nearest

# NOTE: wpg includes wal generation
# wpg -s "$WALLPAPER"

# INFO : IMAGINE MAN CHECKT OB IN DER HYPRLAND ENV DER GO/BIN PATH DRINNE IST NOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOORRRRRRRRRRRRRRRRRR
echo "KILLING ALL INSTANCES OF OKWALL->"
killall okwall
echo "RUNNING OKWALL->"
$HOME/go/bin/okwall -ok "$WALLPAPER"

# prep colors for hyprland usage, is probably broken by now
# sed -i -e 's/^/$/' ~/.cache/wal/colors-oomox
# cp ~/.cache/wal/colors-oomox ~/.config/hypr/colors.conf
