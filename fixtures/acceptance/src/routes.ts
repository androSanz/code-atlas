import express from "express";
import { load, save } from "./service";
export function handle(flag: boolean) {
  if (flag) { load(); } else { save(); }
  return load();
}
export function register(app: any) {
  app.get("/item", handle);
  app.on("saved", () => save());
}
export function dynamic(service: any) { return service.run(); }
