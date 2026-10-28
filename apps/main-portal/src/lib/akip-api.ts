import { apiFetch } from "./portal-api";

export async function akipResponse<T>(response: Response): Promise<T> {
  const body = await response.json().catch(() => null);
  if (!response.ok) throw new Error(typeof body?.error === "string" ? body.error : `Data belum dapat diproses (${response.status}).`);
  if (body === null || typeof body !== "object") throw new Error("Respons belum dapat dibaca. Muat ulang dan coba kembali.");
  return body as T;
}
export async function akipMutation<T>(path: string, data: unknown) {
  return akipResponse<T>(await apiFetch(path, { method: "POST", credentials: "same-origin", cache: "no-store", headers: { "Content-Type": "application/json", "X-SatuSNSU-Request": "akip" }, body: JSON.stringify(data) }));
}
export async function akipDownload(path: string, fileName: string) {
  const response = await apiFetch(path, { credentials: "same-origin", cache: "no-store" });
  if (!response.ok) { await akipResponse(response); return; }
  const url = URL.createObjectURL(await response.blob()), link = document.createElement("a");
  link.href = url; link.download = fileName; document.body.append(link); link.click(); link.remove();
  window.setTimeout(() => URL.revokeObjectURL(url), 1000);
}
