package main

import (
	"bytes"
	"context"
	"github.com/pdfcpu/pdfcpu/pkg/api"
	x "github.com/xuri/excelize/v2"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func check(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func sample(t *testing.T) (string, *Store, Doc) {
	dir := t.TempDir()
	s, e := load(dir)
	check(t, e)
	check(t, s.put("Clients", "", Row{"name": "测试客户", "tax_id": "T01"}))
	check(t, s.put("Companies", "", Row{"name": "测试公司", "phone": "12345"}))
	return dir, s, Doc{
		Client: s.Clients[0]["id"], Company: s.Companies[0]["id"],
		Number: "SC-20260101-001", Kind: "合同", Date: "2026-01-01",
		Delivery: "款到14天内", DeliveryPlace: "测试地址", Transport: "公路运输", Freight: "甲方",
		Recipient: "王某", RecipientPhone: "00123", Prepayment: "10", ShippingTime: "收到预付款后3日内",
		Payment: "款到发货", Days: 30, Fee: true, Rate: "10", Minimum: "1500",
		Items: []Row{{"name": "设备", "price": "7500", "qty": "2"}, {"name": "附件", "price": "1.25", "qty": "1"}},
	}
}
func TestQuotations(t *testing.T) {
	dir, s, d := sample(t)
	kind := "报价单"
	d.Kind = kind
	ctx, e := s.context(d)
	check(t, e)
	if ctx["技术服务费"] != "1500.13" || ctx["合计"] != "16501.38" {
		t.Fatal(ctx)
	}
	for _, custom := range []bool{false, true} {
		d.Template = ""
		if custom {
			ref, e := excelReference(kind)
			check(t, e)
			b, e := ref.WriteToBuffer()
			check(t, e)
			ref.Close()
			check(t, s.addTemplate(dir, kind, kind, b.Bytes(), true))
			d.Template = s.Defaults[kind]
		}
		res, e := s.generate(dir, d, func(int) {})
		check(t, e)
		f, e := x.OpenFile(filepath.Join(dir, "output", res.Files[0]))
		check(t, e)
		defer f.Close()
		sh := f.GetSheetName(0)
		for a, want := range map[string]string{
			"B8": "测试客户", "B15": "设备", "B16": "附件", "H15": "15000", "H16": "1.25",
			"H17": "15001.25", "H18": "1500.13", "F19": "3", "H19": "16501.38",
			"C20": "壹万陆仟伍佰零壹元叁角捌分", "A21": "备注：单价均含13%增值税",
			"A22": "报价说明", "A23": "1. 本报价单有效期为30天；",
		} {
			v, e := f.GetCellValue(sh, a, x.Options{RawCellValue: true})
			check(t, e)
			if v != want {
				t.Errorf("cached value %s = %q, want %s", a, v, want)
			}
			if (a[0] == 'H' || a == "F19") && !custom {
				formula, err := f.GetCellFormula(sh, a)
				check(t, err)
				if formula == "" {
					t.Errorf("missing formula in %s", a)
				}
				v, e = f.CalcCellValue(sh, a, x.Options{RawCellValue: true})
				check(t, e)
			}
			if v != want {
				t.Errorf("%s custom=%v %s got %q want %s", kind, custom, a, v, want)
			}
		}
	}
}
func TestPDF(t *testing.T) {
	if os.Getenv("PDF_TEST") == "" {
		t.Skip("PDF_TEST=1 to test office")
	}
	dir, s, d := sample(t)
	img := image.NewRGBA(image.Rect(0, 0, 120, 120))
	for i := 0; i < 120; i++ {
		img.Set(i, i, color.RGBA{255, 0, 0, 255})
	}
	var b bytes.Buffer
	check(t, png.Encode(&b, img))
	name, e := s.seal(dir, b.Bytes())
	check(t, e)
	s.Companies[0]["seal_image"] = name
	for _, k := range []string{"合同", "报价单", "开单"} {
		d.Kind = k
		d.PDF = true
		d.Image = k == "合同"
		d.Stamp = true
		res, e := s.generate(dir, d, func(int) {})
		check(t, e)
		if len(res.Files) != 2 {
			t.Fatal(res.Message)
		}
		dims, e := api.PageDimsFile(context.Background(), filepath.Join(dir, "output", res.Files[1]))
		check(t, e)
		pages := 1
		if k == "合同" {
			pages = 2
		}
		if len(dims) != pages || dims[0].Width < 594 || dims[0].Width > 596 {
			t.Fatal(dims)
		}
	}
}
func TestQuotationFraction(t *testing.T) {
	base, s, d := sample(t)
	d.Kind = "报价单"
	d.Fee = false
	d.Items = []Row{{"name": "钢板", "model": "1.0", "material": "304", "pieces": "5", "remark": "测试备注", "qty": "0.125", "price": "1"}}
	res, e := s.generate(base, d, func(int) {})
	check(t, e)
	f, e := x.OpenFile(filepath.Join(base, "output", res.Files[0]))
	check(t, e)
	defer f.Close()
	sh := f.GetSheetName(0)
	for cell, want := range map[string]string{
		"A14": "序号", "B14": "品名", "C14": "规格", "D14": "材质", "E14": "支数", "F14": "数量(T)", "G14": "单价(元/T)", "H14": "金额", "I14": "备注",
		"D15": "304", "E15": "5支", "F15": "0.125", "G15": "1", "H15": "0.13", "I15": "测试备注",
		"A18": "合计", "F18": "0.125", "H18": "0.13", "A19": "金额（大写）", "C19": "零元壹角叁分",
		"A20": "备注：单价均含13%增值税",
	} {
		v, e := f.GetCellValue(sh, cell, x.Options{RawCellValue: true})
		check(t, e)
		if v != want {
			t.Errorf("%s=%q want %s", cell, v, want)
		}
	}
	for _, row := range []int{16, 17} {
		visible, err := f.GetRowVisible(sh, row)
		check(t, err)
		if visible {
			t.Errorf("unexpected fee breakdown at row %d", row)
		}
	}
}

func TestQuoteLongRemarks(t *testing.T) {
	dir, s, d := sample(t)
	d.Kind, d.Fee = "报价单", false
	d.Items[0]["remark"] = "按图纸切割，表面拉丝，分批打包，标注尺寸"
	d.Items[0]["qty"], d.Items[1]["qty"] = "3.125", "0.125"
	ctx, err := s.context(d)
	check(t, err)
	f, err := s.workbook(dir, d, ctx)
	check(t, err)
	defer f.Close()
	sh := f.GetSheetName(0)
	tall, err := f.GetRowHeight(sh, 15)
	check(t, err)
	normal, err := f.GetRowHeight(sh, 16)
	check(t, err)
	defaultHeight, err := f.GetRowHeight(sh, 101)
	check(t, err)
	if tall != defaultHeight || normal <= defaultHeight {
		t.Errorf("expected automatic height for long remarks only, got %v and %v", tall, normal)
	}
	for cell, want := range map[string]string{"F19": "3.25", "H19": "23437.66"} {
		got, err := f.CalcCellValue(sh, cell, x.Options{RawCellValue: true})
		check(t, err)
		if got != want {
			t.Errorf("%s=%q want %s", cell, got, want)
		}
	}
}
