# KOGGE Monitor — manual (beta)

KOGGE Monitor 1.1 · Richard A. Hendriksen, PD3RAH · https://koggemode.org

Otros idiomas: [Nederlands](MANUAL-nl.md) · [English](MANUAL-en.md) · [Deutsch](MANUAL-de.md) · [Français](MANUAL-fr.md)

El idioma del programa se elige arriba (NL, EN, DE, FR, ES, IT) o en *Ajustes → Otros → Idioma*.

## 1. Qué es

KOGGE Monitor escucha junto a KOGGE Chat. Usted transmite con KOGGE Chat y deja que el Monitor
decodifique el audio de un SDR en línea (WebSDR, KiwiSDR, OpenWebRX) situado en otro lugar del
mundo. Cada ráfaga que oye el SDR se decodifica: la cabecera, los bloques de datos y
el texto. Así ve exactamente lo que otra estación recibiría de su transmisión, sin que haga falta
una segunda estación en el aire.

También puede usar el Monitor como puesto de escucha: entonces oye a todos los que están en el aire
con KOGGE Chat, lleva un registro de escucha (SWL) y, si lo desea, notifica en el mapa de estaciones
lo que oye.

**El Monitor nunca transmite.** No tiene CAT ni PTT y funciona tranquilamente junto a KOGGE Chat en el
mismo ordenador. Cada programa tiene su propio puerto y sus propios ajustes.

El Monitor reconoce los tres perfiles de KOGGE Chat: ancho (CHAT-W, 480 Hz), medio (CHAT-M, 300 Hz)
y estrecho (CHAT-N, 187,5 Hz).

## 2. Instalación

1. Descargue `KOGGE-Monitor-Setup-<versión>.exe` de koggemode.org o de la página de versiones en
   GitHub.
2. ¿Windows dice *«Windows protegió su PC»* (SmartScreen)? Pulse **Más información** y luego
   **Ejecutar de todas formas**. El instalador aún no está firmado digitalmente.
3. Elija el idioma del instalador (inglés, neerlandés, alemán, francés, español o italiano) y pulse *Siguiente → Acepto → Instalar → Terminar*.
4. Inicie KOGGE Monitor desde el menú Inicio. Se abre en su propia ventana (una ventana de
   aplicación de Edge o Chrome).

Una versión para Chromebook (Linux) llegará pronto.

## 3. Primer inicio

1. **¿Quién escucha?** Elija *Radioaficionado* e introduzca su indicativo, o elija *Escucha (SWL)* e
   introduzca su número de escucha (por ejemplo NL-12345). Como radioaficionado aparece en el mapa
   como `INDICATIVO/SDR`; el /SDR se añade automáticamente, para que todos vean que es un receptor.
   Esto se introduce una vez; puede cambiarlo más tarde en *Ajustes → Puesto de escucha → Cambiar*.
2. **Ajustes → Puesto de escucha**: el locator y la frecuencia de dial del **SDR en línea**, no los
   suyos (vea el capítulo 5).
3. **Ajustes → Audio**: la entrada por la que llega el sonido del SDR (vea el capítulo 4).

¿Quiere echar un vistazo primero? Pulse **Demo** arriba: dos estaciones simuladas hacen un contacto
y usted escucha. No se notifica ni se registra nada. Pulse **Demo** de nuevo para volver. El Monitor
siempre arranca en modo normal.

## 4. Hacer entrar el audio del SDR

Hay cinco formas. Las dos primeras son las más sencillas.

**1. Compartir una pestaña** (nada que instalar). Abra el SDR en línea en una pestaña del mismo
navegador en el que funciona el Monitor. Pulse **Compartir pestaña SDR…**, elija esa pestaña y active
*Compartir audio de la pestaña* en la ventana que aparece. Para parar: **Dejar de compartir**.

**2. Escuchar por sus altavoces.** Elija como entrada un dispositivo con **[meeluisteren]** tras el
nombre, por ejemplo *Altavoces (Realtek(R) Audio) [meeluisteren]*. El Monitor oye entonces
exactamente lo que sale por esa salida, sea cual sea el programa, y usted sigue oyendo el SDR. Si
el SDR suena en auriculares o en una salida HDMI, elija esa. Si queda en silencio, mire en el
mezclador de volumen de Windows qué salida usa el navegador y elija la misma.

**3. Mezcla estéreo.** Si su tarjeta de sonido la tiene, actívela en la configuración de sonido de
Windows y elíjala como entrada. Eso sí, capta todo el sonido del PC.

**4. VB-Cable** (cable de audio virtual gratuito). En Windows ponga la salida del navegador en
*CABLE Input* y elija *CABLE Output* en el Monitor. La forma más limpia. Para oír el SDR usted
mismo, active en Windows *Escuchar este dispositivo* en CABLE Input.

**5. Archivo WAV.** Grabe el SDR y pulse **Abrir WAV…**. El archivo entero se analiza de una vez,
unas treinta veces más rápido que reproducirlo. Casi cualquier WAV sirve: 8, 16, 24 o 32 bits,
coma flotante, A-law y mu-law, mono o multicanal, cualquier frecuencia de muestreo, hasta 200 MB (más de media hora a 48 kHz mono). Con varios
canales, el Monitor toma el que tiene más señal. MP3, FLAC, Opus, M4A y Ogg *no* sirven: guarde
como WAV. Grabe la transmisión entera, desde antes del primer tono hasta después del último; media
ráfaga es descartada por la comprobación.

El bloque **Audio del SDR** a la izquierda muestra el nivel. Arriba a la derecha, un indicador
muestra *señal entrando*, *silencio* o *sin audio*. Mantenga el nivel por debajo de −18 dB, fuera
de la parte coloreada del medidor; si llega ahí, baje el volumen del SDR o del navegador.

## 5. El puesto de escucha: la misma frecuencia de dial

Esta es con diferencia la razón más común de que no llegue nada: **ponga el SDR en línea
exactamente en la misma frecuencia de dial que KOGGE Chat, en USB.** Así su señal aparece en el
Monitor en la misma frecuencia de audio que en KOGGE Chat. Si el SDR está desviado 2 kHz, su señal
queda fuera de su ventana y el Monitor no oye nada, aunque su señal sea perfectamente clara en la
banda.

Los diales estándar de KOGGE Chat (kHz, USB):

| Banda | Dial | Banda | Dial |
|---|---|---|---|
| 160 m | 1843,000 | 17 m | 18097,000 |
| 80 m | 3581,000 | 15 m | 21083,000 |
| 60 m | 5359,000 | 12 m | 24917,000 |
| 40 m | 7051,000 | 10 m | 28083,000 |
| 30 m | 10133,000 | 6 m | 50320,000 |
| 20 m | 14083,000 | 2 m | 144180,000 |
| 70 cm | 432070,000 | 23 cm | 1296600,000 |

La barra **Puesto de escucha** bajo las bandas:

- **Banda** — elija la banda; la frecuencia de dial salta al estándar de KOGGE Chat.
- **locator** y **dial** — los del SDR. Pulse **Fijar** (o Intro). El Monitor solo oye audio y no
  sabe dónde está sintonizado el SDR; usa estos datos para las distancias, el registro y el mapa.
- **★ Guardar** — guarda este SDR como favorito. Después lo elige con un clic en la lista de la
  izquierda, y el locator y el dial quedan ajustados al momento.
- **Abrir SDR** — abre la web del SDR (se introduce en *Ajustes → Puesto de escucha*).

Atención: si escucha a través de un SDR en, por ejemplo, Andorra, introduzca el locator de Andorra,
no el suyo.

## 6. La pantalla

| Parte | Lo que ve |
|---|---|
| Barra superior | su puesto de escucha, el reloj UTC, los botones **Compartir pestaña SDR…**, **Demo**, **Abrir WAV…**, **Borrar**, **Ajustes**, **Manual**, comentarios, pantalla completa y día/noche. Debajo: la fuente de audio, en qué perfiles se busca, el idioma y el indicador de señal |
| Barra de bandas | las bandas, brillo y contraste, la paleta de colores, **Pico**, **2D/3D** y **Borrar** para la cascada |
| Puesto de escucha | favoritos, locator y dial del SDR, **Fijar**, **★ Guardar**, **Abrir SDR** |
| Cascada | el espectro de audio de 250 a 2500 Hz, con la curva de espectro encima (vea el capítulo 7) Arrastre el borde inferior para hacerla más alta o más baja |
| Audio del SDR | el nivel de entrada |
| Escucha | los contadores (vea el capítulo 8) |
| Mensajes leídos | cada mensaje que llegó completo. Con **◀** delante del título contrae la columna izquierda y gana espacio; **▶** la vuelve a mostrar |
| Ráfagas captadas | cada transmisión decodificada, la más reciente arriba (vea el capítulo 8) |
| En el aire ahora | quién vio transmitir el mapa de estaciones en la última media hora, con banda, frecuencia y perfil. Un clic ajusta la banda y el dial del puesto de escucha para que la estación caiga en la cascada; después sintonice el SDR en línea a mano en el dial indicado |
| Escuchados | las estaciones que conoce el Monitor; clic para las estadísticas |
| Registro de escucha | cada estación oída, para guardar como CSV o ADIF (vea el capítulo 10) |

**Buscar en** (arriba): normalmente el Monitor busca en los tres perfiles. Si sabe que solo se usa
un perfil, elija *solo ancho*, *solo medio* o *solo estrecho*; ahorra cálculo en un ordenador lento.

## 7. La cascada

**El color es la fuerza**: el azul es débil, el naranja y el amarillo son fuertes. Lo mismo vale para
los banderines y las listas.

Cada ráfaga captada recibe un **banderín** con indicativo y reporte (SNR en dB), en el color de ese
reporte. Un banderín con **borde rojo** es su propia transmisión. Cuanto más antiguo, más tenue; a
los diez minutos desaparece. En 2D una franja clara marca el ancho de la ráfaga.

- **Brillo** y **Contraste** — ajuste la cascada al ruido del SDR.
- **Paleta de colores** — Elfsteden, Spectrum, Fuego, Viridis (apta para daltonismo) o Gris.
- **Pico** — retiene el valor más alto en la curva de espectro, útil para volver a encontrar una
  señal débil.
- **Más alta o más baja** — arrastre la pequeña barra de la parte inferior de la cascada. Un *doble clic*
  en ella restablece la altura normal. El Monitor recuerda su elección.
- **2D / 3D** — la cascada 3D muestra el espectro como un paisaje: las señales fuertes son montañas.
  *Arrastre* para girar e inclinar, *desplace la rueda* para acercar o alejar, *doble clic* para la
  vista inicial. **Altura** fija lo altas que son las montañas. El Monitor recuerda su elección.
- **Borrar** — vacía la cascada.

## 8. Qué significan las cifras

**Escucha**

| Contador | Significado |
|---|---|
| Perfiles | en qué perfiles se busca (W, M, N) |
| Ráfagas captadas | transmisiones cuya cabecera se decodificó |
| Cabeceras buenas | de ellas, las cabeceras con comprobación correcta (CRC). Debería coincidir con el número de ráfagas |
| Bloques de datos | cuántos bloques llegaron bien y cuántos mal. Mal no es perdido: KOGGE Chat los repite automáticamente |
| Mensajes completos | mensajes que llegaron enteros |
| Última ráfaga | hace cuánto llegó la última ráfaga |
| Candidatos descartados | la búsqueda también reacciona al ruido; la comprobación de la cabecera lo elimina. Miles por cuarto de hora es normal y no dice nada de la recepción |

**Ráfagas captadas** — por transmisión:

| Columna | Significado |
|---|---|
| UTC | hora |
| Mod | perfil: W (ancho), M (medio) o N (estrecho) |
| Hz | frecuencia de audio de la ráfaga |
| SNR | relación señal/ruido en dB; el color sigue a la fuerza |
| Tipo | CQ, conexión, mensaje, confirmación, etc. |
| De / A | indicativos; una estrella ★ es su propia estación |
| Niv | el nivel de protección: cuánta corrección de errores llevaba la ráfaga |
| Bloques | bloques de datos buenos / total |
| Qué contenía | breve resumen del contenido |

Con **solo las mías** quedan solo sus propias transmisiones. **Borrar** vacía la lista; el registro de
escucha y las estadísticas se mantienen.

## 9. Indicativos

KOGGE Chat envía los indicativos como una clave corta; el indicativo completo va en el primer
mensaje de una conexión. Si el Monitor se pierde ese mensaje, muestra la clave como `#XXXX`.
Introduzca el indicativo en **Añadir indicativo** y pulse **Vincular**: a partir de entonces el
Monitor lo reconoce.

## 10. Registro de escucha y estadísticas

Cada estación que llega con un indicativo legible entra en el **registro de escucha**: una línea por
estación, banda y puesto de escucha cada cinco minutos, para que siga siendo un registro y no una
grabación. Guarde el registro con **CSV** o **ADIF**. El ADIF sigue ADIF 3, con `SWL=Y` y su puesto
de escucha como `STATION_CALLSIGN`, para importarlo en su propio programa de registro.

Pulse **Estadísticas** en **Escuchados** (o en una estación) para un resumen por estación: número de
ráfagas, mejor SNR y SNR medio, bandas, perfiles, la mayor distancia a su puesto de escucha, y
cuándo se oyó la estación por primera y por última vez. **A cero** reinicia las estadísticas.

Las estaciones de demostración y lo que viene de un archivo WAV no se registran ni se cuentan.

## 11. En el mapa: KOGGE Spot

En *Ajustes → Puesto de escucha* active **Notificar a KOGGE Spot lo que oye este receptor**. Cada
estación que llega con un indicativo legible se notifica entonces al mapa de estaciones en
https://koggemode.org/spot/. Allí aparece una línea del transmisor a su puesto de escucha. Es
especialmente útil con un SDR lejano: ve trayectos sin que nadie más tenga que estar en el aire con
KOGGE.

Para ello, el locator y la frecuencia de dial del SDR deben ser correctos; si no, la notificación
acaba en el lugar o la frecuencia equivocados. Con **Enviar notificación de prueba** comprueba que
las notificaciones llegan. Normalmente no hace falta cambiar la dirección del servidor de
notificaciones ni la clave.

## 12. Ajustes

| Pestaña | Qué |
|---|---|
| Puesto de escucha | quién escucha, notificar al mapa, locator, frecuencia de dial y web del SDR, el servidor de notificaciones |
| Audio | la entrada, con la explicación de las cinco formas |
| Otros | idioma, el **supresor de ruido**, y si el Monitor avisa de que hay una versión nueva |

El **supresor de ruido** elimina pulsos cortos y fuertes (tormentas, fuentes conmutadas) antes de
decodificar. Con una señal limpia cambia poco; en una banda concurrida, a veces mucho. Está activado
por defecto.

**Versión nueva.** Una vez al día el Monitor descarga un pequeño archivo de koggemode.org para ver si
hay una versión más reciente. No se envía nada. Si hay una lista, aparece arriba a la derecha una
barra con **Descargar** y **Más tarde**. Si hay noticias en la web, el botón **Noticias** se vuelve
naranja.

## 13. Cuando no llega nada

1. **¿Está el SDR en la misma frecuencia de dial que KOGGE Chat, en USB?** Es la causa nueve de cada
   diez veces (vea el capítulo 5).
2. **¿Se mueve el medidor de nivel?** Si no, no llega audio: elija otra entrada o vuelva a compartir
   la pestaña (capítulo 4).
3. **¿Ve su señal en la cascada pero ninguna ráfaga?** Entonces la señal es demasiado débil en el
   SDR, o queda fuera de la banda de paso del SDR (normalmente 0 a 3 kHz de audio). Pruebe un SDR
   más cercano, o el perfil estrecho.
4. **¿Está *Buscar en* en un solo perfil?** Póngalo en *todos los perfiles*.
5. **¿Un archivo WAV no da nada?** Grabe la transmisión entera y guárdela como WAV (no MP3).

## 14. Archivos

| Qué | Dónde |
|---|---|
| Ajustes | `%APPDATA%\KOGGEMonitor\config.json` |
| Estadísticas | `%APPDATA%\KOGGEMonitor\statistiek.json` |
| Archivo de registro del programa | `%APPDATA%\KOGGEMonitor\kogge.log` |
| Registro de escucha | `Documentos\KOGGE Monitor\swl-logboek.jsonl` |

Pegue una ruta con `%APPDATA%` directamente en la barra de direcciones del Explorador.

**Si el programa se bloquea.** Hay un vigilante. Si el núcleo no responde durante más de seis
segundos, aparece arriba una barra roja (*Sin conexión con el programa*) y el Monitor anota en
`kogge.log` exactamente dónde estaba en ese momento. Adjunte ese archivo cuando lo notifique. Si la
barra roja se queda pero las cifras siguen corriendo tras **Ctrl+R**, el problema era la ventana y
no el programa.

## 15. Comentarios y ayuda

¿Algo va mal o tiene una idea? Pulse arriba el **icono de comentarios** (el bocadillo): abre el
formulario de comentarios en koggemode.org. Indique la versión (abajo en la pantalla), qué SDR usa
y qué ocurrió.

- Web: https://koggemode.org
- Código fuente: https://github.com/PD3RAH/kogge-monitor
- Grupo de Facebook: https://www.facebook.com/groups/koggechat/

KOGGE Monitor es software libre bajo la licencia MIT, sin ninguna garantía. La descripción técnica
del modo está en `SPEC.md` en la carpeta de instalación.
