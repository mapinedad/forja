// Progreso local en IndexedDB (sin cuentas ni telemetría). Si IndexedDB no está disponible
// (modo privado, contextos restringidos), se usa memoria y se avisa al jugador.

const DB = "forja";
const STORE = "progreso";
const CLAVE = "actual";

let memoria: string | null = null;

function abrir(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    const req = indexedDB.open(DB, 1);
    req.onupgradeneeded = () => req.result.createObjectStore(STORE);
    req.onsuccess = () => resolve(req.result);
    req.onerror = () => reject(req.error);
  });
}

export async function leer(): Promise<string | null> {
  try {
    const db = await abrir();
    return await new Promise((resolve, reject) => {
      const r = db.transaction(STORE, "readonly").objectStore(STORE).get(CLAVE);
      r.onsuccess = () => resolve((r.result as string | undefined) ?? null);
      r.onerror = () => reject(r.error);
    });
  } catch {
    return memoria;
  }
}

export async function guardar(json: string): Promise<boolean> {
  memoria = json;
  try {
    const db = await abrir();
    await new Promise<void>((resolve, reject) => {
      const tx = db.transaction(STORE, "readwrite");
      tx.objectStore(STORE).put(json, CLAVE);
      tx.oncomplete = () => resolve();
      tx.onerror = () => reject(tx.error);
    });
    return true;
  } catch {
    return false;
  }
}
