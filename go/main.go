package main

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	x "github.com/xuri/excelize/v2"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

//go:embed ui/*
var assets embed.FS

type App struct {
	base, legacy string
	mu           sync.Mutex
	progress     atomic.Int32
	quit         func()
}

func (a *App) progressTo(n int) { a.progress.Store(int32(n)) }
func (a *App) action(q Request) (res Result, e error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if q.Action == "quit" {
		go a.quit()
		return res, nil
	}
	s, e := load(a.base)
	if e != nil {
		return res, e
	}
	if q.Action != "state" && q.Action != "open" && q.Revision != s.Revision {
		return res, errors.New("资料已变化，请重新加载窗口")
	}
	dirty := true
	rm := ""
	switch q.Action {
	case "state":
		dirty = false
	case "put":
		e = s.put(q.Group, q.ID, q.Row)
	case "remove":
		e = s.remove(q.Group, q.IDs)
	case "parse":
		res.Parsed = parse(q.Text)
		return res, nil
	case "import":
		res.Message, e = s.importRows(q.Group, q.Data)
	case "export":
		name, err := s.export(a.base, q.Group)
		res.Files = []string{name}
		return res, err
	case "migrate":
		res.Message, e = s.migrate(a.base, a.legacy)
	case "seal":
		_, e = s.seal(a.base, q.Data)
	case "template":
		e = s.addTemplate(a.base, q.Kind, q.Name, q.Data, q.Default)
	case "default":
		if q.Kind == "Companies" && find(s.Companies, q.ID) != nil {
			s.Defaults[q.Kind] = q.ID
		} else if kindOK(q.Kind) {
			ok := q.ID == ""
			for _, t := range s.Templates {
				if t.Kind == q.Kind && t.ID == q.ID && (t.Kind != "合同" || t.Ext == ".docx") {
					ok = true
				}
			}
			if !ok {
				return res, invalid
			}
			s.Defaults[q.Kind] = q.ID
			delete(s.Defaults, "last"+q.Kind)
		} else {
			return res, invalid
		}
	case "removeTemplate":
		for i, t := range s.Templates {
			if t.ID == q.ID {
				rm = filepath.Join(a.base, "templates", t.ID+t.Ext)
				if s.Defaults["last"+t.Kind] == t.ID {
					delete(s.Defaults, "last"+t.Kind)
				}
				s.Templates = append(s.Templates[:i], s.Templates[i+1:]...)
				if s.Defaults[t.Kind] == t.ID {
					delete(s.Defaults, t.Kind)
				}
				break
			}
		}
		if rm == "" {
			return res, invalid
		}
	case "reference":
		data, err := forms.ReadFile(wordReference)
		if err != nil {
			return res, err
		}
		contract, err := publish(a.base, "合同模板参考", ".docx", data)
		if err != nil {
			return res, err
		}
		res.Files = []string{contract}
		for _, kind := range []string{"报价单", "开单"} {
			f, err := excelReference(kind)
			if err != nil {
				return res, err
			}
			name, err := publishBook(a.base, kind+"模板参考", f)
			f.Close()
			if err != nil {
				return res, err
			}
			res.Files = append(res.Files, name)
		}
		return res, nil
	case "generate":
		a.progressTo(5)
		defer a.progressTo(100)
		res, e = s.generate(a.base, q.Doc, a.progressTo)
		if e == nil {
			d := q.Doc
			s.Defaults["kind"] = d.Kind
			s.Defaults["last"+d.Kind] = d.Template
			s.Defaults["pdf"] = strconv.FormatBool(d.PDF)
			s.Defaults["stamp"] = strconv.FormatBool(d.Stamp)
			s.Defaults["image"] = strconv.FormatBool(d.Image)
		}
	case "pdf":
		a.progressTo(5)
		defer a.progressTo(100)
		f, err := x.OpenReader(bytes.NewReader(q.Data))
		if err != nil {
			return res, err
		}
		f.Close()
		seal := ""
		if q.Doc.Stamp {
			name := find(s.Companies, q.Doc.Company)["seal_image"]
			if !contains(s.Seals, name) {
				return res, errors.New("该公司没有配置印章")
			}
			seal = filepath.Join(a.base, "seals", filepath.Base(name))
		}
		b, err := makePDF(q.Data, ".xlsx", seal, q.Doc.Image, a.progressTo)
		if err != nil {
			return res, err
		}
		name, err := publish(a.base, safe(strings.TrimSuffix(q.Name, filepath.Ext(q.Name))), ".pdf", b)
		res.Files = []string{name}
		return res, err
	case "open":
		if !contains([]string{"", "output", "templates"}, q.Group) {
			return res, invalid
		}
		path := filepath.Join(a.base, q.Group)
		if q.Name != "" {
			if q.Group != "output" || filepath.Base(q.Name) != q.Name || !contains([]string{".docx", ".xlsx", ".pdf"}, filepath.Ext(q.Name)) {
				return res, invalid
			}
			path = filepath.Join(path, q.Name)
		}
		return res, open(path)
	default:
		return res, invalid
	}
	if e != nil {
		return res, e
	}
	if dirty {
		if e = s.save(a.base); e != nil {
			return res, e
		}
		if rm != "" {
			if e = os.Remove(rm); e != nil {
				res.Message = "模板已移除，文件清理失败：" + e.Error()
			}
		}
	}
	s.index()
	res.State = s
	return res, nil
}
func (a *App) handler(host string) http.Handler {
	files, _ := fs.Sub(assets, "ui")
	static := http.FileServer(http.FS(files))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		if r.Host != host {
			http.Error(w, "invalid host", 403)
			return
		}
		switch r.URL.Path {
		case "/progress":
			fmt.Fprint(w, a.progress.Load())
		case "/seal":
			name := r.URL.Query().Get("id")
			if name != filepath.Base(name) || !strings.HasPrefix(name, "seal_") || !contains([]string{".png", ".jpeg"}, filepath.Ext(name)) {
				http.NotFound(w, r)
				return
			}
			http.ServeFile(w, r, filepath.Join(a.base, "seals", name))
		case "/api":
			if r.Method != "POST" || r.Header.Get("Content-Type") != "application/json" || r.Header.Get("Origin") != "http://"+host {
				http.Error(w, "invalid request", 403)
				return
			}
			var req Request
			if e := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<20)).Decode(&req); e != nil {
				http.Error(w, "文件过大或请求格式错误", 400)
				return
			}
			out, e := a.action(req)
			if e != nil {
				http.Error(w, e.Error(), 400)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(out)
		default:
			static.ServeHTTP(w, r)
		}
	})
}
func main() {
	runtime.LockOSThread()
	base := flag.String("home", os.Getenv("CONTRACTG_GO_HOME"), "独立资料目录")
	legacy := flag.String("legacy", "..", "原 Python 工程目录")
	headless := flag.Bool("server", false, "仅运行本机界面服务")
	flag.Parse()
	fatal := func(err error) {
		if *headless {
			log.Fatal(err)
		}
		desktopError(err)
		os.Exit(1)
	}
	if *base == "" {
		root, e := os.UserConfigDir()
		if e != nil {
			fatal(e)
		}
		*base = filepath.Join(root, "contractG-Go")
	}
	home, e := filepath.Abs(*base)
	if e != nil {
		fatal(e)
	}
	if *legacy == ".." {
		if exe, err := os.Executable(); err == nil {
			dir := filepath.Dir(exe)
			for i := 0; i < 6; i++ {
				if _, err = os.Stat(filepath.Join(dir, "src", "launcher.py")); err == nil {
					*legacy = dir
					break
				}
				dir = filepath.Dir(dir)
			}
		}
	}
	old, e := filepath.Abs(*legacy)
	if e != nil {
		fatal(e)
	}
	if _, e = load(home); e != nil {
		fatal(e)
	}
	listener, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		fatal(e)
	}
	host := listener.Addr().String()
	prefix := "/" + id() + "/"
	mux := http.NewServeMux()
	server := http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	a := &App{base: home, legacy: old, quit: func() {
		// Let the browser receive the quit acknowledgement before exiting.
		server.Shutdown(context.Background())
		os.Exit(0)
	}}
	mux.Handle(prefix, http.StripPrefix(strings.TrimSuffix(prefix, "/"), a.handler(host)))
	link := "http://" + host + prefix
	go func() {
		if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
			fatal(err)
		}
	}()
	defer server.Close()
	if *headless {
		fmt.Println(link)
		select {}
	}
	window(link, a)
}
