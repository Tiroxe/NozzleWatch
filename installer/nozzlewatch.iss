; Installateur Windows de NozzleWatch (Inno Setup 6) · compilé par .github/workflows/release.yml
; Windows installer for NozzleWatch (Inno Setup 6) · built by .github/workflows/release.yml
;
; Installation par utilisateur dans %LOCALAPPDATA%\Programs\NozzleWatch : l'appli range ses
; réglages et son historique à côté de l'exe, il lui faut donc un dossier où elle peut écrire
; (pas Program Files), et aucun droit administrateur n'est demandé.

#ifndef AppVersion
  #define AppVersion "1.0.0"
#endif

[Setup]
AppId={{7B6C2E4A-9F1D-4C8B-A5E3-2D4F6A8B0C1E}
AppName=NozzleWatch
AppVersion={#AppVersion}
AppVerName=NozzleWatch {#AppVersion}
AppPublisher=Le Petit Print
AppPublisherURL=https://github.com/Tiroxe/NozzleWatch
AppSupportURL=https://github.com/Tiroxe/NozzleWatch/issues
AppUpdatesURL=https://github.com/Tiroxe/NozzleWatch/releases
AppCopyright=© 2026 Tiroxe - Le Petit Print (@le.petit.print)
DefaultDirName={localappdata}\Programs\NozzleWatch
DefaultGroupName=NozzleWatch
DisableProgramGroupPage=yes
PrivilegesRequired=lowest
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
OutputDir=..\dist
OutputBaseFilename=NozzleWatch-Setup
SetupIconFile=..\icon.ico
UninstallDisplayIcon={app}\NozzleWatch.exe
UninstallDisplayName=NozzleWatch
Compression=lzma2/max
SolidCompression=yes
WizardStyle=modern
CloseApplications=force
RestartApplications=no

[Languages]
Name: "fr"; MessagesFile: "compiler:Languages\French.isl"; InfoBeforeFile: "info_fr.txt"
Name: "en"; MessagesFile: "compiler:Default.isl"; InfoBeforeFile: "info_en.txt"
Name: "de"; MessagesFile: "compiler:Languages\German.isl"; InfoBeforeFile: "info_de.txt"
Name: "es"; MessagesFile: "compiler:Languages\Spanish.isl"; InfoBeforeFile: "info_es.txt"

[CustomMessages]
fr.Startup=Démarrer NozzleWatch avec Windows
en.Startup=Start NozzleWatch with Windows
de.Startup=NozzleWatch mit Windows starten
es.Startup=Iniciar NozzleWatch con Windows
fr.Launch=Lancer NozzleWatch
en.Launch=Launch NozzleWatch
de.Launch=NozzleWatch starten
es.Launch=Iniciar NozzleWatch

[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:AdditionalIcons}"
Name: "startup"; Description: "{cm:Startup}"; GroupDescription: "{cm:AdditionalIcons}"

[Files]
Source: "..\dist\NozzleWatch.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\dist\go2rtc-LICENSE.txt"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\LICENSE"; DestDir: "{app}"; DestName: "LICENSE.txt"; Flags: ignoreversion
Source: "..\NOTICE"; DestDir: "{app}"; DestName: "NOTICE.txt"; Flags: ignoreversion
Source: "installe.txt"; DestDir: "{app}"; Flags: ignoreversion

[InstallDelete]
; La caméra (go2rtc) est maintenant intégrée à NozzleWatch.exe : on retire l'ancien fichier séparé.
Type: files; Name: "{app}\go2rtc.exe"

[Icons]
Name: "{group}\NozzleWatch"; Filename: "{app}\NozzleWatch.exe"
Name: "{autodesktop}\NozzleWatch"; Filename: "{app}\NozzleWatch.exe"; Tasks: desktopicon

[Registry]
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueType: string; ValueName: "NozzleWatch"; ValueData: """{app}\NozzleWatch.exe"""; Flags: uninsdeletevalue; Tasks: startup

[Run]
Filename: "{app}\NozzleWatch.exe"; Description: "{cm:Launch}"; Flags: nowait postinstall skipifsilent

[UninstallRun]
Filename: "{sys}\taskkill.exe"; Parameters: "/F /IM NozzleWatch.exe"; Flags: runhidden; RunOnceId: "StopApp"
Filename: "{sys}\taskkill.exe"; Parameters: "/F /IM go2rtc.exe"; Flags: runhidden; RunOnceId: "StopCam"

[UninstallDelete]
; On garde config.json et history.json (réglages et historique) en cas de réinstallation.
Type: files; Name: "{app}\go2rtc.yaml"
Type: files; Name: "{app}\*.log"
