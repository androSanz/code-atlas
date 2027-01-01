import { load, save } from "./service.js";
export async function asyncWork() { return await load(); }
export function promise(p) { return p.then(() => save()); }
