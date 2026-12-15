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
	check(t, s.put("Clients", "", Row{"name": "测试甲方", "tax_id": "T01"}))
	check(t, s.put("Companies", "", Row{"name": "测试乙方", "phone": "12345"}))
	return dir, s, Doc{Client: s.Clients[0]["id"], Company: s.Companies[0]["id"], Number: "SC-20260101-001", Kind: "合同", Date: "2026-01-01", Payment: "款到发货", Days: 30, Fee: true, Rate: "10", Minimum: "1500", Items: []Row{{"name": "设备", "price": "7500", "qty": "2"}, {"name": "附件", "price": "1.25", "qty": "1"}}}
}
func TestDocuments(t *testing.T) {
	dir, s, d := sample(t)
	for _, kind := range []string{"合同", "报价单"} {
		d.Kind = kind
		ctx, e := s.context(d)
		check(t, e)
		if ctx["技术服务费"] != "1500.13" || ctx["合计"] != "16501.38" {
			t.Fatal(ctx)
		}
		for _, custom := range []bool{false, true} {
			d.Template = ""
			if custom {
				ref, e := reference(kind)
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
			for a, want := range map[string]string{"B8": "测试甲方", "B15": "设备", "B16": "附件", "G15": "15000", "G16": "1.25", "G18": "1500.13", "G19": "16501.38"} {
				v, e := f.GetCellValue(sh, a, x.Options{RawCellValue: true})
				check(t, e)
				if v != want {
					t.Errorf("cached value %s = %q, want %s", a, v, want)
				}
				if a[0] == 'G' && !custom {
					v, e = f.CalcCellValue(sh, a, x.Options{RawCellValue: true})
					check(t, e)
				}
				if v != want {
					t.Errorf("%s custom=%v %s got %q want %s", kind, custom, a, v, want)
				}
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
	for _, k := range []string{"合同", "报价单"} {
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
		if len(dims) != 1 || dims[0].Width < 594 || dims[0].Width > 596 {
			t.Fatal(dims)
		}
	}
}
