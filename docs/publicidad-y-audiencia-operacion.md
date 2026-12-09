# Uso de audiencia y publicidad

Panel local: http://localhost:8088/admin/

## Consultar audiencia

En **Audiencia y consumo**:

- **En vivo** distingue perfiles reproduciendo, cuentas, sesiones, navegación, pausa y buffering. Se actualiza cada 10 segundos; un equipo sin señales deja de contarse tras 90 segundos.
- **Horarios y picos** muestra consumo por hora peruana y mapa de calor interactivo. Los rangos recientes usan horas completas; “Hoy” incluye la hora provisional.
- **Secciones y contenidos** separa navegación del tiempo realmente reproducido y permite filtrar películas, episodios y canales.
- **Análisis** compara consumo y muestra rangos históricos cuando existe suficiente muestra. No garantiza cuántos anuncios podrá entregar una campaña.
- **Reportes** conserva copias con fecha de corte en este navegador. Descargar JSON permite compartir la copia; “Exportar CSV” descarga la serie del rango consultado.

Los rangos personalizados admiten hasta 31 días por consulta. El detalle por perfil permite únicos exactos durante 90 días; los agregados anónimos permanecen 24 meses. “—” indica métrica no disponible.

## Preparar una venta

1. En **Anuncios → Creatividades y campañas**, crea o selecciona una campaña de reproducción, su imagen, clasificación, destinos y horario. La duración comercial admitida es de 3 a 30 segundos.
2. En **Pedidos y ventas**, vincula esa campaña y elige explícitamente:
   - **Participación horaria:** compra una, dos, tres o cuatro partes de cada hora.
   - **Impresiones:** N exposiciones válidas; un mismo perfil puede repetir en ciclos separados.
   - **Perfiles únicos:** N perfiles distintos dentro del pedido.
3. Configura anunciante, fechas, precio acordado, máximo por perfil y ritmo. Para alcanzar varias impresiones por perfil, ajusta el máximo; el valor cero no añade un tope adicional.
4. Guarda el pedido como borrador. Para participación horaria, entra en **Calendario**, selecciona ese pedido y reserva entre una y cuatro participaciones en horas completas de Perú. Los borradores pueden reservar; las reservas se añaden a las existentes.
5. Publica la campaña y usa **Revisar entrega / Activar** en el pedido. El resumen muestra material, empresa, periodo, meta, precio, frecuencia, reservas y condiciones pendientes. **Confirmar activación** vuelve a validar las condiciones en el servidor. Una campaña sin pedido comercial no entrega publicidad nueva en el reproductor.
6. Los pedidos por cantidad pueden reservar capacidad o usar la libre, respetando exclusividades ajenas. **Crear venta** en una campaña abre un pedido con ese material preseleccionado; **Ver pedidos** filtra sus ventas. 

Un pedido por cantidad sin reserva consume capacidad libre. Cuatro participaciones vendidas a otra empresa bloquean esa capacidad. Comprar las cuatro asegura exclusividad sobre oportunidades aptas de esas horas; cada perfil sigue necesitando acumular el tiempo mínimo de reproducción.

## Duración, frecuencia y catálogo

- **Tiempo visible** controla cuánto permanece la imagen. En reproducción se admiten de 3 a 30 segundos; no implica que cada exposición dure los 30 segundos completos.
- **Frecuencia por perfil** controla las horas acumuladas entre oportunidades durante reproducción. El editor muestra la política vigente y permite abrir su configuración conservando el borrador.
- **Repetición en catálogo** se muestra solo si la campaña incluye catálogo. No gobierna el reproductor ni suma a los contratos comerciales de reproducción.
- En una campaña mixta se muestran ambas reglas separadas. Materiales antiguos incompatibles muestran «Requiere ajustar duración», sin recorte automático.
- Publicación y entrega son diferentes: una campaña publicada todavía necesita pedido y condiciones aptas. Cambiar horarios/duración/ubicación o archivar no puede dejar pedidos activos o pausados sin posibilidad de entrega; el servidor explica el conflicto.

## Frecuencia

En **Frecuencia y control**, un superadministrador puede elegir 1, 2, 3 o 4 horas, la gracia de entrada y pausar globalmente la entrega. No puede reducirse el mínimo de una hora. El tiempo pertenece al perfil, se conserva entre contenidos y no aumenta por adelantar el video. Los ciclos ya iniciados conservan su intervalo vigente.

La app precarga la imagen y solicita autorización antes de mostrarla. La confirmación requiere dos segundos continuos con al menos la mitad del banner visible y video reproduciendo. Al pausar, abrir controles o salir durante la presentación, esta termina; el video no depende de que publicidad o estadísticas estén disponibles.

## Entrega y cierre

**Resultados** muestra impresiones, alcance sin sumar repetidos por hora, reservas inciertas y extras sin cobro. El pedido por cantidad termina al confirmarse su meta, incluso si la alcanza en la primera tanda.

Si la red se corta después de mostrar un anuncio, el cupo puede quedar incierto. Se conserva mientras la app reintenta. Tras 24 horas un superadministrador puede liberarlo expresamente; una confirmación posterior queda como extra sin cobro. Cancelar un pedido libera capacidad futura y conserva su historial; pausarlo conserva sus reservas.

Una meta vencida con entrega parcial no se amplía ni se cobra automáticamente por el objetivo completo. La extensión o compensación se acuerda comercialmente.

## Sesión y perfiles con PIN

La cuenta renueva automáticamente su token de acceso. Si el permiso de entrada de un perfil con PIN vence durante el video, se solicita nuevamente ese PIN. El tiempo acreditado del perfil se conserva; no se reutilizan permisos parentales vencidos. Las confirmaciones pendientes de anuncios ya autorizados pueden enviarse después de esa renovación.

## Buscar y administrar catálogos grandes

Las listas de películas, series, canales, temporadas, episodios, categorías, destacados, campañas, pedidos, administradores y perfiles predefinidos incluyen búsqueda. Películas y series admiten nombre original cuando exista; los nombres se buscan sin distinguir mayúsculas o tildes. En canales se pueden buscar dígitos presentes en el nombre; el modelo actual no tiene un número de canal independiente.

Los listados consultan PostgreSQL antes de paginar; no es necesario cargar miles de registros en el navegador. Elige 25, 50 o 100 resultados por página. Los selectores de contenidos, campañas y pedidos presentan 20. Los filtros y la búsqueda principal se conservan en la sesión de este navegador al navegar; nunca se usan como autorización.

**Buscar contenido en el catálogo**, en la cabecera, abre el editor de la película, serie o canal. La búsqueda para importar metadatos sigue siendo independiente. Los destinos publicitarios se eligen por nombre, con temporadas limitadas a la serie y episodios a la temporada seleccionada.

En audiencia, **Buscar contenido** consulta todos los consumos del periodo antes de escoger los 100 mayores resultados coincidentes; el resumen por tipo conserva los totales globales. Los reportes guardados siguen siendo copias locales.

## Interpretar una venta

- Cuatro participaciones son partes del reparto horario, no cuatro anuncios por espectador. Una parte aproxima 25 % de oportunidades aptas; no garantiza 25 % de vistas confirmadas ni de perfiles conectados.
- Impresiones permite repetir un perfil en ciclos diferentes si el máximo por perfil lo permite. Perfiles únicos deduplica dentro del pedido.
- El precio en soles es el **importe contratado**. El CPM equivalente o precio por perfil objetivo es orientativo; guardar o activar no realiza un cobro ni emite un comprobante.
- Un pedido vencido no equivale a meta cumplida. La revisión no promete audiencia: analiza condiciones configuradas y reservas, y la entrega sigue dependiendo del consumo real.
