#define AppVersion "1.0.0"

[Setup]
AppId={{751A6F70-6FB2-4B11-9D87-CFDD22810755}
AppName=NotifyHAWinLin
AppVersion={#AppVersion}
AppPublisher=quietvw
DefaultDirName={autopf}\NotifyHAWinLin
DefaultGroupName=NotifyHAWinLin
PrivilegesRequired=admin
OutputDir=..\..\dist\windows
OutputBaseFilename=NotifyHAWinLin-setup
ArchitecturesAllowed=x64
ArchitecturesInstallIn64BitMode=x64
UninstallDisplayIcon={app}\notifyhawinlin.exe
SolidCompression=yes

[Files]
Source: "..\..\dist\windows\notifyhawinlin.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\config.example.json"; DestDir: "{commonappdata}\NotifyHAWinLin"; DestName: "config.json"; Flags: onlyifdoesntexist

[Run]
Filename: "{sys}\icacls.exe"; Parameters: """{commonappdata}\NotifyHAWinLin"" /inheritance:r /grant:r *S-1-5-18:(OI)(CI)F *S-1-5-32-544:(OI)(CI)F"; Flags: runhidden waituntilterminated
Filename: "{sys}\icacls.exe"; Parameters: """{commonappdata}\NotifyHAWinLin\config.json"" /inheritance:r /grant:r *S-1-5-18:F *S-1-5-32-544:F"; Flags: runhidden waituntilterminated
Filename: "{app}\notifyhawinlin.exe"; Parameters: "--install-service"; Flags: runhidden waituntilterminated

[Icons]
Name: "{autoprograms}\NotifyHAWinLin\Configure NotifyHAWinLin"; Filename: "{app}\notifyhawinlin.exe"; Parameters: "--gui"; WorkingDir: "{app}"

[UninstallRun]
Filename: "{app}\notifyhawinlin.exe"; Parameters: "--uninstall-service"; Flags: runhidden waituntilterminated

[Code]
function PrepareToInstall(var NeedsRestart: Boolean): String;
var
  ResultCode: Integer;
begin
  Result := '';
  if RegKeyExists(HKEY_LOCAL_MACHINE, 'SYSTEM\CurrentControlSet\Services\NotifyHAWinLin') then
  begin
    Exec(ExpandConstant('{sys}\sc.exe'), 'stop NotifyHAWinLin', '', SW_HIDE, ewWaitUntilTerminated, ResultCode);
    Sleep(12000);
  end;
end;
