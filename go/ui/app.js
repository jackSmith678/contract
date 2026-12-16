"use strict";
const $ = (id) => document.getElementById(id),
  all = (q) => Array.from(document.querySelectorAll(q));
const escapeHTML = (v) =>
  String(v ?? "").replace(
    /[&<>"']/g,
    (c) =>
      ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[
        c
      ],
  );
const h = escapeHTML;
const paths = {
  logo: "M5 3h11l4 4v13H5z M15 3v6h5 M9 12h5 M9 16h7",
  doc: "M5 2h10l5 5v15H5z M14 2v6h6 M9 12h7 M9 16h5",
  users:
    "M15 21v-2a5 5 0 0 0-5-5H7a5 5 0 0 0-5 5v2 M12.5 7a4 4 0 1 1-8 0a4 4 0 1 1 8 0 M16 4q6 3 0 7 M18 15q4 1 4 6",
  box: "M3 7l9-5 9 5v10l-9 5-9-5z M3 7l9 5 9-5 M12 12v10 M7.5 4.5l9 5",
  building:
    "M3 21h18 M5 21V3h10v18 M15 9h5v12 M8 7h1 M11 7h1 M8 11h1 M11 11h1 M9 21v-5h2v5",
  layout: "M3 3h18v18H3z M3 9h18 M10 9v12",
  pdf: "M4 7h15l-4-4 M20 17H5l4 4 M20 7v5 M4 12v5",
  plus: "M5 12h14 M12 5v14",
  folder: "M2 5h8l2 3h10v12H2z M2 11h20",
  help: "M22 12a10 10 0 1 1-20 0a10 10 0 1 1 20 0 M9 9a3 3 0 1 1 4 3q-1 0-1 2 M12 17h.1",
  exit: "M9 4H4v16h5 M10 12h11l-4-4 M21 12l-4 4",
  calc: "M4 2h16v20H4z M8 6h8v3H8z M8 13h.2 M12 13h.2 M16 13h.2 M8 17h.2 M12 17h.2 M16 17h.2",
  sliders:
    "M3 6h5m4 0h9 M3 12h11m4 0h3 M3 18h4m4 0h10 M8 4h4v4H8z M14 10h4v4h-4z M7 16h4v4H7z",
  download: "M12 3v12l-5-5 M12 15l5-5 M3 15v6h18v-6",
  upload: "M12 16V3l-5 5 M12 3l5 5 M3 15v6h18v-6",
  close: "M6 6l12 12 M6 18L18 6",
  edit: "M4 20l1-5L17 3l4 4L9 19z M14 6l4 4",
};
const icon = (k) =>
  k
    ? '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="' +
      paths[k] +
      '"/></svg>'
    : "";
const btn = (a, label, cls = "", ico = "", id = "") =>
  '<button type="button" class="' +
  cls +
  '" data-act="' +
  a +
  '" data-id="' +
  h(id) +
  '">' +
  icon(ico) +
  h(label) +
  "</button>";
const names = {
  Editor: "单据生成",
  Clients: "客户管理",
  Products: "商品管理",
  PDF: "Excel 转 PDF",
  Companies: "公司管理",
  Templates: "模板管理",
};
const icons = {
  Editor: "doc",
  Clients: "users",
  Products: "box",
  PDF: "pdf",
  Companies: "building",
  Templates: "layout",
};
const entity = { Clients: "客户", Products: "商品", Companies: "公司" };
const party = {
  name: "公司名称",
  contact: "联系人",
  phone: "联系电话",
  address: "地址",
  bank_name: "开户银行",
  bank_account: "银行账号",
  tax_id: "税号",
};
const product = {
  name: "品名",
  model: "规格",
  material: "材质",
  pieces: "支数",
  qty: "数量 (T)",
  price: "单价 (元/T)",
  amount: "金额 (元)",
  remark: "备注",
};
const signature = {
  contact: "代理人",
  bank_name: "开户银行",
  bank_account: "账号",
  tax_id: "税号",
  phone: "电话",
};
const partyInputs = {
  A: Object.keys(signature),
  B: Object.keys(signature),
  saleA: [
    "contact",
    "phone",
    "address",
    "company_phone",
    "bank_name",
    "bank_account",
  ],
  saleB: ["contact", "phone"],
};
const signatureFields = (side) =>
  Object.fromEntries(
    partyInputs[side].map((k) => [k, $(side + "_" + k).value.trim()]),
  );

// Preserve document edits on unrelated saves, but replace them on a party change.
function syncParties(reset = false) {
  const buyer = pick("Clients", client);
  const supplier = pick("Companies", $("company").value);
  function sync(id, source, key) {
    const input = $(id);
    const value = source?.[key] || "";
    if (
      reset ||
      input.dataset.source !== (source?.id || "") ||
      input.value === input.defaultValue
    ) {
      input.value = value;
    }
    input.defaultValue = value;
    input.dataset.source = source?.id || "";
  }
  for (const [side, keys] of Object.entries(partyInputs)) {
    const source = side.endsWith("A") ? supplier : buyer;
    for (const k of keys)
      sync(side + "_" + k, source, k === "company_phone" ? "phone" : k);
  }
  sync("invoicePhone", supplier, "invoice_phone");
  sync("deliveryPlace", buyer, "address");
  sync("recipient", buyer, "contact");
  sync("recipientPhone", buyer, "phone");
}
const modal = $("modal"),
  ask = $("ask");
let db,
  tab = "Editor",
  kind = "合同",
  tk = "合同",
  client = "",
  items = [],
  timer,
  sortBy = "",
  direction = 1,
  chosen = new Set(),
  editing,
  picking,
  filter = "",
  selectedTemplate = {},
  working = false;
const today = new Date();
const iso = new Date(today - today.getTimezoneOffset() * 60000)
  .toISOString()
  .slice(0, 10);
const number = () => "SC-" + iso.replaceAll("-", "") + "-001";
const pick = (group, id) => db[group].find((r) => r.id === id);
if (!$("toast").showPopover) $("toast").hidden = true;
function toast(text, error = false) {
  const t = $("toast");
  t.textContent = text;
  t.className = error ? "error" : "";
  if (t.showPopover) {
    if (!t.matches(":popover-open")) t.showPopover();
  } else {
    (modal.open ? modal : document.body).append(t);
    t.hidden = false;
  }
  clearTimeout(timer);
  timer = setTimeout(
    () => (t.hidePopover ? t.hidePopover() : (t.hidden = true)),
    error ? 6500 : 3400,
  );
}
function dialog(title, content, wide = false) {
  modal.className = wide ? "wide" : "";
  modal.innerHTML =
    '<div class="bar"><h2>' +
    h(title) +
    "</h2>" +
    btn("close", "", "text", "close") +
    "</div>" +
    content;
  if (!modal.open) modal.showModal();
}
function confirmAction(text) {
  return new Promise((resolve) => {
    ask.innerHTML =
      "<h2>请确认操作</h2><p>" +
      h(text) +
      '</p><div class="actions">' +
      btn("no", "取消") +
      btn("yes", "确认", "primary") +
      "</div>";
    ask.returnValue = "";
    ask.onclose = () => resolve(ask.returnValue === "yes");
    ask.showModal();
  });
}
function connection(label) {
  const status = $("connection");
  status.textContent = label;
  status.parentElement.classList.toggle("offline", label !== "本地运行");
}
async function isRunning() {
  try {
    const ping = await fetch("progress", {
      signal: AbortSignal.timeout?.(1800),
    });
    return ping.ok && /^\d+$/.test(await ping.text());
  } catch {
    return false;
  }
}
async function api(Action, body = {}) {
  const options = {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ Action, Revision: db?.Revision || 0, ...body }),
  };
  let r, text;
  try {
    r = await fetch("api", options);
    text = await r.text();
  } catch (cause) {
    // Probe without replaying a write that may have already taken effect.
    const running = await isRunning();
    connection(running ? "本地运行" : "连接中断");
    let message = running
      ? "本机程序仍在运行，但未收到本次操作的结果。"
      : "无法连接本机程序。请重新启动 contractG，使用新打开的页面。";
    if (Action === "put") message += "请先核对是否已保存，避免重复录入。";
    throw Error(message, { cause });
  }
  connection("本地运行");
  if (!r.ok) throw Error(text);
  const out = JSON.parse(text);
  if (out.State) {
    db = out.State;
    for (const k of ["Clients", "Products", "Companies", "Templates", "Seals"])
      db[k] ??= [];
    refresh();
  }
  return out;
}
async function wait(fn, track = false) {
  if (working) return;
  working = true;
  const el = $("busy"),
    p = el.querySelector("progress");
  p.removeAttribute("value");
  el.showModal();
  let ticker;
  if (track)
    ticker = setInterval(async () => {
      try {
        p.value = Number(await (await fetch("progress")).text());
      } catch {}
    }, 350);
  try {
    return await fn();
  } finally {
    working = false;
    clearInterval(ticker);
    el.close();
  }
}
function done(r) {
  dialog(
    r.Message ? "处理结果" : "文件已生成",
    "<pre>" +
      h(r.Message || "已保存至输出文件夹，点击文件即可打开。") +
      "</pre>" +
      r.Files.map((f) => btn("file", f, "file", "doc", f)).join("") +
      '<div class="actions">' +
      btn("output", "打开输出文件夹", "", "folder") +
      btn("close", "完成", "primary") +
      "</div>",
  );
}
function options(rows, selected, label) {
  return (
    (label ? '<option value="">' + h(label) + "</option>" : "") +
    rows
      .map(
        (r) =>
          '<option value="' +
          h(r.id) +
          '" ' +
          (r.id === selected ? "selected" : "") +
          ">" +
          h(r.name) +
          "</option>",
      )
      .join("")
  );
}
function refresh() {
  const legacy = document.querySelector("#tools [data-act=migrate]");
  if (legacy && !emptyStore()) legacy.remove();
  const sel = $("company"),
    co = pick("Companies", sel.value);
  sel.innerHTML = options(
    db.Companies,
    co?.id || db.Defaults.Companies,
    db.Companies.length ? "" : "请先新增公司",
  );
  if (!pick("Clients", client)) client = "";
  $("client").textContent = pick("Clients", client)?.name || "搜索或选择客户";
  $("client").style.color = client ? "" : "#8290a7";
  syncParties();
  setKind(kind);
}
const kinds = {
  合同: {
    company: "甲方（供方）",
    client: "乙方（需方）",
    date: "归档日期",
    template: "内置 · 物资购销合同",
    generate: "生成合同",
  },
  报价单: {
    company: "报价公司",
    client: "客户",
    date: "报价日期",
    template: "内置默认 · 报价单",
    generate: "生成报价单",
  },
  开单: {
    company: "供货单位",
    client: "购货单位",
    date: "开单日期",
    template: "内置 · 供货协议",
    generate: "生成供货协议",
  },
};
function setKind(k) {
  kind = k;
  all("[data-kind]").forEach((b) =>
    b.classList.toggle("active", b.dataset.kind === kind),
  );
  const contract = k === "合同";
  all("[data-contract]").forEach((el) => (el.hidden = !contract));
  all("[data-quote]").forEach((el) => (el.hidden = k !== "报价单"));
  all("[data-sale]").forEach((el) => (el.hidden = k !== "开单"));
  all("[data-excel]").forEach((el) => (el.hidden = contract));
  $("companyLabel").textContent = kinds[k].company;
  $("clientLabel").textContent = kinds[k].client;
  $("numberLabel").textContent = k + "编号";
  $("dateLabel").textContent = kinds[k].date;
  $("totalLabel").textContent = k === "开单" ? "总金额（元）" : "价税合计（元）";
  const list = db.Templates.filter(
    (t) => t.Kind === k && (!contract || t.Ext === ".docx"),
  ).map((t) => ({
    name: t.Name,
    id: t.ID,
  }));
  $("template").innerHTML = options(
    list,
    selectedTemplate[k] ?? db.Defaults[k],
    kinds[k].template,
  );
  updateTemplateHint();
  $("generate").innerHTML = icon("download") + kinds[k].generate;
  totals();
}
function updateTemplateHint() {
  $("templateHint").hidden = kind === "报价单" || !!$("template").value;
  $("templateHint").textContent = kind === "开单"
    ? "金额大写在开单时生成，调整明细后请重新导出。"
    : "钢材购销，单价含 13% 增值税";
  $("quoteNote").hidden = kind !== "报价单" || !!$("template").value;
}
function emptyStore() {
  return (
    !db.Clients.length &&
    !db.Products.length &&
    !db.Companies.length &&
    !db.Templates.length
  );
}
function nav(t) {
  tab = t;
  filter = "";
  chosen.clear();
  sortBy = "";
  direction = 1;
  all("[data-act=nav]").forEach((b) =>
    b.classList.toggle("active", b.dataset.id === t),
  );
  $("title").textContent = names[t];
  $("page").hidden = t === "Editor";
  $("editor").hidden = t !== "Editor";
  $("tools").innerHTML =
    (emptyStore() ? btn("migrate", "导入旧版资料", "soft", "upload") : "") +
    btn("data", "数据目录", "", "folder") +
    (t === "Editor"
      ? btn("reset", "新建单据", "primary", "plus")
      : entity[t]
        ? btn("add", "新增" + entity[t], "primary", "plus")
        : t === "Templates"
          ? btn("addTemplate", "导入模板", "primary", "upload")
          : "");
  if (entity[t]) library();
  if (t === "Templates") templates();
  if (t === "PDF") pdfPage();
  window.scrollTo(0, 0);
}
function recent(p) {
  const who = pick("Clients", client);
  return (
    who &&
    db.Prices[
      [who.name, p.name, p.model, ...(p.material ? [p.material] : [])]
        .map((s) => (s || "").trim())
        .join("||")
    ]?.price
  );
}
function chooseClient(id) {
  client = id;
  for (const r of items) {
    r.price = recent(r) ?? pick("Products", r.id)?.price ?? r.price;
  }
  refresh();
  lines();
}
const moneyPattern = /^\d{1,13}(\.\d{1,2})?$/;
function cents(v) {
  if (!moneyPattern.test(v)) return 0n;
  const [a, b = ""] = v.split(".");
  return BigInt(a + b.padEnd(2, "0"));
}
function cash(n) {
  return (
    "¥ " +
    (n / 100n).toLocaleString("en-US") +
    "." +
    String(n % 100n).padStart(2, "0")
  );
}
const qtyScale = 100000000n;
function quantity(value) {
  if (!/^\d{1,7}(\.\d{1,8})?$/.test(value)) return 0n;
  const [whole, fraction = ""] = value.split(".");
  const q = BigInt(whole + fraction.padEnd(8, "0"));
  return q <= 9999999n * qtyScale ? q : 0n;
}
function amount(r) {
  return (cents(r.price) * quantity(r.qty) + qtyScale / 2n) / qtyScale;
}
function validateItem(row) {
  const pieces = (row.pieces || "").trim();
  if (pieces && !/^0*[1-9]\d*\s*\p{Script=Han}?$/u.test(pieces))
    throw Error("支数请填写正整数，可带一个汉字单位，如 5支");
  if (!quantity(row.qty))
    throw Error("数量应大于 0 且不超过 9999999，最多八位小数");
  if (!cents(row.price) || cents(row.price) > 999999999n)
    throw Error("单价应大于 0 且不超过 9999999.99，最多两位小数");
}
function prepaymentInput() {
  return $("byAmount").checked ? $("prepaymentFixed") : $("prepayment");
}
function updatePrepayment(subtotal) {
  const fixed = $("byAmount").checked;
  const input = prepaymentInput();
  $("prepayment").parentElement.hidden = fixed;
  $("prepaymentFixed").parentElement.hidden = !fixed;
  const raw = input.value.trim();
  const value = cents(raw);
  let error = "";
  if (!raw) error = fixed ? "请输入预付款金额" : "请输入预付款比例";
  else if (!moneyPattern.test(raw)) error = "请输入非负数，最多两位小数";
  else if (!fixed && value > 10000n) error = "预付款比例不能超过 100%";
  else if (fixed && items.length && value > subtotal)
    error = "预付款金额不能超过合同总金额";
  input.setCustomValidity(error);
  $("prepaymentError").hidden = !raw || !error;
  $("prepaymentError").textContent = error;
  $("advance").textContent = error
    ? "—"
    : cash(fixed ? value : (subtotal * value + 5000n) / 10000n);
}
function totals() {
  let subtotal = 0n,
    qty = 0n;
  items.forEach((r, i) => {
    const v = amount(r);
    subtotal += v;
    qty += quantity(r.qty);
    $("amt" + i).textContent = cash(v);
  });
  const fee = (subtotal * cents($("rate").value) + 5000n) / 10000n,
    min = cents($("minimum").value);
  const hasFee = kind === "报价单" && $("fee").checked;
  const service = items.length && hasFee ? (fee < min ? min : fee) : 0n;
  $("feeBox").hidden = !hasFee;
  $("quantity").textContent =
    String(qty / qtyScale) +
    ("." + String(qty % qtyScale).padStart(8, "0")).replace(/\.?0+$/, "");
  if (kind === "合同") updatePrepayment(subtotal);
  $("sub").textContent = cash(subtotal);
  $("service").textContent = cash(service);
  $("total").textContent = cash(subtotal + service);
}
function lines() {
  $("count").textContent = items.length;
  $("items").innerHTML =
    "<table><thead><tr><th>" +
    Object.values(product).join("</th><th>") +
    "</th><th>操作</th></tr></thead><tbody>" +
    items
      .map(
        (r, i) =>
          '<tr data-line="' +
          i +
          '">' +
          ["name", "model", "material"]
            .map((k) => "<td>" + h(r[k]) + "</td>")
            .join("") +
          ["pieces", "qty", "price"]
            .map(
              (k) =>
                '<td><input aria-label="' +
                product[k].split(" ")[0] +
                '" inputmode="' +
                (k === "pieces" ? "text" : "decimal") +
                '" data-field="' +
                k +
                '" value="' +
                h(r[k]) +
                '"></td>',
            )
            .join("") +
          '<td id="amt' +
          i +
          '"></td><td>' +
          h(r.remark) +
          "</td><td>" +
          btn("editLine", "编辑", "text", "", i) +
          btn("removeLine", "移除", "danger", "", i) +
          "</td></tr>",
      )
      .join("") +
    "</tbody></table>" +
    (!items.length
      ? '<div class="empty">' +
        icon("box") +
        "还没有商品，添加后将自动计算金额<br>" +
        btn("products", "从商品库选择", "text") +
        "</div>"
      : "");
  totals();
}
function dataDoc() {
  const PDF = $("pdf").checked;
  const common = {
    Kind: kind,
    Number: $("number").value.trim(),
    Date: $("signed").value,
    Template: $("template").value,
    Client: client,
    Company: $("company").value,
    PDF,
    Stamp: PDF && $("stamp").checked,
    Image: PDF && $("image").checked,
    Items: items,
  };
  if (kind === "开单")
    return {
      ...common,
      Vehicle: $("vehicle").value.trim(),
      SaleRemark: $("saleRemark").value.trim(),
      InvoicePhone: $("invoicePhone").value.trim(),
      PartyA: signatureFields("saleA"),
      PartyB: signatureFields("saleB"),
    };
  if (kind === "报价单")
    return {
      ...common,
      Delivery: $("quoteDelivery").value.trim(),
      Payment: $("payment").value,
      Days: +$("days").value,
      Fee: $("fee").checked,
      Rate: $("rate").value,
      Minimum: $("minimum").value,
    };
  return {
    ...common,
    Delivery: $("delivery").value.trim(),
    DeliveryPlace: $("deliveryPlace").value.trim(),
    Transport: $("transport").value.trim(),
    Freight: $("freight").value,
    Recipient: $("recipient").value.trim(),
    RecipientPhone: $("recipientPhone").value.trim(),
    PrepaymentMode: $("byAmount").checked ? "fixed" : "percent",
    Prepayment: prepaymentInput().value.trim(),
    ShippingTime: $("shippingTime").value.trim(),
    PartyA: signatureFields("A"),
    PartyB: signatureFields("B"),
  };
}
async function generate() {
  if (!client || !$("company").value || !items.length)
    throw Error("请先选择客户、公司，并添加商品");
  items.forEach(validateItem);
  if (kind === "合同") {
    if (!prepaymentInput().reportValidity()) return;
    for (const input of all(".logistics input, .logistics select")) {
      if (!input.value.trim()) {
        input.focus();
        throw Error(
          "请填写" + input.parentElement.firstChild.textContent.trim(),
        );
      }
    }
  }
  const r = await wait(() => api("generate", { Doc: dataDoc() }), true);
  done(r);
  if (!r.Message)
    $("number").value = $("number").value.replace(
      /-(\d+)$/,
      (_, n) => "-" + String(Number(n) + 1).padStart(n.length, "0"),
    );
}
function reset() {
  client = "";
  items = [];
  $("number").value = number();
  $("signed").value = iso;
  $("quoteDelivery").value = "款到14天内";
  for (const k of ["delivery", "transport", "freight", "vehicle", "saleRemark"])
    $(k).value = "";
  $("byPercent").checked = true;
  $("prepayment").value = "10";
  $("prepaymentFixed").value = "";
  $("shippingTime").value = "收到预付款后3日内";
  $("payment").value = "款到发货";
  $("days").value = 30;
  $("rate").value = 10;
  $("minimum").value = 1500;
  $("fee").checked = true;
  $("company").value = db.Defaults.Companies || "";
  nav("Editor");
  refresh();
  syncParties(true);
  lines();
}
const matches = (r, q) =>
  q
    .toLowerCase()
    .trim()
    .split(/\s+/)
    .every((k) => r.search.includes(k));
function picker(g) {
  picking = g;
  dialog(
    g === "Clients" ? "选择客户" : "添加商品",
    '<div class="row"><input id="query" placeholder="输入名称、拼音或首字母">' +
      btn("quickAdd", "新增" + entity[g], "soft", "plus") +
      '</div><div class="scroll" id="choices"></div><div class="actions">' +
      btn("close", "完成", "primary") +
      "</div>",
    true,
  );
  $("query").oninput = choices;
  choices();
  $("query").focus();
}
function choices() {
  const isProduct = picking === "Products";
  const rows = db[picking].filter((r) => matches(r, $("query").value));
  const headers = isProduct
    ? Object.values(product)
    : ["名称", "联系人", "电话"];
  const body = rows
    .map((r) => {
      let values = [h(r.name), h(r.contact), h(r.phone)];
      if (isProduct) {
        const previous = recent(r);
        const price = previous ?? r.price;
        values = [
          h(r.name),
          h(r.model),
          h(r.material),
          h(r.pieces),
          h(r.qty),
          cash(cents(price)) + (previous ? "<small>客户最近单价</small>" : ""),
          cash(amount({ price, qty: r.qty })),
          h(r.remark),
        ];
      }
      const select = btn(
        "select",
        isProduct ? "添加" : "选择",
        "soft",
        "",
        r.id,
      );
      return "<tr><td>" + [...values, select].join("</td><td>") + "</td></tr>";
    })
    .join("");
  $("choices").innerHTML = rows.length
    ? "<table><thead><tr><th>" +
      headers.join("</th><th>") +
      "</th><th></th></tr></thead><tbody>" +
      body +
      "</tbody></table>"
    : '<div class="empty">没有匹配的资料，可直接新增或从管理页导入 Excel。</div>';
}
function select(id) {
  if (picking === "Clients") {
    chooseClient(id);
    modal.close();
    return;
  }
  const r = pick("Products", id);
  items.push({
    id,
    name: r.name,
    model: r.model,
    material: r.material || "",
    pieces: r.pieces || "",
    unit: r.unit,
    price: recent(r) ?? r.price,
    qty: r.qty || "1",
    remark: r.remark || "",
  });
  lines();
  toast("已添加 " + r.name + "，共 " + items.length + " 行");
}
function library() {
  $("page").innerHTML =
    '<article><div class="bar"><h2>' +
    icon(icons[tab]) +
    entity[tab] +
    '列表 <small id="stats"></small></h2><div>' +
    btn("reload", "刷新列表") +
    btn("import", "导入 Excel", "", "upload") +
    btn("export", "导出 Excel", "", "download") +
    '</div></div><div class="row"><input id="search" placeholder="搜索名称、拼音、首字母或其他信息" value="' +
    h(filter) +
    '">' +
    btn("batch", "批量删除", "danger") +
    '</div><div class="scroll" id="rows"></div></article>';
  $("search").oninput = () => {
    filter = $("search").value;
    chosen.clear();
    table();
  };
  table();
}
function viewRows() {
  const rows = db[tab].filter((r) => matches(r, filter));
  if (sortBy)
    rows.sort(
      (a, b) =>
        direction *
        (["pieces", "price", "qty", "amount"].includes(sortBy)
          ? parseFloat(a[sortBy] || 0) - parseFloat(b[sortBy] || 0)
          : String(a[sortBy] || "").localeCompare(b[sortBy] || "", "zh-CN")),
    );
  return rows;
}
function table() {
  const rows = viewRows(),
    cols = tab === "Products" ? product : party;
  $("stats").textContent = rows.length + " / " + db[tab].length + " 条";
  document.querySelector("[data-act=batch]").disabled = !chosen.size;
  document.querySelector("[data-act=batch]").textContent =
    "批量删除" + (chosen.size ? " (" + chosen.size + ")" : "");
  $("rows").innerHTML =
    '<table><thead><tr><th><input type="checkbox" title="全选" id="all" ' +
    (rows.length && rows.every((r) => chosen.has(r.id)) ? "checked" : "") +
    "></th>" +
    Object.entries(cols)
      .map(
        ([k, v]) =>
          "<th>" +
          btn(
            "sort",
            v + (sortBy === k ? (direction > 0 ? " ↑" : " ↓") : ""),
            "text",
            "",
            k,
          ) +
          "</th>",
      )
      .join("") +
    "<th>操作</th></tr></thead><tbody>" +
    rows
      .map((r) => {
        const company = tab === "Companies",
          def = company && db.Defaults.Companies === r.id;
        return (
          '<tr data-record="' +
          h(r.id) +
          '"><td><input type="checkbox" data-check="' +
          h(r.id) +
          '" ' +
          (chosen.has(r.id) ? "checked" : "") +
          "></td>" +
          Object.keys(cols)
            .map(
              (k) =>
                "<td>" +
                h(r[k]) +
                (k === "name" && def ? ' <span class="tag">默认</span>' : "") +
                (k === "name" && company && r.seal_image
                  ? " <small>已配置印章</small>"
                  : "") +
                "</td>",
            )
            .join("") +
          "<td>" +
          btn("edit", "编辑", "text", "", r.id) +
          (company && !def
            ? btn("default", "设为默认", "text", "", r.id)
            : "") +
          btn("delete", "删除", "danger", "", r.id) +
          "</td></tr>"
        );
      })
      .join("") +
    "</tbody></table>" +
    (!rows.length
      ? '<div class="empty">' +
        icon(icons[tab]) +
        "暂无匹配的" +
        entity[tab] +
        "<br>" +
        btn("add", "新增" + entity[tab], "text", "plus") +
        "</div>"
      : "");
}
function edit(g, id = "", back = "") {
  const line = g === "Line",
    isParty = g !== "Products" && !line;
  const row = line ? items[id] : pick(g, id) || {};
  const cols = isParty ? party : product;
  editing = { g, id, back, cols };
  const fields = Object.entries(cols)
    .map(([k, v]) => {
      const required =
        ["name", "price", "qty"].includes(k) ||
        (g === "Clients" && k === "tax_id");
      return (
        "<label>" +
        v +
        (required ? " *" : "") +
        '<input id="f_' +
        k +
        '" ' +
        (required ? "required" : "") +
        (k === "amount" ? " readonly" : "") +
        (k === "pieces" ? ' placeholder="选填，如 5 或 5支"' : "") +
        (["qty", "price"].includes(k) ? ' inputmode="decimal"' : "") +
        ' value="' +
        h(row[k] ?? (k === "qty" ? "1" : "")) +
        '"></label>'
      );
    })
    .join("");
  const parseBox =
    '<textarea id="raw" placeholder="粘贴开票或公司信息，每行一项，例如 公司名称：示例公司"></textarea><div class="row">' +
    btn("parse", "识别并填入", "soft") +
    "</div>";
  const sealBox =
    '<div class="row"><label>公司印章<select id="sealSelect">' +
    options(
      db.Seals.map((s, i) => ({
        id: s,
        name: "印章 " + (i + 1) + " · " + s.slice(5, 13),
      })),
      row.seal_image,
      "无印章",
    ) +
    "</select></label>" +
    btn("uploadSeal", "上传印章", "", "upload") +
    '<img id="preview" hidden alt="印章预览"></div>';
  dialog(
    line ? "编辑明细" : (id ? "编辑" : "新增") + entity[g],
    '<form id="record">' +
      (isParty ? parseBox : "") +
      '<div class="fields">' +
      fields +
      "</div>" +
      (g === "Companies" ? sealBox : "") +
      '<div class="actions">' +
      (g === "Companies" ? btn("clearForm", "清空表单", "text") : "") +
      btn("close", "取消") +
      '<button class="primary">保存</button></div></form>',
  );
  if (!isParty) {
    const updateAmount = () => {
      const value = amount({
        qty: $("f_qty").value,
        price: $("f_price").value,
      });
      $("f_amount").value = cash(value).slice(2);
    };
    $("f_qty").oninput = $("f_price").oninput = updateAmount;
    updateAmount();
  }
  if (g === "Companies") {
    $("sealSelect").onchange = preview;
    preview();
  }
  $("record").onsubmit = (e) => {
    e.preventDefault();
    saveRecord().catch(fail);
  };
}
function preview() {
  const value = $("sealSelect").value;
  $("preview").hidden = !value;
  if (value) $("preview").src = "seal?id=" + encodeURIComponent(value);
}
async function saveRecord() {
  const { g, id, back, cols } = editing;
  const row = Object.fromEntries(
    Object.keys(cols).map((k) => [k, $("f_" + k).value.trim()]),
  );
  if (g === "Line" || g === "Products") {
    validateItem(row);
    delete row.amount;
  }
  if (g === "Line") {
    Object.assign(items[id], row);
    lines();
    modal.close();
    return;
  }
  if (g === "Companies") row.seal_image = $("sealSelect").value;
  await api("put", { Group: g, Row: row, ID: id });
  const added = db[g].at(-1);
  modal.close();
  if (back === "pick") {
    picker(g);
    select(added.id);
  } else if (back === "editor") {
    if (g === "Clients") chooseClient(added.id);
    else {
      $("company").value = added.id;
      syncParties();
    }
  } else library();
  toast("已保存");
}
function upload(accept, fn) {
  const input = document.createElement("input");
  input.type = "file";
  input.accept = accept;
  input.hidden = true;
  input.oncancel = () => input.remove();
  input.onchange = () => {
    const file = input.files[0];
    input.remove();
    if (file) fn(file).catch(fail);
  };
  // Keep the input in the active document until WebKit returns the selection.
  (modal.open ? modal : document.body).append(input);
  input.click();
}
async function encode(file) {
  if (file.size > 45 * 1024 * 1024) throw Error("请选择小于 45 MB 的文件");
  return new Promise((resolve, reject) => {
    const r = new FileReader();
    r.onload = () => resolve(r.result.split(",")[1]);
    r.onerror = () => reject(Error("文件读取失败"));
    r.readAsDataURL(file);
  });
}
function templates() {
  const list = [
    { ID: "", Name: "内置默认" },
    ...db.Templates.filter((t) => t.Kind === tk),
  ];
  $("page").innerHTML =
    '<article><div class="bar"><div class="segment">' +
    Object.keys(kinds)
      .map((k) => btn("tk", k, k === tk ? "active" : "", "", k))
      .join("") +
    "</div><div>" +
    btn("folder", "模板文件夹", "", "folder") +
    btn("reference", "导出参考模板", "", "download") +
    '</div></div><div class="scroll"><table><thead><tr><th>模板名称</th><th>文件</th><th>操作</th></tr></thead><tbody>' +
    list
      .map((t) => {
        const def = t.ID === (db.Defaults[tk] || "");
        const legacy = tk === "合同" && t.Ext === ".xlsx";
        return (
          "<tr><td>" +
          h(t.Name) +
          (def ? ' <span class="tag">默认</span>' : "") +
          "</td><td>" +
          (t.ID
            ? h(t.ID + t.Ext)
            : tk === "合同"
              ? "Word · .docx"
              : "Excel · .xlsx") +
          "</td><td>" +
          (legacy
            ? "旧版，仅保留文件"
            : !def
              ? btn("default", "设为默认", "text", "", t.ID)
              : "") +
          (t.ID ? btn("deleteTemplate", "删除", "danger", "", t.ID) : "—") +
          "</td></tr>"
        );
      })
      .join("") +
    "</tbody></table></div><pre>" +
    (tk === "合同"
      ? "合同使用 Word（.docx）模板。甲方是供方，乙方是需方。\n内置条款适用于钢材购销，单价含 13% 增值税。可导出参考模板，修改条款后重新导入。"
      : tk === "开单"
        ? "开单使用 Excel（.xlsx）供货协议。可导出参考模板，修改条款和样式后重新导入。\n请保留 A 至 H 列的一行商品占位符及其下一行的数量和金额合计。"
        : "报价单使用 Excel（.xlsx）模板。可导出参考模板，修改版式和条款后重新导入。") +
    "\n将 {{品名}}、{{规格}}、{{材质}}、{{支数}}、{{数量}}、{{单价}}、{{金额}}、{{备注}} 放在同一行。\n{{支数}} 仅填数字时自动带上“支”字，未填写时留空。请核对固定文字和签章区域。</pre></article>";
}
function pdfPage() {
  $("page").innerHTML =
    "<article><h2>" +
    icon("pdf") +
    'Excel 转 PDF</h2><div class="row"><label class="check"><input type="checkbox" id="raster">图片式 PDF</label><label class="check"><input type="checkbox" id="mark">加盖印章</label><label><select id="signer">' +
    options(db.Companies, db.Defaults.Companies, "") +
    '</select></label></div><div class="drop" id="drop">' +
    icon("upload") +
    '<b>拖放 Excel 文件到这里</b><p>自动转换为 A4 PDF，或从电脑选择文件</p><input type="file" id="excel" accept=".xlsx"></div><div id="converted"></div><p class="muted">仅支持 .xlsx 文件。转换在本机完成，需要 LibreOffice 或 Windows 版 Microsoft Excel。</p></article>';
  const drop = $("drop");
  drop.ondragover = (e) => {
    e.preventDefault();
    drop.classList.add("over");
  };
  drop.ondragleave = () => drop.classList.remove("over");
  drop.ondrop = (e) => {
    e.preventDefault();
    drop.classList.remove("over");
    convert(e.dataTransfer.files[0]).catch(fail);
  };
  $("excel").onchange = (e) => convert(e.target.files[0]).catch(fail);
}
async function convert(f) {
  if (!f || !f.name.toLowerCase().endsWith(".xlsx"))
    throw Error("请选择 .xlsx 文件");
  const Doc = {
    Stamp: $("mark").checked,
    Image: $("raster").checked,
    Company: $("signer").value,
  };
  const r = await wait(
    async () => api("pdf", { Doc, Data: await encode(f), Name: f.name }),
    true,
  );
  $("converted").innerHTML =
    '<div class="bar"><div>转换完成 ' +
    h(r.Files[0]) +
    "</div><div>" +
    btn("file", "打开 PDF", "primary", "", r.Files[0]) +
    btn("again", "重新选择") +
    "</div></div>";
  toast("PDF 已保存");
}
async function action(a, id) {
  switch (a) {
    case "nav":
      nav(id);
      break;
    case "yes":
    case "no":
      ask.close(a);
      break;
    case "close":
      modal.close();
      break;
    case "pick":
      picker("Clients");
      break;
    case "products":
      picker("Products");
      break;
    case "newClient":
      edit("Clients", "", "editor");
      break;
    case "newCompany":
      edit("Companies", "", "editor");
      break;
    case "select":
      select(id);
      break;
    case "quickAdd":
      edit(picking, "", "pick");
      break;
    case "add":
      edit(tab);
      break;
    case "edit":
      edit(tab, id);
      break;
    case "editLine":
      edit("Line", id);
      break;
    case "removeLine":
      items.splice(+id, 1);
      lines();
      break;
    case "clear":
      if (items.length && (await confirmAction("清空单据中的所有商品？"))) {
        items = [];
        lines();
      }
      break;
    case "reset":
      if (
        (!items.length && !client) ||
        (await confirmAction("清空当前单据并新建？"))
      )
        reset();
      break;
    case "generate":
      await generate();
      break;
    case "reload":
      await api("state");
      chosen.clear();
      library();
      break;
    case "clearForm":
      for (const input of all("#record input,#record textarea,#record select"))
        input.value = "";
      if ($("sealSelect")) preview();
      break;
    case "sort":
      direction = sortBy === id ? -direction : 1;
      sortBy = id;
      table();
      break;
    case "batch":
    case "delete": {
      const ids = a === "batch" ? [...chosen] : [id];
      if (
        await confirmAction(
          "删除选中的 " + ids.length + " 条" + entity[tab] + "资料？",
        )
      ) {
        await api("remove", { Group: tab, IDs: ids });
        chosen.clear();
        library();
      }
      break;
    }
    case "parse": {
      const r = await api("parse", { Text: $("raw").value });
      for (const [k, v] of Object.entries(r.Parsed))
        if (v && $("f_" + k)) $("f_" + k).value = v;
      toast(
        "已识别 " +
          Object.values(r.Parsed).filter(Boolean).length +
          " 个字段，请核对",
      );
      break;
    }
    case "uploadSeal":
      upload("image/png,image/jpeg", async (file) => {
        await api("seal", { Data: await encode(file) });
        $("sealSelect").add(
          new Option(
            "新印章 · " + db.Seals.at(-1).slice(5, 13),
            db.Seals.at(-1),
            true,
            true,
          ),
        );
        preview();
      });
      break;
    case "default":
      await api("default", {
        Kind: tab === "Templates" ? tk : "Companies",
        ID: id,
      });
      if (tab === "Templates") {
        delete selectedTemplate[tk];
        templates();
        refresh();
      } else {
        $("company").value = id;
        syncParties();
        library();
      }
      break;
    case "import":
      upload(".xlsx", async (file) => {
        const result = await wait(async () =>
          api("import", { Group: tab, Data: await encode(file) }),
        );
        library();
        dialog(
          "导入结果",
          "<pre>" +
            h(result.Message) +
            "</pre>" +
            btn("close", "完成", "primary"),
        );
      });
      break;
    case "export":
      done(await api("export", { Group: tab }));
      break;
    case "tk":
      tk = id;
      templates();
      break;
    case "addTemplate":
      dialog(
        "导入" + tk + "模板",
        '<label>模板文件<input type="file" accept="' +
          (tk === "合同" ? ".docx" : ".xlsx") +
          '" id="templateFile"></label><br><label>显示名称<input id="templateName"></label><br><label class="check"><input type="checkbox" id="defaultTemplate">导入后设为默认模板</label><div class="actions">' +
          btn("close", "取消") +
          btn("saveTemplate", "确认导入", "primary") +
          "</div>",
      );
      $("templateFile").onchange = (e) => {
        $("templateName").value =
          e.target.files[0]?.name.replace(/\.(xlsx|docx)$/i, "") || "";
      };
      break;
    case "saveTemplate": {
      const f = $("templateFile").files[0];
      if (!f) throw Error("请选择模板文件");
      await api("template", {
        Kind: tk,
        Name: $("templateName").value,
        Data: await encode(f),
        Default: $("defaultTemplate").checked,
      });
      if ($("defaultTemplate").checked) {
        delete selectedTemplate[tk];
        refresh();
      }
      modal.close();
      templates();
      break;
    }
    case "deleteTemplate":
      if (await confirmAction("删除此模板文件？已生成的单据不受影响。")) {
        await api("removeTemplate", { ID: id });
        delete selectedTemplate[tk];
        templates();
        refresh();
      }
      break;
    case "reference":
      done(await api("reference"));
      break;
    case "again":
      pdfPage();
      break;
    case "file":
    case "output":
    case "folder":
    case "data":
      await api("open", {
        Group: a === "data" ? "" : a === "folder" ? "templates" : "output",
        Name: id,
      });
      break;
    case "quit":
      if (
        await confirmAction(
          "退出工作台？所有页面将断开连接，未保存的内容将丢失。",
        )
      ) {
        await api("quit");
        connection("已退出");
        ask.innerHTML =
          "<h2>工作台已退出</h2><p>可以关闭此页面。再次使用时，请重新启动 contractG。</p>";
        ask.oncancel = (e) => e.preventDefault();
        ask.showModal();
      }
      break;
    case "help":
      dialog(
        "帮助与关于",
        "<h2>contractG · Go 桌面版</h2><pre>1. 在公司管理中新增签约公司，按需上传 PNG 或 JPEG 印章。\n2. 新增或导入客户、商品。选择客户后会优先使用该客户最近一次成交单价。\n3. 合同使用 Word，甲方为供方，乙方为需方。报价单和开单使用 Excel。开单时核对双方代表与收款资料，按需填写车号、整单备注和开票电话，再生成供货协议。\n4. 数量支持小数，双击商品行可修改详情。金额逐行四舍五入到分后合计。可同时生成 PDF。\n\n快捷键  ⌘ / Ctrl + N 新建，⌘ / Ctrl + Q 退出。\n数据目录包含本地资料、模板、印章和输出文件，请妥善备份。</pre>" +
          btn("migrate", "导入原 Python 项目资料", "soft", "folder"),
      );
      break;
    case "migrate":
      if (
        await confirmAction(
          "将原项目的客户、商品、公司、关联印章、模板和历史价格复制到空资料库？",
        )
      ) {
        const result = await wait(() => api("migrate"));
        nav("Editor");
        dialog(
          "资料迁移",
          "<pre>" +
            h(result.Message) +
            "</pre>" +
            btn("close", "完成", "primary"),
        );
      }
      break;
  }
}
function fail(e) {
  console.error(e);
  toast(e.message || String(e), true);
}
document.addEventListener("click", (e) => {
  const b = e.target.closest("button");
  if (!b) return;
  if (b.dataset.kind) setKind(b.dataset.kind);
  if (b.dataset.act) action(b.dataset.act, b.dataset.id || "").catch(fail);
});
document.addEventListener("dblclick", (e) => {
  if (e.target.closest("button,input")) return;
  const r = e.target.closest("tr");
  if (!r) return;
  if (r.dataset.line) edit("Line", r.dataset.line);
  if (r.dataset.record) edit(tab, r.dataset.record);
});
document.addEventListener("input", (e) => {
  const k = e.target.dataset.field;
  if (k) {
    items[e.target.closest("tr").dataset.line][k] = e.target.value;
    totals();
  }
  if (
    ["rate", "minimum", "fee", "prepayment", "prepaymentFixed"].includes(
      e.target.id,
    )
  )
    totals();
});
document.addEventListener("change", (e) => {
  const t = e.target;
  if (t.id === "all") {
    chosen = new Set(t.checked ? viewRows().map((r) => r.id) : []);
    table();
  }
  if (t.dataset.check) {
    if (t.checked) chosen.add(t.dataset.check);
    else chosen.delete(t.dataset.check);
    table();
  }
  if (t.name === "prepaymentMode") totals();
  if (
    (t === prepaymentInput() || t.name === "prepaymentMode") &&
    /^0+(\.0+)?$/.test(prepaymentInput().value.trim()) &&
    $("shippingTime").value === "收到预付款后3日内"
  ) {
    $("shippingTime").value = "";
  }
  if (t.id === "company") syncParties();
  if (t.id === "pdf") $("options").hidden = !t.checked;
  if (t.id === "template") {
    selectedTemplate[kind] = t.value;
    updateTemplateHint();
  }
});
document.addEventListener("keydown", (e) => {
  if (!(e.ctrlKey || e.metaKey) || modal.open || ask.open || working) return;
  if (["n", "q"].includes(e.key)) {
    e.preventDefault();
    action(e.key === "n" ? "reset" : "quit").catch(fail);
  }
});
for (const event of ["drop", "dragover"])
  window.addEventListener(event, (e) => e.preventDefault());
$("busy").oncancel = (e) => e.preventDefault();
async function init() {
  all("[data-icon]").forEach((el) =>
    el.insertAdjacentHTML("afterbegin", icon(el.dataset.icon)),
  );
  Object.keys(names).forEach((k, i) =>
    $(i < 4 ? "nav" : "config").insertAdjacentHTML(
      "beforeend",
      btn("nav", names[k], "", icons[k], k),
    ),
  );
  $("date").textContent = today.toLocaleDateString("zh-CN", {
    year: "numeric",
    month: "long",
    day: "numeric",
    weekday: "short",
  });
  $("parties").innerHTML = ["A", "B"]
    .map(
      (side) =>
        "<div>" +
        Object.entries(signature)
          .map(
            ([key, label]) =>
              "<label>" +
              (side === "A" ? "甲方" : "乙方") +
              label +
              '<input id="' +
              side +
              "_" +
              key +
              '"></label>',
          )
          .join("") +
        "</div>",
    )
    .join("");
  await api("state");
  kind = db.Defaults.kind || "合同";
  for (const k of ["pdf", "stamp", "image"])
    $(k).checked = db.Defaults[k] === "true";
  $("options").hidden = !$("pdf").checked;
  for (const k of Object.keys(kinds))
    if ("last" + k in db.Defaults)
      selectedTemplate[k] = db.Defaults["last" + k];
  reset();
}
init().catch(fail);
