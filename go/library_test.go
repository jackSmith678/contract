package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	x "github.com/xuri/excelize/v2"
)

func TestLegacyMigration(t *testing.T) {
	if os.Getenv("LEGACY_TEST") == "" {
		t.Skip("LEGACY_TEST=1 to test with the original adjacent project")
	}
	base := t.TempDir()
	s, e := load(base)
	check(t, e)
	msg, e := s.migrate(base, "..")
	check(t, e)
	if len(s.Clients) == 0 || len(s.Companies) == 0 || len(s.Products) == 0 {
		t.Fatal("missing records", msg)
	}
	check(t, s.save(base))
	s, e = load(base)
	check(t, e)
	_, _, d := sample(t)
	d.Company = s.Companies[0]["id"]
	d.Client = s.Clients[0]["id"]
	result, e := s.generate(base, d, func(int) {})
	check(t, e)
	text := contractText(t, filepath.Join(base, "output", result.Files[0]))
	for _, want := range []string{"甲方（供方）：" + s.Companies[0]["name"], "乙方（需方）：" + s.Clients[0]["name"], "附件"} {
		if !strings.Contains(text, want) {
			t.Fatal("legacy mismatch", want)
		}
	}
}
func TestRoundTrip(t *testing.T) {
	base, s, _ := sample(t)
	check(t, s.put("Products", "", Row{"name": "光学仪器", "price": "123.5", "model": "G1", "unit": "台"}))
	s.index()
	if !strings.Contains(s.Products[0]["search"], "gxyq") {
		t.Fatal("pinyin")
	}
	dest, e := load(t.TempDir())
	check(t, e)
	for _, g := range []string{"Clients", "Products", "Companies"} {
		file, e := s.export(base, g)
		check(t, e)
		data, e := os.ReadFile(filepath.Join(base, "output", file))
		check(t, e)
		_, e = dest.importRows(g, data)
		check(t, e)
		if len(*dest.rows(g)) != 1 {
			t.Fatal(g)
		}
		if _, e = dest.importRows(g, data); e == nil {
			t.Fatal("duplicate")
		}
	}
	if dest.Products[0]["price"] != "123.50" || dest.Clients[0]["tax_id"] != "T01" {
		t.Fatal("round-trip")
	}
}
func TestPriceHistory(t *testing.T) {
	base, s, d := sample(t)
	_, e := s.context(d)
	check(t, e)
	s.record(d)
	check(t, s.save(base))
	s, e = load(base)
	check(t, e)
	if s.Prices[key("测试客户", d.Items[0])]["price"] != "7500.00" || s.Prices[key("另一家", d.Items[0])] != nil {
		t.Fatal("customer price")
	}
}
func TestPublishNeverOverwrites(t *testing.T) {
	base := t.TempDir()
	_, e := load(base)
	check(t, e)
	for _, name := range []string{"test", "test_2", "test_3"} {
		f, e := publish(base, "test", ".xlsx", []byte(name))
		check(t, e)
		if f != name+".xlsx" {
			t.Fatal(f)
		}
	}
	b, e := os.ReadFile(filepath.Join(base, "output", "test.xlsx"))
	check(t, e)
	if string(b) != "test" {
		t.Fatal("overwritten")
	}
}
func TestParse(t *testing.T) {
	r := parse("公司名称：测试客户\n开户银行：测试银行\n账号：001234567890123456\n联系人 李先生\n电话:13800000000\n税号：913000000000000000")
	if r["bank_name"] != "测试银行" || r["phone"] != "13800000000" || r["contact"] != "李先生" || r["tax_id"] != "913000000000000000" || r["bank_account"] != "001234567890123456" {
		t.Fatal(r)
	}
}
func TestHeaderTemplateAndTokens(t *testing.T) {
	_, s, d := sample(t)
	d.Kind = "报价单"
	ctx, e := s.context(d)
	check(t, e)
	for _, marked := range []bool{false, true} {
		f := x.NewFile()
		sh := f.GetSheetName(0)
		check(t, f.SetCellStr(sh, "A1", "客户 {{ 甲方名称 }}"))
		check(t, f.SetSheetRow(sh, "A2", &[]string{"序号", "产品名称", "型号", "数量", "单价", "金额"}))
		if marked {
			check(t, f.SetSheetRow(sh, "A3", &[]string{"{{INDEX}}", "{{NAME}}", "{{MODEL}}", "{{QTY}}", "{{PRICE}}", "{{AMOUNT}}", "{{ITEMS_START}}"}))
		} else {
			check(t, f.SetCellStr(sh, "A3", "示例"))
		}
		check(t, f.SetCellStr(sh, "A4", "合计 {{总计}}"))
		check(t, fill(f, d, ctx, false))
		for pos, want := range map[string]string{"A1": "客户 测试客户", "B4": "附件", "F4": "1.25", "A5": "合计 16501.38"} {
			v, e := f.GetCellValue(sh, pos)
			check(t, e)
			if v != want {
				t.Fatalf("%s: %q", pos, v)
			}
		}
		f.Close()
	}
}
func TestInvalidItems(t *testing.T) {
	_, s, d := sample(t)
	for _, v := range []string{"0", "-1", "1.001", "NaN", "inf", ""} {
		d.Items[0]["price"] = v
		if _, e := s.context(d); e == nil {
			t.Fatal(v)
		}
	}
}

func TestMaterialAndProductDefaults(t *testing.T) {
	base, s, d := sample(t)
	for _, material := range []string{"304", "316"} {
		check(t, s.put("Products", "", Row{"name": "板材", "model": "S", "material": material, "pieces": "5 支", "remark": "含税", "qty": "3.125", "price": "1.00", "amount": "999"}))
	}
	d.Items = s.Products
	d.Items[1]["price"] = "2"
	_, e := s.context(d)
	check(t, e)
	s.record(d)
	for i, want := range []string{"1.00", "2.00"} {
		if s.Prices[key(s.Clients[0]["name"], s.Products[i])]["price"] != want {
			t.Fatal("price mixed between materials")
		}
	}
	filename, e := s.export(base, "Products")
	check(t, e)
	data, e := os.ReadFile(filepath.Join(base, "output", filename))
	check(t, e)
	dest, e := load(t.TempDir())
	check(t, e)
	_, e = dest.importRows("Products", data)
	check(t, e)
	r := dest.Products[0]
	if len(dest.Products) != 2 || r["pieces"] != "5" || r["qty"] != "3.125" || r["material"] != "304" || r["remark"] != "含税" || r["amount"] != "3.13" {
		t.Fatal(dest.Products)
	}
}

func TestPieceCount(t *testing.T) {
	_, s, d := sample(t)
	item := d.Items[0]
	for _, input := range []string{"0", "-2", "1.5", "支", "5支支"} {
		item["pieces"] = input
		if _, err := s.context(d); err == nil {
			t.Errorf("accepted invalid piece count %q", input)
		}
	}
	for input, want := range map[string]string{"": "", "  ": "", "5": "5支", "005 支": "5支"} {
		item["pieces"] = input
		ctx, err := s.context(d)
		check(t, err)
		if itemText(item, "pieces") != want || ctx["数量合计"] != "3" || ctx["合计金额"] != "15001.25" {
			t.Fatalf("pieces=%q, item=%v, totals=%v", input, item, ctx)
		}
	}
}

func TestImportPreviousProductColumns(t *testing.T) {
	_, s, _ := sample(t)
	f := x.NewFile()
	defer f.Close()
	sh := f.GetSheetName(0)
	check(t, f.SetSheetRow(sh, "A1", &[]string{"品名*", "规格", "材质", "备注", "数量", "单价*", "金额"}))
	check(t, f.SetSheetRow(sh, "A2", &[]string{"角铁", "50×50×4", "304", "5 支", "3.25", "1205.4", "3917.55"}))
	data, err := f.WriteToBuffer()
	check(t, err)
	_, err = s.importRows("Products", data.Bytes())
	check(t, err)
	item := s.Products[0]
	if item["pieces"] != "" || item["remark"] != "5 支" || item["qty"] != "3.25" || item["amount"] != "3917.55" {
		t.Fatal(item)
	}
}

func TestLoadOldStore(t *testing.T) {
	base, s, _ := sample(t)
	s.Products = []Row{{"name": "圆管", "model": "A1", "unit": "吨", "price": "12.30", "id": "old"}}
	s.Templates = []Template{{ID: "legacy", Name: "旧表", Kind: "合同"}}
	s.Defaults["合同"], s.Defaults["last合同"] = "legacy", "legacy"
	check(t, s.save(base))
	s, e := load(base)
	check(t, e)
	r := s.Products[0]
	if r["qty"] != "1" || r["amount"] != "12.30" || r["material"] != "" || r["unit"] != "吨" || s.Templates[0].Ext != ".xlsx" || s.Defaults["合同"] != "" || s.Defaults["last合同"] != "" {
		t.Fatal(s)
	}
	check(t, s.put("Products", "old", Row{"name": "圆管", "model": "A1", "price": "12.30", "material": "碳钢", "qty": "0.5"}))
	if s.Products[0]["unit"] != "吨" || s.Products[0]["amount"] != "6.15" {
		t.Fatal(s.Products)
	}
}
