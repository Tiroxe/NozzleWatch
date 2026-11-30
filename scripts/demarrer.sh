#!/bin/sh
# Lance Print Monitor en mode serveur (NAS, Raspberry Pi...) et le relance s'il s'arrête
# (après une mise à jour : déposer le nouveau binaire sous le nom « update » dans ce dossier). À appeler au démarrage, ex. Planificateur de tâches Synology :
#   sh /chemin/vers/demarrer.sh
cd "$(dirname "$0")"
BIN=./print-monitor
[ -x "$BIN" ] || BIN=$(ls ./print-monitor-linux-* 2>/dev/null | head -n1)
while true; do
  "$BIN" --serveur >> sortie.log 2>&1
  sleep 3
done
