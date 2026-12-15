const { chromium } = require("playwright"),
  fs = require("fs"),
  assert = require("assert");
(async () => {
  const { spawn } = require("node:child_process"),
    os = require("node:os"),
    path = require("node:path");
  const base = fs.mkdtempSync(path.join(os.tmpdir(), "contractg-ui-"));
  const app = spawn(
    process.argv[2] || "./contractg",
    ["-server", "-home", base],
    { stdio: ["ignore", "pipe", "inherit"] },
  );
  const url = await new Promise((resolve, reject) => {
    app.stdout.once("data", (b) => resolve(b.toString().trim()));
    app.once("error", reject);
    app.once("exit", () => reject(Error("service exited")));
  });
  let browser;
  try {
    browser = await chromium.launch({ channel: "chrome", headless: true });
    try {
      const p = await browser.newPage({
        viewport: { width: 1340, height: 840 },
      });
      const errors = [];
      p.on("pageerror", (e) => errors.push(e));
      p.on("console", (m) => {
        if (m.type() === "error") console.log(m.text());
      });
      p.setDefaultTimeout(3500);
      await p.goto(url);
      const act = (a, id) =>
        p.click("[data-act=" + a + "]" + (id ? '[data-id="' + id + '"]' : ""));
      const fill = (k, v) => p.fill("#" + k, v),
        save = async () => {
          await p.click("#record button.primary");
          await p.waitForSelector("#record", { state: "hidden" });
        };
      await p.waitForSelector("#company option", { state: "attached" });

      await act("newCompany");
      await fill("f_name", "云岭科技有限公司");
      await save();
      await act("newClient");
      await fill(
        "raw",
        "公司名称：海川设备有限公司\n税号：913300000000000001\n联系人：张经理",
      );
      await act("parse");
      await p.waitForFunction(
        () => document.querySelector("#f_tax_id").value.length > 0,
      );
      await save();
      await act("products");
      await act("quickAdd");
      await fill("f_name", "工业显示屏");
      await fill("f_model", "XT-32");
      await fill("f_price", "15001.25");
      await p.click("#record button.primary");
      await p.waitForSelector("#query");
      await p.click("#modal [data-act=close]");
      assert.equal(await p.innerText("#total"), "¥ 16,501.38");
      await p.evaluate(() => document.getElementById("toast").hidePopover());
      if (process.env.PREVIEW)
        await p.screenshot({ path: process.env.PREVIEW });
      await p.check("#pdf");
      await act("generate");
      await p.waitForSelector(".file", { timeout: 20000 });
      await p.click("#modal [data-act=close]");
      await p.click('[data-kind="报价单"]');
      await act("generate");
      await p.waitForSelector(".file", { timeout: 20000 });
      await p.click("#modal [data-act=close]");
      if (process.env.PREVIEW) {
        for (const name of fs
          .readdirSync(path.join(base, "output"))
          .filter((f) => f.endsWith(".pdf"))) {
          fs.copyFileSync(
            path.join(base, "output", name),
            path.join(
              path.dirname(process.env.PREVIEW),
              name.split("_").at(-1),
            ),
          );
        }
      }
      await act("nav", "Products");
      await fill("search", "gyxsp");
      assert(await p.locator("tbody tr").count());
      await act("export");
      await p.waitForSelector(".file");
      await p.click("#modal [data-act=close]");
      await act("nav", "Templates");
      await act("reference");
      await p.waitForSelector(".file");
      await p.click("#modal [data-act=close]");
      await act("addTemplate");
      await p.setInputFiles(
        "#templateFile",
        path.join(base, "output", "合同模板参考.xlsx"),
      );
      await p.check("#defaultTemplate");
      await act("saveTemplate");
      await p.waitForSelector("[data-act=deleteTemplate]");
      await act("deleteTemplate");
      await act("yes");
      await p.waitForSelector("[data-act=deleteTemplate]", { state: "hidden" });
      await act("nav", "PDF");
      await p.setInputFiles("#excel", "forms/合同模板参考.xlsx");
      await p.waitForSelector("#converted button", { timeout: 20000 });

      await act("nav", "Products");
      await p.check("#all");
      await act("batch");
      await act("yes");
      await p.waitForSelector("#rows .empty");
      const chooser = p.waitForEvent("filechooser");
      await act("import");
      await (
        await chooser
      ).setFiles(path.join(base, "output", "商品目录.xlsx"));
      await p.waitForSelector("#modal pre");
      await p.click("#modal [data-act=close]");
      assert.equal(await p.locator("#rows tbody tr").count(), 1);
      await act("nav", "Clients");
      await fill("search", "hcsb");
      assert.equal(await p.locator("#rows tbody tr").count(), 1);
      await p.reload();
      await p.waitForSelector("#valid");
      assert.equal(await p.locator("#kind .active").innerText(), "报价单");
      assert.deepEqual(errors, []);
      console.log("browser workflows passed");
    } finally {
      await browser.close();
    }
  } finally {
    app.kill();
    fs.rmSync(base, { recursive: true, force: true });
  }
})().catch((e) => {
  console.error(e);
  process.exitCode = 1;
});
