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
      await fill("f_name", "云岭钢材有限公司");
      await fill("f_contact", "周经理");
      await fill("f_address", "示例市云岭路 88 号");
      await fill("f_bank_name", "示例银行城东支行");
      await fill("f_bank_account", "0001000200030004");
      await fill("f_tax_id", "TEST00000000000001");
      await fill("f_phone", "010-00000001");
      await save();
      await act("newClient");
      await fill(
        "raw",
        "公司名称：海川设备有限公司\n税号：TEST00000000000002\n联系人：张经理\n电话：010-00000002\n地址：示例市工业园区一号仓库\n开户行：示例银行城西支行\n账号：0003000200010000",
      );
      await act("parse");
      await p.waitForFunction(
        () => document.querySelector("#f_tax_id").value.length > 0,
      );
      await save();
      assert.equal(await p.inputValue("#recipient"), "张经理");
      assert.equal(await p.inputValue("#A_bank_account"), "0001000200030004");
      assert.equal(await p.inputValue("#B_tax_id"), "TEST00000000000002");
      assert.equal(
        await p.inputValue("#deliveryPlace"),
        "示例市工业园区一号仓库",
      );
      await fill("number", "HT-EXAMPLE-001");
      await fill("recipient", "王师傅");
      await fill("recipientPhone", "010-00000003");
      await fill("A_contact", "刘经理");
      await fill("delivery", "合同签订后14日内");
      await fill("transport", "铁路运输");
      await p.selectOption("#freight", "乙方");
      assert(await p.isChecked("#byPercent"));
      assert.equal(await p.inputValue("#prepayment"), "10");
      await fill("prepayment", "12.5");
      await fill("shippingTime", "收到预付款后5日内");
      await act("products");
      await act("quickAdd");
      await fill("f_name", "不锈钢角铁");
      await fill("f_model", "50×50×4");
      await fill("f_material", "304");
      await fill("f_pieces", "5");
      await fill("f_remark", "按图切割");
      await fill("f_price", "1205.40");
      await fill("f_qty", "3.25");
      assert.equal(await p.inputValue("#f_amount"), "3,917.55");
      await p.click("#record button.primary");
      await p.waitForSelector("#query");
      await p.click("#modal [data-act=close]");
      assert.equal(await p.innerText("#total"), "¥ 3,917.55");
      assert.equal(await p.inputValue('[data-field="pieces"]'), "5");
      await p.fill('[data-field="pieces"]', "6");
      assert.equal(await p.innerText("#total"), "¥ 3,917.55");
      assert.equal(await p.innerText("#quantity"), "3.25");
      assert.equal(await p.innerText("#advance"), "¥ 489.69");
      await p.check("#byAmount");
      assert(await p.isHidden("#prepayment"));
      assert.equal(await p.inputValue("#prepaymentFixed"), "");
      assert.equal(await p.innerText("#advance"), "—");
      await fill("prepaymentFixed", "1000.123");
      assert(await p.isVisible("#prepaymentError"));
      await fill("prepaymentFixed", "1000.25");
      assert.equal(await p.innerText("#advance"), "¥ 1,000.25");
      assert.equal(await p.innerText("#total"), "¥ 3,917.55");
      await p.fill('[data-field="qty"]', "2");
      assert.equal(await p.innerText("#advance"), "¥ 1,000.25");
      assert.equal(await p.inputValue("#A_contact"), "刘经理");
      assert.equal(await p.inputValue("#recipient"), "王师傅");
      await p.fill('[data-field="qty"]', "0.125");
      assert.equal(await p.innerText("#total"), "¥ 150.68");
      assert((await p.innerText("#prepaymentError")).includes("不能超过"));
      await act("generate");
      assert(await p.locator("#prepaymentFixed:focus").count());
      assert.deepEqual(fs.readdirSync(path.join(base, "output")), []);
      await p.check("#byPercent");
      assert.equal(await p.inputValue("#prepayment"), "12.5");
      assert.equal(await p.innerText("#advance"), "¥ 18.84");
      await act("editLine");
      assert.equal(await p.inputValue("#f_pieces"), "6");
      assert.equal(await p.inputValue("#f_remark"), "按图切割");
      await fill("f_pieces", "5");
      await fill("f_qty", "3.25");
      await save();
      assert.equal(await p.innerText("#total"), "¥ 3,917.55");
      assert(await p.locator("#items").getByText("304").isVisible());
      await p.evaluate(() => document.getElementById("toast").hidePopover());
      if (process.env.PREVIEW) {
        await p.setViewportSize({ width: 1340, height: 1340 });
        await p.evaluate(() => window.scrollTo(0, 0));
        await p.screenshot({ path: process.env.PREVIEW, fullPage: true });
        await p.setViewportSize({ width: 1340, height: 840 });
      }
      await p.check("#pdf");
      await act("generate");
      await p.waitForSelector(".file", { timeout: 20000 });
      await p.click("#modal [data-act=close]");
      const docx = fs
        .readdirSync(path.join(base, "output"))
        .find((f) => f.endsWith(".docx"));
      assert(docx && docx.includes("HT-EXAMPLE-001_合同"));
      if (process.env.PREVIEW)
        fs.copyFileSync(
          path.join(base, "output", docx),
          path.join(path.dirname(process.env.PREVIEW), "sample.docx"),
        );
      assert(await p.isHidden("#quoteNote"));
      await p.click('[data-kind="报价单"]');
      assert(await p.isVisible("#quoteNote"));
      assert.equal(await p.innerText("#quoteNote"), "备注：单价均含13%增值税");
      assert(await p.isVisible("#quantity"));
      assert.equal(await p.innerText("#quantity"), "3.25");
      assert.equal(await p.innerText("#total"), "¥ 5,417.55");
      await act("generate");
      await p.waitForSelector(".file", { timeout: 20000 });
      await p.click("#modal [data-act=close]");
      await p.click('[data-kind="开单"]');
      assert.equal(await p.innerText("#generate"), "生成供货协议");
      assert(await p.isHidden("#quoteNote"));
      assert(await p.isHidden("#fee"));
      assert(await p.isHidden("#advance"));
      assert(await p.isHidden("#delivery"));
      assert.equal(await p.innerText("#total"), "¥ 3,917.55");
      assert.equal(await p.inputValue("#saleA_contact"), "周经理");
      assert.equal(await p.inputValue("#saleB_contact"), "张经理");
      assert.equal(await p.inputValue("#saleA_bank_account"), "0001000200030004");
      assert.equal(await p.inputValue("#saleA_company_phone"), "010-00000001");
      assert.equal(await p.inputValue("#saleRemark"), "");
      await fill("number", "KD-EXAMPLE-001");
      await fill("vehicle", "示例车 01");
      await fill("saleRemark", "按规格分批打包");
      await fill("saleA_phone", "13000000001");
      await fill("invoicePhone", "010-00000004");
      await p.click('[data-kind="合同"]');
      assert.equal(await p.inputValue("#A_contact"), "刘经理");
      await p.click('[data-kind="开单"]');
      assert.equal(await p.inputValue("#vehicle"), "示例车 01");
      if (process.env.PREVIEW) {
        await p.evaluate(() => window.scrollTo(0, 0));
        await p.screenshot({
          path: path.join(path.dirname(process.env.PREVIEW), "sale.png"),
          fullPage: true,
        });
      }
      await act("generate");
      await p.waitForSelector(".file", { timeout: 20000 });
      assert((await p.innerText(".file")).endsWith("_KD-EXAMPLE-001_开单.xlsx"));
      await p.click("#modal [data-act=close]");
      if (process.env.PREVIEW) {
        for (const name of fs
          .readdirSync(path.join(base, "output"))
          .filter((f) => f.endsWith(".pdf") || f.endsWith(".xlsx"))) {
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
      await fill("search", "bxgjt");
      assert(await p.locator("tbody tr").count());
      await act("export");
      await p.waitForSelector(".file");
      await p.click("#modal [data-act=close]");
      await act("nav", "Templates");
      await act("reference");
      await p.waitForSelector(".file");
      assert(await p.getByText("开单模板参考.xlsx", { exact: true }).isVisible());
      await p.click("#modal [data-act=close]");
      await act("tk", "开单");
      await act("addTemplate");
      await p.setInputFiles(
        "#templateFile",
        path.join(base, "output", "开单模板参考.xlsx"),
      );
      await p.check("#defaultTemplate");
      await act("saveTemplate");
      await p.waitForSelector("[data-act=deleteTemplate]");
      await act("nav", "Editor");
      assert.notEqual(await p.inputValue("#template"), "");
      assert.equal(await p.inputValue("#invoicePhone"), "010-00000004");
      await p.uncheck("#pdf");
      await p.fill('[data-field="pieces"]', "2杯");
      await act("generate");
      await p.waitForSelector(".file");
      assert((await p.innerText(".file")).endsWith("_KD-EXAMPLE-002_开单.xlsx"));
      await p.click("#modal [data-act=close]");
      await p.fill('[data-field="pieces"]', "5");
      await act("nav", "Templates");
      await act("tk", "合同");
      await act("addTemplate");
      await p.setInputFiles(
        "#templateFile",
        path.join(base, "output", "合同模板参考.docx"),
      );
      await p.check("#defaultTemplate");
      await act("saveTemplate");
      await p.waitForSelector("[data-act=deleteTemplate]");
      await act("nav", "Editor");
      await p.click('[data-kind="合同"]');
      await p.uncheck("#pdf");
      assert.notEqual(await p.inputValue("#template"), "");
      await p.check("#byAmount");
      assert.equal(await p.inputValue("#prepaymentFixed"), "1000.25");
      assert.equal(await p.innerText("#advance"), "¥ 1,000.25");
      await act("generate");
      await p.waitForSelector(".file");
      assert((await p.innerText(".file")).endsWith(".docx"));
      const fixed = path.join(base, "output", await p.innerText(".file"));
      if (process.env.PREVIEW)
        fs.copyFileSync(
          fixed,
          path.join(path.dirname(process.env.PREVIEW), "fixed.docx"),
        );
      await p.click("#modal [data-act=close]");
      await act("reset");
      await act("yes");
      await p.waitForSelector("#prepayment");
      assert(await p.isChecked("#byPercent"));
      assert.equal(await p.inputValue("#prepayment"), "10");
      assert.equal(await p.inputValue("#prepaymentFixed"), "");
      await p.click('[data-kind="开单"]');
      for (const id of ["vehicle", "saleRemark", "invoicePhone", "saleB_contact"])
        assert.equal(await p.inputValue("#" + id), "");
      assert.equal(await p.inputValue("#saleA_phone"), "010-00000001");
      await act("nav", "Templates");
      await act("deleteTemplate");
      await act("yes");
      await p.waitForSelector("[data-act=deleteTemplate]", { state: "hidden" });
      await act("nav", "PDF");
      await p.setInputFiles("#excel", "forms/报价单模板参考.xlsx");
      await p.waitForSelector("#converted button", { timeout: 20000 });

      await act("nav", "Products");
      await p.check("#all");
      await act("batch");
      await act("yes");
      await p.waitForSelector("#rows .empty");
      const openImport = async () => {
        const chooser = p.waitForEvent("filechooser");
        await act("import");
        const picker = await chooser;
        // WebKit needs a live input while the native picker is open.
        assert(await picker.element().evaluate((input) => input.isConnected));
        return picker;
      };
      const canceled = await openImport();
      await canceled.element().dispatchEvent("cancel");
      assert.equal(await p.locator('input[type="file"]').count(), 0);
      const picker = await openImport();
      await picker.setFiles(path.join(base, "output", "商品目录.xlsx"));
      await p.waitForSelector("#modal pre");
      assert.equal(await p.locator('input[type="file"]').count(), 0);
      await p.click("#modal [data-act=close]");
      assert.equal(await p.locator("#rows tbody tr").count(), 1);
      assert((await p.innerText("#rows")).includes("3.25"));
      assert((await p.innerText("#rows")).includes("3917.55"));
      assert.equal(await p.innerText("#rows tbody td:nth-child(5)"), "5");
      assert((await p.innerText("#rows")).includes("按图切割"));
      await act("nav", "Clients");
      await fill("search", "hcsb");
      assert.equal(await p.locator("#rows tbody tr").count(), 1);
      await p.reload();
      await p.waitForSelector("#company option", { state: "attached" });
      assert.equal(await p.locator("#kind .active").innerText(), "合同");
      assert.equal(await p.inputValue("#A_contact"), "周经理");
      assert.equal(await p.inputValue("#template"), "");

      // A browser tab may still be open after the local process goes away.
      await act("nav", "Products");
      const failed = [];
      await p.route("**/progress", (route) => route.abort("connectionrefused"));
      await p.route("**/api", (route) => {
        failed.push(route.request().postDataJSON().Action);
        return route.abort("connectionrefused");
      });
      await act("data");
      await p.waitForSelector("#toast.error:visible");
      assert.match(await p.innerText("#toast"), /重新启动 contractG/);
      assert.match(await p.innerText(".status"), /连接中断/);
      await p.evaluate(() => document.getElementById("toast").hidePopover());
      await act("add");
      await fill("f_name", "断线测试方钢");
      await fill("f_qty", "1.25");
      await fill("f_price", "80");
      await p.click("#record .primary");
      await p.waitForSelector("#toast.error:visible");
      assert.match(await p.innerText("#toast"), /保存/);
      assert.equal(await p.inputValue("#f_name"), "断线测试方钢");
      assert.equal(await p.inputValue("#f_amount"), "100.00");
      assert.deepEqual(failed, ["open", "put"]);
      // A dropped response does not necessarily mean the local program stopped.
      await p.unroute("**/progress");
      await p.evaluate(() => document.getElementById("toast").hidePopover());
      await p.click("#record .primary");
      await p.waitForSelector("#toast.error:visible");
      assert.match(await p.innerText("#toast"), /本机程序仍在运行/);
      assert.doesNotMatch(await p.innerText("#toast"), /重新启动/);
      assert.match(await p.innerText(".status"), /本地运行/);
      assert.deepEqual(failed, ["open", "put", "put"]);
      await p.unroute("**/api");
      await save();
      assert.match(await p.innerText(".status"), /本地运行/);
      await p.reload();
      await p.waitForSelector("#company option", { state: "attached" });
      await act("nav", "Products");
      assert.equal(
        await p.getByText("断线测试方钢", { exact: true }).count(),
        1,
      );
      await act("quit");
      await act("yes");
      await p.waitForSelector("text=工作台已退出");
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
