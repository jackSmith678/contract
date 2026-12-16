package main

import (
	"errors"
	"fmt"
	"strings"

	"github.com/mattn/go-runewidth"
	x "github.com/xuri/excelize/v2"
)

func (d Doc) saleContext(ctx, company Row) {
	ctx["开单编号"], ctx["开单日期"] = d.Number, ctx["签订日期"]
	ctx["整单备注"], ctx["车号"] = strings.TrimSpace(d.SaleRemark), strings.TrimSpace(d.Vehicle)
	ctx["公司电话"] = company["phone"]
	if phone, ok := d.PartyA["company_phone"]; ok {
		ctx["公司电话"] = strings.TrimSpace(phone)
	}
	ctx["开票电话"] = strings.TrimSpace(d.InvoicePhone)
	if ctx["开票电话"] != "" {
		ctx["开票信息"] = "  开票:" + ctx["开票电话"]
	} else {
		ctx["开票信息"] = ""
	}
	for label, party := range map[string]string{"供方代表": "甲方", "需方代表": "乙方"} {
		name, phone := ctx[party+"联系人"], ctx[party+"电话"]
		switch {
		case name == "":
			ctx[label] = phone
		case phone == "":
			ctx[label] = name
		default:
			ctx[label] = name + "（" + phone + "）"
		}
	}
}

// Sales formulas use columns E:G. Reject an example with literal rows or a
// quotation layout before expanding it and potentially leaving old data in place.
func validateSaleLayout(rows [][]string, start int) error {
	if start > 0 && start < len(rows) && len(rows[start-1]) >= 8 && len(rows[start]) >= 7 &&
		rows[start][4] == "{{数量合计}}" && rows[start][6] == "{{合计金额}}" {
		for col, label := range []string{"品名", "规格", "材质", "支数", "数量", "单价", "金额", "备注"} {
			if rows[start-1][col] != "{{"+label+"}}" {
				return fmt.Errorf("请在开单模板的 %s 保留 {{%s}}", axis(col+1, start), label)
			}
		}
		return nil
	}
	return errors.New("请使用开单参考模板，保留一行商品占位符和紧接的数量、金额合计行")
}

func finishSale(f *x.File, sh string, items []Row, first int) error {
	last := first + len(items) - 1
	if err := lineFormulas(f, sh, first, last, 7); err != nil {
		return err
	}
	if err := f.SetCellFormula(sh, axis(5, last+1), fmt.Sprintf("ROUND(SUM(E%d:E%d),8)", first, last)); err != nil {
		return err
	}
	if err := f.SetCalcProps(&x.CalcPropsOptions{FullCalcOnLoad: new(true)}); err != nil {
		return err
	}
	return fitSaleRows(f, sh, items, first)
}

// Merged cells don't auto-fit when printed. Estimate the wrapped lines in
// column-width units, preserving the template's height for short entries.
func fitSaleRows(f *x.File, sh string, items []Row, first int) error {
	var widths [8]float64
	for i, col := range "ABCDEFGH" {
		width, err := f.GetColWidth(sh, string(col))
		if err != nil {
			return err
		}
		widths[i] = width
	}
	heights := map[int]float64{}
	fit := func(row int, text string, width float64) {
		lineHeight := 20.0
		if row == 2 { // The agreement title uses 20-point type.
			lineHeight, width = 32, width*0.6
		}
		capacity := max(1, int(width)-2)
		lines := 0
		for _, line := range strings.Split(text, "\n") {
			lines += max(1, (runewidth.StringWidth(line)+capacity-1)/capacity)
		}
		if lines > 1 {
			heights[row] = max(heights[row], min(409, float64(lines)*lineHeight))
		}
	}
	for i, item := range items {
		for col, key := range []string{"name", "model", "material", "pieces"} {
			fit(first+i, itemText(item, key), widths[col])
		}
		fit(first+i, item["remark"], widths[7])
	}
	merges, err := f.GetMergeCells(sh)
	if err != nil {
		return err
	}
	for _, m := range merges {
		left, row, err := x.CellNameToCoordinates(m.GetStartAxis())
		if err != nil {
			return err
		}
		right, end, err := x.CellNameToCoordinates(m.GetEndAxis())
		if err != nil {
			return err
		}
		if end != row || right > len(widths) || right < left {
			continue
		}
		var width float64
		for _, w := range widths[left-1 : right] {
			width += w
		}
		fit(row, m.GetCellValue(), width)
	}
	for row, height := range heights {
		h, err := f.GetRowHeight(sh, row)
		if err != nil {
			return err
		}
		if height > h {
			if err := f.SetRowHeight(sh, row, height); err != nil {
				return err
			}
		}
	}
	return nil
}
