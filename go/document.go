package main

import (
	"bytes"
	"crypto/rand"
	"embed"
	"errors"
	"fmt"
	"math/big"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	x "github.com/xuri/excelize/v2"
)

//go:embed forms/*
var forms embed.FS
var itemLabels = [][]string{
	{"序号", "编号", "NO", "NO.", "INDEX"}, {"商品名称", "品名", "产品名称", "名称", "NAME"},
	{"规格型号", "型号", "规格", "MODEL"}, {"单位", "计量单位", "UNIT"}, {"数量", "QTY"},
	{"单价", "单价(元)", "价格", "单价（元）", "UNIT PRICE", "PRICE"}, {"金额", "金额(元)", "TOTAL", "AMOUNT"}, {"备注", "REMARK", "REMARKS"},
}
var itemFields = []string{"index", "name", "model", "unit", "qty", "price", "amount", "remark"}
var tokenRE = regexp.MustCompile(`\{\{\s*([^{}]+?)\s*\}\}`)

func kindOK(k string) bool     { return k == "合同" || k == "报价单" }
func axis(col, row int) string { a, _ := x.CoordinatesToCellName(col, row); return a }
func (s *Store) context(d Doc) (Row, error) {
	a, b := find(s.Clients, d.Client), find(s.Companies, d.Company)
	if a == nil || b == nil || len(d.Items) == 0 {
		return nil, errors.New("请选择客户、公司并添加商品")
	}
	if !kindOK(d.Kind) || strings.TrimSpace(d.Number) == "" {
		return nil, errors.New("请填写单据编号")
	}
	date, e := time.Parse("2006-01-02", d.Date)
	if e != nil {
		return nil, errors.New("签订日期无效")
	}
	if d.Kind == "报价单" && (d.Days < 1 || d.Days > 90) {
		return nil, errors.New("报价有效期应在 1 到 90 天之间")
	}
	subtotal, fee := decimal.Zero, decimal.Zero
	for i, r := range d.Items {
		price, e := money(r["price"])
		if e != nil {
			return nil, e
		}
		if !price.IsPositive() {
			return nil, errors.New("商品单价必须大于零")
		}
		q, e := strconv.Atoi(r["qty"])
		if e != nil || q <= 0 || q > 9999999 || strings.TrimSpace(r["name"]) == "" {
			return nil, fmt.Errorf("第 %d 行请填写商品名称、正整数数量", i+1)
		}
		amount := price.Mul(decimal.NewFromInt(int64(q)))
		r["price"] = price.StringFixed(2)
		r["amount"] = amount.StringFixed(2)
		r["index"] = strconv.Itoa(i + 1)
		subtotal = subtotal.Add(amount)
	}
	if d.Fee {
		rate, e := money(d.Rate)
		if e != nil || rate.GreaterThan(decimal.NewFromInt(100)) {
			return nil, errors.New("费率应为 0 到 100 之间的数值")
		}
		min, e := money(d.Minimum)
		if e != nil {
			return nil, e
		}
		fee = decimal.Max(min, subtotal.Mul(rate).Shift(-2).Round(2))
	}
	total := subtotal.Add(fee)
	if total.GreaterThanOrEqual(decimal.NewFromInt(10000000000000)) {
		return nil, errors.New("合计超过 Excel 精度限制")
	}
	n, e := rand.Int(rand.Reader, big.NewInt(900))
	if e != nil {
		return nil, e
	}
	full := d.Number + strconv.Itoa(100+int(n.Int64()))
	if d.Delivery == "" {
		d.Delivery = "款到14天内"
	}
	ctx := Row{"文档类型": d.Kind, "合同编号": d.Number, "合同编号完整": full, "报价单编号": "BJ" + strings.TrimPrefix(strings.TrimPrefix(full, "SC"), "BJ"),
		"签订日期": date.Format("2006年01月02日"), "交货时间": d.Delivery, "交货条款": "三、交货时间：" + d.Delivery + "。",
		"付款方式": d.Payment, "报价有效期": strconv.Itoa(d.Days), "合同总金额": subtotal.StringFixed(2), "技术服务费": fee.StringFixed(2),
		"合计": total.StringFixed(2), "总计": total.StringFixed(2), "合计金额": total.StringFixed(2)}
	for i, f := range parties {
		suffix := strings.TrimPrefix(partyHeaders[i], "公司")
		ctx["甲方"+suffix] = a[f]
		ctx["乙方"+suffix] = b[f]
	}
	return ctx, nil
}

// Turn the original formatted samples into editable, reusable templates.
func reference(kind string) (*x.File, error) {
	data, e := forms.ReadFile("forms/" + kind + "模板参考.xlsx")
	if e != nil {
		return nil, e
	}
	f, e := x.OpenReader(bytes.NewReader(data))
	if e != nil {
		return nil, e
	}
	return prepareReference(f, kind)
}
func prepareReference(f *x.File, kind string) (*x.File, error) {
	var e error
	sheet := f.GetSheetName(0)
	cells := Row{"G16": "{{合同总金额}}", "G17": "{{技术服务费}}", "G18": "{{合计金额}}"}
	for i, l := range itemLabels {
		cells[axis(i+1, 15)] = "{{" + l[0] + "}}"
	}
	if kind == "合同" {
		cells["F6"] = "合同编号：{{合同编号完整}}"
		cells["B8"] = "{{甲方名称}}"
		cells["B9"] = "{{乙方名称}}"
		cells["A21"] = "二、付款方式：{{付款方式}}"
		cells["A22"] = "{{交货条款}}"
		for col, p := range map[string]string{"A": "甲方", "E": "乙方"} {
			for i, label := range []string{p + "（盖章）：", "税号：", "开户行：", "账号：", "地址：", "电话：", "日期："} {
				field := p + []string{"名称", "税号", "开户银行", "银行账号", "地址", "电话", ""}[i]
				if i == 6 {
					field = "签订日期"
				}
				cells[col+strconv.Itoa(i+38)] = label + "{{" + field + "}}"
			}
		}
	} else {
		cells["B4"] = "{{乙方名称}}"
		cells["F4"] = "{{报价单编号}}"
		cells["B5"] = "{{乙方地址}}"
		cells["F5"] = "{{签订日期}}"
		cells["B6"] = "{{乙方电话}}"
		cells["B8"] = "{{甲方名称}}"
		cells["B9"] = "{{甲方电话}}"
		cells["A20"] = "1. 本报价单有效期为{{报价有效期}}天；"
		cells["A21"] = "2. 付款方式：{{付款方式}}；"
		cells["A22"] = "3. 交货时间：{{交货时间}}；"
		cells["A27"] = "© {{乙方名称}} - 专业服务，值得信赖"
		cells["F26"] = "报价方签章处"
	}
	for a, v := range cells {
		if e = f.SetCellStr(sheet, a, v); e != nil {
			f.Close()
			return nil, e
		}
	}
	return f, nil
}
func itemKey(v string) string {
	v = strings.ToUpper(strings.TrimSpace(v))
	for i, names := range itemLabels {
		if contains(names, v) {
			return itemFields[i]
		}
	}
	return ""
}
func detail(rows [][]string) (int, map[int]string) {
	best, score, header := 0, 0, 0
	var columns map[int]string
	for i, row := range rows {
		count := 0
		cols := map[int]string{}
		for j, v := range row {
			if k := itemKey(v); k != "" {
				cols[j+1] = k
			}
			for _, m := range tokenRE.FindAllStringSubmatch(v, -1) {
				if m[1] == "ITEMS" || m[1] == "ITEMS_START" {
					return i + 1, nil
				}
				if itemKey(m[1]) != "" {
					count++
				}
			}
		}
		if count > score {
			best = i + 1
			score = count
		}
		if header == 0 && len(cols) >= 4 {
			for _, v := range cols {
				if v == "name" || v == "model" {
					columns = cols
					header = i + 2
				}
			}
		}
	}
	if best != 0 {
		return best, nil
	}
	return header, columns
}
func replace(f *x.File, sh, cell, v string, ctx Row, item Row) error {
	if !strings.Contains(v, "{{") {
		return nil
	}
	numeric := false
	value := tokenRE.ReplaceAllStringFunc(v, func(m string) string {
		k := tokenRE.FindStringSubmatch(m)[1]
		if k == "ITEMS" || k == "ITEMS_START" {
			return ""
		}
		if field := itemKey(k); field != "" && item != nil {
			numeric = m == v && contains([]string{"qty", "price", "amount", "index"}, field)
			return item[field]
		}
		if val, ok := ctx[k]; ok {
			numeric = m == v && contains([]string{"合计金额", "合同总金额", "总计", "合计", "技术服务费", "报价有效期"}, k)
			return val
		}
		return m
	})
	if numeric {
		n, e := strconv.ParseFloat(value, 64)
		if e != nil {
			return e
		}
		return f.SetCellFloat(sh, cell, n, -1, 64)
	}
	return f.SetCellStr(sh, cell, value)
}
func fill(f *x.File, d Doc, ctx Row, builtin bool) error {
	expanded := false
	for _, sh := range f.GetSheetList() {
		rows, e := f.GetRows(sh)
		if e != nil {
			return e
		}
		start, cols := detail(rows)
		extra := 0
		if start > 0 {
			expanded = true
			extra = len(d.Items) - 1
			for i := 0; i < extra; i++ {
				if e = f.DuplicateRowTo(sh, start, start+1); e != nil {
					return e
				}
			}
			for i, r := range d.Items {
				for c, k := range cols {
					if e = replace(f, sh, axis(c, start+i), "{{"+itemLabels[indexOf(itemFields, k)][0]+"}}", ctx, r); e != nil {
						return e
					}
				}

			}
		}
		for i, row := range rows {
			pos, count := i+1, 1
			if start > 0 && pos > start {
				pos += extra
			} else if pos == start {
				count += extra
			}
			for j, v := range row {
				if !strings.Contains(v, "{{") {
					continue
				}
				for n := 0; n < count; n++ {
					var r Row
					if i+1 == start {
						r = d.Items[n]
					}
					if e = replace(f, sh, axis(j+1, pos+n), v, ctx, r); e != nil {
						return e
					}
				}
			}
		}
		if builtin {
			// SetCellFormula keeps the previous cell value as its cache. Install
			// formulas only after replacing every numeric placeholder, so readers
			// that skip recalculation see amounts instead of shared string indices.
			for i := range d.Items {
				y := strconv.Itoa(start + i)
				if e = f.SetCellFormula(sh, "G"+y, "ROUND(E"+y+"*F"+y+",2)"); e != nil {
					return e
				}
			}
			last := 14 + len(d.Items)
			fee := "0"
			if d.Fee {
				fee = fmt.Sprintf("MAX(ROUND(G%d*%s/100,2),%s)", last+1, d.Rate, d.Minimum)
			}
			for i, formula := range []string{fmt.Sprintf("ROUND(SUM(G15:G%d),2)", last), fee, fmt.Sprintf("ROUND(G%d+G%d,2)", last+1, last+2)} {
				if e = f.SetCellFormula(sh, axis(7, last+1+i), formula); e != nil {
					return e
				}
			}
			one := 1
			if e = f.SetPageLayout(sh, &x.PageLayoutOptions{FitToWidth: &one, FitToHeight: &one}); e != nil {
				return e
			}
		}
	}
	if !expanded {
		return errors.New("模板中没有找到商品占位符或表头，请参照内置模板")
	}
	return nil
}
func indexOf(a []string, k string) int {
	for i, v := range a {
		if v == k {
			return i
		}
	}
	return -1
}
func (s *Store) workbook(base string, d Doc, ctx Row) (*x.File, error) {
	var f *x.File
	var e error
	if d.Template == "" {
		f, e = reference(d.Kind)
	} else {
		for _, t := range s.Templates {
			if t.ID == d.Template && t.Kind == d.Kind {
				f, e = x.OpenFile(filepath.Join(base, "templates", t.ID+".xlsx"))
				break
			}
		}
	}
	if e != nil {
		return nil, e
	}
	if f == nil {
		return nil, errors.New("模板不存在")
	}
	// Older exports contain literal sample values instead of placeholders.
	builtin := d.Template == ""
	if !builtin && len(f.GetSheetList()) == 1 {
		sh := f.GetSheetName(0)
		read := func(a string) string { v, _ := f.GetCellValue(sh, a); return v }
		if read("B15") == "示例商品" && read("B8") == "示例甲方公司" && read("A16") == "设备小计" {
			if d.Kind == "合同" && read("B9") != "示例乙方公司" || d.Kind == "报价单" && read("B4") != "示例乙方公司" {
				f.Close()
				return nil, errors.New("参考模板类型不匹配")
			}
			if f, e = prepareReference(f, d.Kind); e != nil {
				return nil, e
			}
			builtin = true
		}
	}
	if e = fill(f, d, ctx, builtin); e != nil {
		f.Close()
		return nil, e
	}
	return f, nil
}
