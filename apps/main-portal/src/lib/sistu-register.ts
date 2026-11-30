/** Page bounds for a register; an empty result has no fictitious first row. */
export function registerPagination(requestedPage: number | string, total: number, pageSize = 20) {
  const count = Number.isFinite(total) ? Math.max(0, Math.floor(total)) : 0;
  const size = Number.isFinite(pageSize) ? Math.max(1, Math.floor(pageSize)) : 20;
  const pages = Math.max(1, Math.ceil(count / size));
  const requested = Number(requestedPage);
  const page = Math.min(pages, Math.max(1, Number.isFinite(requested) ? Math.floor(requested) : 1));
  const offset = (page - 1) * size;
  return { page, pages, offset, start: count ? offset + 1 : 0, end: Math.min(offset + size, count), total: count, pageSize: size };
}
