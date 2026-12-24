Unicode true
!include "MUI2.nsh"
!define APPNAME "KOGGE Monitor"
!define VERSION "1.1.0"
!define PUBLISHER "Richard A. Hendriksen, PD3RAH"
!define UNINSTKEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\KOGGEMonitor"

Name "${APPNAME} ${VERSION}"
OutFile "build\KOGGE-Monitor-Setup-${VERSION}.exe"
InstallDir "$PROGRAMFILES64\KOGGE Monitor"
InstallDirRegKey HKLM "Software\KOGGEMonitor" "InstallDir"
RequestExecutionLevel admin
SetCompressor /SOLID lzma
BrandingText "KOGGE Monitor ${VERSION} · PD3RAH"
VIProductVersion "1.1.0.0"
VIAddVersionKey /LANG=1043 "ProductName" "KOGGE Monitor"
VIAddVersionKey /LANG=1043 "CompanyName" "PD3RAH"
VIAddVersionKey /LANG=1043 "FileDescription" "KOGGE Monitor installatieprogramma"
VIAddVersionKey /LANG=1043 "FileVersion" "${VERSION}"
VIAddVersionKey /LANG=1043 "LegalCopyright" "(c) Richard A. Hendriksen, PD3RAH - MIT"

!define MUI_ICON "res\kogge.ico"
!define MUI_UNICON "res\kogge.ico"
!define MUI_WELCOMEFINISHPAGE_BITMAP "res\side.bmp"
!define MUI_UNWELCOMEFINISHPAGE_BITMAP "res\side.bmp"
!define MUI_HEADERIMAGE
!define MUI_HEADERIMAGE_RIGHT
!define MUI_HEADERIMAGE_BITMAP "res\header.bmp"
!define MUI_ABORTWARNING
!define MUI_WELCOMEPAGE_TITLE "$(TxtWelkomTitel)"
!define MUI_WELCOMEPAGE_TEXT "$(TxtWelkom)"
!define MUI_FINISHPAGE_RUN "$INSTDIR\KOGGEMonitor.exe"
!define MUI_FINISHPAGE_RUN_TEXT "$(TxtStart)"
!define MUI_FINISHPAGE_SHOWREADME ""
!define MUI_FINISHPAGE_SHOWREADME_FUNCTION ToonHandleiding
!define MUI_FINISHPAGE_SHOWREADME_TEXT "$(TxtToonHandleiding)"
!define MUI_FINISHPAGE_SHOWREADME_NOTCHECKED
!define MUI_LANGDLL_ALLLANGUAGES
!define MUI_LANGDLL_ALWAYSSHOW
!define MUI_LANGDLL_REGISTRY_ROOT "HKLM"
!define MUI_LANGDLL_REGISTRY_KEY "Software\KOGGEMonitor"
!define MUI_LANGDLL_REGISTRY_VALUENAME "Installer Language"

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_LICENSE $(LicTekst)
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"
!insertmacro MUI_LANGUAGE "Dutch"
!insertmacro MUI_LANGUAGE "German"
!insertmacro MUI_LANGUAGE "French"
!insertmacro MUI_LANGUAGE "Spanish"
!insertmacro MUI_LANGUAGE "Italian"

LicenseLangString LicTekst ${LANG_ENGLISH} "res\LICENSE-EN.txt"
LicenseLangString LicTekst ${LANG_DUTCH} "res\LICENSE.txt"
LicenseLangString LicTekst ${LANG_GERMAN} "res\LICENSE-EN.txt"
LicenseLangString LicTekst ${LANG_FRENCH} "res\LICENSE-EN.txt"
LicenseLangString LicTekst ${LANG_SPANISH} "res\LICENSE-EN.txt"
LicenseLangString LicTekst ${LANG_ITALIAN} "res\LICENSE-EN.txt"

LangString TxtWelkomTitel ${LANG_ENGLISH} "Welcome to KOGGE Monitor ${VERSION} (beta)"
LangString TxtWelkomTitel ${LANG_DUTCH} "Welkom bij KOGGE Monitor ${VERSION} (bèta)"
LangString TxtWelkomTitel ${LANG_GERMAN} "Willkommen bei KOGGE Monitor ${VERSION} (Beta)"
LangString TxtWelkomTitel ${LANG_FRENCH} "Bienvenue dans KOGGE Monitor ${VERSION} (bêta)"
LangString TxtWelkomTitel ${LANG_SPANISH} "Bienvenido a KOGGE Monitor ${VERSION} (beta)"
LangString TxtWelkomTitel ${LANG_ITALIAN} "Benvenuto in KOGGE Monitor ${VERSION} (beta)"

LangString TxtWelkom ${LANG_ENGLISH} "KOGGE Monitor listens in passively on KOGGE Chat.$\r$\n$\r$\nYou transmit with KOGGE Chat and let this program read the audio of an online SDR. It decodes every burst it hears and shows what really comes out of your antenna: headers, data blocks and text.$\r$\n$\r$\nThe program never transmits and runs alongside KOGGE Chat.$\r$\n$\r$\nClick Next to continue."
LangString TxtWelkom ${LANG_DUTCH} "KOGGE Monitor luistert passief mee met KOGGE Chat.$\r$\n$\r$\nJe zendt met KOGGE Chat en laat dit programma de audio van een online SDR uitlezen. Het decodeert elke burst die het hoort en laat zien wat er werkelijk uit je antenne komt: koppen, datablokken en tekst.$\r$\n$\r$\nHet programma zendt nooit zelf en draait naast KOGGE Chat.$\r$\n$\r$\nKlik op Volgende om verder te gaan."
LangString TxtWelkom ${LANG_GERMAN} "KOGGE Monitor hört passiv bei KOGGE Chat mit.$\r$\n$\r$\nDu sendest mit KOGGE Chat und lässt dieses Programm den Ton eines Online-SDR auswerten. Es dekodiert jeden Burst, den es hört, und zeigt, was wirklich aus deiner Antenne kommt: Köpfe, Datenblöcke und Text.$\r$\n$\r$\nDas Programm sendet nie selbst und läuft neben KOGGE Chat.$\r$\n$\r$\nKlicke auf Weiter."
LangString TxtWelkom ${LANG_FRENCH} "KOGGE Monitor écoute passivement KOGGE Chat.$\r$\n$\r$\nVous émettez avec KOGGE Chat et ce programme lit l'audio d'un SDR en ligne. Il décode chaque salve qu'il entend et montre ce qui sort réellement de votre antenne : en-têtes, blocs de données et texte.$\r$\n$\r$\nLe programme n'émet jamais et fonctionne à côté de KOGGE Chat.$\r$\n$\r$\nCliquez sur Suivant pour continuer."
LangString TxtWelkom ${LANG_SPANISH} "KOGGE Monitor escucha de forma pasiva KOGGE Chat.$\r$\n$\r$\nUsted transmite con KOGGE Chat y este programa lee el audio de un SDR en línea. Decodifica cada ráfaga que oye y muestra lo que realmente sale de su antena: cabeceras, bloques de datos y texto.$\r$\n$\r$\nEl programa nunca transmite y funciona junto a KOGGE Chat.$\r$\n$\r$\nPulse Siguiente para continuar."
LangString TxtWelkom ${LANG_ITALIAN} "KOGGE Monitor ascolta in modo passivo KOGGE Chat.$\r$\n$\r$\nTrasmetti con KOGGE Chat e lasci che questo programma legga l'audio di un SDR online. Decodifica ogni burst che sente e mostra cosa esce davvero dalla tua antenna: intestazioni, blocchi di dati e testo.$\r$\n$\r$\nIl programma non trasmette mai e funziona accanto a KOGGE Chat.$\r$\n$\r$\nFai clic su Avanti per continuare."

LangString TxtStart ${LANG_ENGLISH} "Start KOGGE Monitor now"
LangString TxtStart ${LANG_DUTCH} "KOGGE Monitor nu starten"
LangString TxtStart ${LANG_GERMAN} "KOGGE Monitor jetzt starten"
LangString TxtStart ${LANG_FRENCH} "Lancer KOGGE Monitor maintenant"
LangString TxtStart ${LANG_SPANISH} "Iniciar KOGGE Monitor ahora"
LangString TxtStart ${LANG_ITALIAN} "Avvia KOGGE Monitor ora"

LangString TxtToonHandleiding ${LANG_ENGLISH} "Show the manual"
LangString TxtToonHandleiding ${LANG_DUTCH} "Handleiding tonen"
LangString TxtToonHandleiding ${LANG_GERMAN} "Anleitung anzeigen"
LangString TxtToonHandleiding ${LANG_FRENCH} "Afficher le mode d'emploi"
LangString TxtToonHandleiding ${LANG_SPANISH} "Mostrar el manual"
LangString TxtToonHandleiding ${LANG_ITALIAN} "Mostra il manuale (inglese)"

LangString TxtHandleidingBestand ${LANG_ENGLISH} "manual\MANUAL-en.md"
LangString TxtHandleidingBestand ${LANG_DUTCH} "manual\MANUAL-nl.md"
LangString TxtHandleidingBestand ${LANG_GERMAN} "manual\MANUAL-de.md"
LangString TxtHandleidingBestand ${LANG_FRENCH} "manual\MANUAL-fr.md"
LangString TxtHandleidingBestand ${LANG_SPANISH} "manual\MANUAL-es.md"
LangString TxtHandleidingBestand ${LANG_ITALIAN} "manual\MANUAL-en.md"

LangString TxtHandleiding ${LANG_ENGLISH} "Manual"
LangString TxtHandleiding ${LANG_DUTCH} "Handleiding"
LangString TxtHandleiding ${LANG_GERMAN} "Anleitung"
LangString TxtHandleiding ${LANG_FRENCH} "Mode d'emploi"
LangString TxtHandleiding ${LANG_SPANISH} "Manual"
LangString TxtHandleiding ${LANG_ITALIAN} "Manuale (inglese)"

LangString TxtVerwijder ${LANG_ENGLISH} "Uninstall KOGGE Monitor"
LangString TxtVerwijder ${LANG_DUTCH} "KOGGE Monitor verwijderen"
LangString TxtVerwijder ${LANG_GERMAN} "KOGGE Monitor deinstallieren"
LangString TxtVerwijder ${LANG_FRENCH} "Désinstaller KOGGE Monitor"
LangString TxtVerwijder ${LANG_SPANISH} "Desinstalar KOGGE Monitor"
LangString TxtVerwijder ${LANG_ITALIAN} "Disinstalla KOGGE Monitor"

Function .onInit
  !insertmacro MUI_LANGDLL_DISPLAY
FunctionEnd

Function ToonHandleiding
  Exec 'notepad.exe "$INSTDIR\$(TxtHandleidingBestand)"'
FunctionEnd

Function un.onInit
  !insertmacro MUI_UNGETLANGUAGE
FunctionEnd

Section "KOGGE Monitor" SecMain
  SectionIn RO
  SetShellVarContext all
  nsExec::Exec 'taskkill /F /IM KOGGEMonitor.exe'
  Sleep 500
  SetOutPath "$INSTDIR"
  File "build\KOGGEMonitor.exe"
  File "res\kogge.ico"
  File "res\LEESMIJ.txt"
  File "res\LICENSE.txt"
  File "res\LICENSE-EN.txt"
  File "res\SPEC.md"
  SetOutPath "$INSTDIR\manual"
  File "ui\handleiding\MANUAL-*.md"
  SetOutPath "$INSTDIR"
  WriteUninstaller "$INSTDIR\Verwijderen.exe"
  CreateDirectory "$SMPROGRAMS\KOGGE Monitor"
  CreateShortcut "$SMPROGRAMS\KOGGE Monitor\KOGGE Monitor.lnk" "$INSTDIR\KOGGEMonitor.exe" "" "$INSTDIR\kogge.ico"
  CreateShortcut "$SMPROGRAMS\KOGGE Monitor\LEESMIJ.lnk" "$INSTDIR\LEESMIJ.txt"
  CreateShortcut "$SMPROGRAMS\KOGGE Monitor\$(TxtHandleiding).lnk" "notepad.exe" '"$INSTDIR\$(TxtHandleidingBestand)"'
  StrCmp $LANGUAGE ${LANG_ENGLISH} +2
  CreateShortcut "$SMPROGRAMS\KOGGE Monitor\Manual (English).lnk" "notepad.exe" '"$INSTDIR\manual\MANUAL-en.md"'
  CreateShortcut "$SMPROGRAMS\KOGGE Monitor\$(TxtVerwijder).lnk" "$INSTDIR\Verwijderen.exe"
  CreateShortcut "$DESKTOP\KOGGE Monitor.lnk" "$INSTDIR\KOGGEMonitor.exe" "" "$INSTDIR\kogge.ico"
  WriteRegStr HKLM "Software\KOGGEMonitor" "InstallDir" "$INSTDIR"
  WriteRegStr HKLM "${UNINSTKEY}" "DisplayName" "KOGGE Monitor ${VERSION}"
  WriteRegStr HKLM "${UNINSTKEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKLM "${UNINSTKEY}" "Publisher" "${PUBLISHER}"
  WriteRegStr HKLM "${UNINSTKEY}" "DisplayIcon" "$INSTDIR\kogge.ico"
  WriteRegStr HKLM "${UNINSTKEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKLM "${UNINSTKEY}" "UninstallString" '"$INSTDIR\Verwijderen.exe"'
  WriteRegStr HKLM "${UNINSTKEY}" "URLInfoAbout" "https://www.pd3rah.nl"
  WriteRegDWORD HKLM "${UNINSTKEY}" "NoModify" 1
  WriteRegDWORD HKLM "${UNINSTKEY}" "NoRepair" 1
  WriteRegDWORD HKLM "${UNINSTKEY}" "EstimatedSize" 8000
SectionEnd

Section "Uninstall"
  SetShellVarContext all
  nsExec::Exec 'taskkill /F /IM KOGGEMonitor.exe'
  Sleep 500
  Delete "$INSTDIR\KOGGEMonitor.exe"
  Delete "$INSTDIR\kogge.ico"
  Delete "$INSTDIR\LEESMIJ.txt"
  Delete "$INSTDIR\LICENSE.txt"
  Delete "$INSTDIR\LICENSE-EN.txt"
  Delete "$INSTDIR\SPEC.md"
  Delete "$INSTDIR\LEESMIJ-CHROMEBOOK.txt"
  Delete "$INSTDIR\manual\MANUAL-*.md"
  RMDir "$INSTDIR\manual"
  Delete "$INSTDIR\Verwijderen.exe"
  RMDir "$INSTDIR"
  Delete "$SMPROGRAMS\KOGGE Monitor\*.lnk"
  RMDir "$SMPROGRAMS\KOGGE Monitor"
  Delete "$DESKTOP\KOGGE Monitor.lnk"
  DeleteRegKey HKLM "${UNINSTKEY}"
  DeleteRegKey HKLM "Software\KOGGEMonitor"
  ; logboek (Documenten\KOGGE Monitor) en instellingen blijven bewaard
SectionEnd
