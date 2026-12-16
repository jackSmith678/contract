package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	x "github.com/xuri/excelize/v2"
)

func TestSale(t *testing.T) {
	dir, s, d := sample(t)
	d = Doc{
		Kind: "开单", Client: d.Client, Company: d.Company, Number: "001562", Date: "2026-12-16",
		Fee: true, Minimum: "1500", // Switching from a quote must not add service charges.
		PartyA: Row{"contact": "王经理", "phone": "013000000001"},
		PartyB: Row{"contact": "张经理", "phone": "013000000002"},
		Items: []Row{
			{"name": "不锈钢", "model": "25*65", "material": "QT666", "pieces": "1", "qty": "1.65", "price": "10", "remark": "切割"},
			{"name": "饮料", "pieces": "2杯", "qty": "1", "price": "20.99"},
			{"name": "钢板", "pieces": "1支", "qty": "1", "price": "20"},
		},
	}
	s.Companies[0]["bank_name"], s.Companies[0]["bank_account"] = "示例银行", "00012345678901234567"
	s.Companies[0]["address"] = "工业路一号"
	result, err := s.generate(dir, d, func(int) {})
	check(t, err)
	if len(result.Files) != 1 || !strings.HasSuffix(result.Files[0], "_001562_开单.xlsx") {
		t.Fatal(result)
	}
	f, err := x.OpenFile(filepath.Join(dir, "output", result.Files[0]))
	check(t, err)
	defer f.Close()
	sh := f.GetSheetName(0)
	for cell, want := range map[string]string{
		"A2": "测试公司供货协议", "A3": "购货单位：测试客户", "E3": "NO. 001562", "A4": "开单日期：2026年12月16日",
		"A6": "品名", "H6": "备注", "A7": "不锈钢", "B7": "25*65", "C7": "QT666", "D7": "1支", "E7": "1.65", "F7": "10",
		"G7": "16.5", "H7": "切割", "D8": "2杯", "D9": "1支", "A10": "总计", "E10": "3.65", "G10": "57.49",
		"B11": "伍拾柒元肆角玖分", "B12": "", "A14": "供方代表：王经理（013000000001）", "E14": "需方代表：张经理（013000000002）",
		"A15": "地址：工业路一号", "E15": "车号：", "A16": "公司电话：12345", "A17": "银行名称：示例银行", "A18": "银行账号：00012345678901234567",
	} {
		got, err := f.GetCellValue(sh, cell, x.Options{RawCellValue: true})
		check(t, err)
		if got != want {
			t.Errorf("%s = %q, want %q", cell, got, want)
		}
	}
	terms, err := f.GetCellValue(sh, "A13")
	check(t, err)
	if !strings.Contains(terms, "此销售单即为销售合同") || strings.Count(terms, "\n") != 2 {
		t.Error(terms)
	}
	if s.Companies[0]["phone"] != "12345" || s.Clients[0]["contact"] != "" {
		t.Fatal("本单修改写入了资料库")
	}
	check(t, f.SetCellFloat(sh, "E8", 2, -1, 64))
	for cell, want := range map[string]string{"G8": "41.98", "E10": "4.65", "G10": "78.48"} {
		got, err := f.CalcCellValue(sh, cell, x.Options{RawCellValue: true})
		check(t, err)
		if got != want {
			t.Errorf("%s recalculated = %q, want %q", cell, got, want)
		}
	}
}

func TestSaleTemplate(t *testing.T) {
	dir, s, d := sample(t)
	d.Kind = "开单"
	r, err := (&App{base: dir}).action(Request{Action: "reference"})
	check(t, err)
	if !contains(r.Files, "开单模板参考.xlsx") {
		t.Fatal(r.Files)
	}
	data, err := os.ReadFile(filepath.Join(dir, "output", "开单模板参考.xlsx"))
	check(t, err)
	check(t, s.addTemplate(dir, d.Kind, "自定义", data, true))
	d.Template = s.Defaults[d.Kind]
	for _, n := range []int{1, 7} {
		d.Items = nil
		for range n {
			d.Items = append(d.Items, Row{"name": "方管", "qty": "0.125", "price": "1"})
		}
		ctx, err := s.context(d)
		check(t, err)
		f, err := s.workbook(dir, d, ctx)
		check(t, err)
		sh := f.GetSheetName(0)
		got, err := f.CalcCellValue(sh, axis(7, 7+n), x.Options{RawCellValue: true})
		check(t, err)
		if want := fmt.Sprintf("0.%02d", 13*n); got != want {
			t.Errorf("total %s, want %s", got, want)
		}
		for cell, want := range map[string]string{axis(1, 6+n): "方管", axis(1, 7+n): "总计", axis(2, 8+n): ctx["金额大写"], axis(1, 11+n): "供方代表：12345"} {
			got, err = f.GetCellValue(sh, cell)
			check(t, err)
			if got != want {
				t.Errorf("%s = %q, want %q", cell, got, want)
			}
		}
		check(t, f.Close())
	}
}

func TestSaleLongText(t *testing.T) {
	dir, s, d := sample(t)
	d.Kind, d.Vehicle, d.InvoicePhone = "开单", "车号001", "0999"
	d.SaleRemark = strings.Repeat("请逐件核对。", 10)
	d.PartyA = Row{"address": strings.Repeat("长地址", 12), "company_phone": "010-123 010-456"}
	d.Items[0]["remark"] = "按图纸切割，表面拉丝，分批打包，标注尺寸"
	ctx, err := s.context(d)
	check(t, err)
	f, err := s.workbook(dir, d, ctx)
	check(t, err)
	defer f.Close()
	sh := f.GetSheetName(0)
	for _, row := range []int{7, 11, 14} {
		height, err := f.GetRowHeight(sh, row)
		check(t, err)
		if height <= 22 {
			t.Errorf("row %d clips wrapped text with height %v", row, height)
		}
	}
	height, err := f.GetRowHeight(sh, 8)
	check(t, err)
	if height != 22 {
		t.Errorf("short item height = %v, want 22", height)
	}
	for cell, want := range map[string]string{
		"B11": d.SaleRemark, "E14": "车号：车号001", "A15": "公司电话：010-123 010-456  开票:0999",
	} {
		got, err := f.GetCellValue(sh, cell)
		check(t, err)
		if got != want {
			t.Errorf("%s = %q, want %q", cell, got, want)
		}
	}
}

func TestSaleRejectsQuoteLayout(t *testing.T) {
	dir, s, _ := sample(t)
	data, err := forms.ReadFile("forms/报价单模板参考.xlsx")
	check(t, err)
	if err := s.addTemplate(dir, "开单", "误选报价单", data, true); err == nil || len(s.Templates) != 0 {
		t.Fatal("accepted a quote as a sales template")
	}
}
