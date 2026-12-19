#!/usr/bin/env bash

WALLPAPER_DIR="$HOME/wallpapers/used"
CURRENT_WALL=$(awww query | grep --max-count=1 -o "/.*")
WALLPAPER=$(find "$WALLPAPER_DIR" -type f ! -wholename "$CURRENT_WALL" | shuf -n 1)


awww img "$WALLPAPER" \
    --transition-type grow \
    --transition-pos 0.8,0.3 \
    --transition-fps 240 \
    --transition-duration 2 \
    # --filter Nearest

# NOTE: wpg includes wal generation
# wpg -s "$WALLPAPER"

# INFO : IMAGINE MAN CHECKT OB IN DER HYPRLAND ENV DER GO/BIN PATH DRINNE IST NOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOOORRRRRRRRRRRRRRRRRR
echo "KILLING ALL INSTANCES OF OKWALL->"
killall okwall
echo "RUNNING OKWALL->"
$HOME/go/bin/okwall -ok $WALLPAPER

# prep colors for hyprland usage, is probably broken by now
sed -i -e 's/^/$/' ~/.cache/wal/colors-oomox
cp ~/.cache/wal/colors-oomox ~/.config/hypr/colors.conf
