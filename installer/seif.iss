; Установщик Сейфа. Собирается в Windows после ./package.sh (Inno Setup 6):
;   ISCC.exe /DVersion=0.10.0 installer\seif.iss
; Ставит программу только для текущего пользователя, без прав администратора.
; База лежит в %APPDATA%\Seif, установщик её не создаёт и не удаляет.

#ifndef Version
  #error Укажите версию: /DVersion=0.10.0
#endif
#define HostKey "Software\Google\Chrome\NativeMessagingHosts\by.seif.host"
#define Site "https://github.com/marchenkovma/seif"

[Setup]
AppId={{6E0B2C53-6F0B-4B8E-9B0E-3E5D6C1A7F42}
AppName={cm:AppTitle}
AppVersion={#Version}
AppVerName={cm:AppTitle} {#Version}
AppPublisher=Maksim Marchenkov
AppPublisherURL={#Site}
AppSupportURL={#Site}/issues
AppUpdatesURL={#Site}/releases
VersionInfoVersion={#Version}
DefaultDirName={autopf}\Seif
DisableProgramGroupPage=yes
PrivilegesRequired=lowest
MinVersion=10.0
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
SourceDir=..
OutputDir=dist\release
OutputBaseFilename=Seif-Setup-{#Version}
SetupIconFile=assets\seif.ico
UninstallDisplayIcon={app}\seif-window.exe
WizardStyle=modern
ShowLanguageDialog=auto
; Chrome держит seif.exe запущенным, пока открыто расширение.
CloseApplications=force
RestartApplications=no

[Languages]
Name: "en"; MessagesFile: "compiler:Default.isl"
Name: "ru"; MessagesFile: "compiler:Languages\Russian.isl"
Name: "uk"; MessagesFile: "compiler:Languages\Ukrainian.isl"
Name: "de"; MessagesFile: "compiler:Languages\German.isl"
Name: "es"; MessagesFile: "compiler:Languages\Spanish.isl"
Name: "fr"; MessagesFile: "compiler:Languages\French.isl"
Name: "pl"; MessagesFile: "compiler:Languages\Polish.isl"
Name: "ptbr"; MessagesFile: "compiler:Languages\BrazilianPortuguese.isl"
Name: "zh"; MessagesFile: "installer\ChineseSimplified.isl"
Name: "ja"; MessagesFile: "compiler:Languages\Japanese.isl"

[CustomMessages]
; Имя в меню «Пуск», на рабочем столе и в списке программ.
AppTitle=Seif
ConnectChrome=Connect to Google Chrome (for the Seif extension)
MoveChrome=Connect Chrome to this copy of Seif. Now it uses %1
ExtensionHelp=How to add the Chrome extension (opens the website)
ExtensionURL={#Site}/blob/main/docs/GUIDE.en.md#chrome-extension
CloseSeif=Seif is running. Close its window and Google Chrome, then try again.
VaultKept=Your passwords were not deleted. The vault is still in this folder:

ru.AppTitle=Сейф
ru.ConnectChrome=Подключить к Google Chrome (для расширения Сейфа)
ru.MoveChrome=Подключить Chrome к этой копии Сейфа. Сейчас он работает с %1
ru.ExtensionHelp=Как добавить расширение Chrome (откроется сайт)
ru.ExtensionURL={#Site}/blob/main/docs/GUIDE.md#расширение-chrome
ru.CloseSeif=Сейф запущен. Закройте его окно и Google Chrome, затем повторите.
ru.VaultKept=Ваши пароли не удалены. База осталась в этой папке:

uk.ConnectChrome=Підключити до Google Chrome (для розширення Seif)
uk.MoveChrome=Підключити Chrome до цієї копії Seif. Зараз він працює з %1
uk.ExtensionHelp=Як додати розширення Chrome (відкриється сайт)
uk.CloseSeif=Seif запущено. Закрийте його вікно та Google Chrome, потім повторіть.
uk.VaultKept=Ваші паролі не видалено. База залишилася в цій папці:

de.ConnectChrome=Mit Google Chrome verbinden (für die Seif-Erweiterung)
de.MoveChrome=Chrome mit dieser Seif-Kopie verbinden. Zurzeit verwendet Chrome %1
de.ExtensionHelp=So fügen Sie die Chrome-Erweiterung hinzu (öffnet die Website)
de.CloseSeif=Seif wird ausgeführt. Schließen Sie das Fenster und Google Chrome und versuchen Sie es erneut.
de.VaultKept=Ihre Passwörter wurden nicht gelöscht. Die Datenbank liegt weiterhin in diesem Ordner:

es.ConnectChrome=Conectar con Google Chrome (para la extensión de Seif)
es.MoveChrome=Conectar Chrome con esta copia de Seif. Ahora utiliza %1
es.ExtensionHelp=Cómo añadir la extensión de Chrome (abre el sitio web)
es.CloseSeif=Seif está abierto. Cierre su ventana y Google Chrome e inténtelo de nuevo.
es.VaultKept=Sus contraseñas no se han eliminado. La base sigue en esta carpeta:

fr.ConnectChrome=Connecter à Google Chrome (pour l'extension Seif)
fr.MoveChrome=Connecter Chrome à cette copie de Seif. Il utilise actuellement %1
fr.ExtensionHelp=Comment ajouter l'extension Chrome (ouvre le site)
fr.CloseSeif=Seif est ouvert. Fermez sa fenêtre et Google Chrome, puis réessayez.
fr.VaultKept=Vos mots de passe n'ont pas été supprimés. La base se trouve toujours dans ce dossier :

pl.ConnectChrome=Połącz z Google Chrome (dla rozszerzenia Seif)
pl.MoveChrome=Połącz Chrome z tą kopią Seif. Teraz używa %1
pl.ExtensionHelp=Jak dodać rozszerzenie Chrome (otworzy się strona)
pl.CloseSeif=Seif jest uruchomiony. Zamknij jego okno i Google Chrome, a potem spróbuj ponownie.
pl.VaultKept=Hasła nie zostały usunięte. Baza nadal znajduje się w tym folderze:

ptbr.ConnectChrome=Conectar ao Google Chrome (para a extensão do Seif)
ptbr.MoveChrome=Conectar o Chrome a esta cópia do Seif. Agora ele usa %1
ptbr.ExtensionHelp=Como adicionar a extensão do Chrome (abre o site)
ptbr.CloseSeif=O Seif está aberto. Feche a janela dele e o Google Chrome e tente novamente.
ptbr.VaultKept=Suas senhas não foram excluídas. A base continua nesta pasta:

zh.ConnectChrome=连接到 Google Chrome（用于 Seif 扩展程序）
zh.MoveChrome=将 Chrome 连接到此 Seif 副本。当前使用 %1
zh.ExtensionHelp=如何添加 Chrome 扩展程序（打开网站）
zh.CloseSeif=Seif 正在运行。请关闭其窗口和 Google Chrome，然后重试。
zh.VaultKept=您的密码未被删除。密码库仍在此文件夹中：

ja.ConnectChrome=Google Chrome に接続する（Seif 拡張機能用）
ja.MoveChrome=Chrome をこの Seif に接続する。現在の接続先: %1
ja.ExtensionHelp=Chrome 拡張機能の追加方法（ウェブサイトを開きます）
ja.CloseSeif=Seif が実行中です。Seif のウィンドウと Google Chrome を閉じてから、もう一度お試しください。
ja.VaultKept=パスワードは削除されていません。保管庫は次のフォルダーに残っています：

[Tasks]
Name: "chrome"; Description: "{cm:ConnectChrome}"; Check: not OtherCopy
; Chrome уже подключён к другой копии: молча переключать его на другую базу нельзя.
Name: "movechrome"; Description: "{cm:MoveChrome,{code:ChromeFolder}}"; Flags: unchecked; Check: OtherCopy
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"

[InstallDelete]
; Файлы расширения, которых в новой версии может не быть.
Type: filesandordirs; Name: "{app}\extension"
; Ярлыки прежних версий и другого языка, чтобы не было двух сразу.
Type: files; Name: "{autoprograms}\Seif.lnk"
Type: files; Name: "{autoprograms}\Сейф.lnk"
Type: files; Name: "{autodesktop}\Seif.lnk"; Tasks: desktopicon
Type: files; Name: "{autodesktop}\Сейф.lnk"; Tasks: desktopicon

[Files]
Source: "dist\release\app\*"; DestDir: "{app}"; Flags: ignoreversion recursesubdirs

[Icons]
Name: "{autoprograms}\{cm:AppTitle}"; Filename: "{app}\seif-window.exe"
Name: "{autodesktop}\{cm:AppTitle}"; Filename: "{app}\seif-window.exe"; Tasks: desktopicon

[Registry]
; Удаляет это значение код ниже: к тому времени оно может указывать на другую копию.
Root: HKCU; Subkey: "{#HostKey}"; ValueType: string; ValueData: "{app}\by.seif.host.json"; Tasks: chrome movechrome

[Run]
Filename: "{app}\seif-window.exe"; Description: "{cm:LaunchProgram,{cm:AppTitle}}"; Flags: nowait postinstall skipifsilent
Filename: "{cm:ExtensionURL}"; Description: "{cm:ExtensionHelp}"; Flags: shellexec nowait postinstall skipifsilent unchecked

[UninstallDelete]
; Служебные файлы WebView2. Паролей в них нет.
Type: filesandordirs; Name: "{localappdata}\SeifWindow"

[Code]
function ChromeHost: String;
begin
  if not RegQueryStringValue(HKCU, '{#HostKey}', '', Result) then
    Result := '';
end;

function ChromeFolder(Param: String): String;
begin
  Result := ExtractFileDir(ChromeHost);
end;

function OtherCopy: Boolean;
begin
  Result := (ChromeHost <> '') and FileExists(ChromeHost) and
    (CompareText(ChromeFolder(''), RemoveBackslashUnlessRoot(WizardDirValue)) <> 0);
end;

// Запущенную программу Windows не даёт открыть на запись.
function Busy(Name: String): Boolean;
var
  Path: String;
  F: TFileStream;
begin
  Result := False;
  Path := ExpandConstant('{app}\') + Name;
  if not FileExists(Path) then
    Exit;
  try
    F := TFileStream.Create(Path, fmOpenReadWrite or fmShareDenyNone);
    F.Free;
  except
    Result := True;
  end;
end;

function InitializeUninstall: Boolean;
begin
  Result := True;
  while Result and (Busy('seif-window.exe') or Busy('seif.exe')) do
    Result := SuppressibleMsgBox(CustomMessage('CloseSeif'), mbError, MB_RETRYCANCEL, IDCANCEL) = IDRETRY;
end;

procedure CurUninstallStepChanged(Step: TUninstallStep);
var
  Folder: String;
begin
  if (Step = usUninstall) and (CompareText(ChromeHost, ExpandConstant('{app}\by.seif.host.json')) = 0) then
    RegDeleteKeyIncludingSubkeys(HKCU, '{#HostKey}');
  if Step = usPostUninstall then begin
    Folder := ExpandConstant('{userappdata}\Seif');
    if FileExists(Folder + '\notes.dat') then
      SuppressibleMsgBox(CustomMessage('VaultKept') + #13#10 + Folder, mbInformation, MB_OK, IDOK);
  end;
end;
