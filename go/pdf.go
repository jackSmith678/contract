package main

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

func init() { api.DisableConfigDir() }
func office() string {
	home, _ := os.UserHomeDir()
	for _, c := range []string{os.Getenv("CONTRACTG_SOFFICE"), "soffice", "libreoffice", "/Applications/LibreOffice.app/Contents/MacOS/soffice", "/opt/homebrew/bin/soffice", "/usr/local/bin/soffice", `C:\Program Files\LibreOffice\program\soffice.exe`, filepath.Join(home, ".cache/codex-runtimes/codex-primary-runtime/dependencies/bin/override/soffice")} {
		if p, e := exec.LookPath(c); e == nil {
			return p
		}
	}
	return ""
}
func convert(ctx context.Context, dir, ext string) error {
	src := filepath.Join(dir, "input"+ext)
	format := "pdf:calc_pdf_Export"
	if ext == ".docx" {
		format = "pdf:writer_pdf_Export"
	}
	if exe := office(); exe != "" {
		profile := filepath.ToSlash(filepath.Join(dir, "profile"))
		if runtime.GOOS == "windows" {
			profile = "/" + profile
		}
		u := url.URL{Scheme: "file", Path: profile}
		cmd := exec.CommandContext(ctx, exe, "-env:UserInstallation="+u.String(), "--headless", "--convert-to", format, "--outdir", dir, src)
		// Some headless macOS distributions omit Chinese system fonts.
		// Limit the fontconfig override to this conversion process.
		if runtime.GOOS == "darwin" && os.Getenv("FONTCONFIG_FILE") == "" {
			fontFile := filepath.Join(dir, "fonts.conf")
			const config = `<fontconfig><dir>/System/Library/Fonts</dir><dir>/Library/Fonts</dir><dir>~/Library/Fonts</dir><cachedir prefix="xdg">fontconfig</cachedir></fontconfig>`
			if e := os.WriteFile(fontFile, []byte(config), 0600); e != nil {
				return e
			}
			cmd.Env = append(os.Environ(), "FONTCONFIG_FILE="+fontFile)
		}
		b, e := cmd.CombinedOutput()
		if _, err := os.Stat(filepath.Join(dir, "input.pdf")); err != nil || e != nil {
			return fmt.Errorf("LibreOffice 转换失败 %s %v", b, e)
		}
		return nil
	}
	if ext == ".docx" {
		return fmt.Errorf("Word 转 PDF 需要 LibreOffice")
	}
	if runtime.GOOS == "windows" {
		cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", `$ErrorActionPreference="Stop"
$excel=New-Object -ComObject Excel.Application
try {
 $excel.DisplayAlerts=$false
 $excel.AutomationSecurity=3
 $wb=$excel.Workbooks.Open($env:CG_INPUT,0,$true)
 $wb.ExportAsFixedFormat(0,$env:CG_OUTPUT)
} finally {
 if ($wb) { $wb.Close($false) }
 $excel.Quit()
}`)
		cmd.Env = append(os.Environ(), "CG_INPUT="+src, "CG_OUTPUT="+filepath.Join(dir, "input.pdf"))
		if out, e := cmd.CombinedOutput(); e != nil {
			return fmt.Errorf("Excel 转换失败 %s %w", out, e)
		}
		return nil
	}
	return fmt.Errorf("未找到 LibreOffice，请安装后重试，或仅生成 Excel")
}
func raster(ctx context.Context, dir, path string) (string, error) {
	dims, e := api.PageDimsFile(ctx, path)
	if e != nil {
		return "", e
	}
	pdf := fpdf.New("P", "pt", "A4", "")
	pdf.SetAutoPageBreak(false, 0)
	for i, dim := range dims {
		page := fmt.Sprint(i + 1)
		prefix := filepath.Join(dir, page)
		if e = renderPage(ctx, path, page, prefix); e != nil {
			return "", e
		}
		pdf.AddPageFormat("P", fpdf.SizeType{Wd: dim.Width, Ht: dim.Height})
		pdf.Image(prefix+".jpg", 0, 0, dim.Width, dim.Height, false, "JPG", 0, "")
		if pdf.Error() != nil {
			return "", pdf.Error()
		}
	}
	out := filepath.Join(dir, "image.pdf")
	return out, pdf.OutputFileAndClose(out)
}
func makePDF(data []byte, ext, seal string, image bool, progress func(int)) ([]byte, error) {
	dir, e := os.MkdirTemp("", "contractg-*")
	if e != nil {
		return nil, e
	}
	defer os.RemoveAll(dir)
	if e = os.WriteFile(filepath.Join(dir, "input"+ext), data, 0600); e != nil {
		return nil, e
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	progress(20)
	if e = convert(ctx, dir, ext); e != nil {
		return nil, e
	}
	progress(55)
	cfg, e := pdfcpu.ParseResizeConfig("form:A4", types.POINTS)
	if e != nil {
		return nil, e
	}
	path := filepath.Join(dir, "a4.pdf")
	if e = api.ResizeFile(ctx, filepath.Join(dir, "input.pdf"), path, nil, cfg, nil); e != nil {
		return nil, e
	}
	if seal != "" {
		stamped := filepath.Join(dir, "seal.pdf")
		var pages []string
		position := "pos:br, off:-80 80, scale:0.20 rel"
		if ext == ".docx" {
			// The supplier signs in the left column of the final page.
			count, err := api.PageCountFile(ctx, path)
			if err != nil {
				return nil, err
			}
			pages = []string{fmt.Sprint(count)}
			position = "pos:bl, off:130 35, scale:0.17 rel"
		}
		if e = api.AddImageWatermarksFile(ctx, path, stamped, pages, true, seal, position, nil); e != nil {
			return nil, e
		}
		path = stamped
	}
	progress(75)
	if image {
		path, e = raster(ctx, dir, path)
		if e != nil {
			return nil, e
		}
	}
	progress(95)
	return os.ReadFile(path)
}
func (s *Store) generate(base string, d Doc, progress func(int)) (Result, error) {
	var res Result
	ctx, e := s.context(d)
	if e != nil {
		return res, e
	}
	seal := ""
	if d.Stamp {
		name := find(s.Companies, d.Company)["seal_image"]
		if name == "" || !contains(s.Seals, name) {
			return res, fmt.Errorf("请先在公司管理中配置印章")
		}
		seal = filepath.Join(base, "seals", filepath.Base(name))
	}
	var data []byte
	ext, format, num := ".docx", "Word", ctx["合同编号"]
	if d.Kind == "合同" {
		data, e = s.contract(base, d, ctx)
		if e != nil {
			return res, e
		}
	} else {
		ext, format, num = ".xlsx", "Excel", ctx[d.Kind+"编号"]
		f, e := s.workbook(base, d, ctx)
		if e != nil {
			return res, e
		}
		defer f.Close()
		b, e := f.WriteToBuffer()
		if e != nil {
			return res, e
		}
		data = b.Bytes()
	}
	name := strings.Join([]string{safe(ctx["甲方名称"]), safe(ctx["乙方名称"]), safe(d.Date), safe(num), d.Kind}, "_")
	file, e := publish(base, name, ext, data)
	if e != nil {
		return res, e
	}
	res.Files = []string{file}
	s.record(d)
	if d.PDF || d.Stamp || d.Image {
		out, err := makePDF(data, ext, seal, d.Image, progress)
		if err != nil {
			res.Message = format + " 已生成，PDF 失败：" + err.Error()
			return res, nil
		}
		file, err = publish(base, strings.TrimSuffix(file, ext), ".pdf", out)
		if err != nil {
			res.Message = format + " 已生成，PDF 未保存：" + err.Error()
			return res, nil
		}
		res.Files = append(res.Files, file)
	}
	return res, nil
}
