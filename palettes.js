// Thèmes de couleurs, chacun en version sombre et claire. Partagé par le tableau de bord et l'Atelier.
(function () {
  var K = ["bg", "surface", "field", "line", "ink", "muted", "accent", "accentInk", "accentSoft", "gold", "goldSoft", "good", "goodSoft", "warn", "warnSoft", "bad", "stripe"];
  function p(a) { var o = {}; a.split(" ").forEach(function (v, i) { o[K[i]] = v; }); return o; }
  var P = {
    nuit: { name: "Bleu nuit", tag: "cuivre et doré",
      dark: p("#0d1628 #152240 #0f1a31 #2a3b5f #f6ecdc #b3a993 #e07a52 #1a0f08 #3a2722 #e3b25e #33301f #8cc49a #1d3528 #e8a764 #3a2b1a #f07a68 #d9cdb6"),
      light: p("#f6ecdc #fffaf0 #efe3cc #dccdb2 #13203a #6f6656 #c2582f #ffffff #f6dccd #a8741c #f3e5c4 #2f7d4a #dcefe1 #b8691f #f7e3cc #c2413a #13203a") },
    foret: { name: "Forêt", tag: "vert sapin et ambre",
      dark: p("#0f1a16 #17271f #11201a #2b4237 #eef0e4 #a7b09c #e39a4f #1a1006 #3a2c1c #c9b977 #2e2f1e #8fd1a0 #193326 #e8b55e #3a301a #ef7f6d #c9d3c0"),
      light: p("#eef1e8 #fbfcf7 #e2e8da #cdd6c3 #142019 #5f6b5c #b86a24 #ffffff #f3e0cc #7d7230 #ebe8cf #2c7a46 #d7ecdc #a8651a #f3e4c9 #b9423a #142019") },
    ardoise: { name: "Ardoise", tag: "graphite et turquoise",
      dark: p("#101317 #181d24 #12161c #2a323d #e9edf1 #9aa4b0 #2fbfab #04201c #15312e #e2c169 #2f2b1b #7fd39a #17302a #e9b25f #352b19 #f07c74 #c4ccd5"),
      light: p("#eef1f4 #ffffff #e3e8ed #d0d7df #141a21 #5e6874 #0f8f7e #ffffff #d3efea #9a7a1c #f1e8cc #237a49 #d8eedf #a8661a #f5e5cc #c03b35 #141a21") },
    prune: { name: "Prune", tag: "aubergine et rose poudré",
      dark: p("#18111d #231829 #1c1322 #3b2a44 #f5eaf0 #b7a3b3 #e98aa8 #2a0f19 #3d2230 #efc27f #35291e #96d2aa #1f3329 #f0b46a #3a2a1b #f2806f #dcc8d4"),
      light: p("#f7eef2 #fffafc #efe1e8 #e0cdd7 #2a1630 #765f72 #b8476d #ffffff #f4d9e3 #a06b1e #f4e6cc #2f7d4a #dcefe1 #b0641c #f6e3cc #c0393a #2a1630") },
    sable: { name: "Sable", tag: "expresso, miel et sauge",
      dark: p("#17130f #221c16 #1b1611 #3a3027 #f4ebdf #b2a593 #e5a54a #221505 #3a2d1a #9fc0b0 #22302b #9ccf95 #22311f #eba361 #3a2a19 #ee7d68 #d8ccbb"),
      light: p("#f5efe6 #fffcf6 #ece3d5 #ddd0bd #241a12 #74685a #b0731d #ffffff #f3e3c8 #4f7f6c #dbe9e2 #3a7a35 #dcedd8 #a9611c #f4e2cb #bb3f33 #241a12") },
    classique: { name: "Classique", tag: "bleu sobre",
      dark: p("#0f1115 #171a20 #1f232b #2a2f39 #e8eaed #8b93a1 #4f8cff #ffffff #1c2a45 #ffb020 #3a2f15 #34c759 #16301f #ffb020 #3a2f15 #ff5a5f #c9ced6"),
      light: p("#f4f5f7 #ffffff #f0f2f5 #e1e4ea #15181d #6b7280 #2563eb #ffffff #dbe6fd #d97706 #fbecd5 #16a34a #dcf3e4 #d97706 #fbecd5 #dc2626 #15181d") }
  };
  function vars(c, target) {
    return { "--bg": c.bg, "--sf": c.surface, "--sf2": c.field, "--bd": c.line, "--tx": c.ink, "--mu": c.muted, "--ac": c.accent, "--aci": c.accentInk,
      "--ok": c.good, "--wa": c.warn, "--er": c.bad, "--gd": c.gold };
  }
  window.PALETTES = P;
  window.applyPalette = function (name, mode, target, root) {
    var pal = P[name] || P.nuit, c = pal[mode === "light" ? "light" : "dark"], el = (root || document).documentElement, v = vars(c, target);
    Object.keys(v).forEach(function (k) { el.style.setProperty(k, v[k]); });
    el.style.colorScheme = mode === "light" ? "light" : "dark";
    el.dataset.palette = name; el.dataset.mode = mode === "light" ? "light" : "dark";
  };
})();
