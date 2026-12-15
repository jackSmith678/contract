package main

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
)

const wordReference = "forms/合同模板参考.docx"
const wordPart = "word/document.xml"
const wordNS = "http://schemas.openxmlformats.org/wordprocessingml/2006/main"

// Earlier templates kept the percentage wording and unit outside the field.
// Treat that full expression as one field, even across multiple Word runs.
var wordTokenRE = regexp.MustCompile(`合同总金额的[\s　]*\{\{\s*预付款\s*\}\}[\s　]*[%％]|` + tokenRE.String())

// Keep the original OOXML, including run formatting and namespace prefixes.
// A field can span several w:t elements when a user edits the template in Word.
type wordSpan struct{ start, end int }
type wordField struct {
	wordSpan
	key string
}
type wordRow struct {
	wordSpan
	fields []wordField
}

func paragraphFields(src []byte, spans []wordSpan) []wordField {
	var text []byte
	for _, span := range spans {
		text = append(text, src[span.start:span.end]...)
	}
	var fields []wordField
	for _, m := range wordTokenRE.FindAllSubmatchIndex(text, -1) {
		key := "预付款说明"
		if m[2] >= 0 {
			key = string(text[m[2]:m[3]])
		}
		offset := 0
		for _, span := range spans {
			next := offset + span.end - span.start
			if m[0] < next && m[1] > offset {
				// Insert at the first run only, clearing the rest of the token.
				start := span.start + max(0, m[0]-offset)
				end := span.start + min(next, m[1]) - offset
				fields = append(fields, wordField{wordSpan{start, end}, key})
				key = ""
			}
			offset = next
			if offset >= m[1] {
				break
			}
		}
	}
	return fields
}

func renderWordXML(src []byte, ctx Row, items []Row) ([]byte, error) {
	dec := xml.NewDecoder(bytes.NewReader(src))
	var out bytes.Buffer
	var spans []wordSpan
	var row *wordRow
	var found, inText bool
	cursor := 0
	writeFields := func(fields []wordField, item Row) error {
		for _, field := range fields {
			out.Write(src[cursor:field.start])
			cursor = field.end
			if field.key == "" {
				continue
			}
			val, ok := ctx[field.key]
			if k := itemKey(field.key); k != "" && item != nil {
				val, ok = itemText(item, k), true
			}
			if !ok && ctx != nil {
				if field.key == "预付款" {
					return errors.New("此模板使用旧版预付款比例，请将包含百分号的比例表述替换为 {{预付款说明}}，或选择内置模板")
				}
				return fmt.Errorf("合同模板中有无法识别的字段 {{%s}}", field.key)
			}
			if e := xml.EscapeText(&out, []byte(val)); e != nil {
				return e
			}
		}
		return nil
	}
	for {
		begin := int(dec.InputOffset())
		token, e := dec.Token()
		if e == io.EOF {
			break
		}
		if e != nil {
			return nil, e
		}
		end := int(dec.InputOffset())
		switch t := token.(type) {
		case xml.StartElement:
			if t.Name.Space != wordNS {
				continue
			}
			switch t.Name.Local {
			case "tr":
				if row != nil {
					return nil, errors.New("合同模板不支持嵌套表格")
				}
				row = &wordRow{wordSpan: wordSpan{start: begin}}
			case "t":
				inText = true
			}
		case xml.CharData:
			if inText {
				spans = append(spans, wordSpan{begin, end})
			}
		case xml.EndElement:
			if t.Name.Space != wordNS {
				continue
			}
			switch t.Name.Local {
			case "t":
				inText = false
			case "p":
				fields := paragraphFields(src, spans)
				spans = spans[:0]
				if row != nil {
					row.fields = append(row.fields, fields...)
				} else if e := writeFields(fields, nil); e != nil {
					return nil, e
				}
			case "tr":
				row.end = end
				repeat := false
				for _, f := range row.fields {
					if itemKey(f.key) == "name" {
						repeat = true
						break
					}
				}
				if repeat {
					found = true
					out.Write(src[cursor:row.start])
					for _, item := range items {
						cursor = row.start
						if e := writeFields(row.fields, item); e != nil {
							return nil, e
						}
						out.Write(src[cursor:row.end])
					}
					cursor = row.end
				} else if e := writeFields(row.fields, nil); e != nil {
					return nil, e
				}
				row = nil
			}
		}
	}
	if !found {
		return nil, errors.New("请在 Word 合同模板的商品行使用 {{品名}} 等占位符")
	}
	out.Write(src[cursor:])
	return out.Bytes(), nil
}

func openWord(data []byte) (*zip.Reader, []byte, error) {
	z, e := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if e != nil {
		return nil, nil, errors.New("请使用 .docx 格式的合同模板")
	}
	f, e := z.Open(wordPart)
	if e != nil {
		return nil, nil, errors.New("合同模板缺少 Word 正文")
	}
	defer f.Close()
	const limit = 32 << 20
	src, e := io.ReadAll(io.LimitReader(f, limit+1))
	if e != nil {
		return nil, nil, e
	}
	if len(src) > limit {
		return nil, nil, errors.New("合同模板正文过大")
	}
	return z, src, nil
}

func (s *Store) contract(base string, d Doc, ctx Row) ([]byte, error) {
	var data []byte
	var e error
	if d.Template == "" {
		data, e = forms.ReadFile(wordReference)
	} else {
		for _, t := range s.Templates {
			if t.ID == d.Template && t.Kind == "合同" && t.Ext == ".docx" {
				data, e = os.ReadFile(filepath.Join(base, "templates", t.ID+t.Ext))
				break
			}
		}
		if data == nil && e == nil {
			return nil, errors.New("请选择 Word 合同模板")
		}
	}
	if e != nil {
		return nil, e
	}
	z, src, e := openWord(data)
	if e != nil {
		return nil, e
	}
	filled, e := renderWordXML(src, ctx, d.Items)
	if e != nil {
		return nil, e
	}
	var buf bytes.Buffer
	out := zip.NewWriter(&buf)
	for _, f := range z.File {
		if f.FileInfo().IsDir() {
			continue
		}
		if f.Name == wordPart {
			w, e := out.Create(wordPart)
			if e != nil {
				return nil, e
			}
			if _, e = w.Write(filled); e != nil {
				return nil, e
			}
		} else if e := out.Copy(f); e != nil {
			return nil, e
		}
	}
	if e = out.Close(); e != nil {
		return nil, e
	}
	return buf.Bytes(), nil
}
