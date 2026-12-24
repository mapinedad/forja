// Textos de la interfaz en español (idioma por defecto). Para traducir, crea en.ts con las mismas
// claves y selecciona el diccionario según navigator.language.
const es = {
  nivel: "Nivel",
  completada: "completada",
  modos: "Modos",
  requisitos: "Requisitos",
  disco: "de disco",
  pistas: "Pistas graduadas",
  pista: "Pista",
  pedirPista: "Pedir pista",
  verSolucion: "Ver la solución explicada y los errores comunes",
  solucionBloqueada: "Solución explicada: disponible al superar la misión o tras usar las 3 pistas",
  superada: "Misión superada",
  todaviaNo: "Todavía no: revisa los puntos marcados",
  reiniciado: "Escenario reiniciado",
  preparando: "Preparando el escenario. Si hay que crear el clúster kind, tarda unos minutos...",
  enTuTerminal: "En tu terminal",
  archivoGrande: "El archivo de progreso supera 1 MiB",
  importado: "Progreso importado",
  guardado: "Guardado",
  modoReal: "Modo real (tu máquina)",
  modoEmulado: "Modo emulado (en el navegador)",
  cargandoMotor: "Cargando el motor emulado...",
  motorReiniciado: "El motor se reinició (un comando tardó demasiado). El escenario volvió al estado inicial.",
  misionLista: "Misión lista",
  bienvenida:
    "Terminal emulada de Forja: nada se ejecuta de verdad. Escribe \x1b[1mhelp\x1b[0m para ver los comandos.",
} as const;

export type Clave = keyof typeof es;

export function t(k: Clave): string {
  return es[k];
}
