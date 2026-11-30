# Print Monitor

Suivi en direct de toutes tes imprimantes **Bambu Lab** sur ton réseau local : avancement, temps restant, températures, bobines AMS, caméra, historique avec coût de revient, notifications et overlay pour OBS.

Un seul fichier, aucune dépendance, aucun compte : l'appli parle directement aux imprimantes (MQTT local), rien ne passe par le cloud.

![Tableau de bord](docs/tableau.png)

> 🇬🇧 *English summary at the bottom.*

## Fonctions

- **Tableau de bord multi-imprimantes** : état, progression, couche, temps restant et heure de fin, buse / plateau, filtres (en cours, en pause, terminées, problèmes).
- **AMS** : couleur, matière et quantité restante de chaque bobine, humidité et température.
- **Vue détaillée** : caméra en direct (X1, P2S, H2), courbe des températures, ventilateurs, vitesse, Wi-Fi, erreurs HMS.
- **Historique** : chaque impression avec durée, filaments, poids, résultat (modifiable), **coût d'électricité et de filament**, statistiques, export CSV/Excel.
- **Notifications** : bulle Windows près de l'horloge (fin, échec, pause, bientôt fini) et, au choix, sur le téléphone avec [ntfy](https://ntfy.sh).
- **Overlay OBS** pour les streams (source navigateur 600×160, ou fichier `live.js`).
- **Accès depuis le téléphone** protégé par code PIN, installable comme appli sur l'écran d'accueil.
- **Mode serveur** pour un NAS ou un Raspberry Pi (Linux, 24 h/24), le PC ne gardant que les notifications.
- **6 thèmes de couleurs**, chacun en clair et en sombre.
- **Mode démo** (15 imprimantes simulées) pour essayer sans imprimante.

| Historique et coûts | Vue détaillée | Téléphone |
|---|---|---|
| ![Historique](docs/historique.png) | ![Détail](docs/detail.png) | ![Mobile](docs/mobile.png) |

L'interface est en français.

## Installation (Windows)

1. Télécharge `PrintMonitor-windows.zip` dans les [Releases](../../releases) et décompresse-le dans un dossier à toi (par ex. `Documents\Print Monitor`). L'appli range ses données à côté de l'exe.
2. Lance **Print Monitor.exe**. Une icône apparaît près de l'horloge et le tableau de bord s'ouvre sur `http://127.0.0.1:8765`.
3. **Sur l'imprimante** : active le **mode LAN** et note le **code d'accès** (Réglages > Réseau). Sur les firmwares récents, il faut aussi activer le **mode développeur** pour que les applis locales puissent se connecter.
4. Dans l'appli : **+ Ajouter une imprimante**, puis saisis son adresse IP, son numéro de série et le code d'accès.

**Caméra (facultatif)** : télécharge [go2rtc](https://github.com/AlexxIT/go2rtc/releases) (`go2rtc_win64.zip`) et pose `go2rtc.exe` à côté de Print Monitor. La caméra fonctionne avec les modèles qui diffusent en RTSPS (X1, P2S, H2). Les P1 et A1 utilisent un autre format, qui n'est pas pris en charge pour l'instant.

**Mise à jour** : dépose le nouvel exe sous le nom `update.exe` dans le dossier de l'appli. Elle se remplace toute seule en quelques secondes, sans perdre tes réglages.

## Mode serveur (NAS, Raspberry Pi)

Sous Linux, l'appli démarre en mode serveur et écoute sur le port `8765` de toutes les interfaces.

```sh
mkdir -p ~/print-monitor && cd ~/print-monitor
# copie ici print-monitor-linux-arm64 (ou -amd64) et scripts/demarrer.sh
chmod +x print-monitor-linux-* demarrer.sh
sh demarrer.sh &
```

- **Synology** : Panneau de configuration > Planificateur de tâches > Créer > Tâche déclenchée > Démarrage, avec la commande `sh /volume1/<dossier>/demarrer.sh`.
- Ouvre `http://<ip-du-serveur>:8765`, puis **choisis tout de suite un code PIN** dans ⚙ Réglages.
- **Sur le PC** : dans `config.json`, ajoute `"nas": "http://<ip-du-serveur>:8765"`. Le PC passe alors en mode « notifications seulement » : il garde l'icône, les bulles et le fichier `live.js` pour OBS, mais ne se connecte plus aux imprimantes.
- **Hors de chez toi** : le plus simple et le plus sûr est [Tailscale](https://tailscale.com) sur le serveur et le téléphone. N'ouvre pas le port 8765 sur ta box.
- **Appli installable sur le téléphone** : le navigateur ne propose « Installer » qu'en **HTTPS**. Avec Tailscale, la commande `tailscale serve --bg 8765` sur le serveur donne une adresse `https://<machine>.<tailnet>.ts.net` avec un certificat valide. Sinon, « Ajouter à l'écran d'accueil » crée un simple raccourci.

## Overlay OBS

Ajoute une **source navigateur** de 600×160 avec l'adresse indiquée dans ⚙ Réglages, par exemple `http://127.0.0.1:8765/overlay?id=<id>&theme=dark`. Pour des overlays en fichiers locaux, l'appli écrit aussi `live.js` dans le dossier choisi dans les réglages.

## Sécurité et vie privée

- L'appli ne communique qu'avec tes imprimantes, sur ton réseau. Aucune télémétrie.
- Sous Windows, les codes d'accès sont chiffrés avec DPAPI : seul ton compte Windows, sur ce PC, peut les lire. **Sous Linux, ils sont stockés en clair** dans `config.json` : protège ce dossier.
- Par défaut, le tableau de bord n'écoute que sur `127.0.0.1`. L'accès téléphone (port `8766`) et le mode serveur sont protégés par code PIN, avec un cookie signé et une limite de tentatives.
- Ne publie jamais ton `config.json` : il est exclu par le `.gitignore`.

## Compiler

Avec Go 1.24 ou plus récent, sans aucune dépendance externe :

```sh
# Windows (icône et infos de version via rsrc_windows_amd64.syso)
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H=windowsgui" -o "Print Monitor.exe" .
# Linux / NAS
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o print-monitor-linux-arm64 .
```

Pour régénérer les ressources Windows après avoir modifié `icon.ico`, `app.manifest` ou `versioninfo.json` :
`go install github.com/josephspurrier/goversioninfo/cmd/goversioninfo@latest && goversioninfo -64 -o rsrc_windows_amd64.syso versioninfo.json`

Pousser un tag `v*` déclenche la compilation et la publication automatiques d'une release (`.github/workflows/release.yml`).

## Licence

[MIT](LICENSE). La caméra utilise [go2rtc](https://github.com/AlexxIT/go2rtc) (licence MIT), qui n'est pas inclus dans ce dépôt et se télécharge séparément.

Ce projet indépendant n'est ni affilié à Bambu Lab, ni approuvé par Bambu Lab. « Bambu Lab » est une marque de son propriétaire.

---

## English summary

**Print Monitor** is a single-binary, dependency-free dashboard for **Bambu Lab** printers on your LAN, using local MQTT with no cloud and no account. It shows:

- live progress, ETA, temperatures and AMS spools;
- the camera on X1, P2S and H2 (needs [go2rtc](https://github.com/AlexxIT/go2rtc));
- print history with electricity and filament cost, plus CSV export;
- Windows tray notifications, optional phone push via ntfy, and an OBS overlay;
- PIN-protected phone access and a Linux server mode for a NAS or Raspberry Pi.

The UI is in French. To get started:

1. Enable LAN mode on the printer, plus developer mode on recent firmware.
2. Run the binary and open `http://127.0.0.1:8765`.
3. Add the printer with its IP, serial number and access code.

It is MIT licensed and not affiliated with Bambu Lab.
