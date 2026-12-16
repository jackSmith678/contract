package main

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func contractText(t *testing.T, path string) string {
	t.Helper()
	if filepath.Ext(path) != ".docx" {
		t.Fatal(path)
	}
	z, e := zip.OpenReader(path)
	check(t, e)
	defer z.Close()
	f, e := z.Open("word/document.xml")
	check(t, e)
	defer f.Close()
	dec := xml.NewDecoder(f)
	var text strings.Builder
	for {
		tok, e := dec.Token()
		if e == io.EOF {
			break
		}
		check(t, e)
		switch v := tok.(type) {
		case xml.CharData:
			text.Write(v)
		case xml.EndElement:
			if v.Name.Local == "tc" {
				text.WriteString("|")
			}
			if v.Name.Local == "tr" {
				text.WriteString("\n")
			}
		}
	}
	return text.String()
}

func TestWordContract(t *testing.T) {
	base, s, d := sample(t)
	d.Items = []Row{
		{"name": "304不锈钢角铁", "model": "50*50*4", "material": "Q23B", "pieces": "5", "remark": "按图切割", "qty": "3.25", "price": "1205.4"},
		{"name": "甲<&>乙", "model": "50*50*3", "material": "Q96B", "pieces": "1支", "remark": "/", "qty": "1.65", "price": "2046"},
	}
	d.PartyA = Row{"contact": "张经理", "bank_name": "甲行", "bank_account": "000123", "tax_id": "税甲", "phone": "010-1234"}
	d.PartyB = Row{"contact": "李经理", "bank_name": "乙行", "bank_account": "009876", "phone": "020-5678"}
	d.Delivery = "2026年12月15日"
	d.DeliveryPlace = "仓库A&B区"
	d.Transport = "铁路运输"
	d.Freight = "乙方"
	d.Recipient = "收货人王某"
	d.RecipientPhone = "010-567890"
	d.Prepayment = "12.50"
	d.ShippingTime = "收到预付款后5日内"
	for _, custom := range []bool{false, true} {
		if custom {
			data, e := forms.ReadFile("forms/合同模板参考.docx")
			check(t, e)
			check(t, s.addTemplate(base, "合同", "自定义", data, true))
			d.Template = s.Defaults["合同"]
		}
		res, e := s.generate(base, d, func(int) {})
		check(t, e)
		if len(res.Files) != 1 {
			t.Fatal(res)
		}
		text := contractText(t, filepath.Join(base, "output", res.Files[0]))
		for _, want := range []string{"物资购销合同", "合同编号：" + d.Number + "甲方（供方）：测试公司乙方（需方）：测试客户",
			"序号|品名|规格|材质|支数|数量(T)|单价(元/T)|金额|备注|", "1|304不锈钢角铁|50*50*4|Q23B|5支|3.25|1205.40|3917.55|按图切割|",
			"2|甲<&>乙|50*50*3|Q96B|1支|1.65|2046.00|3375.90|/|", "合计||4.9||7293.45||", "柒仟贰佰玖拾叁元肆角伍分（¥：7293.45）",
			d.Delivery, d.DeliveryPlace, d.Transport, "运输费用由 乙方 承担", d.Recipient + "（" + d.RecipientPhone + "）", "12.5%", d.ShippingTime,
			"委托代理人：张经理|委托代理人：李经理", "开户银行：甲行|开户银行：乙行", "账号：000123|账号：009876", "税号：税甲|税号：T01", "电话：010-1234|电话：020-5678", "九、其他约定事项"} {
			if !strings.Contains(text, want) {
				t.Errorf("missing %q in %s", want, text)
				break
			}
		}
		if strings.Contains(text, "{{") || strings.Contains(text, "张三公司") || s.Companies[0]["phone"] != "12345" {
			t.Fatal("sample data or party override leaked")
		}
	}
	if err := s.addTemplate(base, "合同", "无效", bytes.Repeat([]byte("x"), 32), false); err == nil {
		t.Fatal("invalid document accepted")
	}
}

func TestDecimalQuantity(t *testing.T) {
	_, s, d := sample(t)
	for _, r := range d.Items {
		r["qty"] = "0.125"
		r["price"] = "1.00"
		r["amount"] = "888"
	}
	d.Fee = false
	ctx, e := s.context(d)
	check(t, e)
	if d.Items[0]["amount"] != "0.13" || ctx["合计金额"] != "0.26" || ctx["数量合计"] != "0.25" {
		t.Fatal(ctx)
	}
	for _, v := range []string{"0", "-1", "1e3", "NaN", "10000000", "0.000000001", ""} {
		d.Items[0]["qty"] = v
		if _, e := s.context(d); e == nil {
			t.Errorf("accepted %q", v)
		}
	}
	for _, v := range []string{"-1", "101", "10.001"} {
		d.Items[0]["qty"] = "1"
		d.Prepayment = v
		if _, e := s.context(d); e == nil {
			t.Errorf("accepted prepayment %q", v)
		}
	}
}

func TestUpperRMB(t *testing.T) {
	for input, want := range map[string]string{
		"0.00": "零元整", "0.01": "零元壹分", "10.00": "壹拾元整", "110.05": "壹佰壹拾元零伍分",
		"10001.30": "壹万零壹元叁角", "100000001.00": "壹亿零壹元整", "100100100.01": "壹亿零壹拾万零壹佰元零壹分",
		"1000000000000.00": "壹万亿元整",
	} {
		if got := upperRMB(input); got != want {
			t.Errorf("%s got %s want %s", input, got, want)
		}
	}
}

func TestReferences(t *testing.T) {
	a := &App{base: t.TempDir()}
	r, e := a.action(Request{Action: "reference"})
	check(t, e)
	if len(r.Files) != 3 || r.Files[0] != "合同模板参考.docx" || r.Files[1] != "报价单模板参考.xlsx" || r.Files[2] != "开单模板参考.xlsx" {
		t.Fatal(r)
	}
	data, e := os.ReadFile(filepath.Join(a.base, "output", r.Files[0]))
	check(t, e)
	r, e = a.action(Request{Action: "template", Name: "A", Kind: "合同", Data: data, Default: true})
	check(t, e)
	id := r.State.Defaults["合同"]
	_, e = a.action(Request{Action: "removeTemplate", Revision: r.State.Revision, ID: id})
	check(t, e)
	if _, e = os.Stat(filepath.Join(a.base, "templates", id+".docx")); !os.IsNotExist(e) {
		t.Fatal("template still exists")
	}
}

func TestWordSplitFields(t *testing.T) {
	// Editing a placeholder in Word can split its text across multiple runs.
	src := []byte(`<w:document xmlns:w="` + wordNS + `"><w:body>
<w:p><w:r><w:t>编号 {{合</w:t></w:r><w:r><w:t>同编号}} {{甲方}}</w:t></w:r></w:p>
<w:tbl><w:tr><w:tc><w:p><w:r><w:t>{{</w:t></w:r><w:r><w:t>品名}}</w:t></w:r></w:p></w:tc></w:tr></w:tbl>
</w:body></w:document>`)
	data, e := renderWordXML(src, Row{"合同编号": "A&B", "甲方": "甲公司"}, []Row{{"name": "<板材>"}, {"name": "{{原样}}"}})
	check(t, e)
	for _, want := range []string{"编号 A&amp;B", " 甲公司", "&lt;板材&gt;", "{{原样}}"} {
		if !bytes.Contains(data, []byte(want)) {
			t.Fatalf("missing %q in %s", want, data)
		}
	}
	if bytes.Count(data, []byte("<w:tr>")) != 2 {
		t.Fatal(string(data))
	}
}

func TestPrepaymentModes(t *testing.T) {
	base, s, d := sample(t)
	d.Items = []Row{{"name": "钢板", "qty": "1.25", "price": "100.04"}} // 125.05
	for _, tc := range []struct{ mode, input, amount, term string }{
		{"", "10", "12.51", "合同总金额的10%"},
		{"percent", "12.50", "15.63", "合同总金额的12.5%"},
		{"fixed", "100.5", "100.50", "人民币 100.50 元"},
		{"fixed", "125.05", "125.05", "人民币 125.05 元"},
		{"fixed", "0", "0.00", "人民币 0.00 元"},
	} {
		d.PrepaymentMode, d.Prepayment = tc.mode, tc.input
		ctx, e := s.context(d)
		check(t, e)
		if ctx["预付款金额"] != tc.amount || ctx["合计金额"] != "125.05" {
			t.Fatalf("%+v: %v", tc, ctx)
		}
		res, e := s.generate(base, d, func(int) {})
		check(t, e)
		body := contractText(t, filepath.Join(base, "output", res.Files[0]))
		if !strings.Contains(body, "支付 "+tc.term+" 作为预付款") || strings.Contains(body, "{{") {
			t.Fatalf("%+v: %s", tc, body)
		}
	}
	d.PrepaymentMode = "fixed"
	for _, v := range []string{"", "-0.01", "125.06", "12.345", "NaN", "1e2", "30%"} {
		d.Prepayment = v
		if _, e := s.context(d); e == nil {
			t.Errorf("accepted fixed %q", v)
		}
	}
	d.PrepaymentMode, d.Prepayment = "other", "10"
	if _, e := s.context(d); e == nil {
		t.Error("accepted unknown prepayment mode")
	}
}

func TestFixedPaymentLegacyTemplate(t *testing.T) {
	_, s, d := sample(t)
	d.PrepaymentMode, d.Prepayment = "fixed", "1500"
	ctx, e := s.context(d)
	check(t, e)
	src := []byte(`<w:document xmlns:w="` + wordNS + `"><w:body>
<w:p><w:r><w:t>应支付合同总金额的 </w:t></w:r><w:r><w:t>{{预付</w:t></w:r><w:r><w:t>款}} </w:t></w:r><w:r><w:t>% 作为预付款</w:t></w:r></w:p>
<w:tbl><w:tr><w:tc><w:p><w:r><w:t>{{品名}}</w:t></w:r></w:p></w:tc></w:tr></w:tbl>
</w:body></w:document>`)
	body, e := renderWordXML(src, ctx, d.Items)
	check(t, e)
	if !bytes.Contains(body, []byte("人民币 1500.00 元")) || bytes.Contains(body, []byte("%")) || bytes.Contains(body, []byte("合同总金额的")) {
		t.Fatalf("%s", body)
	}
	unsafe := bytes.Replace(src, []byte("合同总金额的"), []byte("货款的"), 1)
	if _, e = renderWordXML(unsafe, ctx, d.Items); e == nil {
		t.Error("ambiguous legacy percentage should not receive fixed amount")
	}
}
