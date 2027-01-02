# Проверяет готовый установщик на чистой машине автосборки: ставит, запускает,
# обновляет и удаляет. На своём компьютере не запускать: установит и удалит Сейф.
param([Parameter(Mandatory)][string]$Version, [string]$Shots = "shots")
$ErrorActionPreference = 'Stop'
if (-not $env:CI) { throw 'Только для автосборки' }

$release = Resolve-Path "$PSScriptRoot\..\dist\release"
$setup = "$release\Seif-Setup-$Version.exe"
$app = "$env:LOCALAPPDATA\Programs\Seif"
$data = "$env:APPDATA\Seif"
$key = 'HKCU:\Software\Google\Chrome\NativeMessagingHosts\by.seif.host'
$origin = 'chrome-extension://gmmcfifckelcfdcngcamkcjehdhcecof/'
New-Item -ItemType Directory -Force $Shots | Out-Null
$Shots = Resolve-Path $Shots

function Check($name, $ok) {
  if (-not $ok) { throw "НЕ ПРОШЛО: $name" }
  Write-Host "ok  $name"
}
function Install([string[]]$more) {
  $p = Start-Process $setup (@('/VERYSILENT', '/SUPPRESSMSGBOXES', '/NORESTART', "/LOG=$Shots\setup.log") + $more) -Wait -PassThru
  Check "установщик завершился: $($p.ExitCode)" ($p.ExitCode -eq 0)
}
function Uninstall {
  $p = Start-Process "$app\unins000.exe" '/VERYSILENT', '/SUPPRESSMSGBOXES', '/NORESTART' -Wait -PassThru
  $p.ExitCode
}
function Host-Path { if (Test-Path $key) { (Get-Item $key).GetValue('') } }
function Shot($name) {
  Add-Type -AssemblyName System.Windows.Forms, System.Drawing
  $b = [System.Windows.Forms.Screen]::PrimaryScreen.Bounds
  $img = New-Object System.Drawing.Bitmap $b.Width, $b.Height
  [System.Drawing.Graphics]::FromImage($img).CopyFromScreen($b.Location, [System.Drawing.Point]::Empty, $b.Size)
  $img.Save("$Shots\$name.png")
}
# Один запрос по протоколу Native Messaging, как это делает Chrome.
function Ask($exe, $json) {
  $i = New-Object System.Diagnostics.ProcessStartInfo $exe, $origin
  $i.UseShellExecute = $false; $i.RedirectStandardInput = $true; $i.RedirectStandardOutput = $true
  $p = [System.Diagnostics.Process]::Start($i)
  $body = [Text.Encoding]::UTF8.GetBytes($json)
  $in = $p.StandardInput.BaseStream
  $in.Write([BitConverter]::GetBytes([int]$body.Length), 0, 4); $in.Write($body, 0, $body.Length); $in.Close()
  $m = New-Object IO.MemoryStream; $p.StandardOutput.BaseStream.CopyTo($m); $p.WaitForExit()
  if ($p.ExitCode -ne 0 -or $m.Length -lt 5) { throw "seif.exe: код $($p.ExitCode), ответ $($m.Length) байт" }
  [Text.Encoding]::UTF8.GetString($m.ToArray(), 4, $m.Length - 4)
}
function Try-Window($exe, $name) {
  $p = Start-Process $exe -PassThru
  Start-Sleep 15
  $p.Refresh()
  Shot $name
  Check "$name`: окно открыто, заголовок «$($p.MainWindowTitle)»" (-not $p.HasExited -and $p.MainWindowTitle -in 'Seif', 'Сейф')
  $p
}

Check 'Сейфа ещё нет' (-not (Test-Path $app) -and -not (Host-Path))

Install
foreach ($f in 'seif.exe', 'seif-window.exe', 'WebView2Loader.dll', 'by.seif.host.json', 'extension\manifest.json', 'LICENSE.txt', 'THIRD-PARTY-NOTICES.txt') {
  Check "есть $f" (Test-Path "$app\$f")
}
Check 'метки portable нет' (-not (Test-Path "$app\portable"))
$menu = "$env:APPDATA\Microsoft\Windows\Start Menu\Programs"
$desktop = [Environment]::GetFolderPath('Desktop')
Check 'ярлыки в меню «Пуск» и на рабочем столе' ((Test-Path "$menu\Seif.lnk") -and (Test-Path "$desktop\Seif.lnk"))
Check 'Chrome подключён' ((Host-Path) -eq "$app\by.seif.host.json")
Check 'версия' ((& "$app\seif.exe" version) -eq "seif $Version")

$new = Ask "$app\seif.exe" '{"id":1,"op":"create","password":"installer test pass"}'
Check 'расширение создало базу' ($new -notmatch '"error"')
Check 'база в папке данных' (Test-Path "$data\notes.dat")
$hash = (Get-FileHash "$data\notes.dat").Hash

$w = Try-Window "$app\seif-window.exe" 'window'
$code = Uninstall
Check "запущенный Сейф не удаляется (код $code)" (Test-Path "$app\seif-window.exe")
Install   # обновление поверх открытого окна
$w.Refresh(); Check 'обновление закрыло окно' $w.HasExited
Install '/LANG=ru'
Check 'по-русски ярлыки называются «Сейф», старых нет' ((Test-Path "$menu\Сейф.lnk") -and (Test-Path "$desktop\Сейф.lnk") -and -not (Test-Path "$menu\Seif.lnk") -and -not (Test-Path "$desktop\Seif.lnk"))
Check 'после обновления Chrome подключён' ((Host-Path) -eq "$app\by.seif.host.json")

$null = Uninstall
Check 'программа удалена' (-not (Test-Path $app))
Check 'ярлыки удалены' (-not (Test-Path "$menu\Сейф.lnk") -and -not (Test-Path "$desktop\Сейф.lnk"))
Check 'связь с Chrome удалена' (-not (Host-Path))
Check 'база не тронута' ((Get-FileHash "$data\notes.dat").Hash -eq $hash)

# Переносная версия и установка рядом с ней.
Expand-Archive "$release\Seif-$Version-portable.zip" "$env:RUNNER_TEMP\portable"
$port = "$env:RUNNER_TEMP\portable\Seif"
'' | & "$port\install.cmd" | Out-Null
Check 'install.cmd подключил переносную версию' ((Host-Path) -eq "$port\by.seif.host.json")
$null = Ask "$port\seif.exe" '{"id":1,"op":"create","password":"installer test pass"}'
Check 'база рядом с переносной версией' (Test-Path "$port\notes.dat")
(Try-Window "$port\seif-window.exe" 'portable') | Stop-Process -Force
Install
Check 'установка не переключила Chrome на другую базу' ((Host-Path) -eq "$port\by.seif.host.json")
$null = Uninstall
Check 'удаление не тронуло чужую связь' ((Host-Path) -eq "$port\by.seif.host.json")
Install '/MERGETASKS=movechrome'
Check 'по галочке Chrome переключён' ((Host-Path) -eq "$app\by.seif.host.json")

# Как выглядит сам установщик.
foreach ($l in 'en', 'ru', 'zh') {
  $s = Start-Process $setup "/LANG=$l" -PassThru
  Start-Sleep 5
  Shot "setup-$l"
  Get-Process | Where-Object Name -like 'Seif-Setup*' | Stop-Process -Force
}
$null = Uninstall
Write-Host 'Все проверки установщика прошли.'
