package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	x "github.com/xuri/excelize/v2"
)

func titles(g string) []string {
	if g == "Products" {
		return productHeaders
	}
	return partyHeaders
}
func (s *Store) importRows(group string, data []byte) (string, error) {
	if s.rows(group) == nil {
		return "", invalid
	}
	f, e := x.OpenReader(bytes.NewReader(data))
	if e != nil {
		return "", e
	}
	defer f.Close()
	rows, e := f.GetRows(f.GetSheetName(0))
	if e != nil {
		return "", e
	}
	if len(rows) < 2 {
		return "", errors.New("表格没有数据")
	}
	keys := map[int]string{}
	for i, v := range rows[0] {
		v = strings.TrimSpace(strings.ReplaceAll(v, "*", ""))
		if group == "Products" && itemKey(v) == "unit" {
			keys[i] = "unit"
		}
		if (group == "Clients" || group == "Companies") && (v == "代理人" || v == "委托代理人") {
			keys[i] = "contact"
		}
		for j, h := range titles(group) {
			if v == h || v == fields[group][j] || group == "Products" && itemKey(v) == fields[group][j] {
				keys[i] = fields[group][j]
			}
		}
	}
	n := 0
	var bad []string
	for i, row := range rows[1:] {
		if len(row) == 0 {
			continue
		}
		r := Row{}
		for j, k := range keys {
			if j < len(row) {
				r[k] = strings.TrimSpace(row[j])
			}
		}
		if group == "Products" {
			r["price"] = strings.ReplaceAll(r["price"], ",", "")
			r["qty"] = strings.ReplaceAll(r["qty"], ",", "")
			if r["qty"] == "" {
				r["qty"] = "1"
			}
		}
		if e = s.put(group, "", r); e != nil {
			bad = append(bad, fmt.Sprintf("第 %d 行 %s", i+2, e))
			continue
		}
		n++
	}
	msg := fmt.Sprintf("导入 %d 条，跳过 %d 条", n, len(bad))
	if len(bad) > 0 {
		msg += "\n" + strings.Join(bad[:min(6, len(bad))], "\n")
	}
	if n == 0 {
		return "", errors.New(msg)
	}
	return msg, nil
}
func (s *Store) export(base, group string) (string, error) {
	rows := s.rows(group)
	if rows == nil {
		return "", invalid
	}
	f := x.NewFile()
	defer f.Close()
	sh := f.GetSheetName(0)
	style, e := f.NewStyle(&x.Style{Font: &x.Font{Bold: true, Color: "FFFFFF"}, Fill: x.Fill{Type: "pattern", Pattern: 1, Color: []string{"2154B2"}}})
	if e != nil {
		return "", e
	}
	for i, h := range titles(group) {
		a := axis(i+1, 1)
		col, _ := x.ColumnNumberToName(i + 1)
		if i == 0 || group == "Products" && fields[group][i] == "price" {
			h += "*"
		}
		if e = f.SetCellStr(sh, a, h); e != nil {
			return "", e
		}
		if e = f.SetCellStyle(sh, a, a, style); e != nil {
			return "", e
		}
		if e = f.SetColWidth(sh, col, col, 28); e != nil {
			return "", e
		}
		for j, r := range *rows {
			if e = f.SetCellStr(sh, axis(i+1, j+2), r[fields[group][i]]); e != nil {
				return "", e
			}
		}
	}
	return publishBook(base, map[string]string{"Clients": "客户资料", "Products": "商品目录", "Companies": "公司资料"}[group], f)
}
func (s *Store) seal(base string, data []byte) (string, error) {
	cfg, format, e := image.DecodeConfig(bytes.NewReader(data))
	if e != nil || format != "png" && format != "jpeg" || int64(cfg.Width)*int64(cfg.Height) > 25000000 {
		return "", errors.New("请使用有效的 PNG 或 JPEG 印章图片")
	}
	name := "seal_" + id()[:8] + "." + format
	if e = os.WriteFile(filepath.Join(base, "seals", name), data, 0600); e != nil {
		return "", e
	}
	s.Seals = append(s.Seals, name)
	return name, nil
}
func (s *Store) addTemplate(base, kind, name string, data []byte, def bool) error {
	name = strings.TrimSpace(name)
	if !kindOK(kind) || name == "" {
		return invalid
	}
	for _, t := range s.Templates {
		if t.Name == name && t.Kind == kind {
			return errors.New("该名称已被使用")
		}
	}
	t := Template{ID: id(), Name: name, Kind: kind, Ext: ".xlsx"}
	if kind == "合同" {
		t.Ext = ".docx"
		_, src, e := openWord(data)
		if e != nil {
			return e
		}
		if _, e = renderWordXML(src, nil, nil); e != nil {
			return e
		}
	} else if e := validateExcelTemplate(kind, data); e != nil {
		return e
	}
	if e := os.WriteFile(filepath.Join(base, "templates", t.ID+t.Ext), data, 0600); e != nil {
		return e
	}
	s.Templates = append(s.Templates, t)
	if def {
		s.Defaults[kind] = t.ID
		delete(s.Defaults, "last"+kind)
	}
	return nil
}

func validateExcelTemplate(kind string, data []byte) error {
	f, e := x.OpenReader(bytes.NewReader(data))
	if e != nil {
		return e
	}
	defer f.Close()
	if kind == "开单" && len(f.GetSheetList()) != 1 {
		return errors.New("开单模板请仅保留一张供货协议工作表")
	}
	found := false
	for _, sh := range f.GetSheetList() {
		rows, e := f.GetRows(sh)
		if e != nil {
			return e
		}
		i, _ := detail(rows)
		if kind == "开单" {
			return validateSaleLayout(rows, i)
		}
		if i != 0 {
			found = true
		}
	}
	if !found {
		return errors.New("未检测到商品行，请使用参考模板")
	}
	return nil
}

// Copy selected legacy files only. Do not share writable files with Python.
func (s *Store) migrate(base, from string) (string, error) {
	if len(s.Clients)+len(s.Products)+len(s.Companies)+len(s.Templates) > 0 {
		return "", errors.New("仅空资料库可整体迁移，可使用 Excel 分别导入")
	}
	var messages []string
	for _, g := range []string{"Clients", "Products"} {
		file := map[string]string{"Clients": "customers", "Products": "products"}[g]
		b, e := os.ReadFile(filepath.Join(from, "data", file+".xlsx"))
		if e != nil {
			return "", e
		}
		msg, e := s.importRows(g, b)
		if e != nil {
			messages = append(messages, e.Error())
		} else {
			messages = append(messages, msg)
		}
	}
	b, e := os.ReadFile(filepath.Join(from, "config", "company.json"))
	if e == nil {
		var cs []struct {
			Name, Contact, Phone, Address string
			Bank                          string `json:"bank_name"`
			Account                       string `json:"bank_account"`
			Tax                           string `json:"tax_id"`
			Default                       bool   `json:"is_default"`
			Seal                          string `json:"seal_image"`
		}
		if bytes.HasPrefix(bytes.TrimSpace(b), []byte("{")) {
			b = []byte("[" + string(b) + "]")
		}
		if e = json.Unmarshal(b, &cs); e != nil {
			return "", e
		}
		for _, c := range cs {
			r := Row{"name": c.Name, "contact": c.Contact, "phone": c.Phone, "address": c.Address, "bank_name": c.Bank, "bank_account": c.Account, "tax_id": c.Tax}
			if c.Seal != "" {
				data, err := os.ReadFile(filepath.Join(from, "resources", "seals", filepath.Base(c.Seal)))
				if err == nil {
					r["seal_image"], err = s.seal(base, data)
				}
				if err != nil {
					messages = append(messages, "未复制印章，请重新上传")
				}
			}
			if e = s.put("Companies", "", r); e != nil {
				return "", e
			}
			if c.Default {
				s.Defaults["Companies"] = s.Companies[len(s.Companies)-1]["id"]
			}
		}
	}
	if b, e = os.ReadFile(filepath.Join(from, "data", "price_history.json")); e == nil {
		if e = json.Unmarshal(b, &s.Prices); e != nil || s.Prices == nil {
			return "", errors.New("历史价格文件格式错误")
		}
	}
	ini, _ := os.ReadFile(filepath.Join(from, "config", "settings.ini"))
	settings := Row{}
	for _, line := range strings.Split(string(ini), "\n") {
		k, v, ok := strings.Cut(line, "=")
		if ok {
			settings[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	for _, k := range []string{"合同", "报价单"} {
		prefix := map[string]string{"合同": "contract_template", "报价单": "quote_template"}[k]
		list := settings[prefix+"s"]
		if list == "" {
			list = settings[prefix]
		}
		for _, part := range strings.Split(list, ";") {
			name, path, ok := strings.Cut(strings.TrimSpace(part), "::")
			if !ok {
				path = name
				name = strings.TrimSuffix(filepath.Base(path), ".xlsx")
			}
			if !strings.HasSuffix(path, ".xlsx") {
				continue
			}
			if k == "合同" {
				messages = append(messages, "旧版 Excel 合同模板保留在原目录，新合同使用 Word 模板。")
				continue
			}
			b, e = os.ReadFile(filepath.Join(from, "templates", filepath.Base(path)))
			if e != nil {
				continue
			}
			if e = s.addTemplate(base, k, name, b, settings[prefix+"_default"] == name); e != nil {
				messages = append(messages, e.Error())
			}
		}
	}
	return strings.Join(messages, "\n") + "\n已复制 " + strconv.Itoa(len(s.Companies)) + " 家公司。请核对自定义模板中的固定文字。", nil
}

var unsafeName = regexp.MustCompile(`[\x00-\x1f/\\:*?"<>|]+`)

func safe(v string) string {
	a := []rune(strings.Trim(unsafeName.ReplaceAllString(v, "_"), " ."))
	return string(a[:min(24, len(a))])
}
func publishBook(base, name string, f *x.File) (string, error) {
	b, e := f.WriteToBuffer()
	if e != nil {
		return "", e
	}
	return publish(base, name, ".xlsx", b.Bytes())
}
func publish(base, name, ext string, data []byte) (string, error) {
	for i := 1; ; i++ {
		file := name + ext
		if i > 1 {
			file = fmt.Sprintf("%s_%d%s", name, i, ext)
		}
		path := filepath.Join(base, "output", file)
		out, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if os.IsExist(e) {
			continue
		}
		if e != nil {
			return "", e
		}
		_, e = out.Write(data)
		if err := out.Close(); e == nil {
			e = err
		}
		if e != nil {
			os.Remove(path)
			return "", e
		}
		return file, nil
	}
}
