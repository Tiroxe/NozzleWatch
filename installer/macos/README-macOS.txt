NozzleWatch for macOS (beta)
============================

Beta: launch-tested automatically on macOS, not yet with a real printer. Feedback welcome.

1. Move this NozzleWatch folder where you want to keep it (for example in your home folder).
   Your settings and history are saved inside it.

2. macOS blocks apps downloaded from the internet that are not signed by Apple.
   Open Terminal and run this once (drag the folder into the window to type its path):

      xattr -dr com.apple.quarantine ~/NozzleWatch

3. Double-click "Start NozzleWatch.command".
   The dashboard opens in your browser at http://127.0.0.1:8765
   Keep the Terminal window open: closing it stops NozzleWatch.

Notes
- Camera: X1 / P2S / H2 (needs "LAN mode liveview" on the printer). P1 / A1 not supported yet.
- No menu bar icon: everything is in the browser. Notifications use macOS notifications.
- Access codes are stored in config.json in this folder (readable only by your user account).
- Free and open source, no support: https://github.com/Tiroxe/NozzleWatch


NozzleWatch pour macOS (beta)
=============================

Beta : testée au lancement automatiquement sur macOS, pas encore avec une vraie imprimante. Tes retours sont les bienvenus.

1. Place ce dossier NozzleWatch où tu veux le garder (par exemple dans ton dossier personnel).
   Tes réglages et ton historique sont enregistrés dedans.

2. macOS bloque les applis téléchargées qui ne sont pas signées par Apple.
   Ouvre le Terminal et lance une fois (glisse le dossier dans la fenêtre pour écrire son chemin) :

      xattr -dr com.apple.quarantine ~/NozzleWatch

3. Double-clique sur « Start NozzleWatch.command ».
   Le tableau de bord s'ouvre dans le navigateur : http://127.0.0.1:8765
   Laisse la fenêtre du Terminal ouverte : la fermer arrête NozzleWatch.
