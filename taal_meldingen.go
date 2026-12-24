// KOGGE Monitor - meeluisteren met KOGGE Chat
// Copyright (c) 2026 Richard A. Hendriksen, PD3RAH
// Vrije software onder de MIT-licentie; zie het bestand LICENSE.

package main

import (
	"regexp"
	"sort"
	"strings"
	"sync/atomic"
)

// Meldingen en foutmeldingen uit het programma zelf, in de taal van het
// scherm. De bediening wordt in de pagina vertaald (ui/talen.js); hier staat
// wat de kern opstelt. Elke regel: Nederlands (de sleutel), dan Engels,
// Duits, Frans, Spaans en Italiaans. %s is een invulplek; wat daar staat
// wordt zelf ook weer vertaald, zodat in elkaar geschoven foutmeldingen
// ("Transceiver: COM5 openen mislukt: time-out ...") helemaal goed komen.
var meldTalen = []string{"en", "de", "fr", "es", "it"}

var meldSjablonen = [][6]string{
	{"AudioToolbox laden mislukt: %s", "loading AudioToolbox failed: %s", "AudioToolbox laden fehlgeschlagen: %s", "échec du chargement d'AudioToolbox : %s", "no se pudo cargar AudioToolbox: %s", "caricamento di AudioToolbox non riuscito: %s"},
	{"CoreAudio laden mislukt: %s", "loading CoreAudio failed: %s", "CoreAudio laden fehlgeschlagen: %s", "échec du chargement de CoreAudio : %s", "no se pudo cargar CoreAudio: %s", "caricamento di CoreAudio non riuscito: %s"},
	{"CoreFoundation laden mislukt: %s", "loading CoreFoundation failed: %s", "CoreFoundation laden fehlgeschlagen: %s", "échec du chargement de CoreFoundation : %s", "no se pudo cargar CoreFoundation: %s", "caricamento di CoreFoundation non riuscito: %s"},
	{"audio-ingang %s niet gevonden; is het apparaat losgekoppeld? Kies hem opnieuw onder Instellingen → Audio", "audio input %s not found; is the device disconnected? Choose it again under Settings → Audio", "Audioeingang %s nicht gefunden; ist das Gerät getrennt? Wähle ihn neu unter Einstellungen → Audio", "entrée audio %s introuvable ; l'appareil est-il débranché ? Choisissez-la à nouveau dans Réglages → Audio", "no se encuentra la entrada de audio %s; ¿está desconectado el dispositivo? Elígela de nuevo en Ajustes → Audio", "ingresso audio %s non trovato; il dispositivo è scollegato? Sceglilo di nuovo in Impostazioni → Audio"},
	{"apparaatnaam omzetten mislukt", "converting the device name failed", "Gerätename umwandeln fehlgeschlagen", "échec de la conversion du nom de l'appareil", "no se pudo convertir el nombre del dispositivo", "conversione del nome del dispositivo non riuscita"},
	{"geluidsapparaat kiezen mislukt (fout %s)", "choosing the sound device failed (error %s)", "Audiogerät wählen fehlgeschlagen (Fehler %s)", "échec du choix de l'appareil audio (erreur %s)", "no se pudo elegir el dispositivo de audio (error %s)", "scelta del dispositivo audio non riuscita (errore %s)"},
	{"audio-ingang openen mislukt (fout %s)", "opening the audio input failed (error %s)", "Audioeingang öffnen fehlgeschlagen (Fehler %s)", "échec de l'ouverture de l'entrée audio (erreur %s)", "no se pudo abrir la entrada de audio (error %s)", "apertura dell'ingresso audio non riuscita (errore %s)"},
	{"audiobuffer maken mislukt (fout %s)", "creating an audio buffer failed (error %s)", "Audiopuffer anlegen fehlgeschlagen (Fehler %s)", "échec de la création d'un tampon audio (erreur %s)", "no se pudo crear un búfer de audio (error %s)", "creazione di un buffer audio non riuscita (errore %s)"},
	{"audio-ingang starten mislukt (fout %s); heeft KOGGE Monitor toegang tot de microfoon? Zie Systeeminstellingen → Privacy en beveiliging → Microfoon", "starting the audio input failed (error %s); does KOGGE Monitor have access to the microphone? See System Settings → Privacy & Security → Microphone", "Audioeingang starten fehlgeschlagen (Fehler %s); hat KOGGE Monitor Zugriff auf das Mikrofon? Siehe Systemeinstellungen → Datenschutz & Sicherheit → Mikrofon", "échec du démarrage de l'entrée audio (erreur %s) ; KOGGE Monitor a-t-il accès au micro ? Voir Réglages Système → Confidentialité et sécurité → Micro", "no se pudo iniciar la entrada de audio (error %s); ¿tiene KOGGE Monitor acceso al micrófono? Consulta Ajustes del Sistema → Privacidad y seguridad → Micrófono", "avvio dell'ingresso audio non riuscito (errore %s); KOGGE Monitor ha accesso al microfono? Vedi Impostazioni di Sistema → Privacy e sicurezza → Microfono"},
	{"baudrate %s wordt niet ondersteund", "baud rate %s is not supported", "Baudrate %s wird nicht unterstützt", "le débit %s n'est pas pris en charge", "la velocidad %s no es compatible", "il baud rate %s non è supportato"},
	{"poort %s openen mislukt: %s", "opening port %s failed: %s", "Port %s öffnen fehlgeschlagen: %s", "échec de l'ouverture du port %s : %s", "no se pudo abrir el puerto %s: %s", "apertura della porta %s non riuscita: %s"},
	{"poortinstellingen lezen mislukt: %s", "reading the port settings failed: %s", "Porteinstellungen lesen fehlgeschlagen: %s", "échec de la lecture des réglages du port : %s", "no se pudieron leer los ajustes del puerto: %s", "lettura delle impostazioni della porta non riuscita: %s"},
	{"poort instellen mislukt: %s", "setting up the port failed: %s", "Port einrichten fehlgeschlagen: %s", "échec du réglage du port : %s", "no se pudo configurar el puerto: %s", "configurazione della porta non riuscita: %s"},
	{"audio-ingang %s niet gevonden; is het apparaat losgekoppeld of heeft Windows de naam veranderd? Kies hem opnieuw onder Instellingen → Audio", "audio input %s not found; is the device disconnected, or did Windows change its name? Choose it again under Settings → Audio", "Audioeingang %s nicht gefunden; ist das Gerät getrennt, oder hat Windows den Namen geändert? Wähle ihn neu unter Einstellungen → Audio", "entrée audio %s introuvable ; l'appareil est-il débranché, ou Windows a-t-il changé son nom ? Choisissez-la à nouveau dans Réglages → Audio", "no se encuentra la entrada de audio %s; ¿está desconectado el dispositivo o Windows cambió su nombre? Elígela de nuevo en Ajustes → Audio", "ingresso audio %s non trovato; il dispositivo è scollegato, o Windows ha cambiato il nome? Sceglilo di nuovo in Impostazioni → Audio"},
	{"audio-uitgang %s niet gevonden; is het apparaat losgekoppeld of heeft Windows de naam veranderd? Kies hem opnieuw onder Instellingen → Audio", "audio output %s not found; is the device disconnected, or did Windows change its name? Choose it again under Settings → Audio", "Audioausgang %s nicht gefunden; ist das Gerät getrennt, oder hat Windows den Namen geändert? Wähle ihn neu unter Einstellungen → Audio", "sortie audio %s introuvable ; l'appareil est-il débranché, ou Windows a-t-il changé son nom ? Choisissez-la à nouveau dans Réglages → Audio", "no se encuentra la salida de audio %s; ¿está desconectado el dispositivo o Windows cambió su nombre? Elígela de nuevo en Ajustes → Audio", "uscita audio %s non trovata; il dispositivo è scollegato, o Windows ha cambiato il nome? Sceglila di nuovo in Impostazioni → Audio"},
	{"audio-ingang: geen geheugen voor de buffers", "audio input: no memory for the buffers", "Audioeingang: kein Speicher für die Puffer", "entrée audio : pas de mémoire pour les tampons", "entrada de audio: no hay memoria para los búferes", "ingresso audio: nessuna memoria per i buffer"},
	{"audio-uitgang %s kan niet openen (MMSYSERR %s)", "audio output %s cannot be opened (MMSYSERR %s)", "Audioausgang %s lässt sich nicht öffnen (MMSYSERR %s)", "impossible d'ouvrir la sortie audio %s (MMSYSERR %s)", "no se puede abrir la salida de audio %s (MMSYSERR %s)", "impossibile aprire l'uscita audio %s (MMSYSERR %s)"},
	{"audio-uitgang: geen geheugen voor de buffer", "audio output: no memory for the buffer", "Audioausgang: kein Speicher für den Puffer", "sortie audio : pas de mémoire pour le tampon", "salida de audio: no hay memoria para el búfer", "uscita audio: nessuna memoria per il buffer"},
	{"audio-uitgang reageert niet meer na stoppen", "audio output no longer responds after stopping", "Audioausgang reagiert nach dem Stoppen nicht mehr", "la sortie audio ne répond plus après l'arrêt", "la salida de audio ya no responde tras detenerse", "l'uscita audio non risponde più dopo l'arresto"},
	{"OK:%s", "OK:%s", "OK:%s", "OK:%s", "OK:%s", "OK:%s"},
	{"de website is niet te vinden", "the website cannot be found", "die Website ist nicht zu finden", "le site est introuvable", "no se encuentra el sitio web", "il sito non si trova"},
	{"de website antwoordde niet op tijd", "the website did not answer in time", "die Website antwortete nicht rechtzeitig", "le site n'a pas répondu à temps", "el sitio web no respondió a tiempo", "il sito non ha risposto in tempo"},
	{"het beveiligingscertificaat van de website klopt niet", "the website's security certificate is not valid", "das Sicherheitszertifikat der Website stimmt nicht", "le certificat de sécurité du site n'est pas valable", "el certificado de seguridad del sitio no es válido", "il certificato di sicurezza del sito non è valido"},
	{"de verbinding werd niet aangenomen", "the connection was refused", "die Verbindung wurde nicht angenommen", "la connexion a été refusée", "la conexión fue rechazada", "la connessione è stata rifiutata"},
	{"aangekomen op %s: %s bewaard, %s afgevallen", "arrived at %s: %s stored, %s rejected", "angekommen auf %s: %s gespeichert, %s abgelehnt", "arrivé sur %s : %s enregistrés, %s rejetés", "llegó a %s: %s guardados, %s descartados", "arrivato su %s: %s salvati, %s scartati"},
	{"te kort om naar het spectrum te kijken", "too short to look at the spectrum", "zu kurz, um das Spektrum anzusehen", "trop court pour examiner le spectre", "demasiado corto para mirar el espectro", "troppo corto per guardare lo spettro"},
	{"geen signaal in de opname", "no signal in the recording", "kein Signal in der Aufnahme", "pas de signal dans l'enregistrement", "no hay señal en la grabación", "nessun segnale nella registrazione"},
	{"alleen ruis tussen 250 en 2500 Hz", "only noise between 250 and 2500 Hz", "nur Rauschen zwischen 250 und 2500 Hz", "uniquement du bruit entre 250 et 2500 Hz", "solo ruido entre 250 y 2500 Hz", "solo rumore tra 250 e 2500 Hz"},
	{"sterkste signaal rond %s Hz, %s dB boven de ruis", "strongest signal around %s Hz, %s dB above the noise", "stärkstes Signal um %s Hz, %s dB über dem Rauschen", "signal le plus fort vers %s Hz, %s dB au-dessus du bruit", "señal más fuerte hacia %s Hz, %s dB sobre el ruido", "segnale più forte intorno a %s Hz, %s dB sopra il rumore"},
	{"Verbonden! Dialfrequentie %s kHz", "Connected! Dial frequency %s kHz", "Verbunden! Dialfrequenz %s kHz", "Connecté ! Fréquence %s kHz", "¡Conectado! Frecuencia de dial %s kHz", "Collegato! Frequenza %s kHz"},
	{"dat is geen roepnaam en geen luisternummer (bijv. NL-12345)", "that is neither a call sign nor a listener number (e.g. NL-12345)", "das ist weder ein Rufzeichen noch eine Hörernummer (z. B. DE-E12345)", "ce n'est ni un indicatif ni un numéro d'écouteur (p. ex. F-12345)", "no es un indicativo ni un número de escucha (p. ej. EA-12345)", "non è né un nominativo né un numero d'ascolto (es. I-12345)"},
	{"ongeldige locator", "invalid locator", "ungültiger Locator", "locator non valide", "locator no válido", "locator non valido"},
	{"die dialfrequentie ligt in geen amateurband", "that dial frequency is not in an amateur band", "diese Dialfrequenz liegt in keinem Amateurband", "cette fréquence n'est dans aucune bande amateur", "esa frecuencia no está en ninguna banda de aficionado", "quella frequenza non è in una banda radioamatoriale"},
	{"vul eerst je roepnaam of luisternummer in", "enter your call sign or listener number first", "trage zuerst dein Rufzeichen oder deine Hörernummer ein", "saisissez d'abord votre indicatif ou numéro d'écouteur", "introduce primero tu indicativo o número de escucha", "inserisci prima il tuo nominativo o numero d'ascolto"},
	{"vul de locator van de luisterpost in", "enter the locator of the listening post", "trage den Locator des Hörpostens ein", "saisissez le locator du poste d'écoute", "introduce el locator del puesto de escucha", "inserisci il locator del posto d'ascolto"},
	{"vul de dialfrequentie van de luisterpost in", "enter the dial frequency of the listening post", "trage die Dialfrequenz des Hörpostens ein", "saisissez la fréquence du poste d'écoute", "introduce la frecuencia de dial del puesto de escucha", "inserisci la frequenza del posto d'ascolto"},
	{"er ging niets weg; staat het adres goed?", "nothing was sent; is the address right?", "es wurde nichts gesendet; stimmt die Adresse?", "rien n'est parti ; l'adresse est-elle bonne ?", "no se envió nada; ¿está bien la dirección?", "non è partito niente; l'indirizzo è giusto?"},
	{"seriële poorten alleen ondersteund op Windows in deze build", "serial ports are only supported on Windows in this build", "serielle Ports werden in diesem Build nur unter Windows unterstützt", "ports série pris en charge uniquement sous Windows dans cette version", "puertos serie solo compatibles con Windows en esta versión", "porte seriali supportate solo su Windows in questa versione"},
	{"Gelukt, %s.", "Done, %s.", "Geschafft, %s.", "Réussi, %s.", "Hecho, %s.", "Fatto, %s."},
	{" Let op: in de demo meldt de monitor geen gehoorde stations, alleen deze proef.", " Note: in demo mode the monitor reports no heard stations, only this test.", " Achtung: im Demo-Modus meldet der Monitor keine gehörten Stationen, nur diesen Test.", " Attention : en mode démo le moniteur ne signale aucune station, seulement cet essai.", " Ojo: en modo demo el monitor no notifica estaciones, solo esta prueba.", " Attenzione: in modalità demo il monitor non segnala stazioni, solo questa prova."},
	{"Gelukt, %s. Let op: in de demo meldt de monitor geen gehoorde stations, alleen deze proef.", "Done, %s. Note: in demo mode the monitor reports no heard stations, only this test.", "Geschafft, %s. Achtung: im Demo-Modus meldet der Monitor keine gehörten Stationen, nur diesen Test.", "Réussi, %s. Attention : en mode démo le moniteur ne signale aucune station, seulement cet essai.", "Hecho, %s. Ojo: en modo demo el monitor no notifica estaciones, solo esta prueba.", "Fatto, %s. Attenzione: in modalità demo il monitor non segnala stazioni, solo questa prova."},
	{"er staat geen signaal in deze opname. Staat de online SDR op dezelfde dialfrequentie als KOGGE Chat, en in USB?", "there is no signal in this recording. Is the online SDR on the same dial frequency as KOGGE Chat, and in USB?", "in dieser Aufnahme ist kein Signal. Steht der Online-SDR auf derselben Dialfrequenz wie KOGGE Chat, und in USB?", "il n'y a pas de signal dans cet enregistrement. Le SDR en ligne est-il sur la même fréquence que KOGGE Chat, et en USB ?", "no hay señal en esta grabación. ¿Está el SDR en línea en la misma frecuencia de dial que KOGGE Chat, y en USB?", "non c'è segnale in questa registrazione. L'SDR online è sulla stessa frequenza di KOGGE Chat, e in USB?"},
	{"de opname duurt %s s. Een CQ duurt 4,9 s in CHAT-W en 12,6 s in CHAT-N, en een lang bericht ruim een minuut — neem de hele uitzending op, niet een stukje.", "the recording lasts %s s. A CQ takes 4.9 s in CHAT-W and 12.6 s in CHAT-N, and a long message more than a minute — record the whole transmission, not a part.", "die Aufnahme dauert %s s. Ein CQ dauert 4,9 s in CHAT-W und 12,6 s in CHAT-N, eine lange Nachricht über eine Minute — nimm die ganze Aussendung auf, nicht nur ein Stück.", "l'enregistrement dure %s s. Un CQ dure 4,9 s en CHAT-W et 12,6 s en CHAT-N, un long message plus d'une minute — enregistrez toute l'émission, pas un morceau.", "la grabación dura %s s. Un CQ dura 4,9 s en CHAT-W y 12,6 s en CHAT-N, y un mensaje largo más de un minuto — graba toda la emisión, no un trozo.", "la registrazione dura %s s. Un CQ dura 4,9 s in CHAT-W e 12,6 s in CHAT-N, un messaggio lungo oltre un minuto — registra tutta la trasmissione, non un pezzo."},
	{"er staat wel signaal in, maar geen KOGGE. Controleer of de SDR op dezelfde dialfrequentie staat als KOGGE Chat en of je op het goede profiel zoekt (breed of smal).", "there is a signal, but no KOGGE. Check that the SDR is on the same dial frequency as KOGGE Chat and that you search the right profile (wide or narrow).", "es ist Signal da, aber kein KOGGE. Prüfe, ob der SDR auf derselben Dialfrequenz wie KOGGE Chat steht und ob du im richtigen Profil suchst (breit oder schmal).", "il y a du signal, mais pas de KOGGE. Vérifiez que le SDR est sur la même fréquence que KOGGE Chat et que vous cherchez le bon profil (large ou étroit).", "hay señal, pero no KOGGE. Comprueba que el SDR está en la misma frecuencia que KOGGE Chat y que buscas en el perfil correcto (ancho o estrecho).", "c'è segnale, ma non KOGGE. Controlla che l'SDR sia sulla stessa frequenza di KOGGE Chat e che cerchi nel profilo giusto (largo o stretto)."},
	{"CAT-PTT zonder CAT-verbinding", "CAT PTT without a CAT connection", "CAT-PTT ohne CAT-Verbindung", "PTT par CAT sans liaison CAT", "PTT por CAT sin conexión CAT", "PTT via CAT senza collegamento CAT"},
	{"audio-uitgang schrijven mislukt", "writing to the audio output failed", "Schreiben auf den Audioausgang fehlgeschlagen", "échec de l'écriture sur la sortie audio", "falló la escritura en la salida de audio", "scrittura sull'uscita audio non riuscita"},
	{"de opname is korter dan een seconde", "the recording is shorter than one second", "die Aufnahme ist kürzer als eine Sekunde", "l'enregistrement dure moins d'une seconde", "la grabación dura menos de un segundo", "la registrazione dura meno di un secondo"},
	{"deze versie leest geen geluidsapparaten uit. Gebruik \"SDR-tabblad delen\" voor de online SDR, of open een WAV-bestand", "this version does not read sound devices. Use \"Share SDR tab\" for the online SDR, or open a WAV file", "diese Version liest keine Audiogeräte aus. Nutze „SDR-Tab teilen“ für den Online-SDR oder öffne eine WAV-Datei", "cette version ne lit pas les périphériques audio. Utilisez « Partager l'onglet SDR » pour le SDR en ligne, ou ouvrez un fichier WAV", "esta versión no lee dispositivos de sonido. Usa «Compartir pestaña SDR» para el SDR en línea o abre un archivo WAV", "questa versione non legge i dispositivi audio. Usa «Condividi scheda SDR» per l'SDR online, o apri un file WAV"},
	{"geen COM-poort gekozen", "no COM port selected", "kein COM-Port gewählt", "aucun port COM choisi", "ningún puerto COM elegido", "nessuna porta COM scelta"},
	{"geen poort voor RTS/DTR", "no port for RTS/DTR", "kein Port für RTS/DTR", "pas de port pour RTS/DTR", "no hay puerto para RTS/DTR", "nessuna porta per RTS/DTR"},
	{"onverwacht CI-V-antwoord", "unexpected CI-V reply", "unerwartete CI-V-Antwort", "réponse CI-V inattendue", "respuesta CI-V inesperada", "risposta CI-V inattesa"},
	{"onverwacht meterantwoord", "unexpected meter reply", "unerwartete Messwert-Antwort", "réponse de mesure inattendue", "respuesta de medida inesperada", "risposta di misura inattesa"},
	{"time-out CI-V", "CI-V time-out", "CI-V-Zeitüberschreitung", "délai CI-V dépassé", "tiempo de espera CI-V agotado", "timeout CI-V"},
	{"time-out: geen antwoord van transceiver", "time-out: no reply from the transceiver", "Zeitüberschreitung: keine Antwort vom Transceiver", "délai dépassé : pas de réponse du transceiver", "tiempo agotado: sin respuesta del transceptor", "timeout: nessuna risposta dal ricetrasmettitore"},
	{"transceiver weigert commando (NG)", "the transceiver refuses the command (NG)", "der Transceiver verweigert den Befehl (NG)", "le transceiver refuse la commande (NG)", "el transceptor rechaza la orden (NG)", "il ricetrasmettitore rifiuta il comando (NG)"},
	{"%s instellen mislukt: %s", "setting %s failed: %s", "%s einstellen fehlgeschlagen: %s", "échec du réglage de %s : %s", "falló la configuración de %s: %s", "impostazione di %s non riuscita: %s"},
	{"Instellingen konden niet worden opgeslagen: %s", "Settings could not be saved: %s", "Einstellungen konnten nicht gespeichert werden: %s", "Impossible d'enregistrer les réglages : %s", "No se pudieron guardar los ajustes: %s", "Impossibile salvare le impostazioni: %s"},
	{"%s openen mislukt: %s (in gebruik door ander programma?)", "opening %s failed: %s (in use by another program?)", "%s öffnen fehlgeschlagen: %s (von einem anderen Programm belegt?)", "échec de l'ouverture de %s : %s (utilisé par un autre programme ?)", "no se pudo abrir %s: %s (¿lo usa otro programa?)", "apertura di %s non riuscita: %s (usata da un altro programma?)"},
	{"WASAPI niet beschikbaar", "WASAPI not available", "WASAPI nicht verfügbar", "WASAPI indisponible", "WASAPI no disponible", "WASAPI non disponibile"},
	{"audio-ingang openen mislukt (MMSYSERR %s)", "opening the audio input failed (MMSYSERR %s)", "Öffnen des Audioeingangs fehlgeschlagen (MMSYSERR %s)", "échec de l'ouverture de l'entrée audio (MMSYSERR %s)", "no se pudo abrir la entrada de audio (MMSYSERR %s)", "apertura dell'ingresso audio non riuscita (MMSYSERR %s)"},
	{"audio-uitgang openen mislukt (MMSYSERR %s)", "opening the audio output failed (MMSYSERR %s)", "Öffnen des Audioausgangs fehlgeschlagen (MMSYSERR %s)", "échec de l'ouverture de la sortie audio (MMSYSERR %s)", "no se pudo abrir la salida de audio (MMSYSERR %s)", "apertura dell'uscita audio non riuscita (MMSYSERR %s)"},
	{"er wordt al een opname nagelopen; wacht tot die klaar is", "a recording is already being processed; wait until it is done", "es wird schon eine Aufnahme ausgewertet; warte, bis sie fertig ist", "un enregistrement est déjà en cours d'analyse ; attendez la fin", "ya se está analizando una grabación; espera a que termine", "si sta già analizzando una registrazione; attendi che finisca"},
	{"de monitor zendt nooit", "the monitor never transmits", "der Monitor sendet nie", "le moniteur n'émet jamais", "el monitor nunca transmite", "il monitor non trasmette mai"},
	{"de server antwoordde met %s", "the server replied with %s", "der Server antwortete mit %s", "le serveur a répondu %s", "el servidor respondió con %s", "il server ha risposto con %s"},
	{"die uitgang bestaat niet meer", "that output no longer exists", "diesen Ausgang gibt es nicht mehr", "cette sortie n'existe plus", "esa salida ya no existe", "quell'uscita non esiste più"},
	{"formaat van de uitgang onbekend (%s)", "unknown output format (%s)", "unbekanntes Ausgangsformat (%s)", "format de sortie inconnu (%s)", "formato de salida desconocido (%s)", "formato dell'uscita sconosciuto (%s)"},
	{"geen uitgangen gevonden", "no outputs found", "keine Ausgänge gefunden", "aucune sortie trouvée", "no se encontraron salidas", "nessuna uscita trovata"},
	{"het versiebestand is niet te lezen", "the version file cannot be read", "die Versionsdatei ist nicht lesbar", "le fichier de version est illisible", "no se puede leer el archivo de versión", "il file di versione non è leggibile"},
	{"het versiebestand noemt geen versie", "the version file gives no version", "die Versionsdatei nennt keine Version", "le fichier de version n'indique pas de version", "el archivo de versión no indica versión", "il file di versione non indica alcuna versione"},
	{"onbekend protocol %s", "unknown protocol %s", "unbekanntes Protokoll %s", "protocole inconnu %s", "protocolo desconocido %s", "protocollo sconosciuto %s"},
	{"onwerkbaar formaat van de uitgang", "unusable output format", "unbrauchbares Ausgangsformat", "format de sortie inutilisable", "formato de salida inutilizable", "formato dell'uscita inutilizzabile"},
	{"opname starten mislukt (%s)", "starting the recording failed (%s)", "Aufnahme starten fehlgeschlagen (%s)", "échec du démarrage de l'enregistrement (%s)", "no se pudo iniciar la grabación (%s)", "avvio della registrazione non riuscito (%s)"},
	{"uitgang %s niet gevonden", "output %s not found", "Ausgang %s nicht gefunden", "sortie %s introuvable", "salida %s no encontrada", "uscita %s non trovata"},
	{"uitgang openen mislukt (%s)", "opening the output failed (%s)", "Öffnen des Ausgangs fehlgeschlagen (%s)", "échec de l'ouverture de la sortie (%s)", "no se pudo abrir la salida (%s)", "apertura dell'uscita non riuscita (%s)"},
	{"deze Windows laat meeluisteren met een uitgang niet toe. Gebruik anders \"SDR-tabblad delen\" als de SDR in de browser staat, of zet Stereo Mix aan in het geluidsmenu van Windows.", "this Windows does not allow listening to an output. Otherwise use \"Share SDR tab\" if the SDR is in the browser, or turn on Stereo Mix in the Windows sound settings.", "dieses Windows erlaubt kein Mithören an einem Ausgang. Nutze sonst „SDR-Tab teilen“, wenn der SDR im Browser läuft, oder schalte Stereomix in den Windows-Soundeinstellungen ein.", "ce Windows ne permet pas d'écouter une sortie. Sinon utilisez « Partager l'onglet SDR » si le SDR est dans le navigateur, ou activez le Mixage stéréo dans les paramètres son de Windows.", "este Windows no permite escuchar una salida. Si no, usa «Compartir pestaña SDR» si el SDR está en el navegador, o activa la Mezcla estéreo en el sonido de Windows.", "questo Windows non permette di ascoltare un'uscita. Altrimenti usa «Condividi scheda SDR» se l'SDR è nel browser, o attiva Stereo Mix nelle impostazioni audio di Windows."},
	{"deze uitgang is door een ander programma in beslag genomen (exclusieve modus). Gebruik anders \"SDR-tabblad delen\" als de SDR in de browser staat, of zet Stereo Mix aan in het geluidsmenu van Windows.", "this output is taken by another program (exclusive mode). Otherwise use \"Share SDR tab\" if the SDR is in the browser, or turn on Stereo Mix in the Windows sound settings.", "dieser Ausgang ist von einem anderen Programm belegt (exklusiver Modus). Nutze sonst „SDR-Tab teilen“, wenn der SDR im Browser läuft, oder schalte Stereomix in den Windows-Soundeinstellungen ein.", "cette sortie est prise par un autre programme (mode exclusif). Sinon utilisez « Partager l'onglet SDR » si le SDR est dans le navigateur, ou activez le Mixage stéréo dans les paramètres son de Windows.", "esta salida la ocupa otro programa (modo exclusivo). Si no, usa «Compartir pestaña SDR» si el SDR está en el navegador, o activa la Mezcla estéreo en el sonido de Windows.", "questa uscita è occupata da un altro programma (modalità esclusiva). Altrimenti usa «Condividi scheda SDR» se l'SDR è nel browser, o attiva Stereo Mix nelle impostazioni audio di Windows."},
	{"het formaat van deze uitgang wordt niet ondersteund. Gebruik anders \"SDR-tabblad delen\" als de SDR in de browser staat, of zet Stereo Mix aan in het geluidsmenu van Windows.", "the format of this output is not supported. Otherwise use \"Share SDR tab\" if the SDR is in the browser, or turn on Stereo Mix in the Windows sound settings.", "das Format dieses Ausgangs wird nicht unterstützt. Nutze sonst „SDR-Tab teilen“, wenn der SDR im Browser läuft, oder schalte Stereomix in den Windows-Soundeinstellungen ein.", "le format de cette sortie n'est pas pris en charge. Sinon utilisez « Partager l'onglet SDR » si le SDR est dans le navigateur, ou activez le Mixage stéréo dans les paramètres son de Windows.", "el formato de esta salida no es compatible. Si no, usa «Compartir pestaña SDR» si el SDR está en el navegador, o activa la Mezcla estéreo en el sonido de Windows.", "il formato di questa uscita non è supportato. Altrimenti usa «Condividi scheda SDR» se l'SDR è nel browser, o attiva Stereo Mix nelle impostazioni audio di Windows."},
	{"deze uitgang is verdwenen; kies hem opnieuw.", "this output has disappeared; choose it again.", "dieser Ausgang ist verschwunden; wähle ihn neu.", "cette sortie a disparu ; choisissez-la à nouveau.", "esta salida ha desaparecido; elígela de nuevo.", "questa uscita è scomparsa; sceglila di nuovo."},
	{"Windows weigert toegang tot dit geluidsapparaat. Kijk bij Instellingen > Privacy > Microfoon of toegang voor bureaubladprogramma's aanstaat.", "Windows refuses access to this sound device. Check under Settings > Privacy > Microphone that access for desktop apps is on.", "Windows verweigert den Zugriff auf dieses Audiogerät. Prüfe unter Einstellungen > Datenschutz > Mikrofon, ob der Zugriff für Desktop-Apps an ist.", "Windows refuse l'accès à ce périphérique audio. Vérifiez dans Paramètres > Confidentialité > Microphone que l'accès des applications de bureau est activé.", "Windows deniega el acceso a este dispositivo de sonido. Comprueba en Configuración > Privacidad > Micrófono que el acceso de las aplicaciones de escritorio está activado.", "Windows nega l'accesso a questo dispositivo audio. Controlla in Impostazioni > Privacy > Microfono che l'accesso per le app desktop sia attivo."},
	{"meeluisteren met deze uitgang lukt niet (%s). Gebruik anders \"SDR-tabblad delen\" als de SDR in de browser staat, of zet Stereo Mix aan in het geluidsmenu van Windows.", "listening to this output does not work (%s). Otherwise use \"Share SDR tab\" if the SDR is in the browser, or turn on Stereo Mix in the Windows sound settings.", "Mithören an diesem Ausgang klappt nicht (%s). Nutze sonst „SDR-Tab teilen“, wenn der SDR im Browser läuft, oder schalte Stereomix in den Windows-Soundeinstellungen ein.", "l'écoute de cette sortie ne fonctionne pas (%s). Sinon utilisez « Partager l'onglet SDR » si le SDR est dans le navigateur, ou activez le Mixage stéréo dans les paramètres son de Windows.", "no se puede escuchar esta salida (%s). Si no, usa «Compartir pestaña SDR» si el SDR está en el navegador, o activa la Mezcla estéreo en el sonido de Windows.", "l'ascolto di questa uscita non funziona (%s). Altrimenti usa «Condividi scheda SDR» se l'SDR è nel browser, o attiva Stereo Mix nelle impostazioni audio di Windows."},
	{"bestand is te kort om een WAV te zijn", "the file is too short to be a WAV", "die Datei ist zu kurz für eine WAV", "le fichier est trop court pour être un WAV", "el archivo es demasiado corto para ser un WAV", "il file è troppo corto per essere un WAV"},
	{"dit is geen WAV-bestand (het begint met %s); sla de opname op als WAV, niet als MP3, FLAC of Opus", "this is not a WAV file (it starts with %s); save the recording as WAV, not as MP3, FLAC or Opus", "das ist keine WAV-Datei (sie beginnt mit %s); speichere die Aufnahme als WAV, nicht als MP3, FLAC oder Opus", "ce n'est pas un fichier WAV (il commence par %s) ; enregistrez en WAV, pas en MP3, FLAC ou Opus", "no es un archivo WAV (empieza por %s); guarda la grabación como WAV, no como MP3, FLAC u Opus", "non è un file WAV (inizia con %s); salva la registrazione come WAV, non come MP3, FLAC o Opus"},
	{"de WAV-kop is beschadigd", "the WAV header is damaged", "der WAV-Kopf ist beschädigt", "l'en-tête WAV est endommagé", "la cabecera WAV está dañada", "l'intestazione WAV è danneggiata"},
	{"de WAV bevat geen formaatblok (fmt)", "the WAV has no format block (fmt)", "die WAV enthält keinen Formatblock (fmt)", "le WAV n'a pas de bloc de format (fmt)", "el WAV no tiene bloque de formato (fmt)", "il WAV non ha un blocco di formato (fmt)"},
	{"de WAV bevat geen geluid", "the WAV contains no sound", "die WAV enthält keinen Ton", "le WAV ne contient pas de son", "el WAV no contiene sonido", "il WAV non contiene audio"},
	{"onwerkbaar aantal kanalen (%s)", "unusable number of channels (%s)", "unbrauchbare Anzahl Kanäle (%s)", "nombre de canaux inutilisable (%s)", "número de canales inutilizable (%s)", "numero di canali inutilizzabile (%s)"},
	{"onwerkbare samplerate (%s Hz)", "unusable sample rate (%s Hz)", "unbrauchbare Abtastrate (%s Hz)", "fréquence d'échantillonnage inutilisable (%s Hz)", "frecuencia de muestreo inutilizable (%s Hz)", "frequenza di campionamento inutilizzabile (%s Hz)"},
	{"dit WAV-formaat kan ik niet lezen (code %s, %s bits); sla de opname op als 16-bit PCM WAV", "I cannot read this WAV format (code %s, %s bits); save the recording as 16-bit PCM WAV", "dieses WAV-Format kann ich nicht lesen (Code %s, %s Bit); speichere die Aufnahme als 16-Bit-PCM-WAV", "je ne sais pas lire ce format WAV (code %s, %s bits) ; enregistrez en WAV PCM 16 bits", "no puedo leer este formato WAV (código %s, %s bits); guarda la grabación como WAV PCM de 16 bits", "non riesco a leggere questo formato WAV (codice %s, %s bit); salva la registrazione come WAV PCM a 16 bit"},
	{"het bestand kon niet helemaal gelezen worden", "the file could not be read completely", "die Datei konnte nicht vollständig gelesen werden", "le fichier n'a pas pu être lu entièrement", "no se pudo leer el archivo por completo", "il file non è stato letto per intero"},
	{"het bestand kwam niet volledig binnen", "the file did not arrive completely", "die Datei kam nicht vollständig an", "le fichier n'est pas arrivé en entier", "el archivo no llegó completo", "il file non è arrivato per intero"},
	{"het bestand is leeg", "the file is empty", "die Datei ist leer", "le fichier est vide", "el archivo está vacío", "il file è vuoto"},
	{"het bestand is groter dan 200 MB; knip de opname in stukken", "the file is larger than 200 MB; split the recording into parts", "die Datei ist größer als 200 MB; teile die Aufnahme auf", "le fichier dépasse 200 Mo ; découpez l'enregistrement", "el archivo supera 200 MB; divide la grabación en partes", "il file supera 200 MB; dividi la registrazione in parti"},
	{"Geen CAT gekozen; poort voor PTT is wel geopend.", "No CAT selected; the port for PTT is open.", "Kein CAT gewählt; der Port für PTT ist geöffnet.", "Pas de CAT choisi ; le port pour le PTT est ouvert.", "Ningún CAT elegido; el puerto para PTT está abierto.", "Nessun CAT scelto; la porta per il PTT è aperta."},
	{"frequentie buiten bereik", "frequency out of range", "Frequenz außerhalb des Bereichs", "fréquence hors limites", "frecuencia fuera de rango", "frequenza fuori intervallo"},
	{"lijst niet te lezen", "list cannot be read", "Liste nicht lesbar", "liste illisible", "no se puede leer la lista", "elenco non leggibile"},
	{"adres te lang", "address too long", "Adresse zu lang", "adresse trop longue", "dirección demasiado larga", "indirizzo troppo lungo"},
	{"onbekende taal", "unknown language", "unbekannte Sprache", "langue inconnue", "idioma desconocido", "lingua sconosciuta"},
	{"Het programma reageert weer.", "The program is responding again.", "Das Programm reagiert wieder.", "Le programme répond à nouveau.", "El programa vuelve a responder.", "Il programma risponde di nuovo."},
	{"Het programma zit vast (%s). Er is een verslag weggeschreven in kogge.log; stuur dat op.", "The program is stuck (%s). A report was written to kogge.log; please send it in.", "Das Programm hängt (%s). Ein Bericht wurde in kogge.log geschrieben; schick ihn bitte ein.", "Le programme est bloqué (%s). Un rapport a été écrit dans kogge.log ; envoyez-le.", "El programa está bloqueado (%s). Se ha escrito un informe en kogge.log; envíalo.", "Il programma è bloccato (%s). È stato scritto un rapporto in kogge.log; invialo."},
	{"kijken mislukt: %s", "check failed: %s", "Prüfen fehlgeschlagen: %s", "échec de la vérification : %s", "falló la comprobación: %s", "controllo non riuscito: %s"},
	{"melden mislukt: %s", "reporting failed: %s", "Melden fehlgeschlagen: %s", "échec du signalement : %s", "falló la notificación: %s", "segnalazione non riuscita: %s"},
	{"aangekomen op %s: %s bewaard", "arrived at %s: %s stored", "angekommen auf %s: %s gespeichert", "arrivé sur %s : %s enregistrés", "llegó a %s: %s guardados", "arrivato su %s: %s salvati"},
	{"de server %s keurde de proefmelding goed", "the server %s accepted the test report", "der Server %s hat die Testmeldung angenommen", "le serveur %s a accepté le signalement d'essai", "el servidor %s aceptó la notificación de prueba", "il server %s ha accettato la segnalazione di prova"},
	{"aangekomen op %s", "arrived at %s", "angekommen auf %s", "arrivé sur %s", "llegó a %s", "arrivato su %s"},
	{"Transceiver: %s", "Transceiver: %s", "Transceiver: %s", "Transceiver : %s", "Transceptor: %s", "Ricetrasmettitore: %s"},
	{"CAT: %s", "CAT: %s", "CAT: %s", "CAT : %s", "CAT: %s", "CAT: %s"},
	{"Audio: %s", "Audio: %s", "Audio: %s", "Audio : %s", "Audio: %s", "Audio: %s"},
}

type meldPatroon struct {
	re  *regexp.Regexp
	uit [5]string
}

var meldPatronen = func() []meldPatroon {
	uit := make([]meldPatroon, 0, len(meldSjablonen))
	for _, f := range meldSjablonen {
		delen := strings.Split(f[0], "%s")
		for i := range delen {
			delen[i] = regexp.QuoteMeta(delen[i])
		}
		re := strings.Join(delen, "(.+?)")
		if strings.HasSuffix(f[0], "%s") {
			re = strings.TrimSuffix(re, "(.+?)") + "(.+)"
		}
		var t [5]string
		copy(t[:], f[1:])
		uit = append(uit, meldPatroon{regexp.MustCompile("^" + re + "$"), t})
	}
	// Een sjabloon dat met een invulplek begint ("%s openen mislukt") past op
	// bijna alles; die komen daarom pas als niets anders paste. Verder gaan
	// de langste sjablonen voor, dan wint "aangekomen op %s: %s bewaard" van
	// "aangekomen op %s".
	sort.SliceStable(uit, func(i, j int) bool {
		a, b := uit[i].re.String(), uit[j].re.String()
		va, vb := strings.HasPrefix(a, "^(.+"), strings.HasPrefix(b, "^(.+")
		if va != vb {
			return !va
		}
		return len(a) > len(b)
	})
	return uit
}()

var globaleTaal atomic.Value

func zetMeldTaal(taal string) { globaleTaal.Store(taal) }

func huidigeTaal() string {
	if v, ok := globaleTaal.Load().(string); ok && v != "" {
		return v
	}
	return "nl"
}

var invulplek = regexp.MustCompile(`%s`)

// vertaalMelding vertaalt een melding; lukt dat niet, dan gaat hij zoals hij is.
func vertaalMelding(taal, nl string) string {
	return vertaalStuk(taal, nl, 0)
}

func vertaalStuk(taal, s string, diepte int) string {
	idx := -1
	for i, t := range meldTalen {
		if t == taal {
			idx = i
		}
	}
	if idx < 0 || diepte > 4 {
		return s
	}
	for _, p := range meldPatronen {
		m := p.re.FindStringSubmatch(s)
		if m == nil {
			continue
		}
		i := 0
		return invulplek.ReplaceAllStringFunc(p.uit[idx], func(string) string {
			i++
			if i < len(m) {
				return vertaalStuk(taal, m[i], diepte+1)
			}
			return ""
		})
	}
	return s
}

// vertaalWavInfo: de korte beschrijving van een WAV ("48 kHz, 2 kanalen,
// 16-bit PCM (kanaal 1 gebruikt)").
func vertaalWavInfo(taal, s string) string {
	w := map[string][3]string{
		"en": {"channels", "channel $1 used", "file is truncated"},
		"de": {"Kanäle", "Kanal $1 benutzt", "Datei ist abgeschnitten"},
		"fr": {"canaux", "canal $1 utilisé", "fichier tronqué"},
		"es": {"canales", "canal $1 usado", "archivo truncado"},
		"it": {"canali", "canale $1 usato", "file troncato"},
	}[taal]
	if w[0] == "" {
		return s
	}
	s = strings.ReplaceAll(s, " kanalen", " "+w[0])
	s = regexp.MustCompile(`kanaal (\d+) gebruikt`).ReplaceAllString(s, w[1])
	return strings.ReplaceAll(s, "bestand is afgekapt", w[2])
}
