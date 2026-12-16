package main

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/mozillazg/go-pinyin"
	"github.com/shopspring/decimal"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type Row map[string]string
type Template struct{ ID, Name, Kind, Ext string }
type Store struct {
	Revision                     int
	Clients, Products, Companies []Row
	Seals                        []string
	Templates                    []Template
	Defaults                     Row
	Prices                       map[string]Row
}
type Doc struct {
	Kind, Number, Date, Delivery, Payment, Template, Client, Company, Rate, Minimum string
	DeliveryPlace, Transport, Freight, Recipient, RecipientPhone, ShippingTime      string
	PrepaymentMode, Prepayment                                                      string
	Vehicle, SaleRemark, InvoicePhone                                               string
	PartyA, PartyB                                                                  Row
	Days                                                                            int
	Fee, PDF, Stamp, Image                                                          bool
	Items                                                                           []Row
}
type Request struct {
	Revision                            int
	Action, Group, ID, Name, Kind, Text string
	IDs                                 []string
	Row                                 Row
	Doc                                 Doc
	Default                             bool
	Data                                []byte
}
type Result struct {
	State   *Store
	Files   []string
	Message string
	Parsed  Row
}

var parties = []string{"name", "contact", "phone", "address", "bank_name", "bank_account", "tax_id"}
var products = []string{"name", "model", "material", "pieces", "qty", "price", "amount", "remark"}
var partyHeaders = []string{"公司名称", "联系人", "电话", "地址", "开户银行", "银行账号", "税号"}
var productHeaders = []string{"品名", "规格", "材质", "支数", "数量(T)", "单价(元/T)", "金额", "备注"}
var fields = map[string][]string{"Clients": parties, "Companies": parties, "Products": products}
var invalid = errors.New("参数无效，请刷新后重试")

func id() string { return rand.Text()[:16] }
func (s *Store) rows(group string) *[]Row {
	switch group {
	case "Clients":
		return &s.Clients
	case "Companies":
		return &s.Companies
	case "Products":
		return &s.Products
	}
	return nil
}
func find(rows []Row, key string) Row {
	for _, r := range rows {
		if r["id"] == key {
			return r
		}
	}
	return nil
}
func key(client string, r Row) string {
	k := strings.TrimSpace(client) + "||" + strings.TrimSpace(r["name"]) + "||" + strings.TrimSpace(r["model"])
	if material := strings.TrimSpace(r["material"]); material != "" {
		k += "||" + material
	}
	return k
}
func (s *Store) index() {
	for g, cols := range fields {
		for _, r := range *s.rows(g) {
			var keys []string
			for _, k := range cols {
				v := r[k]
				if v == "" {
					continue
				}
				var full, abbr strings.Builder
				for _, ch := range v {
					part := string(ch)
					if a := pinyin.SinglePinyin(ch, pinyin.NewArgs()); len(a) > 0 {
						part = a[0]
					}
					full.WriteString(part)
					abbr.WriteRune([]rune(part)[0])
				}
				keys = append(keys, v, full.String(), abbr.String())
			}
			r["search"] = strings.ToLower(strings.Join(keys, " "))
		}
	}
}
func load(base string) (*Store, error) {
	for _, f := range []string{"output", "templates", "seals"} {
		if err := os.MkdirAll(filepath.Join(base, f), 0700); err != nil {
			return nil, err
		}
	}
	s := &Store{Defaults: Row{}, Prices: map[string]Row{}}
	b, e := os.ReadFile(filepath.Join(base, "store.json"))
	if os.IsNotExist(e) {
		return s, nil
	}
	if e != nil {
		return nil, e
	}
	if e = json.Unmarshal(b, s); e != nil {
		return nil, e
	}
	if s.Defaults == nil || s.Prices == nil {
		return nil, invalid
	}
	for _, r := range s.Products {
		if r["qty"] == "" {
			r["qty"], r["amount"] = "1", r["price"]
		}
	}
	for i, t := range s.Templates {
		if t.Ext == "" {
			s.Templates[i].Ext = ".xlsx"
			if t.Kind == "合同" {
				for _, k := range []string{"合同", "last合同"} {
					if s.Defaults[k] == t.ID {
						delete(s.Defaults, k)
					}
				}
			}
		}
	}
	return s, nil
}
func (s *Store) save(base string) error {
	s.Revision++
	b, e := json.MarshalIndent(s, "", "  ")
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(base, ".store-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(b); e == nil {
		e = f.Sync()
	}
	if err := f.Close(); e == nil {
		e = err
	}
	if e != nil {
		return e
	}
	return os.Rename(f.Name(), filepath.Join(base, "store.json"))
}

var moneyRE = regexp.MustCompile(`^[0-9]{1,13}(\.[0-9]{1,2})?$`)
var quantityRE = regexp.MustCompile(`^[0-9]{1,7}(\.[0-9]{1,8})?$`)
var piecesRE = regexp.MustCompile(`^0*([1-9][0-9]*)\s*(\p{Han}?)$`)

// Round each line before summing so the printed line amounts always add up.
func calculateItem(r Row) (decimal.Decimal, decimal.Decimal, error) {
	var qty, amount decimal.Decimal
	if strings.TrimSpace(r["name"]) == "" {
		return qty, amount, errors.New("品名不能为空")
	}
	// Piece count is optional and independent of the weight used for pricing.
	if pieces := strings.TrimSpace(r["pieces"]); pieces != "" {
		match := piecesRE.FindStringSubmatch(pieces)
		if match == nil {
			return qty, amount, errors.New("支数请填写正整数，可带一个汉字单位，如 5支")
		}
		r["pieces"] = match[1] + strings.TrimSuffix(match[2], "支")
	} else {
		r["pieces"] = ""
	}
	price, e := money(r["price"])
	if e != nil || !price.IsPositive() || price.GreaterThanOrEqual(decimal.NewFromInt(10000000)) {
		return qty, amount, errors.New("单价应大于 0 且不超过 9999999.99，最多两位小数")
	}
	if quantityRE.MatchString(r["qty"]) {
		qty, _ = decimal.NewFromString(r["qty"])
	}
	if !qty.IsPositive() || qty.GreaterThan(decimal.NewFromInt(9999999)) {
		return qty, amount, errors.New("数量应大于 0 且不超过 9999999，最多八位小数")
	}
	amount = price.Mul(qty).Round(2)
	r["qty"], r["price"], r["amount"] = qty.String(), price.StringFixed(2), amount.StringFixed(2)
	return qty, amount, nil
}

func money(v string) (decimal.Decimal, error) {
	if !moneyRE.MatchString(v) {
		return decimal.Zero, fmt.Errorf("金额或费率 %q 无效，最多两位小数", v)
	}
	return decimal.NewFromString(v)
}
func (s *Store) put(group, idx string, row Row) error {
	rows := s.rows(group)
	if rows == nil {
		return invalid
	}
	r := Row{"id": idx}
	for _, k := range fields[group] {
		r[k] = strings.TrimSpace(row[k])
	}
	if r["name"] == "" {
		return errors.New("名称不能为空")
	}
	if group == "Products" {
		if _, ok := row["qty"]; !ok {
			r["qty"] = "1"
		}
		if _, _, e := calculateItem(r); e != nil {
			return e
		}
		// Keep the old unit available to imported quotation templates.
		if unit := row["unit"]; unit != "" {
			r["unit"] = unit
		} else if prev := find(*rows, idx); prev["unit"] != "" {
			r["unit"] = prev["unit"]
		}
	}
	if group == "Companies" {
		r["seal_image"] = row["seal_image"]
		if r["seal_image"] != "" && !contains(s.Seals, r["seal_image"]) {
			return errors.New("印章不存在")
		}
	}
	pos := -1
	for i, other := range *rows {
		if other["id"] == idx {
			pos = i
			continue
		}
		if other["name"] == r["name"] && other["model"] == r["model"] && other["material"] == r["material"] {
			return fmt.Errorf("%s 已存在", r["name"])
		}
	}
	if idx == "" {
		r["id"] = id()
		*rows = append(*rows, r)
	} else if pos >= 0 {
		(*rows)[pos] = r
	} else {
		return invalid
	}
	if group == "Companies" && s.Defaults[group] == "" {
		s.Defaults[group] = r["id"]
	}
	return nil
}
func contains(a []string, v string) bool {
	for _, x := range a {
		if x == v {
			return true
		}
	}
	return false
}
func (s *Store) remove(group string, ids []string) error {
	rows := s.rows(group)
	if rows == nil {
		return invalid
	}
	kept := []Row{}
	for _, r := range *rows {
		if !contains(ids, r["id"]) {
			kept = append(kept, r)
		}
	}
	*rows = kept
	if group == "Companies" && contains(ids, s.Defaults[group]) {
		delete(s.Defaults, group)
		if len(kept) > 0 {
			s.Defaults[group] = kept[0]["id"]
		}
	}
	return nil
}

var labels = map[string]string{
	"name":    "名称|公司名称|单位名称|企业名称|公司|单位|客户名称|抬头",
	"contact": "联系人|代理人|委托代理人|负责人|经办人|联系", "phone": "电话|手机|联系方式|联系电话|手机号码|电话号码|联系号码|号码",
	"address":   "地址|单位地址|公司地址|详细地址|住所|所在地|注册地址",
	"bank_name": "开户银行|开户行|银行名称|银行", "bank_account": "账号|银行账号|账户|银行账户|账户号码|银行帐号|帐号",
	"tax_id": "税号|纳税人识别号|税务登记号|纳税识别号|统一社会信用代码",
}

func parse(text string) Row {
	r := Row{}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := regexp.MustCompile(`[：:\s　]+`).Split(line, 2)
		matched := false
		if len(parts) == 2 {
			for k, names := range labels {
				if contains(strings.Split(names, "|"), parts[0]) {
					r[k] = parts[1]
					matched = true
					break
				}
			}
		}
		if matched {
			continue
		}
		switch {
		case strings.Contains(line, "银行"):
			r["bank_name"] = line
		case strings.HasSuffix(line, "公司"):
			r["name"] = line
		case strings.ContainsAny(line, "省市区县路街"):
			r["address"] = line
		case regexp.MustCompile(`^\d{16,19}$`).MatchString(line):
			r["bank_account"] = line
		case regexp.MustCompile(`^[A-Z0-9]{15,20}$`).MatchString(line):
			r["tax_id"] = line
		}
	}
	if r["phone"] == "" {
		r["phone"] = regexp.MustCompile(`1[3-9]\d{9}|0\d{2,3}-\d{7,8}`).FindString(text)
	}
	return r
}
func (s *Store) record(d Doc) {
	for _, r := range d.Items {
		s.Prices[key(find(s.Clients, d.Client)["name"], r)] = Row{"price": r["price"], "updated_at": time.Now().Format(time.RFC3339)}
	}
}
