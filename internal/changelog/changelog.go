// Package changelog guarda los cambios de cada versión, explicados en lenguaje simple. Lo usan el
// instalador (qué trae el Parche) y el programa (la ventana de novedades al actualizar).
package changelog

import (
	"strconv"
	"strings"
)

// Change es un cambio explicado en lenguaje simple.
type Change struct {
	T string `json:"t"` // qué cambió
	X string `json:"x"` // por qué importa y cómo se usa
}

// Release agrupa los cambios de una versión.
type Release struct {
	Version string   `json:"version"`
	Title   string   `json:"title"`
	Changes []Change `json:"changes"`
}

// Releases va de la más nueva a la más vieja.
var Releases = []Release{
	{"3.4.1", "Arreglos en Espacio en disco", []Change{
		{"Botón Explorador", "En «Espacio en disco» abría «Documentos» en vez de la carpeta cuando la ruta tenía espacios. Ahora abre la carpeta con el archivo marcado."},
		{"Archivos en el Mapa", "Debajo de cada carpeta salen sus archivos más grandes, cada uno con «Explorador» y «Papelera». Antes solo se podía actuar sobre carpetas."},
		{"Archivos protegidos", "Los archivos y carpetas de Windows o de programas instalados ahora dicen «Protegido» y explican por qué no se pueden mandar a la Papelera."},
	}},
	{"3.4.0", "Modo simple, modo avanzado (F2) y cuestionario para optimizar", []Change{
		{"Modo simple", "Para quien no sabe del tema: un menú corto (Inicio, Optimizar mi PC, Jugar, Limpiar, Revisar mi PC y Ayuda) con botones grandes y explicaciones simples. Es el modo con el que arrancan las instalaciones nuevas."},
		{"Modo avanzado (F2)", "Como en una BIOS: F2 o el botón grande «MODO AVANZADO» muestra todos los ajustes y herramientas, y F2 vuelve al simple. Si ya usabas el programa, seguís en el avanzado."},
		{"Optimizar mi PC", "Un cuestionario de opción múltiple (para qué usás la PC, qué juegos, cómo anda, qué te molesta, qué cosas de Windows usás y cuánto querés cambiar) que arma la recomendación. Antes de aplicar ves la lista y podés sacar lo que no quieras."},
		{"Jugar y Revisar mi PC", "Prender los FPS en el juego y abrir tus juegos con su perfil desde una sola pantalla, y un semáforo que muestra solo lo que hay que arreglar."},
	}},
	{"3.3.0", "Pruebas de rendimiento, arranque optimizado y asistente de problemas", []Change{
		{"Pruebas de rendimiento", "Sección nueva para medir el procesador (un núcleo y todos), la velocidad y la latencia de la RAM y la lectura y escritura de los discos, con un ranking de tus propios resultados. Incluye una prueba de estabilidad que comprueba cada cuenta y detecta si el procesador baja la velocidad (throttling)."},
		{"Arranque optimizado", "En Modo juego, cada perfil puede guardar cómo se abre el juego (lo busca solo en Steam, Epic, EA, GOG y Ubisoft). «Jugar» abre el overlay, que aplica el perfil, y después el juego; al cerrarlo todo vuelve a como estaba."},
		{"Comparar dos partidas", "En Benchmark marcás dos partidas grabadas y ves la diferencia en FPS, 1% y 0.1% low, el peor cuadro y los picos, con los dos gráficos."},
		{"Solucionar problemas", "Un asistente: elegís qué te pasa (tirones, pocos FPS, lag, calor, Windows lento, cierres o el micrófono) y te lleva paso a paso a la herramienta que sirve."},
		{"Overlay", "Editor para arrastrar el panel a cualquier parte y ordenar sus datos, colores según el uso y la temperatura, temperatura del SSD, avisos de temperatura con notificación de Windows y la opción de mostrarlo solo si hay un problema."},
		{"Micrófono", "Silenciá el micrófono de Windows desde el programa o con un atajo dentro del juego, y probá cómo se escucha con una grabación que no se guarda."},
		{"Opciones de Windows", "Todas las opciones del Panel de control en un lugar, con buscador y favoritos (lo que se conoce como «God Mode»)."},
		{"Y además", "Actualizar programas de a uno con winget, limpieza programada diaria, semanal o mensual eligiendo qué limpiar, prueba de DNS con tu DNS actual y uno propio, tres atajos nuevos y el buscador ahora encuentra herramientas, programas y opciones de Windows."},
	}},
	{"3.2.2", "Ajustes que Windows bloqueaba", []Change{
		{"Compresión de memoria", "Fallaba con el error 1058 si SysMain estaba deshabilitado (por ejemplo, por «Desactivar SysMain y Prefetch»). Ahora lo enciende un momento y lo deja como estaba."},
		{"Servicios innecesarios", "En Windows 11 reciente, el servicio TrkWks no se deja modificar ni por un administrador y hacía fallar todo el ajuste. Ahora se saltea y se aplican los demás."},
		{"Widgets y otros ajustes bloqueados", "Si Windows bloquea todo lo que hace un ajuste (por ejemplo, su protección UCPD con los Widgets), ahora se explica claramente en vez de mostrar un error técnico."},
	}},
	{"3.2.1", "La 3.2, publicada", []Change{
		{"Lo mismo que la 3.2.0, ahora publicado", "La 3.2.0 no llegó a publicarse porque un test fallaba en el servidor de GitHub (que tiene Windows en inglés). Esta versión trae exactamente lo mismo: espacio en disco, perfiles por juego, copias de la configuración, tema claro y lo demás."},
	}},
	{"3.2.0", "Espacio en disco, perfiles por juego, copias de tu configuración y tema claro", []Change{
		{"Espacio en disco", "Una sección nueva al estilo WizTree: analiza una unidad en segundos y muestra un mapa por carpetas, los archivos más grandes, el espacio por tipo y los archivos repetidos. Borrar siempre manda a la Papelera, y las carpetas de Windows y de los programas están protegidas."},
		{"Papelera y puntos de restauración", "En Limpieza: cuánto ocupa la Papelera (y vaciarla) y los puntos de restauración, con la opción de borrar todos menos el más reciente (doble confirmación)."},
		{"Perfiles por juego en Modo juego", "Para cada juego: prioridad alta, plan de energía, silenciar notificaciones, liberar RAM al abrirlo y programas extra para cerrar."},
		{"Copias de tu configuración", "Guardá una foto de todo en una carpeta de tu PC y restaurala viendo antes qué se activa y qué se desactiva. Se guarda una automática antes de cada perfil, del asistente y de cada restauración."},
		{"Tema claro y tamaño de la interfaz", "En Configuración → Apariencia: oscuro, claro o igual que Windows, y la ventana del 90 % al 140 %."},
		{"Inicio personalizable", "Elegí y ordená los bloques del Inicio: puntaje y perfiles, estado de tu PC, accesos rápidos, tu equipo y últimos cambios."},
		{"Overlay", "Diseño mínimo (solo el número de FPS), 0.1 % low como opción y widget de escritorio con CPU, GPU, RAM y temperaturas."},
		{"BIOS y reinicio", "Diagnóstico muestra la versión y la fecha de la BIOS y avisa si tiene más de dos años, con enlace al soporte de tu placa. Nuevo recordatorio si hace una semana que no reiniciás la PC."},
	}},
	{"3.1.0", "Asistente, ajustes que Windows deshizo y más mantenimiento", []Change{
		{"Asistente de primera vez", "Te pregunta qué tipo de juegos jugás (shooters, competitivos, simuladores, deportes…), si es notebook o PC y qué preferís, y arma una recomendación de ajustes seguros. Se repite desde Configuración."},
		{"Ajustes que Windows deshizo", "Si una actualización de Windows (u otro programa) deshace ajustes que aplicaste, Inicio te avisa cuáles son y los vuelve a aplicar con un clic."},
		{"Programas y juegos sin usar", "En Limpieza: lo que no abrís hace meses y cuánto ocupa, con botón para abrir su desinstalador (o Steam)."},
		{"Drivers viejos", "En Limpieza: versiones anteriores de drivers que Windows guarda y ningún dispositivo usa, para borrarlas con confirmación."},
		{"Latencia del sistema (DPC)", "En Diagnóstico: mide cuánto tiempo del procesador se llevan los drivers, la causa típica de cortes de audio y microcortes."},
		{"Aviso de throttling", "Con un juego abierto, avisa si el procesador baja su velocidad por temperatura o energía, o si la placa de video pasa mucho tiempo a más de 90 °C."},
		{"Notificaciones silenciadas al jugar", "En Modo juego: apaga los avisos de Windows mientras hay un juego abierto."},
		{"Después de formatear", "Una sección nueva con los pasos para dejar una PC recién instalada lista para jugar."},
		{"Reportar un problema y overlay como imagen", "Arma un reporte para GitHub que revisás antes de enviar, y guarda la vista previa del overlay como PNG."},
		{"Novedades y recordatorios", "Esta ventana aparece al actualizar. Hay recordatorios opcionales en la bandeja (limpieza y driver viejo)."},
		{"Carpeta de datos renombrada", `Tus datos pasan de C:\ProgramData\FPSForge a C:\ProgramData\OverdriveTuner (se mueven solos, sin perder nada).`},
	}},
	{"3.0.1", "Limpieza en inglés", []Change{
		{"Limpieza traducida", "Con la interfaz en inglés, los objetivos de Limpieza (temporales, cachés de shaders, navegadores, Discord, Steam, Spotify…), sus descripciones y el aviso antes de borrar la caché de shaders ahora aparecen en inglés. También el nombre de RTSS en Instalar programas."},
	}},
	{"3.0.0", "Versión 3.0: todo lo de la 2.8 a la 2.10, revisado", []Change{
		{"Revisión completa", "Se probaron todas las secciones y acciones del programa (ajustes, perfiles, anti-cheat, limpieza, diagnóstico, red, benchmark, overlay, programas, actualizaciones). Reúne lo de las 2.8, 2.9 y 2.10: ventana propia sin Edge, buscador Ctrl+K, ayuda «?», overlay personalizable y en inglés, Configuración al instante y sin pantalla negra."},
		{"Modo demostración seguro", "En el modo demostración, Limpieza y Liberar RAM ahora simulan el resultado: antes borraban temporales y vaciaban memoria de verdad aunque la pantalla decía que todo era simulado. La prueba de red también muestra datos de ejemplo en vez de un error."},
	}},
	{"2.10.3", "Overlay en inglés", []Change{
		{"Idioma del overlay", "En la sección Overlay elegí en qué idioma aparecen los textos del panel (Cuadro/Frame, Hora/Time, Juego/Game y los avisos): igual que el programa, español o inglés. La vista previa también lo respeta."},
	}},
	{"2.10.2", "Configuración ya no se traba y no más pantalla negra", []Change{
		{"No más pantalla negra al abrir", "La animación de apertura podía quedarse en negro si la ventana abría sin foco o tapada; ahora se cierra sola a los pocos segundos pase lo que pase. Y si la carga inicial fallaba, el error quedaba tapado por la pantalla de carga: ahora se ve, con un botón para reintentar. Si el motor de la ventana deja de dibujar, la interfaz se recarga sola."},
		{"Configuración abre al instante", "Antes tardaba unos 6 segundos en aparecer (parecía que el programa se colgaba) porque consultaba de a una las tareas programadas de Windows. Ahora se consultan a la vez, se preparan al abrir el programa y se guardan un minuto."},
	}},
	{"2.10.1", "Primera versión publicada en GitHub", []Change{
		{"Lo mismo que la 2.10.0, ahora publicado", "Esta es la primera versión que se publica en GitHub con su Release: desde acá la actualización automática ya encuentra las versiones nuevas."},
	}},
	{"2.10.0", "Overlay donde quieras, en tu idioma, y escaneo más rápido", []Change{
		{"Posición libre y monitor", "Elegí la separación del borde en píxeles y en qué monitor aparece el overlay (si ese monitor se desconecta, vuelve al principal)."},
		{"Orden y datos nuevos", "Ordená las filas arrastrándolas o con Subir y Bajar, y sumá tiempo de cuadro (ms), hora y el nombre del juego."},
		{"Estilos guardados", "Guardá con un nombre cómo se ve el overlay (colores, forma, letra, diseño, tamaño y transparencia) y volvé a ese aspecto con un clic."},
		{"Overlay en inglés", "Los textos que el overlay dibuja encima del juego siguen el idioma del programa."},
		{"Escaneo del equipo más rápido", "Ahora tarda unos 3 segundos (antes, más de 6). Además se arregló la frecuencia máxima del monitor, que salía en 0."},
	}},
	{"2.9.0", "Overlay a tu gusto: colores y estilo", []Change{
		{"Cualquier color", "En la pestaña Overlay elegís el color del fondo, del número de FPS, de los valores, las etiquetas, el gráfico, los avisos y el borde: con una paleta o escribiendo el código (por ejemplo #00FF88)."},
		{"Temas listos", "Clásico, Verde neón, Cian, Ámbar, Rojo gamer y Alto contraste, a un clic. Si cambiás un color, pasa a «Personalizado»."},
		{"FPS de color según el valor", "Opcional: el número de FPS se pone rojo por debajo de un valor, amarillo por debajo de otro y verde desde ahí. Los límites los elegís vos."},
		{"Fondo transparente, esquinas, borde y letra", "Podés dejar solo los números sobre el juego (con contorno para que se lean), redondear o no las esquinas, agregar un borde y elegir Segoe UI, Bahnschrift o Consolas, el grosor y el tamaño del número de FPS. La vista previa muestra los cambios al instante."},
	}},
	{"2.8.2", "Ventana propia, búsqueda, ayuda rápida y Diagnóstico más rápido", []Change{
		{"Diagnóstico mucho más rápido", "La pestaña abre al instante: los chequeos lentos se preparan en segundo plano al abrir el programa. «Volver a revisar» pasó de unos 24 a unos 7 segundos."},
		{"Menú de clic derecho propio", "En los cuadros de texto: Deshacer, Cortar, Copiar, Pegar, Eliminar y Seleccionar todo. Y donde dice «Historial» ahora podés hacer clic para ir a esa sección."},
		{"Ventana propia, sin Microsoft Edge", "OverdriveTuner, el instalador y el desinstalador ahora tienen su propia ventana. En la barra de tareas aparece OverdriveTuner con su logo (ya no «Microsoft Edge»), el clic derecho no muestra el menú del navegador y no funcionan atajos como F5, Ctrl+P o F12. Por dentro usa WebView2, el motor web que ya trae Windows."},
		{"La interfaz no se selecciona como una página", "Arrastrar el mouse o apretar Ctrl+A ya no pinta todo el texto de la interfaz; sí se puede seleccionar en los cuadros de texto. Ctrl+F lleva al buscador del programa."},
		{"Buscador en el menú", "Arriba del menú hay una barra para buscar cualquier ajuste o sección (también con Ctrl+K). Elegí un resultado y te lleva directo al ajuste, resaltado."},
		{"Botón «?» en cada ajuste", "Al lado del nombre de cada ajuste: explica en pocas líneas qué hace, qué toca en Windows, su riesgo, en qué perfiles está y cómo se deshace."},
		{"«Apps preinstaladas» se puede abrir", "La categoría «Apps preinstaladas» abría por error «Instalar programas». Ahora cada una abre lo suyo."},
		{"Borrar shaders pide confirmación", "La caché de shaders ya no viene marcada en Limpieza ni entra en la limpieza semanal. Si la elegís, se explica que las primeras partidas pueden tener tirones y hay que confirmarlo."},
		{"Aviso de responsabilidad", "La primera vez que abrís el programa se explica qué cambia en Windows y que se usa bajo tu responsabilidad; hay que aceptarlo para seguir. Los ajustes de riesgo medio, «Aplicar todo» de una categoría y los perfiles también piden confirmación."},
		{"El juego se detecta al instante", "El overlay revisa cada segundo (antes cada dos) y lee la lista de programas directo de Windows, sin lanzar tasklist. La comprobación por uso de la placa de video corre aparte y ya no traba el overlay."},
		{"Aviso de pantalla completa exclusiva", "Si el juego está en pantalla completa exclusiva, Windows no deja dibujar nada encima y el overlay no se ve. Ahora se avisa en la bandeja y en la pestaña Overlay: ponelo en «ventana sin bordes»."},
		{"Advertencia en «Desactivar optimizaciones de pantalla completa»", "Ese ajuste pasa los juegos a pantalla completa exclusiva; ahora su advertencia dice que con él activo el overlay no se ve."},
	}},
	{"2.8.1", "Arreglos", []Change{
		{"Ping a servidores más limpio", "Los servicios de juegos se muestran solo con su nombre (Steam, EA, Epic Games…), sin aclarar qué juegos usan cada uno."},
		{"«D:\\Juegos» se veía mal", "En la lista de carpetas de juegos adicionales el ejemplo aparecía como «D:Juegos» (se perdía la barra). Ahora se ve bien."},
		{"Más textos traducidos", "La guía de BIOS, el aviso del Modo juego y la ayuda de carpetas de juegos ahora también salen en inglés."},
	}},
	{"2.8.0", "Más chequeos, ping a servidores y tareas programadas", []Change{
		{"Chequeos de hardware nuevos", "En Diagnóstico ahora ves si Resizable BAR está activo (placas NVIDIA), qué antigüedad tiene el driver de tu gráfica (con botón a la web oficial), el estado, desgaste y temperatura de tus discos, el espacio libre de Windows y una guía de los ajustes de la BIOS que conviene revisar."},
		{"Ping a servidores de juegos", "Un botón mide la latencia, la variación y la pérdida hacia Steam, FACEIT, EA, Epic, Riot y regiones como São Paulo, Virginia o Fráncfort, para saber si el problema es tu internet o la distancia."},
		{"Tareas programadas", "En Configuración podés programar una limpieza semanal de temporales y un punto de restauración semanal. Corren sin ventana y el desinstalador las quita."},
	}},
	{"2.7.5", "Actualizaciones automáticas", []Change{
		{"Se actualiza solo desde GitHub", "Si lo dejás activado, cuando sale una versión nueva en GitHub el programa la descarga, comprueba su SHA-256 y la instala sin que hagas nada (también desde el overlay que arranca con Windows). Solo consulta GitHub, sin enviar datos tuyos."},
		{"Vos decidís en el instalador", "El Setup tiene una casilla para activarlas. Si la desactivás, el programa se queda en esa versión y solo cambia si aplicás el Parche. Se puede cambiar después en Configuración, donde también hay «Buscar actualizaciones»."},
		{"PresentMon eliminado", "Ya no se incluye PresentMon: los FPS salen de RTSS y la temperatura del procesador de Core Temp. El programa pesa menos."},
	}},
	{"2.7.4", "Arranque más rápido", []Change{
		{"La ventana aparece completa al abrir", "El programa guarda el último escaneo de tu equipo y lo muestra al instante al abrirse; el escaneo se repite en segundo plano. Antes había que esperar varios segundos."},
		{"Instalación y parche más ágiles", "Los accesos directos se crean en una sola llamada a PowerShell, el parche ya no recrea los que existen y no se espera al cerrar un programa que no estaba abierto."},
	}},
	{"2.7.3", "Más seguro", []Change{
		{"El desinstalador solo borra lo suyo", "Antes borraba la carpeta de instalación completa. Si habías instalado dentro de una carpeta que ya tenía otras cosas, también se borraban. Ahora quita solo los archivos de OverdriveTuner y la carpeta únicamente si queda vacía."},
		{"Nombres de programa más estrictos", "Los nombres de .exe (juegos, lista del Modo juego, configuración importada) ya no pueden llevar comillas simples, $ ni acentos graves, que PowerShell interpreta dentro de los comandos."},
	}},
	{"2.7.2", "FPS estables", []Change{
		{"Se corrigió el contador de FPS que se rompía", "Al abrir o reabrir un juego, el overlay podía detener su lector de RTSS por un error interno («close of closed channel») y quedarse sin FPS. Ya no pasa."},
	}},
	{"2.7.1", "Parche sin pantalla de instalación", []Change{
		{"Se corrigió la ventana del Parche", "Al abrir el Parche ya no aparece un instante la pantalla del instalador (con las opciones de RTSS y Core Temp). Muestra solo la del parche."},
	}},
	{"2.7.0", "Core Temp ya configurado", []Change{
		{"Sin íconos por núcleo", "Al instalar Core Temp (desde el Setup o «Instalar programas») se deja una configuración lista: sin un ícono por núcleo en la bandeja y con la ventana minimizada. Si ya tenés Core Temp o su CoreTemp.ini, no se toca nada."},
	}},
	{"2.6.9", "Detección de juegos", []Change{
		{"Reconoce juegos en ventana sin conocer su nombre", "Si abrís un juego que no está en la lista (por ejemplo Minecraft con Java, que es javaw.exe), el overlay lo toma como juego cuando la ventana activa está usando fuerte la placa de video. Ya no hace falta escribir el nombre del .exe."},
	}},
	{"2.6.8", "Ventana maximizada", []Change{
		{"Se abre a pantalla completa", "OverdriveTuner, el Setup y el Parche se abren maximizados, ocupando toda la pantalla (con su barra de título para minimizar o cerrar)."},
	}},
	{"2.6.7", "Parche más simple", []Change{
		{"Menos opciones al parchear", "El parche ya no ofrece instalar RTSS ni Core Temp: solo actualiza OverdriveTuner y te deja elegir si se inicia solo al prender la PC e iniciar sesión."},
	}},
	{"2.6.6", "Core Temp incluido y FPS solo con RTSS", []Change{
		{"Los FPS salen solo de RTSS", "Se quitó la opción de PresentMon: el overlay lee los FPS de RTSS y la temperatura del procesador de Core Temp. Se quitó también el selector «Fuente de FPS»."},
		{"Web oficial si winget falla", "Si winget no está o no puede instalar un programa, en «Instalar programas» aparece el botón «Abrir web oficial» para descargarlo vos desde el sitio del fabricante."},
		{"Cómo funciona en todas las secciones", "Se agregó el tutorial de Modo juego y el de Instalar programas, y se corrigieron los de Overlay, Configuración y las categorías de ajustes."},
		{"Core Temp con la app", "El instalador y el parche pueden instalar Core Temp (casilla marcada por defecto) y el overlay lo abre solo en segundo plano, como hace con RTSS, para mostrar la temperatura del procesador sin que tengas que abrir nada."},
	}},
	{"2.6.5", "Menú del ícono del overlay", []Change{
		{"«Cerrar solo el overlay»", "El ícono del overlay que arranca con Windows ahora dice «Cerrar solo el overlay» en su menú, para que quede claro que no cierra la aplicación principal. Solo cierra el overlay."},
	}},
	{"2.6.4", "Desinstalador nuevo", []Change{
		{"Ventana de desinstalación", "Reemplaza los cuadros de Windows por una ventana limpia, igual a la del instalador. Muestra qué se quita (programa, accesos directos, entrada en Aplicaciones instaladas, inicio con Windows) y qué se conserva (tus juegos, tus ajustes de Windows y tus datos)."},
		{"Tus datos, a elección", "Una casilla permite borrar también tus datos (ajustes, copias de seguridad, pruebas e historial). Por defecto se conservan. Solo se borra la carpeta de datos de OverdriveTuner, nada más."},
		{"Aviso de ajustes aplicados", "Si tenés ajustes aplicados, el desinstalador te avisa cuántos son, que siguen activos en Windows y cómo deshacerlos antes de desinstalar."},
		{"Cierra todo antes de borrar", "Cierra OverdriveTuner, el overlay y PresentMon para que no queden archivos en uso, y quita la tarea de inicio con Windows."},
	}},
	{"2.6.3", "Inicio con Windows más claro", []Change{
		{"Ícono en la bandeja", "Cuando el overlay arranca solo con Windows, ahora muestra un ícono junto al reloj y un aviso, porque sin juego abierto no tiene ventana y no se notaba que estaba activo. Clic en el ícono abre OverdriveTuner."},
		{"Estado y prueba en Configuración", "En «Inicio con Windows» ahora se ve si la tarea está registrada, cuándo se ejecutó por última vez y cómo terminó, y si el overlay está activo. El botón «Probar ahora» la ejecuta sin reiniciar la PC."},
		{"Carpeta de trabajo de la tarea", "La tarea ahora arranca el programa desde su propia carpeta, y el overlay deja una línea en el registro (overdrivetuner.log) cuando se inicia."},
	}},
	{"2.6.2", "Temperatura del procesador con Core Temp", []Change{
		{"Temperatura del CPU sin Afterburner", "El overlay ahora lee la temperatura del procesador de Core Temp (gratis y sin límite de horas), además de MSI Afterburner. Alcanza con tener Core Temp abierto; está en «Instalar programas». Solo lee: no entra al juego. Alimenta también la alerta de sobrecalentamiento."},
	}},
	{"2.6.0", "Modo juego, alertas y arranque con Windows", []Change{
		{"El overlay arranca con Windows", "Al encender la PC el overlay se inicia solo, en segundo plano y sin ventana, y aparece cuando abrís un juego. Usa una tarea programada con permisos de administrador, así que Windows no pide confirmación cada vez. Se desactiva en Configuración, «Inicio con Windows»."},
		{"Modo juego", "Sección nueva donde elegís los programas que se cierran sí o sí cuando se abre un juego. La lista se guarda y se puede editar. Nunca se cierra el juego ni procesos de Windows, y los launchers o anti-cheat piden confirmación."},
		{"Alerta de sobrecalentamiento", "Si el procesador o la gráfica pasan el límite que configures (por defecto CPU 90 °C y GPU 85 °C), el valor se pone en rojo y el overlay muestra un aviso de texto, sin sonido. La de la gráfica funciona siempre; la del procesador necesita Core Temp o Afterburner abiertos."},
		{"Más juegos detectados", "El overlay reconoce también los juegos que EA, GOG y Ubisoft guardan en el registro de Windows, aunque estén en otro disco o carpeta."},
		{"Botón DRIVERS", "Abajo del menú: abre la página oficial de drivers de NVIDIA, AMD o Intel en tu navegador y marca cuál es el de tu PC."},
		{"Monitor en el Diagnóstico", "Ya no se supone que el monitor es de 240 Hz: se usa la frecuencia máxima que Windows ofrece a tu monitor. Si querés otro valor, lo guardás a mano y podés volver al detectado."},
		{"Más programas", "Medal, Lossless Scaling, FurMark, Ryzen Master, WhatsApp, TeamSpeak, Google Drive, OneDrive y AnyDesk. Los que no se instalan con winget abren su página oficial. El software de AMD, NVIDIA o Intel aparece solo si tu PC tiene esa marca."},
		{"Instalador y parche", "Casilla para iniciar el overlay con Windows (activada por defecto)."},
	}},
	{"2.5.0", "Liberar RAM, VRAM y más programas", []Change{
		{"Liberar memoria RAM", "En «Limpieza» hay un botón nuevo. Como «Acelerar» de Microsoft PC Manager, le pide a Windows que devuelva la memoria que los programas abiertos no usan y muestra cuánta había libre antes y después. Es temporal y no toca el juego que tengas abierto."},
		{"Detección de la VRAM", "Si Windows no informa la memoria de la placa de video por el método de siempre, ahora se la pide a DirectX. Así aparece cuánta VRAM tiene tu gráfica en Inicio."},
		{"Instalar programas", "Se quitaron los avisos de anti-cheat y se sumaron más de veinte programas: CrystalDiskInfo y CrystalDiskMark, OCCT, LatencyMon, Cinebench, RTSS solo, Logitech G HUB, Razer Synapse, SteelSeries GG, ShareX, Streamlabs, Audacity, HandBrake, Bitwarden, Rufus, Ventoy, LibreOffice, Java, Git, Python, Node.js y otros."},
		{"Instalador y parche", "El instalador avisa que el overlay puede no medir FPS con juegos de anti-cheat de kernel si no tenés RTSS. Esta ventana del parche explica qué cambia en cada versión."},
	}},
	{"2.4.1", "Fuente de FPS", []Change{
		{"Fuente de FPS", "En la pestaña Overlay podés elegir de dónde salen los FPS: Automática, Solo PresentMon (100 % externo, sin Afterburner) o Solo RTSS. Se aplica la próxima vez que abras un juego."},
		{"Guía «Cómo se miden los FPS»", "Un tutorial animado que explica quién mide y quién muestra, por qué ayuda tener Afterburner o RTSS y cuándo puede no funcionar."},
	}},
	{"2.3.0", "Overlay automático", []Change{
		{"Detección automática del juego", "El overlay reconoce solo qué juego abriste: los conocidos, cualquier juego instalado desde Steam, Epic, EA, GOG, Ubisoft o Xbox (en cualquier disco), los de carpetas que agregues vos y los programas a pantalla completa. Aparece al abrir el juego y se esconde al cerrarlo."},
		{"Se abre solo", "El overlay arranca cuando abrís OverdriveTuner y queda en segundo plano, también en la bandeja."},
		{"Más FPS por segundo", "El contador se actualiza hasta 20 veces por segundo (por defecto 10) y se puede elegir la velocidad."},
		{"Temperaturas desde Afterburner", "Si Windows no informa la temperatura del procesador o de la gráfica y MSI Afterburner está abierto, el overlay las lee de ahí. Solo lee; no toca el juego."},
		{"Más estable con RTSS", "La lectura de RTSS se reforzó para que un error nunca cierre el overlay, y el diagnóstico anota qué fuente se usó."},
	}},
	{"2.2.0", "Rediseño de la interfaz", []Change{
		{"Nueva interfaz", "Sin emojis, en blanco y negro, con listas claras, menú agrupado, diálogos propios y la doble confirmación de anti-cheat dentro de la aplicación."},
		{"Programas nuevos", "FACEIT y su anti-cheat, Spotify, WizTree, Malwarebytes, Visual Studio Code e Intel Driver & Support Assistant."},
	}},
}

// vparts convierte «2.4.1» en [2 4 1].
func vparts(v string) []int {
	var out []int
	for _, p := range strings.Split(strings.TrimPrefix(strings.TrimSpace(v), "v"), ".") {
		n, err := strconv.Atoi(p)
		if err != nil {
			return nil
		}
		out = append(out, n)
	}
	return out
}

// Newer dice si a es una versión más nueva que b.
func Newer(a, b string) bool {
	x, y := vparts(a), vparts(b)
	if x == nil || y == nil {
		return false
	}
	for i := 0; i < len(x) || i < len(y); i++ {
		var p, q int
		if i < len(x) {
			p = x[i]
		}
		if i < len(y) {
			q = y[i]
		}
		if p != q {
			return p > q
		}
	}
	return false
}

// Since devuelve las versiones posteriores a la instalada (todas si no se sabe cuál es).
func Since(installed string) []Release {
	if vparts(installed) == nil {
		return Releases
	}
	var out []Release
	for _, r := range Releases {
		if Newer(r.Version, installed) {
			out = append(out, r)
		}
	}
	return out
}

// English tiene la traducción de las versiones nuevas (desde la 3.1.0). Las anteriores solo están en
// español: si falta una versión, se muestra en español.
var English = map[string]Release{
	"3.4.1": {Title: "Disk space fixes", Changes: []Change{
		{"Explorer button", "In «Disk space» it opened «Documents» instead of the folder when the path had spaces. Now it opens the folder with the file selected."},
		{"Files in the Map", "Under each folder you now see its largest files, each with «Explorer» and «Recycle Bin». Before, you could only act on folders."},
		{"Protected files", "Windows and installed-program files and folders now say «Protected» and explain why they cannot be sent to the Recycle Bin."},
	}},
	"3.4.0": {Title: "Simple mode, advanced mode (F2) and an optimization questionnaire", Changes: []Change{
		{"Simple mode", "For people who do not know much about this: a short menu (Home, Optimize my PC, Play, Clean up, Check my PC and Help) with big buttons and plain explanations. New installs start in this mode."},
		{"Advanced mode (F2)", "Like in a BIOS: F2 or the big «ADVANCED MODE» button shows every tweak and tool, and F2 goes back to simple. If you already used the program, you stay in advanced."},
		{"Optimize my PC", "A multiple-choice questionnaire (what you use the PC for, which games, how it runs, what bothers you, which Windows features you use and how much to change) that builds the recommendation. Before applying you see the list and can remove whatever you do not want."},
		{"Play and Check my PC", "Turn on in-game FPS and open your games with their profile from a single screen, and a traffic light that shows only what needs fixing."},
	}},
	"3.3.0": {Title: "Performance tests, optimized launch and troubleshooting assistant", Changes: []Change{
		{"Performance tests", "New section to measure the processor (single core and all cores), RAM speed and latency, and drive read and write speed, with a ranking of your own results. It includes a stability test that checks every calculation and detects whether the processor slows down (throttling)."},
		{"Optimized launch", "In Game mode, each profile can store how the game is opened (it finds it by itself in Steam, Epic, EA, GOG and Ubisoft). «Play» opens the overlay, which applies the profile, and then the game; when you close it everything goes back to how it was."},
		{"Compare two runs", "In Benchmark you select two recorded runs and see the difference in FPS, 1% and 0.1% low, the worst frame and spikes, with both graphs."},
		{"Troubleshooting", "An assistant: choose what is happening (stutters, low FPS, lag, heat, slow Windows, crashes or the microphone) and it takes you step by step to the tool that helps."},
		{"Overlay", "An editor to drag the panel anywhere and reorder its data, colors by usage and temperature, SSD temperature, temperature alerts with a Windows notification and an option to show it only when there is a problem."},
		{"Microphone", "Mute the Windows microphone from the program or with a shortcut inside the game, and test how it sounds with a recording that is not saved."},
		{"Windows options", "Every Control Panel option in one place, with search and favorites (known as «God Mode»)."},
		{"And also", "Update programs one by one with winget, daily, weekly or monthly scheduled cleanup choosing what to clean, DNS test with your current DNS and a custom one, three new shortcuts, and search now finds tools, programs and Windows options."},
	}},
	"3.2.2": {Title: "Tweaks Windows was blocking", Changes: []Change{
		{"Memory compression", "It failed with error 1058 if SysMain was disabled (for example, by «Turn off SysMain and Prefetch»). Now it starts it for a moment and leaves it as it was."},
		{"Unneeded services", "On recent Windows 11, the TrkWks service cannot be changed even by an administrator and it made the whole tweak fail. Now it is skipped and the rest is applied."},
		{"Widgets and other blocked tweaks", "If Windows blocks everything a tweak does (for example, its UCPD protection with Widgets), it is now explained clearly instead of showing a technical error."},
	}},
	"3.2.1": {Title: "Version 3.2, published", Changes: []Change{
		{"The same as 3.2.0, now published", "3.2.0 was not published because a test failed on the GitHub server (which runs Windows in English). This version brings exactly the same: disk space, per-game profiles, configuration backups, light theme and the rest."},
	}},
	"3.2.0": {Title: "Disk space, per-game profiles, configuration backups and light theme", Changes: []Change{
		{"Disk space", "A new WizTree-style section: it analyzes a drive in seconds and shows a folder map, the largest files, space by type and duplicate files. Deleting always sends to the Recycle Bin, and Windows and program folders are protected."},
		{"Recycle Bin and restore points", "In Cleanup: how much the Recycle Bin takes (and emptying it) and the restore points, with the option to delete all but the most recent (double confirmation)."},
		{"Per-game profiles in Game mode", "For each game: high priority, power plan, silence notifications, free RAM on launch and extra programs to close."},
		{"Configuration backups", "Save a snapshot of everything in a folder on your PC and restore it seeing first what gets turned on and off. An automatic one is saved before each profile, the assistant and each restore."},
		{"Light theme and interface size", "In Settings → Appearance: dark, light or same as Windows, and the window from 90% to 140%."},
		{"Customizable Home", "Choose and order the Home blocks: score and profiles, PC status, quick actions, your computer and latest changes."},
		{"Overlay", "Minimal layout (FPS number only), 0.1% low as an option and a desktop widget with CPU, GPU, RAM and temperatures."},
		{"BIOS and restart", "Diagnostics shows the BIOS version and date and warns if it is more than two years old, with a link to your motherboard support page. New reminder if your PC has not restarted in a week."},
	}},
	"3.1.0": {Title: "Assistant, tweaks Windows undid and more maintenance", Changes: []Change{
		{"First-run assistant", "It asks what kind of games you play (shooters, competitive, simulators, sports…), whether it is a laptop or a desktop and what you prefer, and builds a recommendation of safe tweaks. Run it again from Settings."},
		{"Tweaks Windows undid", "If a Windows update (or another program) undoes tweaks you applied, Home tells you which ones and applies them again with one click."},
		{"Unused programs and games", "In Cleanup: what you have not opened in months and how much space it takes, with a button to open its uninstaller (or Steam)."},
		{"Old drivers", "In Cleanup: previous driver versions that Windows keeps and no device uses, to delete them after confirming."},
		{"System latency (DPC)", "In Diagnostics: measures how much processor time drivers take, the typical cause of audio dropouts and micro-stutters."},
		{"Throttling alert", "With a game open, it warns you if the processor lowers its speed because of heat or power limits, or if the graphics card stays above 90 °C for a long time."},
		{"Notifications silenced while gaming", "In Game mode: turns off Windows notifications while a game is open."},
		{"After a clean install", "A new section with the steps to get a freshly installed PC ready for gaming."},
		{"Report a problem and overlay as image", "Builds a GitHub report that you review before sending, and saves the overlay preview as a PNG."},
		{"What's new and reminders", "This window shows up after an update. There are optional tray reminders (cleanup and old driver)."},
		{"Data folder renamed", `Your data moves from C:\ProgramData\FPSForge to C:\ProgramData\OverdriveTuner (it moves by itself, nothing is lost).`},
	}},
}

// Localized devuelve la versión en el idioma pedido («en» o «es»), si hay traducción.
func Localized(r Release, lang string) Release {
	if lang == "en" {
		if e, ok := English[r.Version]; ok {
			e.Version = r.Version
			return e
		}
	}
	return r
}
