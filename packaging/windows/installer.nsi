; Built by build.sh. No driver is installed: the app talks to the HP firmware
; through Windows WMI, which needs administrator rights.
Unicode true
Icon "${ROOT}/packaging/windows/kbdlight.ico"
UninstallIcon "${ROOT}/packaging/windows/kbdlight.ico"
!define NAME "KbdLight"
!define LAYERS "Software\Microsoft\Windows NT\CurrentVersion\AppCompatFlags\Layers"
!define UNINSTALL "Software\Microsoft\Windows\CurrentVersion\Uninstall\${NAME}"

Name "${NAME}"
OutFile "${ROOT}/dist/KbdLight-${VERSION}-Setup.exe"
InstallDir "$PROGRAMFILES64\${NAME}"
RequestExecutionLevel admin

Page directory
Page instfiles
UninstPage uninstConfirm
UninstPage instfiles

Section
	SetRegView 64
	SetShellVarContext all
	SetOutPath "$INSTDIR"
	File "${ROOT}/bin/kbdlight-gui.exe"
	File "${ROOT}/bin/kbdlight.exe"
	WriteUninstaller "$INSTDIR\uninstall.exe"
	CreateShortcut "$SMPROGRAMS\${NAME}.lnk" "$INSTDIR\kbdlight-gui.exe"
	WriteRegStr HKLM "${LAYERS}" "$INSTDIR\kbdlight-gui.exe" "~ RUNASADMIN"
	WriteRegStr HKLM "${UNINSTALL}" "DisplayName" "${NAME}"
	WriteRegStr HKLM "${UNINSTALL}" "DisplayVersion" "${VERSION}"
	WriteRegStr HKLM "${UNINSTALL}" "UninstallString" '"$INSTDIR\uninstall.exe"'
SectionEnd

Section "Uninstall"
	nsExec::Exec 'schtasks /delete /tn KbdLight /f'
	nsExec::Exec 'taskkill /f /im kbdlight-gui.exe'
	SetRegView 64
	SetShellVarContext all
	Delete "$SMPROGRAMS\${NAME}.lnk"
	Delete "$INSTDIR\kbdlight-gui.exe"
	Delete "$INSTDIR\kbdlight.exe"
	Delete "$INSTDIR\uninstall.exe"
	RMDir "$INSTDIR"
	DeleteRegValue HKLM "${LAYERS}" "$INSTDIR\kbdlight-gui.exe"
	DeleteRegKey HKLM "${UNINSTALL}"
SectionEnd
