import type { Profile } from "./types";

const DATABASE_NAME = "webform-drafts";
const DATABASE_VERSION = 1;
const STORE_NAME = "profiles";

function openDatabase(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    const request = indexedDB.open(DATABASE_NAME, DATABASE_VERSION);
    request.onupgradeneeded = () => {
      const database = request.result;
      if (!database.objectStoreNames.contains(STORE_NAME)) {
        database.createObjectStore(STORE_NAME, { keyPath: "id" });
      }
    };
    request.onsuccess = () => resolve(request.result);
    request.onerror = () => reject(request.error ?? new Error("Could not open local draft storage."));
  });
}

async function transact<T>(
  mode: IDBTransactionMode,
  operation: (store: IDBObjectStore) => IDBRequest<T>,
): Promise<T> {
  const database = await openDatabase();
  try {
    return await new Promise<T>((resolve, reject) => {
      const transaction = database.transaction(STORE_NAME, mode);
      const request = operation(transaction.objectStore(STORE_NAME));
      let result: { value: T } | undefined;
      request.onsuccess = () => {
        result = { value: request.result };
      };
      request.onerror = () => reject(request.error ?? new Error("Could not access local draft storage."));
      transaction.oncomplete = () => {
        if (result) {
          resolve(result.value);
        } else {
          reject(new Error("Local draft storage completed without a result."));
        }
      };
      transaction.onerror = () => reject(transaction.error ?? new Error("Local draft storage transaction failed."));
      transaction.onabort = () => reject(transaction.error ?? new Error("Local draft storage transaction was aborted."));
    });
  } finally {
    database.close();
  }
}

export const profileStorage = {
  list: () => transact<Profile[]>("readonly", (store) => store.getAll()),
  save: (profile: Profile) => transact<IDBValidKey>("readwrite", (store) => store.put(profile)),
  delete: (id: string) => transact<undefined>("readwrite", (store) => store.delete(id)),
};
