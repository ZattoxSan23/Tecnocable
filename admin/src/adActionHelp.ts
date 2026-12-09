export type AdActionKey =
  | "saveDraft" | "bookHours" | "activateSale" | "pauseSale" | "cancelSale"
  | "releaseHours" | "savePolicy" | "saveTemplates" | "exportResults"
  | "editMaterialSchedule" | "publishMaterial" | "editSale" | "viewResults"
  | "navigate" | "field" | "nextStep" | "previousStep" | "refresh"
  | "clearFilters" | "editMaterial" | "createMaterial" | "viewCalendar"
  | "retry" | "cloneSale" | "prepareSchedule" | "newSale" | "saveMaterial"
  | "archiveMaterial" | "deleteMaterial" | "duplicateMaterial" | "clearMaterialLimits" | "editMaterialLimits";

export type AdActionDescription = { title: string; before: string; next: string; impact: "read" | "write" | "critical" };

const descriptions: Record<AdActionKey, AdActionDescription> = {
  saveDraft: { title: "Guardar borrador", before: "Guarda los datos de la venta para continuar luego; no muestra anuncios ni activa entregas.", next: "Después revisa el horario, las reservas y la activación.", impact: "write" },
  bookHours: { title: "Reservar horas", before: "Ocupa las partes elegidas en las horas indicadas. La reserva no activa la venta ni equivale a una vista confirmada.", next: "Comprueba la reserva y activa la venta cuando todo esté listo.", impact: "write" },
  activateSale: { title: "Activar venta", before: "Permite entregar anuncios en oportunidades aptas desde el horario acordado; no garantiza vistas inmediatas.", next: "Consulta Resultados para ver las apariciones confirmadas.", impact: "write" },
  pauseSale: { title: "Pausar entregas", before: "Detiene nuevas entregas. Conserva las reservas y las apariciones registradas.", next: "Puedes reactivar la venta desde su edición.", impact: "write" },
  cancelSale: { title: "Cancelar venta", before: "Termina la venta y libera las reservas futuras. Las apariciones históricas se conservan.", next: "Revisa el nombre y las reservas afectadas antes de confirmar.", impact: "critical" },
  releaseHours: { title: "Liberar partes", before: "Devuelve al calendario las partes seleccionadas. La venta sigue existiendo y conserva sus resultados.", next: "Comprueba la capacidad actualizada en el calendario.", impact: "critical" },
  savePolicy: { title: "Guardar reglas globales", before: "Aplica estas reglas de frecuencia y pausa a toda la plataforma; puede afectar ventas activas.", next: "Revisa los valores anteriores y nuevos antes de guardar.", impact: "critical" },
  saveTemplates: { title: "Guardar plantillas", before: "Guarda sugerencias para ventas futuras. No modifica contratos ya guardados.", next: "Las nuevas ventas podrán elegir estas sugerencias.", impact: "write" },
  exportResults: { title: "Exportar resultados", before: "Descarga el último corte consultado con los filtros usados en ese corte. Las cifras provisionales siguen siendo provisionales.", next: "Verifica el período y el corte del informe antes de compartirlo.", impact: "read" },
  editMaterialSchedule: { title: "Cambiar horario del material", before: "Abre directamente Horario, paso 4 del material. Ahí puedes cambiar Inicio, Fin, días y horas.", next: "Guarda el material y vuelve a comprobar el horario de la venta.", impact: "write" },
  publishMaterial: { title: "Publicar material", before: "Hace disponible la imagen en sus destinos y fechas. La venta se activa por separado.", next: "Comprueba la venta vinculada y sus reservas.", impact: "write" },
  editSale: { title: "Editar venta", before: "Abre el acuerdo comercial guardado. Tus cambios no se aplican hasta guardar.", next: "Revisa los cuatro pasos antes de confirmar.", impact: "read" },
  viewResults: { title: "Ver resultados", before: "Muestra apariciones confirmadas y perfiles alcanzados según el corte consultado.", next: "Un perfil no equivale necesariamente a una persona física.", impact: "read" },
  navigate: { title: "Abrir sección", before: "Abre esta parte de Anuncios. Los cambios de formularios quedan pendientes hasta guardarlos.", next: "Revisa el encabezado para saber qué puedes hacer aquí.", impact: "read" },
  field: { title: "Modificar dato", before: "Cambia la selección de este formulario. El dato no se guarda hasta que confirmes la acción correspondiente.", next: "Revisa el resumen antes de guardar.", impact: "read" },
  nextStep: { title: "Continuar", before: "Revisa este paso y avanza. Al salir del paso 2 se guarda la ubicación, el destino y la duración de la imagen. La venta todavía no se activa.", next: "Si falta un dato, el asistente mostrará qué corregir.", impact: "write" },
  previousStep: { title: "Volver al paso anterior", before: "Abre el paso anterior sin borrar los datos que acabas de escribir.", next: "Puedes regresar y continuar después.", impact: "read" },
  refresh: { title: "Actualizar datos", before: "Vuelve a consultar el servidor para mostrar el estado más reciente.", next: "Revisa la hora de actualización y cualquier error de consulta.", impact: "read" },
  clearFilters: { title: "Limpiar filtros", before: "Quita los criterios de búsqueda del formulario; no borra ventas ni resultados guardados.", next: "Actualiza la consulta si quieres un corte nuevo.", impact: "read" },
  editMaterial: { title: "Editar imagen", before: "Abre el nombre, la descripción y el recorte de la imagen. La ubicación, el contenido y el horario se eligen en el asistente.", next: "Guarda la imagen y vuelve al asistente.", impact: "read" },
  createMaterial: { title: "Subir imagen", before: "Abre el editor para subir y recortar una imagen publicitaria. Subirla no activa una venta.", next: "Guarda el material y vuelve al asistente.", impact: "read" },
  viewCalendar: { title: "Ver calendario", before: "Abre las horas y las partes disponibles o reservadas. Consultarlas no cambia el acuerdo.", next: "Selecciona horas futuras si quieres reservar o liberar capacidad.", impact: "read" },
  retry: { title: "Reintentar", before: "Recupera la consulta o solicitud pendiente. Si el guardado pudo completarse, conserva la misma solicitud para evitar duplicados.", next: "Espera la respuesta antes de iniciar otra operación.", impact: "write" },
  cloneSale: { title: "Crear otra venta", before: "Prepara otra venta con los datos de esta como punto de partida. El contrato anterior sigue igual.", next: "Revisa precio, meta, horario y material antes de guardar.", impact: "read" },
  prepareSchedule: { title: "Modificar horario", before: "Cambia los días u horas propuestos en este formulario. La selección no se aplica hasta guardar la venta y confirmar las reservas cuando correspondan.", next: "Comprueba el resumen de horas que aparece debajo.", impact: "read" },
  newSale: { title: "Nueva publicidad", before: "Inicia un acuerdo comercial nuevo. Podrás elegir la imagen, el tipo de venta, el horario y el precio.", next: "El formulario se guarda cuando confirmes el borrador.", impact: "read" },
  saveMaterial: { title: "Guardar imagen", before: "Guarda la imagen y su descripción. La ubicación, el contenido y el calendario se eligen en el asistente.", next: "Vuelve al asistente para completar la publicidad.", impact: "write" },
  archiveMaterial: { title: "Archivar material", before: "Retira este material de publicación futura. Revisa las ventas vinculadas antes de continuar.", next: "Los resultados históricos se conservan.", impact: "critical" },
  deleteMaterial: { title: "Eliminar material", before: "Solicita eliminar este material definitivamente. No se puede deshacer; revisa antes de confirmar.", next: "El sistema comprobará si hay ventas que impiden eliminarlo.", impact: "critical" },
  duplicateMaterial: { title: "Duplicar imagen", before: "Prepara una copia editable de esta imagen. El original conserva su configuración.", next: "Pon otro nombre y guarda la copia cuando esté lista.", impact: "read" },
  clearMaterialLimits: { title: "Quitar límites de la imagen", before: "Prepara la imagen para que las fechas y horas de cada venta controlen cuándo sale en reproducción. Aún debes guardar el material.", next: "Si aparece en catálogo, podrá mostrarse mientras esté publicada.", impact: "write" },
  editMaterialLimits: { title: "Cambiar límites de la imagen", before: "Muestra los límites opcionales de Inicio, Fin, días y horas propios de la imagen.", next: "Usa el calendario de la venta si solo quieres cambiar un acuerdo.", impact: "read" },
};

export function describeAdAction(key: AdActionKey): AdActionDescription { return descriptions[key]; }

export function helpKeyForControl(label: string): AdActionKey {
  const value = label.trim().toLocaleLowerCase("es-PE");
  if (/editar horario del material|ir a la fecha del material/.test(value)) return "editMaterialSchedule";
  if (/subir imagen|recortar banner/.test(value)) return "createMaterial";
  if (/editar imagen|ver material|abrir material|elegir contenidos por nombre/.test(value)) return "editMaterial";
  if (/guardar borrador y reservar|reservar horas|reintentar reserva/.test(value)) return "bookHours";
  if (/liberar partes|reintentar liberación/.test(value)) return "releaseHours";
  if (/guardar material|guardar imagen/.test(value)) return "saveMaterial";
  if (/^editar$/.test(value)) return "editMaterial";
  if (/^duplicar$/.test(value)) return "duplicateMaterial";
  if (/^archivar$/.test(value)) return "archiveMaterial";
  if (/^eliminar$|^eliminar publicidad$/.test(value)) return "deleteMaterial";
  if (/usar solo el calendario de la venta|quitar límites de la imagen/.test(value)) return "clearMaterialLimits";
  if (/añadir límites al material|cambiar límites del material|ocultar límites del material/.test(value)) return "editMaterialLimits";
  if (/^nueva campaña$|^nueva imagen$/.test(value)) return "createMaterial";
  if (/^crear venta$/.test(value)) return "newSale";
  if (/guardar borrador/.test(value)) return "saveDraft";
  if (/activar publicidad|activar venta/.test(value)) return "activateSale";
  if (/pausar/.test(value)) return "pauseSale";
  if (/cancelar publicidad|cancelar venta/.test(value)) return "cancelSale";
  if (/guardar reglas/.test(value)) return "savePolicy";
  if (/guardar plantillas/.test(value)) return "saveTemplates";
  if (/exportar csv/.test(value)) return "exportResults";
  if (/publicar campaña|publicar material/.test(value)) return "publishMaterial";
  if (/editar publicidad|editar acuerdo/.test(value)) return "editSale";
  if (/ver resultados|ver confirmaciones|revisar medición|^resultados$/.test(value)) return "viewResults";
  if (/ver horarios|ver capacidad|calendario de reservas/.test(value)) return "viewCalendar";
  if (/abrir reglas globales/.test(value)) return "navigate";
  if (/corregir horario de venta|revisar venta pausada|completar venta/.test(value)) return "editSale";
  if (/nueva publicidad|crear otra venta/.test(value)) return "newSale";
  if (/duplicar|cambiar modalidad/.test(value)) return "cloneSale";
  if (/^siguiente$|^continuar$/.test(value)) return "nextStep";
  if (/^anterior$|^volver al asistente$/.test(value)) return "previousStep";
  if (/actualizar|revisar borradores|revisar pausadas/.test(value)) return "refresh";
  if (/limpiar filtros/.test(value)) return "clearFilters";
  if (/reintentar|recuperar/.test(value)) return "retry";
  if (/franja|hora|día|domingo|lunes|martes|miércoles|jueves|viernes|sábado/.test(value)) return "prepareSchedule";
  if (/^(resumen|crear publicidad|mis publicidades|calendario|configuración|imágenes)$/.test(value)) return "navigate";
  return "field";
}
