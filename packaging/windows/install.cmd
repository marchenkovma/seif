@echo off
rem Tells Chrome (current user only) where to find seif.exe
reg add "HKCU\Software\Google\Chrome\NativeMessagingHosts\by.seif.host" /ve /t REG_SZ /d "%~dp0by.seif.host.json" /f
pause
