// Traduction de l'interface (français → anglais).
// L'interface est écrite en français ; en anglais, ce script remplace les textes affichés à la volée
// (textes, placeholder, title, alert, confirm). Un texte absent du dictionnaire reste en français.
// UI translation (French → English): the UI is written in French and this script swaps displayed
// strings on the fly. To add or fix a translation, edit EN (exact strings) or RX (patterns).
(function () {
  "use strict";
  const EN = {
    // En-tête, onglets, filtres
    "Imprimantes": "Printers", "Historique": "History", "Réglages": "Settings", "Ajouter une imprimante": "Add a printer",
    "+ Ajouter une imprimante": "+ Add a printer", "Toutes": "All", "En cours": "Printing", "En pause": "Paused",
    "Terminées": "Finished", "Problèmes": "Problems", "Thème clair / sombre": "Light / dark theme",
    "Mode démo : 15 imprimantes simulées. Désactive-le dans les Réglages pour voir tes vraies imprimantes.":
      "Demo mode: 15 simulated printers. Turn it off in Settings to see your real printers.",
    // États
    "En sommeil": "Sleeping", "Hors ligne": "Offline", "Préparation": "Preparing", "Terminée": "Finished", "Échec": "Failed",
    "Au repos": "Idle", "En impression": "Printing", "Terminée ✓": "Finished ✓", "Surveillance désactivée": "Monitoring disabled",
    "Imprimante injoignable": "Printer unreachable", "plus de nouvelles de l'imprimante": "no news from the printer",
    // Cartes
    "Impression": "Print", "Reste": "Left", "Fin vers": "Done at", "Couche": "Layer", "Buse · plateau": "Nozzle · bed",
    "AMS": "AMS", "Bobine externe": "External spool", "Modifier": "Edit", "Afficher dans OBS": "Show in OBS", "Caméra": "Camera",
    "vide": "empty", "en cours": "in use",
    // Étapes de l'imprimante (envoyées par l'appli)
    "Nivellement du plateau": "Auto bed leveling", "Préchauffage du plateau": "Heatbed preheating", "Calibrage vibrations": "Vibration compensation",
    "Changement de filament": "Changing filament", "Pause": "Paused", "Filament épuisé": "Filament runout", "Chauffe de la buse": "Heating nozzle",
    "Calibrage extrusion": "Extrusion calibration", "Scan du plateau": "Scanning bed surface", "Inspection 1re couche": "First layer inspection",
    "Détection du plateau": "Identifying build plate", "Calibrage lidar": "Lidar calibration", "Mise à l'origine": "Homing",
    "Nettoyage de la buse": "Cleaning nozzle", "Pause utilisateur": "Paused by user", "Capot ouvert": "Front cover open",
    "Calibrage débit": "Flow calibration", "Température buse anormale": "Nozzle temperature malfunction",
    "Température plateau anormale": "Bed temperature malfunction", "Déchargement filament": "Unloading filament",
    "Chargement filament": "Loading filament", "Refroidissement chambre": "Cooling chamber",
    "Silencieux": "Silent", "Standard": "Standard", "Sport": "Sport", "Ludicrous": "Ludicrous",
    "Acier inox": "Stainless steel", "Acier trempé": "Hardened steel", "Laiton": "Brass",
    // Vide
    "Aucune imprimante": "No printer",
    "Ajoute ta première imprimante Bambu Lab (même réseau que ce PC), ou essaie le mode démo.":
      "Add your first Bambu Lab printer (same network as this PC), or try demo mode.",
    "Essayer le mode démo": "Try demo mode",
    // Historique
    "Tous les résultats": "All results", "Réussies": "Successful", "Échouées": "Failed", "Annulées": "Cancelled",
    "Réussie": "Success", "Échouée": "Failed", "Annulée": "Cancelled", "✓ Réussie": "✓ Success", "✗ Échouée": "✗ Failed",
    "⬇ Exporter (Excel)": "⬇ Export (Excel)", "Fin": "End", "Imprimante": "Printer", "Fichier": "File", "Durée": "Duration",
    "Filament": "Filament", "Coût de revient": "Cost", "Résultat": "Result", "Toutes les imprimantes": "All printers",
    "Pas encore d'historique": "No history yet",
    "Chaque impression terminée, échouée ou annulée s'ajoute ici automatiquement.": "Every finished, failed or cancelled print is added here automatically.",
    "impressions": "prints", "d'impression réussie": "of successful printing", "ce mois-ci": "this month",
    "de filament": "filament", "d'électricité": "electricity", "temps par matière": "time per material",
    "+ filament ?": "+ filament?", "Changer le résultat": "Change the result",
    "Durée estimée par Bambu Studio (importée de l'historique Bambu)": "Duration estimated by Bambu Studio (imported from the Bambu history)",
    "Estimée : l'appli n'a pas vu tout le déroulé de l'impression (lancée en cours de route ou fermée pendant l'impression)":
      "Estimated: the app did not see the whole print (started mid-print or closed during the print)",
    "relevé des bobines AMS (précision ±10 g par bobine)": "AMS spool readings (±10 g per spool)",
    "pièce du catalogue": "catalogue part", "saisi à la main": "entered by hand",
    // Modifier l'impression
    "Modifier l'impression": "Edit print", "Filament utilisé (grammes)": "Filament used (grams)", "Poids donné par Bambu Studio": "Weight given by Bambu Studio",
    "Le poids est indiqué par Bambu Studio après le découpage (« Filament »), ou dans l'historique de Bambu Handy.":
      "Bambu Studio shows the weight after slicing (\"Filament\"), as does the Bambu Handy history.",
    "Pas modifiable en mode démo.": "Not editable in demo mode.",
    // Vue détaillée
    "← Retour": "← Back", "★ OBS": "★ OBS", "Aucune impression en cours": "No print in progress", "Écoulé": "Elapsed",
    "Démarrée à": "Started at", "Vitesse": "Speed", "Températures · 30 dernières minutes": "Temperatures · last 30 minutes",
    "Buse": "Nozzle", "Plateau": "Bed", "Chambre": "Chamber", "Ventilateurs": "Fans", "Pièce (refroid.)": "Part cooling",
    "Auxiliaire": "Auxiliary", "Tête (heatbreak)": "Hotend (heatbreak)", "Filaments": "Filaments", "Emplacement vide": "Empty slot",
    "Quantité inconnue (bobine sans puce)": "Unknown amount (spool without RFID)", "Pas d'AMS détecté.": "No AMS detected.",
    "Machine": "Machine", "Modèle": "Model", "Éclairage": "Light", "Allumé": "On", "Éteint": "Off", "Wi-Fi": "Wi-Fi",
    "Adresse IP": "IP address", "N° de série": "Serial number", "Erreur": "Error", "Alertes HMS": "HMS alerts", "Aucune": "None",
    "Pas encore d'impression enregistrée.": "No print recorded yet.", "Pas de caméra en mode démo.": "No camera in demo mode.",
    "Caméra désactivée pour cette imprimante (Modifier → Caméra).": "Camera disabled for this printer (Edit → Camera).",
    "Disponible sur X1, P2S et H2.": "Available on X1, P2S and H2.",
    "Relais caméra absent : go2rtc.exe doit être à côté de l'appli.": "Camera relay missing: go2rtc.exe must be next to the app.",
    "La courbe se remplit au fil des minutes (1 point toutes les 10 s).": "The chart fills up over time (1 point every 10 s).",
    "━ buse": "━ nozzle", "━ plateau": "━ bed", "━ chambre": "━ chamber", "Historique de cette imprimante": "History of this printer",
    // Ajouter / modifier une imprimante
    "Modifier l'imprimante": "Edit printer", "Les infos se trouvent sur l'écran de l'imprimante.": "You will find this information on the printer's screen.",
    "Nom affiché": "Display name", "Autre": "Other", "Numéro de série": "Serial number", "Code d'accès LAN (8 caractères)": "LAN access code (8 characters)",
    "8 caractères": "8 characters", "Déjà enregistré (laisse vide)": "Already saved (leave empty)",
    "X1, P2S, H2 : active « Vue en direct LAN » (LAN Only Liveview) sur l'imprimante.": "X1, P2S, H2: turn on \"LAN Only Liveview\" on the printer.",
    "Surveillance active": "Monitoring on", "Décoche pour mettre une imprimante en sommeil sans la supprimer.": "Turn off to put a printer to sleep without deleting it.",
    "Où trouver ces infos :": "Where to find this:",
    "l'IP et le code d'accès sont dans les réglages réseau / Mode LAN de l'imprimante (il suffit d'ouvrir l'écran), le numéro de série dans Réglages → Appareil. Sur les firmwares récents, il peut falloir activer le mode développeur.":
      "the IP and access code are in the printer's network / LAN mode settings (just open the screen), the serial number in Settings → Device. Recent firmware may require developer mode.",
    "Supprimer": "Delete", "Annuler": "Cancel", "Enregistrer": "Save", "Fermer": "Close", "Supprimer cette imprimante ?": "Delete this printer?",
    "Nom, IP et numéro de série sont obligatoires.": "Name, IP and serial number are required.",
    "Le code d'accès est obligatoire pour une nouvelle imprimante.": "The access code is required for a new printer.",
    // Caméra
    "Flux en direct depuis l'imprimante (réseau local).": "Live stream from the printer (local network).",
    "Dans OBS : source « Source média », décoche « Fichier local », entrée :": "In OBS: \"Media Source\", untick \"Local File\", input:",
    "Ou source navigateur :": "Or browser source:",
    "Écran noir ? Vérifie que « Vue en direct LAN » est activée sur l'imprimante. Bambu Studio ou Handy ouverts en même temps sur la caméra peuvent la bloquer.":
      "Black screen? Check that \"LAN Only Liveview\" is on. Bambu Studio or Handy watching the camera at the same time can block it.",
    // Réglages
    "Couleurs": "Colours", "Thème sombre": "Dark theme", "Sinon thème clair. Chaque couleur existe dans les deux.": "Otherwise light theme. Each colour scheme comes in both.",
    "Démarrer avec Windows": "Start with Windows", "L'appli se lance en arrière-plan, près de l'horloge.": "The app starts in the background, next to the clock.",
    "Mode démo": "Demo mode", "15 imprimantes simulées, pour tester ou présenter l'appli.": "15 simulated printers, to test or show the app.",
    "Langue": "Language", "Langue · Language": "Language", "Automatique": "Automatic",
    "Coûts (pour l'historique)": "Costs (for the history)", "Consommation (W)": "Power draw (W)", "Électricité (€/kWh)": "Electricity (€/kWh)",
    "Filament (€/kg)": "Filament (€/kg)", "ex. 150": "e.g. 150", "ex. 0,25": "e.g. 0.25", "ex. 20": "e.g. 20",
    "Laisse vide pour ne pas afficher les coûts. Une P1/P2S consomme en moyenne 100 à 200 W en impression PLA.":
      "Leave empty to hide costs. A P1/P2S draws about 100 to 200 W on average when printing PLA.",
    "Notifications sur téléphone (appli gratuite « ntfy »)": "Phone notifications (free \"ntfy\" app)",
    "Sujet secret, ex. imprimantes-x7k2q9": "Secret topic, e.g. printers-x7k2q9", "Générer": "Generate", "Tester": "Test",
    "Installe ntfy sur ton téléphone, touche « + » et abonne-toi au même sujet. Tu recevras fin d'impression, échec et pause. Choisis un sujet difficile à deviner : n'importe qui le connaissant peut lire les messages.":
      "Install ntfy on your phone, tap \"+\" and subscribe to the same topic. You will get finished, failed and paused alerts. Pick a hard-to-guess topic: anyone who knows it can read the messages.",
    "Test envoyé : regarde ton téléphone.": "Test sent: check your phone.",
    "Imprimante affichée dans OBS": "Printer shown in OBS", "Overlay OBS (source navigateur, 600×160)": "OBS overlay (browser source, 600×160)",
    "Dossier du fichier live.js (overlays personnalisés)": "live.js folder (custom overlays)",
    "Aucun dossier overlays trouvé : fichier non écrit.": "No overlays folder found: file not written.",
    "Journal": "Log", "↻ Tout reconnecter": "↻ Reconnect all",
    "Accès depuis le téléphone": "Phone access", "Imprimantes et caméra depuis ton téléphone, protégés par un code PIN.": "Printers and camera from your phone, protected by a PIN.",
    "Code PIN (4 à 12 chiffres)": "PIN (4 to 12 digits)", "Code PIN d'accès (4 à 12 chiffres)": "Access PIN (4 to 12 digits)",
    "Choisis un code": "Choose a code", "Déjà choisi (laisse vide pour le garder)": "Already set (leave empty to keep it)", "Enregistrer le code": "Save PIN",
    "Adresses à ouvrir sur le téléphone": "Addresses to open on the phone", "Aucune adresse réseau trouvée.": "No network address found.",
    "Au premier lancement, Windows demande d'autoriser l'appli sur le réseau : coche": "On first launch, Windows asks to allow the app on the network: tick",
    "Réseaux privés": "Private networks", "et": "and", "Réseaux publics": "Public networks",
    "(pour Tailscale). Hors de chez toi : installe Tailscale (gratuit) sur ce PC et sur ton téléphone, avec le même compte, puis ouvre l'adresse « Partout ». Le PC doit rester allumé.":
      "(for Tailscale). Away from home: install Tailscale (free) on this PC and your phone with the same account, then open the \"Anywhere\" address. The PC must stay on.",
    "L'appli tourne sur un serveur (NAS). Ce code est demandé sur chaque appareil (PC, téléphone). Les overlays OBS restent accessibles sans code.":
      "The app runs on a server (NAS). Every device (PC, phone) asks for this code. OBS overlays stay reachable without it.",
    "Choisis d'abord un code PIN.": "Choose a PIN first.", "Code PIN enregistré.": "PIN saved.",
    "Code PIN enregistré. Il te sera demandé à la prochaine ouverture.": "PIN saved. You will be asked for it next time.",
    "Le code PIN doit faire 4 à 12 chiffres.": "The PIN must be 4 to 12 digits.",
    "Sécurité : choisis un code PIN dans ⚙ Réglages. Tant qu'il n'y en a pas, tout appareil de ton réseau peut ouvrir l'appli.":
      "Security: choose a PIN in ⚙ Settings. Until you do, any device on your network can open the app.",
    // Thèmes de couleurs
    "Bleu nuit": "Midnight", "cuivre et doré": "copper and gold", "Forêt": "Forest", "vert sapin et ambre": "fir green and amber",
    "Ardoise": "Slate", "graphite et turquoise": "graphite and turquoise", "Prune": "Plum", "aubergine et rose poudré": "aubergine and dusty pink",
    "Sable": "Sand", "expresso, miel et sauge": "espresso, honey and sage", "Classique": "Classic", "bleu sobre": "plain blue",
    // Erreurs
    "données invalides": "invalid data", "refusé": "forbidden", "impression introuvable": "print not found", "poids invalide": "invalid weight",
    "indique d'abord un sujet": "enter a topic first", "imprimantes": "printers", "par": "by",
  };
  // Motifs (textes avec des nombres ou des noms)
  const RX = [
    [/^(\d+) % restant$/, "$1 % left"],
    [/^1 impressions$/, "1 print"], [/^(\d+) impressions$/, "$1 prints"],
    [/^(\d+) % réussies$/, "$1 % successful"],
    [/^réussies \((\d+)\)$/, "successful ($1)"],
    [/^poids connu : (.+) impr\.$/, "weight known: $1 prints"],
    [/^dont (.+) ce mois-ci$/, "incl. $1 this month"],
    [/^(.+) d'électricité$/, "$1 electricity"],
    [/^fil\. ([^·]+)$/, "fil. $1"],
    [/^élec\. ([^·]+)$/, "elec. $1"],
    [/^💧 humidité (.+)$/, "💧 humidity $1"],
    [/^Au repos · buse (.+)$/, "Idle · nozzle $1"],
    [/^Caméra · (.+)$/, "Camera · $1"],
    [/^Actuellement : (.+)\.$/, (m, a) => "Currently: " + tr(a) + "."],
    [/^Écrit dans : (.+)$/, "Written to: $1"],
    [/^Partout \(Tailscale\) : (.+)$/, "Anywhere (Tailscale): $1"],
    [/^À la maison \(Wi-Fi\) : (.+)$/, "At home (Wi-Fi): $1"],
    [/^Échec : (.+)$/, (m, a) => "Failed: " + tr(a)],
    [/^Filament (.+) \+ électricité (.+)$/, (m, a, b) => "Filament " + (a === "inconnu" ? "unknown" : a) + " + electricity " + b],
    [/^Calcul : durée × (.+) W × (.+) €\/kWh \(réglage « Coûts »\)\. Les impressions ratées comptent aussi\.$/,
      "Duration × $1 W × $2 €/kWh (\"Costs\" setting). Failed prints count too."],
    [/^Filament à (.+) €\/kg, ton prix d'achat \(réglage « Coûts »\)\. Poids connu pour (\d+) impression\(s\) sur (\d+)\.$/,
      "Filament at $1 €/kg, your purchase price (\"Costs\" setting). Weight known for $2 of $3 prints."],
    [/^connexion refusée \(code (\d+)\) : vérifie le code d'accès$/, "connection refused (code $1): check the access code"],
  ];
  let lang = (document.documentElement.lang || "fr").slice(0, 2) === "en" ? "en" : "fr";
  const one = t => {
    if (Object.prototype.hasOwnProperty.call(EN, t)) return EN[t];
    for (const [re, rep] of RX) if (re.test(t)) return t.replace(re, rep);
    return null;
  };
  function tr(s) {
    if (lang !== "en" || s == null) return s;
    const t = String(s).trim();
    if (!t || !/[A-Za-zÀ-ÿ]/.test(t)) return s;
    let v = one(t);
    if (v == null && / ✎$/.test(t)) { const b = tr(t.slice(0, -2)); if (b !== t.slice(0, -2)) v = b + " ✎"; }
    if (v == null && t.includes(" · ")) { // morceaux séparés par « · »
      const parts = t.split(" · "), out = parts.map(p => { const x = one(p) ?? (/ ✎$/.test(p) ? (one(p.slice(0, -2)) ?? p.slice(0, -2)) + " ✎" : null); return x ?? p; });
      if (out.some((x, i) => x !== parts[i])) v = out.join(" · ");
    }
    if (v == null) { const m = t.match(/^([^A-Za-zÀ-ÿ0-9]+\s)(.+)$/); if (m) { const b = tr(m[2]); if (b !== m[2]) v = m[1] + b; } }
    return v == null ? s : String(s).replace(t, v);
  }
  const ATTR = ["placeholder", "title"];
  function walk(root) {
    if (lang !== "en" || !root) return;
    if (root.nodeType === 3) { const v = tr(root.nodeValue); if (v !== root.nodeValue) root.nodeValue = v; return; }
    if (root.nodeType !== 1 || root.tagName === "SCRIPT" || root.tagName === "STYLE") return;
    for (const a of ATTR) if (root.hasAttribute(a)) { const o = root.getAttribute(a), v = tr(o); if (v !== o) root.setAttribute(a, v); }
    for (const c of root.childNodes) walk(c);
  }
  const obs = new MutationObserver(ms => { for (const m of ms) {
    if (m.type === "characterData") walk(m.target);
    else if (m.type === "attributes") walk(m.target);
    else m.addedNodes.forEach(walk);
  } });
  function start() {
    walk(document.body); if (document.title) document.title = tr(document.title);
    obs.observe(document.body, { subtree: true, childList: true, characterData: true, attributes: true, attributeFilter: ATTR });
  }
  const _alert = window.alert.bind(window), _confirm = window.confirm.bind(window);
  window.alert = m => _alert(tr(m));
  window.confirm = m => _confirm(tr(m));
  window.t = tr;
  window.pmLang = () => lang;
  window.pmLocale = () => (lang === "en" ? "en-GB" : "fr-FR");
  window.setPmLang = l => {
    l = l === "en" ? "en" : "fr"; if (l === lang) return;
    lang = l; document.documentElement.lang = l;
    if (l === "fr") location.reload(); else walk(document.body);
  };
  if (document.body) start(); else document.addEventListener("DOMContentLoaded", start);
})();
