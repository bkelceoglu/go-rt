#ifndef MyAppVersion
  #define MyAppVersion "0.2.0"
#endif

[Setup]
AppId={{8F6C1A24-6E5E-4E9B-9E3B-6D2C7A4B1020}
AppName=GORT AI Red Teaming Engine
AppVersion={#MyAppVersion}
AppPublisher=Beyazit Kelceoglu
AppPublisherURL=https://github.com/bkelceoglu/go-rt
AppSupportURL=https://github.com/bkelceoglu/go-rt/issues
DefaultDirName={autopf}\GORT
DefaultGroupName=GORT
LicenseFile=..\..\LICENSE
OutputDir=..\..\dist
OutputBaseFilename=gort_{#MyAppVersion}_windows_amd64_setup
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
PrivilegesRequired=lowest
PrivilegesRequiredOverridesAllowed=dialog
ChangesEnvironment=yes

[Tasks]
Name: "addtopath"; Description: "Add GORT installation directory to user PATH"; GroupDescription: "System Integration:"

[Files]
Source: "..\..\dist\gort.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\README.md"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\LICENSE"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{group}\GORT Web Studio (:8585)"; Filename: "{app}\gort.exe"; Parameters: "view 8585"
Name: "{group}\Uninstall GORT"; Filename: "{uninstallexe}"

[Registry]
Root: HKCU; Subkey: "Environment"; ValueType: expandsz; ValueName: "Path"; ValueData: "{olddata};{app}"; Tasks: addtopath; Check: NeedsAddPath(ExpandConstant('{app}'))

[Code]
function NeedsAddPath(Param: string): boolean;
var
  OrigPath: string;
begin
  if not RegQueryStringValue(HKEY_CURRENT_USER, 'Environment', 'Path', OrigPath) then
  begin
    Result := True;
    exit;
  end;
  Result := Pos(';' + Uppercase(Param) + ';', ';' + Uppercase(OrigPath) + ';') = 0;
end;
