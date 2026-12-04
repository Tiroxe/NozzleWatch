# NozzleWatch

**Tableau de bord local pour imprimantes Bambu Lab** · *Local dashboard for Bambu Lab printers*

Suivi en direct de toutes tes imprimantes **Bambu Lab** sur ton réseau local : avancement, temps restant, températures, bobines AMS, caméra, historique avec coût de revient, notifications et overlay pour OBS.

Un seul fichier, aucune dépendance, aucun compte : l'appli parle directement aux imprimantes (MQTT local), rien ne passe par le cloud.

Créé par **[Le Petit Print](https://www.instagram.com/le.petit.print/)** · Instagram **@le.petit.print**

![Tableau de bord](docs/tableau.png)

> 🇬🇧🇩🇪🇪🇸 *The app is available in English, French, German and Spanish. English summary at the bottom.*

## Fonctions

- **Tableau de bord multi-imprimantes** : état, progression, couche, temps restant et heure de fin, buse / plateau, filtres (en cours, en pause, terminées, problèmes).
- **AMS** : couleur, matière et quantité restante de chaque bobine, humidité et température.
- **Vue détaillée** : caméra en direct (X1, P2S, H2) avec zoom, bouton pour allumer ou éteindre la lumière de l'imprimante, courbe des températures, ventilateurs, vitesse, Wi-Fi, erreurs HMS.
- **Recherche automatique** des imprimantes sur le réseau : IP, numéro de série et modèle se remplissent tout seuls. Le code d'accès reste à saisir, et il est vérifié auprès de l'imprimante à l'enregistrement.
- **Historique** : chaque impression avec durée, filaments, poids, résultat (modifiable), **coût d'électricité et de filament**, statistiques, export CSV/Excel.
- **Notifications** : bulle Windows près de l'horloge (fin, échec, pause, bientôt fini) et, au choix, sur le téléphone avec [ntfy](https://ntfy.sh).
- **Overlay OBS** pour les streams, réglable depuis l'appli (imprimante, thème clair ou sombre, caméra, infos affichées) avec aperçu en direct, et bouton **REC** pour choisir les imprimantes à afficher. Aussi en fichier `live.js`.
- **Accès depuis le téléphone** protégé par code PIN, installable comme appli sur l'écran d'accueil.
- **Mode serveur** pour un NAS ou un Raspberry Pi (Linux, 24 h/24), le PC ne gardant que les notifications.
- **6 thèmes de couleurs**, chacun en clair et en sombre.
- **Mode démo** (15 imprimantes simulées) pour essayer sans imprimante.
- **Français, anglais, allemand et espagnol** : langue de Windows par défaut, modifiable dans les réglages.

| Historique et coûts | Vue détaillée | Téléphone |
|---|---|---|
| ![Historique](docs/historique.png) | ![Détail](docs/detail.png) | ![Mobile](docs/mobile.png) |

## Installation (Windows)

1. Télécharge **`NozzleWatch-Setup.exe`** dans les [Releases](../../releases) et lance-le. L'installation se fait dans ton dossier utilisateur, sans droits administrateur. Elle crée les raccourcis (bureau, menu Démarrer), peut lancer l'appli avec Windows et ajoute une désinstallation propre. La caméra (go2rtc) est intégrée à l'appli : rien à installer en plus.
   *Version portable :* `NozzleWatch-windows.zip`, à décompresser dans un dossier à toi (l'appli range ses données à côté de l'exe).
2. Une icône apparaît près de l'horloge et le tableau de bord s'ouvre sur `http://127.0.0.1:8765`.
   *Windows affiche « Windows a protégé votre ordinateur » ?* L'appli n'est pas signée (un certificat coûte plusieurs centaines d'euros par an). Clique sur **Informations complémentaires**, puis **Exécuter quand même**. Le code source est ici : tu peux vérifier ce qu'il fait, ou compiler l'appli toi-même.
3. **Sur l'imprimante** : active le **mode LAN** et note le **code d'accès** (sur la P2S : Paramètres → LAN uniquement → Code d'accès ; le chemin peut varier selon le modèle). Sur les firmwares récents, il faut aussi activer le **mode développeur** pour que les applis locales puissent se connecter.
4. Dans l'appli : **+ Ajouter une imprimante**. La recherche sur le réseau trouve l'imprimante : clique sur **Choisir**, puis saisis le code d'accès. Si l'imprimante n'apparaît pas, saisis son adresse IP et son numéro de série à la main.

**Caméra** : sous Windows, go2rtc est intégré à `NozzleWatch.exe` (installateur et zip). Si tu compiles toi-même, télécharge [go2rtc](https://github.com/AlexxIT/go2rtc/releases) (`go2rtc_win64.zip`) : soit tu poses `go2rtc.exe` à côté de NozzleWatch, soit tu l'intègres (voir « Compiler »). Active aussi « Vue en direct LAN » (LAN Only Liveview) sur l'imprimante. La caméra fonctionne avec les modèles qui diffusent en RTSPS (X1, P2S, H2). Les P1 et A1 utilisent un autre format, qui n'est pas pris en charge pour l'instant.

**Mise à jour** : dépose le nouvel exe sous le nom `update.exe` dans le dossier de l'appli. Elle se remplace toute seule en quelques secondes, sans perdre tes réglages.

## Installation (macOS, beta)

> **Beta :** la version Mac est compilée et testée au lancement automatiquement sur macOS, mais pas encore avec une vraie imprimante. Tes retours sont les bienvenus, surtout sur la caméra et les notifications.

1. Télécharge **`NozzleWatch-macOS-AppleSilicon.zip`** (Mac M1, M2, M3…) ou **`NozzleWatch-macOS-Intel.zip`** dans les [Releases](../../releases), puis décompresse-le. Place le dossier `NozzleWatch` où tu veux le garder : tes réglages et ton historique sont enregistrés dedans. La caméra (go2rtc) est incluse.
2. L'appli n'est pas signée par Apple, donc macOS la bloque. Ouvre le Terminal et lance une fois (en adaptant le chemin du dossier) :
   `xattr -dr com.apple.quarantine ~/NozzleWatch`
3. Double-clique sur **`Start NozzleWatch.command`**. Le tableau de bord s'ouvre dans le navigateur. Laisse la fenêtre du Terminal ouverte : la fermer arrête l'appli.

Il n'y a pas d'icône dans la barre des menus : tout se passe dans le navigateur, et les alertes utilisent les notifications de macOS.

## Mode serveur (NAS, Raspberry Pi)

Sous Linux, l'appli démarre en mode serveur et écoute sur le port `8765` de toutes les interfaces.

```sh
mkdir -p ~/nozzlewatch && cd ~/nozzlewatch
# copie ici nozzlewatch-linux-arm64 (ou -amd64) et scripts/demarrer.sh
chmod +x nozzlewatch-linux-* demarrer.sh
sh demarrer.sh &
```

- **Synology** : Panneau de configuration > Planificateur de tâches > Créer > Tâche déclenchée > Démarrage, avec la commande `sh /volume1/<dossier>/demarrer.sh`.
- Ouvre `http://<ip-du-serveur>:8765`, puis **choisis tout de suite un code PIN** dans ⚙ Réglages.
- **Sur le PC** : dans `config.json`, ajoute `"nas": "http://<ip-du-serveur>:8765"`. Le PC passe alors en mode « notifications seulement » : il garde l'icône, les bulles et le fichier `live.js` pour OBS, mais ne se connecte plus aux imprimantes.
- **Hors de chez toi** : le plus simple et le plus sûr est [Tailscale](https://tailscale.com) sur le serveur et le téléphone. N'ouvre pas le port 8765 sur ta box.
- **Appli installable sur le téléphone** : le navigateur ne propose « Installer » qu'en **HTTPS**. Avec Tailscale, la commande `tailscale serve --bg 8765` sur le serveur donne une adresse `https://<machine>.<tailnet>.ts.net` avec un certificat valide. Sinon, « Ajouter à l'écran d'accueil » crée un simple raccourci.

## Overlay OBS

![Overlay OBS](docs/obs.png)

Dans la vue détaillée d'une imprimante, le bouton **Overlay OBS** ouvre une fenêtre de réglage : imprimante affichée, thème, caméra, températures, couche et temps restant, avec un aperçu en direct. Copie le lien et colle-le dans une **source navigateur** d'OBS (largeur ≈ 620, hauteur ≈ 200, ou ≈ 520 avec la caméra). L'encart apparaît quand une impression démarre et disparaît au repos. Le bouton **REC** (sur les cartes et dans la vue détaillée) choisit les imprimantes affichées ; il clignote pendant une impression en direct.

L'adresse ressemble à `http://127.0.0.1:8765/overlay?id=<id>&theme=dark`. Ajoute `&lang=en` ou `&lang=fr` pour forcer la langue de l'overlay. Pour des overlays en fichiers locaux, l'appli écrit aussi `live.js` dans le dossier choisi dans les réglages : il définit `window.NOZZLEWATCH_LIVE` avec l'état de l'imprimante.

## Sécurité et vie privée

- L'appli ne communique qu'avec tes imprimantes, sur ton réseau. Aucune télémétrie.
- Sous Windows, les codes d'accès sont chiffrés avec DPAPI : seul ton compte Windows, sur ce PC, peut les lire. **Sous Linux et macOS, ils sont stockés en clair** dans `config.json` (lisible seulement par ton compte) : protège ce dossier.
- Par défaut, le tableau de bord n'écoute que sur `127.0.0.1`. L'accès téléphone (port `8766`) et le mode serveur sont protégés par code PIN, avec un cookie signé et une limite de tentatives.
- Ne publie jamais ton `config.json` : il est exclu par le `.gitignore`.

## Compiler

Avec Go 1.24 ou plus récent, sans aucune dépendance externe :

```sh
# Windows (icône et infos de version via rsrc_windows_amd64.syso)
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H=windowsgui" -o "NozzleWatch.exe" .
# Windows avec go2rtc intégré : copie go2rtc.exe en camera_bin/go2rtc, puis
GOOS=windows GOARCH=amd64 go build -tags embedcam -trimpath -ldflags "-s -w -H=windowsgui" -o "NozzleWatch.exe" .
# Linux / NAS
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o nozzlewatch-linux-arm64 .
# macOS (Apple Silicon ; GOARCH=amd64 pour Intel)
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o nozzlewatch .
```

Pour régénérer les ressources Windows après avoir modifié `icon.ico`, `app.manifest` ou `versioninfo.json` :
`go install github.com/josephspurrier/goversioninfo/cmd/goversioninfo@latest && goversioninfo -64 -o rsrc_windows_amd64.syso versioninfo.json`

Publier une release sur GitHub (onglet Releases) déclenche la compilation automatique : l'exe Windows, les versions Mac et les binaires Linux sont ajoutés à la release (`.github/workflows/release.yml`).

## Traductions

L'interface est écrite en français. Les autres langues sont dans `i18n.js` (interface) et `i18n_tr.go` (notifications, menu de l'icône). L'allemand et l'espagnol n'ont pas encore été relus par des locuteurs natifs : les corrections sont les bienvenues. Pour ajouter une langue, il suffit d'ajouter son dictionnaire dans ces deux fichiers et une entrée dans le menu Langue.

## Support

Projet personnel, partagé **gratuitement et sans support**. Les signalements de bugs (Issues) sont les bienvenus, mais il n'y a aucune garantie de réponse ni de correction. Tu peux corriger le problème toi-même et proposer ta modification (Pull Request).

## Licence et crédit

Licence [Apache 2.0](LICENSE) : tu peux utiliser, modifier et redistribuer ce projet librement, y compris dans un projet commercial.

**Une seule condition importante :** toute copie ou version modifiée que tu distribues doit garder le fichier [NOTICE](NOTICE), qui crédite **Le Petit Print (@le.petit.print)**. Tu dois aussi garder la licence et signaler les fichiers que tu as modifiés. Si tu reprends le projet, merci de le mentionner de façon visible, par exemple « basé sur NozzleWatch de Le Petit Print · instagram.com/le.petit.print ».

La caméra utilise [go2rtc](https://github.com/AlexxIT/go2rtc) (licence MIT). Il n'est pas dans ce dépôt, mais il est ajouté, avec sa licence, à l'installateur et au zip au moment de la compilation.

Ce projet indépendant n'est ni affilié à Bambu Lab, ni approuvé par Bambu Lab. « Bambu Lab » est une marque de son propriétaire.

---

## English summary

![Dashboard](docs/dashboard-en.png)

**NozzleWatch** by **[Le Petit Print](https://www.instagram.com/le.petit.print/)** (@le.petit.print) is a single-binary, dependency-free dashboard for **Bambu Lab** printers on your LAN, using local MQTT with no cloud and no account. It shows:

- live progress, ETA, temperatures and AMS spools;
- the camera on X1, P2S and H2 with zoom ([go2rtc](https://github.com/AlexxIT/go2rtc) built into the Windows app), and a button for the printer light;
- automatic printer discovery on the network (IP, serial and model filled in; the access code is checked when you save);
- print history with electricity and filament cost, plus CSV export;
- Windows tray notifications, optional phone push via ntfy, and a configurable OBS overlay with live preview and a REC button per printer;
- PIN-protected phone access and a Linux server mode for a NAS or Raspberry Pi;
- a macOS version (Apple Silicon and Intel, **beta**: launch-tested automatically, not yet with a real printer) that runs in the browser.

The UI is available in English, French, German and Spanish; it follows the Windows language by default and can be changed in Settings. German and Spanish were not reviewed by native speakers yet: corrections are very welcome (edit `i18n.js` and `i18n_tr.go`). To get started:

1. Enable LAN mode on the printer, plus developer mode on recent firmware.
2. Run `NozzleWatch-Setup.exe` from the Releases (no admin rights needed, camera relay included), or the portable zip. The app is not code-signed: if SmartScreen warns you, click *More info → Run anyway*.
   On a Mac, unzip `NozzleWatch-macOS-AppleSilicon.zip` (or `-Intel`), run `xattr -dr com.apple.quarantine ~/NozzleWatch` once in Terminal (the app is not signed by Apple), then double-click `Start NozzleWatch.command`. See `README-macOS.txt` in the zip.
3. Click **+ Add a printer**: the network search finds it, click **Choose** and type the access code (on a P2S: Settings → LAN only → Access code). You can still enter the IP and serial number by hand.

It is free and comes with no support: issues are welcome, but replies and fixes are not guaranteed.

It is licensed under Apache 2.0. You may use, modify and redistribute it, commercially too, as long as you keep the [NOTICE](NOTICE) file crediting **Le Petit Print (@le.petit.print)**, keep the license, and mark the files you changed. A visible "based on NozzleWatch by Le Petit Print" is appreciated.

It is not affiliated with Bambu Lab.
