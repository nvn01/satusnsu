import assert from "node:assert/strict";

const registers = [
  { route: "equipment", catalog: "assets", total: 208, target: "ZZ CI asset 202" },
  { route: "documents", catalog: "documents", total: 508, target: "ZZ CI document 507" },
];

// Measure interaction to the next frame with matching rows. CI timing is
// diagnostic only. Record counts, scope and search behavior are assertions.
export async function verifyRegisterPages(browser, origin, cookies, errors) {
  const results = [];
  for (const width of [1440, 390]) {
    for (const register of registers) {
      const sample = await browser.newContext({ viewport: { width, height: 900 }, reducedMotion: "reduce" });
      try {
        await sample.addCookies(cookies);
        const page = await sample.newPage();
        page.on("pageerror", error => errors.push(error.message));
        const network = await sample.newCDPSession(page);
        await network.send("Network.enable");
        await network.send("Network.emulateNetworkConditions", { offline: false, latency: 40, downloadThroughput: 1250000, uploadThroughput: 625000 });
        results.push({ width, ...await readRegister(page, origin, register) });
      } finally {
        await sample.close();
      }
    }
  }
  return results;
}

async function readRegister(page, origin, { route, catalog, total, target }) {
  await page.addInitScript(({ target, total }) => {
    function measure(name, ready) {
      const start = performance.now();
      function check() {
        if (ready()) performance.measure(name, { start, end: performance.now() });
        else if (performance.now() - start < 15000) requestAnimationFrame(check);
      }
      requestAnimationFrame(check);
    }
    document.addEventListener("click", event => {
      if (event.target.closest("button")?.getAttribute("aria-label") === "Ke halaman berikutnya") {
        measure("register-page", () => document.body.innerText.includes("21–40 dari " + total) && document.querySelectorAll("tbody tr").length === 20);
      }
    }, true);
    document.addEventListener("submit", () => {
      measure("register-search", () => document.querySelectorAll("tbody tr").length === 1 && document.querySelector("tbody").innerText.includes(target));
    }, true);
  }, { target, total });

  const readPage = async (action, expectedPage, query, count) => {
    const pending = page.waitForResponse(response => {
      const url = new URL(response.url());
      return url.pathname === "/api/sistu" && url.searchParams.get("catalog") === catalog &&
        url.searchParams.get("registerPage") === expectedPage && (url.searchParams.get("q") || "") === query;
    });
    await action();
    const response = await pending;
    assert.equal(response.status(), 200);
    const data = await response.json();
    assert.equal(data.registerPage, Number(expectedPage));
    assert.equal(data.registerTotal, count);
    assert.equal(data[catalog].length, Math.min(20, count));
    assert.equal(data[catalog === "assets" ? "documents" : "assets"].length, 0);
  };

  await page.goto(origin + "/labs/snsu-massa/" + route, { waitUntil: "domcontentloaded" });
  await page.getByText("1–20 dari " + total, { exact: true }).first().waitFor();
  assert.equal(await page.locator("tbody tr").count(), 20);
  assert.equal(await page.getByText(target, { exact: true }).count(), 0);
  await readPage(() => page.getByRole("button", { name: "Ke halaman berikutnya", exact: true }).click(), "2", "", total);
  await page.waitForFunction(() => performance.getEntriesByName("register-page").length);
  await page.waitForURL(url => url.searchParams.get("p") === "2");
  const search = page.getByRole("searchbox").first();
  await search.fill(target);
  await readPage(() => search.press("Enter"), "1", target, 1);
  await page.waitForFunction(() => performance.getEntriesByName("register-search").length);
  await page.waitForURL(url => url.searchParams.get("q") === target && !url.searchParams.has("p"));
  assert.equal(await page.locator("tbody tr").count(), 1);
  const timings = await page.evaluate(() => ({
    pageTwoMs: Math.round(performance.getEntriesByName("register-page")[0].duration),
    searchMs: Math.round(performance.getEntriesByName("register-search")[0].duration),
  }));
  return { catalog, total, ...timings };
}
