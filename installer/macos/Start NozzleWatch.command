#!/bin/bash
# Double-clic : lance NozzleWatch et ouvre le tableau de bord. Fermer cette fenêtre arrête l'appli.
# Double-click: starts NozzleWatch and opens the dashboard. Closing this window stops the app.
cd "$(dirname "$0")" || exit 1
exec ./nozzlewatch --bureau
