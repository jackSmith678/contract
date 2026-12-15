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
	if len(s.Clients) == 0 || len(s.Companies) == 0 || len(s.Products) == 0 || len(s.Templates) == 0 {
		t.Fatal("missing records", msg)
	}
	check(t, s.save(base))
	s, e = load(base)
	check(t, e)
	_, _, d := sample(t)
	d.Company = s.Companies[0]["id"]
	d.Client = s.Clients[0]["id"]
	d.Template = s.Templates[0].ID
	result, e := s.generate(base, d, func(int) {})
	check(t, e)
	f, e := x.OpenFile(filepath.Join(base, "output", result.Files[0]))
	check(t, e)
	defer f.Close()
	sh := f.GetSheetName(0)
	for pos, want := range map[string]string{"B8": s.Clients[0]["name"], "B9": s.Companies[0]["name"], "B16": "附件", "A39": "甲方（盖章）：" + s.Clients[0]["name"]} {
		v, e := f.GetCellValue(sh, pos)
		check(t, e)
		if v != want {
			t.Fatalf("legacy mismatch %s", pos)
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
	if s.Prices[key("测试甲方", d.Items[0])]["price"] != "7500.00" || s.Prices[key("另一家", d.Items[0])] != nil {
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
	r := parse("公司名称：测试甲方\n开户银行：测试银行\n账号：001234567890123456\n联系人 李先生\n电话:13800000000\n税号：913000000000000000")
	if r["bank_name"] != "测试银行" || r["phone"] != "13800000000" || r["contact"] != "李先生" || r["tax_id"] != "913000000000000000" || r["bank_account"] != "001234567890123456" {
		t.Fatal(r)
	}
}
func TestHeaderTemplateAndTokens(t *testing.T) {
	_, s, d := sample(t)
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
		for pos, want := range map[string]string{"A1": "客户 测试甲方", "B4": "附件", "F4": "1.25", "A5": "合计 16501.38"} {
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
