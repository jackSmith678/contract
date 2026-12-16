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
	"unicode/utf8"

	"github.com/shopspring/decimal"
	x "github.com/xuri/excelize/v2"
)

//go:embed forms/合同模板参考.docx forms/报价单模板参考.xlsx forms/开单模板参考.xlsx
var forms embed.FS
var itemLabels = [][]string{
	{"序号", "编号", "NO", "NO.", "INDEX"}, {"品名", "商品名称", "产品名称", "名称", "NAME"},
	{"规格", "型号", "规格型号", "MODEL"}, {"材质", "材料", "MATERIAL"}, {"支数", "支数(支)", "支数（支）", "PIECES"},
	{"数量", "数量(T)", "数量（T）", "QTY"}, {"单价", "单价(元/T)", "单价（元/T）", "单价(元)", "价格", "单价（元）", "UNIT PRICE", "PRICE"},
	{"金额", "金额(元)", "TOTAL", "AMOUNT"}, {"备注", "REMARK", "REMARKS"}, {"单位", "计量单位", "UNIT"},
}
var itemFields = []string{"index", "name", "model", "material", "pieces", "qty", "price", "amount", "remark", "unit"}
var tokenRE = regexp.MustCompile(`\{\{\s*([^{}]+?)\s*\}\}`)

func kindOK(k string) bool     { return k == "合同" || k == "报价单" || k == "开单" }
func axis(col, row int) string { a, _ := x.CoordinatesToCellName(col, row); return a }

func (d Doc) setPrepayment(ctx Row, total decimal.Decimal) error {
	value, err := money(strings.TrimSpace(d.Prepayment))
	switch d.PrepaymentMode {
	case "", "percent": // Older requests always supplied a percentage.
		if err != nil || value.GreaterThan(decimal.NewFromInt(100)) {
			return errors.New("预付款比例应为 0 到 100，最多两位小数")
		}
		ctx["预付款"] = value.String()
		ctx["预付款说明"] = "合同总金额的" + ctx["预付款"] + "%"
		ctx["预付款金额"] = total.Mul(value).Shift(-2).StringFixed(2)
	case "fixed":
		if err != nil {
			return errors.New("预付款金额应为非负数，最多两位小数")
		}
		if value.GreaterThan(total) {
			return errors.New("预付款金额不能超过合同总金额")
		}
		ctx["预付款金额"] = value.StringFixed(2)
		ctx["预付款说明"] = "人民币 " + ctx["预付款金额"] + " 元"
	default:
		return errors.New("请选择预付款方式")
	}
	return nil
}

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
		return nil, errors.New("单据日期无效")
	}
	if d.Kind == "报价单" && (d.Days < 1 || d.Days > 90) {
		return nil, errors.New("报价有效期应在 1 到 90 天之间")
	}
	subtotal, fee, quantity := decimal.Zero, decimal.Zero, decimal.Zero
	for i, r := range d.Items {
		q, amount, e := calculateItem(r)
		if e != nil {
			return nil, fmt.Errorf("第 %d 行：%w", i+1, e)
		}
		quantity = quantity.Add(q)
		r["index"] = strconv.Itoa(i + 1)
		subtotal = subtotal.Add(amount)
	}
	if d.Kind == "报价单" && d.Fee {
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
		return nil, errors.New("合计金额应小于 10 万亿元")
	}
	ctx := Row{"文档类型": d.Kind, "合同编号": d.Number, "合同编号完整": d.Number,
		"签订日期": date.Format("2006年01月02日"), "交货时间": d.Delivery, "交货条款": "三、交货时间：" + d.Delivery + "。",
		"付款方式": d.Payment, "报价有效期": strconv.Itoa(d.Days), "合同总金额": subtotal.StringFixed(2), "技术服务费": fee.StringFixed(2),
		"数量合计": quantity.String(), "合计": total.StringFixed(2), "总计": total.StringFixed(2), "合计金额": total.StringFixed(2)}
	ctx["金额大写"] = upperRMB(ctx["合计金额"])
	// Both supply agreements name the vendor as A. Quotations use the opposite mapping.
	if d.Kind != "报价单" {
		a, b = b, a
	}
	switch d.Kind {
	case "合同":
		if d.Freight != "甲方" && d.Freight != "乙方" {
			return nil, errors.New("请选择运费承担方")
		}
		if err := d.setPrepayment(ctx, total); err != nil {
			return nil, err
		}
		ctx["交货地点"], ctx["运输方式"], ctx["运费承担方"] = d.DeliveryPlace, d.Transport, d.Freight
		ctx["收货人"], ctx["收货人联系方式"], ctx["发货时间"] = d.Recipient, d.RecipientPhone, d.ShippingTime
		for _, k := range []string{"交货时间", "交货地点", "运输方式", "收货人", "收货人联系方式", "发货时间"} {
			if strings.TrimSpace(ctx[k]) == "" {
				return nil, fmt.Errorf("请填写%s", k)
			}
		}
	case "报价单":
		n, e := rand.Int(rand.Reader, big.NewInt(900))
		if e != nil {
			return nil, e
		}
		full := d.Number + strconv.Itoa(100+int(n.Int64()))
		ctx["合同编号完整"] = full
		ctx["报价单编号"] = "BJ" + strings.TrimPrefix(strings.TrimPrefix(full, "SC"), "BJ")
	}
	for prefix, row := range map[string]Row{"甲方": a, "乙方": b} {
		overrides := d.PartyA
		if prefix == "乙方" {
			overrides = d.PartyB
		}
		for i, f := range parties {
			v := row[f]
			if value, ok := overrides[f]; d.Kind != "报价单" && ok && f != "name" {
				v = strings.TrimSpace(value)
			}
			ctx[prefix+strings.TrimPrefix(partyHeaders[i], "公司")] = v
		}
		ctx[prefix] = row["name"]
		ctx[prefix+"代理人"] = ctx[prefix+"联系人"]
		ctx[prefix+"账号"] = ctx[prefix+"银行账号"]
	}
	if d.Kind == "开单" {
		d.saleContext(ctx, a)
	}
	return ctx, nil
}

func excelReference(kind string) (*x.File, error) {
	data, e := forms.ReadFile("forms/" + kind + "模板参考.xlsx")
	if e != nil {
		return nil, e
	}
	f, e := x.OpenReader(bytes.NewReader(data))
	if e != nil {
		return nil, e
	}
	sh := f.GetSheetName(0)
	title := "!$14:$14"
	layout := &x.PageLayoutOptions{Size: new(9), FitToWidth: new(1), FitToHeight: new(0)}
	if kind == "开单" {
		title = "!$6:$6"
		layout.Orientation = new("portrait")
		e = f.SetPageMargins(sh, &x.PageLayoutMarginsOptions{
			Left: new(0.75), Right: new(0.75), Top: new(1.0), Bottom: new(1.0), Header: new(0.5), Footer: new(0.5),
		})
	}
	if e == nil {
		e = f.SetSheetProps(sh, &x.SheetPropsOptions{FitToPage: new(true)})
	}
	if e == nil {
		e = f.SetPageLayout(sh, layout)
	}
	if e == nil {
		e = f.SetDefinedName(&x.DefinedName{Name: "_xlnm.Print_Titles", RefersTo: sh + title, Scope: sh})
	}
	if e != nil {
		f.Close()
		return nil, e
	}
	return f, nil
}

// Older sample workbooks placed remarks after the amount in column G.
func prepareLegacyQuote(f *x.File) (*x.File, error) {
	var e error
	sheet := f.GetSheetName(0)
	cells := Row{"G16": "{{合同总金额}}", "G17": "{{技术服务费}}", "G18": "{{合计金额}}"}
	for i, label := range []string{"序号", "品名", "规格", "材质", "数量", "单价", "金额", "备注"} {
		cells[axis(i+1, 15)] = "{{" + label + "}}"
	}
	cells["B14"] = "品名"
	cells["C14"] = "规格"
	cells["D14"] = "材质"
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
	for a, v := range cells {
		if e = f.SetCellStr(sheet, a, v); e != nil {
			f.Close()
			return nil, e
		}
	}
	one := 1
	if e = f.SetPageLayout(sheet, &x.PageLayoutOptions{FitToWidth: &one, FitToHeight: &one}); e != nil {
		f.Close()
		return nil, e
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
func itemText(item Row, key string) string {
	value := item[key]
	if key == "pieces" && value != "" && value[len(value)-1] >= '0' && value[len(value)-1] <= '9' {
		return value + "支"
	}
	return value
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
			return itemText(item, field)
		}
		if val, ok := ctx[k]; ok {
			numeric = m == v && contains([]string{"合计金额", "合同总金额", "总计", "合计", "数量合计", "技术服务费", "报价有效期"}, k)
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
		if d.Kind == "开单" {
			if e = validateSaleLayout(rows, start); e != nil {
				return e
			}
		}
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
		// Install formulas last so their caches contain the numeric values.
		if d.Kind == "开单" {
			if e = finishSale(f, sh, d.Items, start); e != nil {
				return e
			}
		} else if builtin && start > 0 {
			amountCol := indexOf(rows[start-1], "{{金额}}") + 1
			if amountCol != 7 && amountCol != 8 {
				return errors.New("报价单模板中的金额列位置不正确")
			}
			if e = quoteFormulas(f, sh, d, start, start+extra, amountCol); e != nil {
				return e
			}
		}
	}
	if !expanded {
		return errors.New("模板中没有找到商品占位符或表头，请参照内置模板")
	}
	return nil
}

// Keep the template's padding for short entries. Let the spreadsheet size
// the row for text that can exceed two lines in the corresponding column.
func longQuoteItem(item Row) bool {
	for key, limit := range map[string]int{"name": 15, "model": 16, "material": 8, "remark": 12} {
		if strings.ContainsAny(item[key], "\r\n") || utf8.RuneCountInString(item[key]) > limit {
			return true
		}
	}
	return false
}

func lineFormulas(f *x.File, sh string, first, last, col int) error {
	for row := first; row <= last; row++ {
		formula := fmt.Sprintf("ROUND(%s*%s,2)", axis(col-2, row), axis(col-1, row))
		if err := f.SetCellFormula(sh, axis(col, row), formula); err != nil {
			return err
		}
	}
	return f.SetCellFormula(sh, axis(col, last+1), fmt.Sprintf("ROUND(SUM(%s:%s),2)", axis(col, first), axis(col, last)))
}

func quoteFormulas(f *x.File, sh string, d Doc, first, last, col int) error {
	if err := lineFormulas(f, sh, first, last, col); err != nil {
		return err
	}
	subtotal, fee, total := axis(col, last+1), axis(col, last+2), axis(col, last+3)
	formulas := map[string]string{
		fee:   "0",
		total: fmt.Sprintf("ROUND(%s+%s,2)", subtotal, fee),
	}
	if d.Fee {
		formulas[fee] = fmt.Sprintf("MAX(ROUND(%s*%s/100,2),%s)", subtotal, d.Rate, d.Minimum)
	}
	if col == 8 {
		for i, item := range d.Items {
			if longQuoteItem(item) {
				if err := f.SetRowHeight(sh, first+i, -1); err != nil {
					return err
				}
			}
		}
		formulas[axis(6, last+3)] = fmt.Sprintf("ROUND(SUM(F%d:F%d),8)", first, last)
		if !d.Fee {
			for _, row := range []int{last + 1, last + 2} {
				if err := f.SetRowVisible(sh, row, false); err != nil {
					return err
				}
			}
		}
	}
	for cell, formula := range formulas {
		if err := f.SetCellFormula(sh, cell, formula); err != nil {
			return err
		}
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
		f, e = excelReference(d.Kind)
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
	if d.Kind == "报价单" && !builtin && len(f.GetSheetList()) == 1 {
		sh := f.GetSheetName(0)
		read := func(a string) string { v, _ := f.GetCellValue(sh, a); return v }
		if read("B15") == "示例商品" && read("B8") == "示例甲方公司" && read("A16") == "设备小计" {
			if read("B4") != "示例乙方公司" {
				f.Close()
				return nil, errors.New("参考模板类型不匹配")
			}
			if f, e = prepareLegacyQuote(f); e != nil {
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

// upperRMB formats a non-negative, two-decimal total below 10^13 yuan.
func upperRMB(total string) string {
	whole, fraction, _ := strings.Cut(total, ".")
	digits := []rune("零壹贰叁肆伍陆柒捌玖")
	units := []string{"", "拾", "佰", "仟"}
	groups := []string{"", "万", "亿", "万亿"}
	var result strings.Builder
	zero, used := false, false
	for i, c := range whole {
		pos := len(whole) - i - 1
		if c == '0' {
			zero = result.Len() > 0
		} else {
			if zero {
				result.WriteRune('零')
			}
			zero = false
			result.WriteRune(digits[c-'0'])
			result.WriteString(units[pos%4])
			used = true
		}
		if pos%4 == 0 && used {
			result.WriteString(groups[pos/4])
			used = false
		}
	}
	if result.Len() == 0 {
		result.WriteRune('零')
	}
	result.WriteRune('元')
	if fraction == "00" {
		return result.String() + "整"
	}
	if fraction[0] != '0' {
		result.WriteRune(digits[fraction[0]-'0'])
		result.WriteRune('角')
	} else if whole != "0" {
		result.WriteRune('零')
	}
	if fraction[1] != '0' {
		result.WriteRune(digits[fraction[1]-'0'])
		result.WriteRune('分')
	}
	return result.String()
}
